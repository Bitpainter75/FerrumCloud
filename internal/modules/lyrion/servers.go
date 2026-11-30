package lyrion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Die Server eines Kontos liegen als JSON in der Tabelle settings unter lyrion.servers.<Konto>
// (höchstens drei, eine eigene Tabelle lohnt nicht). Das Kennwort steht darin nur
// verschlüsselt (Zweck lyrion.password). Weil Kontonummern nach dem Löschen eines Kontos wieder
// vergeben werden können, trägt der Eintrag den Anlagezeitpunkt des Kontos; passt er nicht,
// gehört der Eintrag einem gelöschten Konto und wird verworfen.

const passwordPurpose = "lyrion.password"

type server struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"` // verschlüsselt
}

type serverList struct {
	Owner   int64    `json:"owner"`
	Servers []server `json:"servers"`
}

// serverView ist die Antwort an die Oberfläche: ohne Kennwort.
type serverView struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Username    string `json:"username"`
	HasPassword bool   `json:"hasPassword"`
}

func viewOf(s server) serverView {
	return serverView{ID: s.ID, Name: s.Name, URL: s.URL, Username: s.Username, HasPassword: s.Password != ""}
}

func serversKey(userID int64) string { return "lyrion.servers." + strconv.FormatInt(userID, 10) }

func ownerStamp(u auth.User) int64 { return u.CreatedAt.Unix() }

func (m *Module) loadServers(ctx context.Context, u auth.User) ([]server, error) {
	var raw string
	err := m.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", serversKey(u.ID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return []server{}, nil
	}
	if err != nil {
		return nil, err
	}
	var l serverList
	if json.Unmarshal([]byte(raw), &l) != nil || l.Owner != ownerStamp(u) {
		return []server{}, nil
	}
	if l.Servers == nil {
		l.Servers = []server{}
	}
	return l.Servers, nil
}

func (m *Module) saveServers(ctx context.Context, u auth.User, list []server) error {
	if len(list) == 0 {
		_, err := m.db.ExecContext(ctx, "DELETE FROM settings WHERE key = ?", serversKey(u.ID))
		return err
	}
	b, err := json.Marshal(serverList{Owner: ownerStamp(u), Servers: list})
	if err != nil {
		return err
	}
	_, err = m.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, serversKey(u.ID), string(b))
	return err
}

// serverFor liefert einen eigenen Server; fremde und unbekannte Nummern ergeben 404.
func (m *Module) serverFor(r *http.Request) (server, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return server{}, errNotFound
	}
	list, err := m.loadServers(r.Context(), userOf(r))
	if err != nil {
		return server{}, err
	}
	for _, s := range list {
		if s.ID == id {
			return s, nil
		}
	}
	return server{}, errNotFound
}

// normalizeURL macht aus einer Eingabe die Basisadresse eines Servers: http oder https, mit
// Rechner, ohne Pfad, Zugangsdaten, Abfrage und Anker. Ohne Schema gilt http, ohne Port der des
// Schemas (80 bzw. 443), nicht der von Lyrion: dessen Port ist je Installation verschieden (9000,
// oft 9002), und hinter einem Reverse Proxy mit https gibt es gar keinen eigenen. Der Port wird
// immer ausdrücklich gespeichert, damit gleiche Adressen gleich aussehen.
func normalizeURL(in string) (string, error) {
	in = strings.TrimSpace(in)
	if in == "" || len(in) > 300 {
		return "", errInvalidURL
	}
	if !strings.Contains(in, "://") {
		in = "http://" + in
	}
	u, err := url.Parse(in)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || strings.Trim(u.Path, "/") != "" {
		return "", errInvalidURL
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return "", errInvalidURL
	}
	port := u.Port()
	if port == "" {
		port = "80"
		if u.Scheme == "https" {
			port = "443"
		}
	}
	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		return "", errInvalidURL
	}
	return u.Scheme + "://" + net.JoinHostPort(host, port), nil
}

var (
	errInvalidURL   = apiError{http.StatusBadRequest, "invalid_url"}
	errInvalidName  = apiError{http.StatusBadRequest, "invalid_name"}
	errTooMany      = apiError{http.StatusConflict, "too_many_servers"}
	errNoEncryption = apiError{http.StatusInternalServerError, "secrets_unavailable"}
)

type serverReq struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password"`
	// ID nur bei "Verbindung testen" eines vorhandenen Servers ohne neues Kennwort.
	ID int `json:"id"`
}

func (req *serverReq) clean() error {
	req.Name = strings.TrimSpace(req.Name)
	req.Username = strings.TrimSpace(req.Username)
	if req.Name == "" || utf8.RuneCountInString(req.Name) > 60 {
		return errInvalidName
	}
	if len(req.Username) > 200 || len(req.Password) > 500 {
		return errBadRequest
	}
	u, err := normalizeURL(req.URL)
	if err != nil {
		return err
	}
	req.URL = u
	return nil
}

func (m *Module) seal(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if m.box == nil {
		return "", errNoEncryption
	}
	return m.box.Seal(passwordPurpose, plain)
}

func (m *Module) handleServers(w http.ResponseWriter, r *http.Request) {
	list, err := m.loadServers(r.Context(), userOf(r))
	if err != nil {
		m.fail(w, r, err)
		return
	}
	out := make([]serverView, 0, len(list))
	for _, s := range list {
		out = append(out, viewOf(s))
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Module) handleServerCreate(w http.ResponseWriter, r *http.Request) {
	var req serverReq
	if err := readJSON(w, r, &req); err != nil {
		m.fail(w, r, err)
		return
	}
	if err := req.clean(); err != nil {
		m.fail(w, r, err)
		return
	}
	u := userOf(r)
	list, err := m.loadServers(r.Context(), u)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	if len(list) >= maxServers {
		m.fail(w, r, errTooMany)
		return
	}
	sealed, err := m.seal(req.Password)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	id := 1
	for _, s := range list {
		if s.ID >= id {
			id = s.ID + 1
		}
	}
	s := server{ID: id, Name: req.Name, URL: req.URL, Username: req.Username, Password: sealed}
	if s.Username == "" {
		s.Password = ""
	}
	if err := m.saveServers(r.Context(), u, append(list, s)); err != nil {
		m.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, viewOf(s))
}

// handleServerUpdate: leeres Kennwort behält das alte, leerer Benutzer entfernt beide.
func (m *Module) handleServerUpdate(w http.ResponseWriter, r *http.Request) {
	s, err := m.serverFor(r)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	var req serverReq
	if err := readJSON(w, r, &req); err != nil {
		m.fail(w, r, err)
		return
	}
	if err := req.clean(); err != nil {
		m.fail(w, r, err)
		return
	}
	if req.Password != "" {
		if s.Password, err = m.seal(req.Password); err != nil {
			m.fail(w, r, err)
			return
		}
	}
	s.Name, s.URL, s.Username = req.Name, req.URL, req.Username
	if s.Username == "" {
		s.Password = ""
	}
	u := userOf(r)
	list, err := m.loadServers(r.Context(), u)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	for i := range list {
		if list[i].ID == s.ID {
			list[i] = s
		}
	}
	if err := m.saveServers(r.Context(), u, list); err != nil {
		m.fail(w, r, err)
		return
	}
	m.dropCache(u.ID, s.ID)
	writeJSON(w, http.StatusOK, viewOf(s))
}

func (m *Module) handleServerDelete(w http.ResponseWriter, r *http.Request) {
	s, err := m.serverFor(r)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	u := userOf(r)
	list, err := m.loadServers(r.Context(), u)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	out := list[:0]
	for _, x := range list {
		if x.ID != s.ID {
			out = append(out, x)
		}
	}
	if err := m.saveServers(r.Context(), u, out); err != nil {
		m.fail(w, r, err)
		return
	}
	m.db.ExecContext(r.Context(), "DELETE FROM settings WHERE key = ?", manifestKey(u.ID, s.ID))
	m.dropCache(u.ID, s.ID)
	w.WriteHeader(http.StatusNoContent)
}

// handleServerTest prüft Adresse und Zugang, ohne zu speichern. Mit id und ohne Kennwort gilt
// das gespeicherte Kennwort dieses (eigenen) Servers.
func (m *Module) handleServerTest(w http.ResponseWriter, r *http.Request) {
	var req serverReq
	if err := readJSON(w, r, &req); err != nil {
		m.fail(w, r, err)
		return
	}
	if req.Name == "" {
		req.Name = "test"
	}
	if err := req.clean(); err != nil {
		m.fail(w, r, err)
		return
	}
	s := server{URL: req.URL, Username: req.Username}
	if req.Password != "" {
		sealed, err := m.seal(req.Password)
		if err != nil {
			m.fail(w, r, err)
			return
		}
		s.Password = sealed
	} else if req.ID > 0 && req.Username != "" {
		list, err := m.loadServers(r.Context(), userOf(r))
		if err != nil {
			m.fail(w, r, err)
			return
		}
		for _, x := range list {
			if x.ID == req.ID {
				s.Password = x.Password
			}
		}
	}
	st, err := m.serverStatus(r.Context(), userOf(r), s)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}
