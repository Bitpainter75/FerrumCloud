// Package bookmarks sind die Lesezeichen von FerrumCloud: private Lesezeichen je Konto mit
// Ordnern, Schlagworten und Notiz, Titel, Beschreibung und Symbol holt der Server selbst. Import
// und Export im HTML-Format der Browser. Abgleich mit Browsern und Handy über Floccus mit der
// Linkwarden-Schnittstelle (linkwarden.go).
package bookmarks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules"
	"github.com/Bitpainter75/FerrumCloud/internal/settings"
)

// Grenzen.
const (
	maxURLLen         = 4096
	maxTitleLen       = 500
	maxDescriptionLen = 2000
	maxNoteLen        = 10000
	maxNameLen        = 200 // Ordner
	maxTagLen         = 64
	maxTagsPerItem    = 50
	maxBatch          = 1000
	maxImportBytes    = 10 << 20
	maxImportItems    = 50000
	defaultLimit      = 100
	maxLimit          = 500
	maxParallelFetch  = 4
)

type Module struct {
	db       *sql.DB
	settings *settings.Store
	log      *slog.Logger
	now      func() time.Time
	fetcher  *fetcher
}

// New baut das Modul.
func New(db *sql.DB, log *slog.Logger) *Module {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	m := &Module{db: db, settings: settings.New(db), log: log, now: time.Now}
	m.fetcher = newFetcher(m.allowPrivate)
	return m
}

// allowPrivate liest die Einstellung bei jedem Abruf frisch.
func (m *Module) allowPrivate() bool {
	return m.settings.BoolValue(context.Background(), settings.BookmarksPrivate)
}

func (m *Module) Info() modules.Info {
	return modules.Info{ID: "bookmarks", Name: "Bookmarks", Icon: "bookmark"}
}

func (m *Module) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /folders", m.handleFolders)
	mux.HandleFunc("POST /folders", m.handleFolderCreate)
	mux.HandleFunc("PUT /folders/{id}", m.handleFolderUpdate)
	mux.HandleFunc("DELETE /folders/{id}", m.handleFolderDelete)

	mux.HandleFunc("GET /tags", m.handleTags)
	mux.HandleFunc("PUT /tags/{id}", m.handleTagUpdate)
	mux.HandleFunc("DELETE /tags/{id}", m.handleTagDelete)

	mux.HandleFunc("GET /bookmarks", m.handleList)
	mux.HandleFunc("POST /bookmarks", m.handleCreate)
	mux.HandleFunc("POST /bookmarks/batch", m.handleBatch)
	mux.HandleFunc("GET /bookmarks/{id}", m.handleGet)
	mux.HandleFunc("PUT /bookmarks/{id}", m.handleUpdate)
	mux.HandleFunc("DELETE /bookmarks/{id}", m.handleDelete)
	mux.HandleFunc("POST /bookmarks/{id}/refresh", m.handleRefresh)
	mux.HandleFunc("GET /bookmarks/{id}/icon", m.handleIcon)
	mux.HandleFunc("POST /meta", m.handleMeta)

	mux.HandleFunc("POST /import", m.handleImport)
	mux.HandleFunc("GET /export", m.handleExport)
	return m.withUser(mux)
}

// withUser verlangt ein angemeldetes Konto; der Server stellt die Anmeldung davor, das hier ist
// nur die zweite Sicherung.
func (m *Module) withUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.UserFrom(r.Context()); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func userID(r *http.Request) int64 {
	u, _ := auth.UserFrom(r.Context())
	return u.ID
}

// --- Fehler und Antworten ---

type apiError struct {
	status  int
	code    string
	message string
}

func (e apiError) Error() string { return e.code }

var (
	errNotFound   = apiError{status: http.StatusNotFound, code: "not_found"}
	errBadRequest = apiError{status: http.StatusBadRequest, code: "bad_request"}
)

func badRequest(code string) error { return apiError{status: http.StatusBadRequest, code: code} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (m *Module) fail(w http.ResponseWriter, err error) {
	var ae apiError
	if errors.As(err, &ae) {
		body := map[string]string{"error": ae.code}
		if ae.message != "" {
			body["message"] = ae.message
		}
		writeJSON(w, ae.status, body)
		return
	}
	m.log.Error("bookmarks", "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
}

// readBody liest JSON (höchstens 1 MiB).
func readBody(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		return errBadRequest
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errNotFound
	}
	return id, nil
}
