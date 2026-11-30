// Package lyrion bindet Lyrion Media Server (früher Logitech Media Server) an: Bibliothek
// durchsuchen, Alben im Browser abspielen (Dateien über den Server von FerrumCloud weitergereicht),
// Lyrion-Geräte fernsteuern, Favoriten setzen und in einen Ordner der Ablage spiegeln. Jedes
// Konto richtet bis zu drei Server für sich ein; Kennwörter liegen verschlüsselt in der
// Datenbank. Alle Verbindungen laufen über netguard (siehe client.go).
//
// Die Fernbedienung ist die einzige Ausnahme von der Regel "Ton nur im Browser": FerrumCloud gibt
// nie selbst Ton aus, schickt aber auf ausdrücklichen Wunsch Befehle an ein Lyrion-Gerät, das
// dann selbst spielt.
package lyrion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// FileStore ist der Ausschnitt der Ablage, den das Spiegeln braucht. Rechte, Symlinks und Namen
// prüft die Ablage selbst.
type FileStore interface {
	CheckWritable(ctx context.Context, u auth.User, areaID int64, dir string) error
	WriteFileResolved(ctx context.Context, u auth.User, areaID int64, dir, name string, r io.Reader, mode, newName string) (string, error)
	ListTreeAs(ctx context.Context, u auth.User, areaID int64, dir string, limit int) ([]files.TreeFile, error)
	TrashAs(ctx context.Context, u auth.User, areaID int64, p string) error
}

// Notifier ist der Ausschnitt der Hinweise (internal/notify), den das Modul braucht.
type Notifier interface {
	Create(ctx context.Context, userID int64, kind, title, body, link string) error
}

// Sealer verschlüsselt Kennwörter (internal/secrets.Box).
type Sealer interface {
	Seal(purpose, plain string) (string, error)
	Open(purpose, sealed string) (string, error)
}

const (
	maxServers     = 3
	maxAlbums      = 50000
	albumCacheTTL  = 2 * time.Minute
	maxMirrorFiles = 100000
)

type Module struct {
	db       *sql.DB
	log      *slog.Logger
	box      Sealer
	notifier Notifier
	files    FileStore
	now      func() time.Time

	// rpcClient für JSON-RPC und Cover (mit Gesamtfrist), streamClient für Dateien (ohne
	// Gesamtfrist, nur Fristen für Verbindung und Kopf).
	rpcClient    *http.Client
	streamClient *http.Client
	// testLoopback erlaubt in Tests Loopback auch für Nicht-Administratoren (httptest).
	testLoopback bool

	// cacheDir: geholte Titel für die Wiedergabe im Browser (streamcache.go); fetching: laufende
	// Abrufe je Schlüssel.
	cacheDir string
	fetching map[string]chan struct{}

	mu      sync.Mutex
	albums  map[cacheKey]*albumCache
	mirrors map[int64]*mirrorJob

	baseCtx context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

type cacheKey struct {
	user   int64
	server int
}

func New(db *sql.DB, log *slog.Logger) *Module {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	ctx, cancel := context.WithCancel(context.Background())
	m := &Module{
		db:       db,
		log:      log,
		now:      time.Now,
		albums:   map[cacheKey]*albumCache{},
		mirrors:  map[int64]*mirrorJob{},
		fetching: map[string]chan struct{}{},
		baseCtx:  ctx,
		cancel:   cancel,
	}
	m.rpcClient = newClient(30 * time.Second)
	m.streamClient = newClient(0)
	return m
}

func (m *Module) SetSecrets(b Sealer)    { m.box = b }
func (m *Module) SetNotifier(n Notifier) { m.notifier = n }
func (m *Module) SetFiles(f FileStore)   { m.files = f }
func (m *Module) Info() modules.Info {
	return modules.Info{ID: "lyrion", Name: "Lyrion", Icon: "server"}
}

// Wait bricht laufende Spiegelungen ab und wartet auf sie (beim Beenden).
func (m *Module) Wait() {
	m.cancel()
	m.wg.Wait()
}

func (m *Module) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /servers", m.handleServers)
	mux.HandleFunc("POST /servers", m.handleServerCreate)
	mux.HandleFunc("POST /servers/test", m.handleServerTest)
	mux.HandleFunc("PUT /servers/{id}", m.handleServerUpdate)
	mux.HandleFunc("DELETE /servers/{id}", m.handleServerDelete)
	mux.HandleFunc("GET /servers/{id}/status", m.handleStatus)
	mux.HandleFunc("POST /servers/{id}/rescan", m.handleRescan)
	mux.HandleFunc("GET /servers/{id}/albums", m.handleAlbums)
	mux.HandleFunc("GET /servers/{id}/artists", m.handleArtists)
	mux.HandleFunc("GET /servers/{id}/albums/{album}", m.handleAlbum)
	mux.HandleFunc("PUT /servers/{id}/favorites", m.handleFavorite)
	mux.HandleFunc("GET /servers/{id}/cover/{cover}", m.handleCover)
	mux.HandleFunc("GET /servers/{id}/stream/{track}", m.handleStream)
	mux.HandleFunc("GET /servers/{id}/players", m.handlePlayers)
	mux.HandleFunc("GET /servers/{id}/players/{player}/status", m.handlePlayerStatus)
	mux.HandleFunc("POST /servers/{id}/players/{player}/control", m.handleControl)
	mux.HandleFunc("POST /servers/{id}/mirror/plan", m.handleMirrorPlan)
	mux.HandleFunc("POST /servers/{id}/mirror", m.handleMirrorStart)
	mux.HandleFunc("GET /mirror", m.handleMirrorStatus)
	mux.HandleFunc("DELETE /mirror", m.handleMirrorCancel)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.UserFrom(r.Context()); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// --- Antworten und Fehler ---

type apiError struct {
	status int
	code   string
}

func (e apiError) Error() string { return e.code }

var (
	errNotFound   = apiError{http.StatusNotFound, "not_found"}
	errBadRequest = apiError{http.StatusBadRequest, "bad_request"}
)

// connError ist ein Fehler beim Gespräch mit dem Lyrion-Server. Administratoren sehen die
// Meldung, alle anderen nur den Code (wie beim Mailabruf: niemand soll über FerrumCloud das
// Heimnetz abtasten und an den Meldungen erkennen, was auf welchem Port antwortet).
type connError struct {
	code   string
	detail string
}

func (e connError) Error() string { return e.code + ": " + e.detail }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	if err := dec.Decode(v); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return apiError{http.StatusRequestEntityTooLarge, "too_large"}
		}
		return errBadRequest
	}
	return nil
}

func (m *Module) fail(w http.ResponseWriter, r *http.Request, err error) {
	var ae apiError
	if errors.As(err, &ae) {
		writeJSON(w, ae.status, map[string]string{"error": ae.code})
		return
	}
	var ce connError
	if errors.As(err, &ce) {
		body := map[string]string{"error": ce.code}
		if u, ok := auth.UserFrom(r.Context()); ok && u.IsAdmin && ce.detail != "" {
			body["detail"] = ce.detail
		}
		writeJSON(w, http.StatusBadGateway, body)
		return
	}
	if errors.Is(err, context.Canceled) {
		return
	}
	if status, code := files.MediaErrorStatus(err); status != http.StatusInternalServerError && code != "" {
		writeJSON(w, status, map[string]string{"error": code})
		return
	}
	m.log.Error("lyrion", "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
}

func userOf(r *http.Request) auth.User {
	u, _ := auth.UserFrom(r.Context())
	return u
}
