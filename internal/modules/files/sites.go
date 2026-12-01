package files

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Veröffentlichte Seiten: ein Ordner mit Markdown-Dateien (in der Oberfläche immer ein Wiki) wird
// unter /p/<slug> zu einer eigenen Website im Leselayout des Wikis. Sichtbar für alle, mit
// Kennwort (wie Freigabelinks) oder nur für angemeldete Konten mit Leserecht auf den Ordner.
// Anlegen darf nur, wer auf dem Ordner Rechte vergeben darf, wie bei Freigabelinks. Je Ordner gibt
// es höchstens eine Veröffentlichung.

const (
	// siteKindDocs ist die einzige Art. Die Spalte kind bleibt in der Tabelle; frühere Blogs
	// werden wie eine Dokumentation gezeigt.
	siteKindDocs = "docs"

	siteVisPublic   = "public"
	siteVisPassword = "password"
	siteVisAccounts = "accounts"
)

var (
	siteSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,62}[a-z0-9]$`)
	siteAccent      = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

	errInvalidSlug  = apiError{http.StatusBadRequest, "invalid_slug"}
	errSlugTaken    = apiError{http.StatusConflict, "slug_taken"}
	errInvalidSite  = apiError{http.StatusBadRequest, "invalid_site"}
	errSiteNotDir   = apiError{http.StatusBadRequest, "not_a_folder"}
	errSiteNoPasswd = apiError{http.StatusBadRequest, "weak_password"}
	errSiteExists   = apiError{http.StatusConflict, "already_published"}
)

type site struct {
	ID          int64  `json:"id"`
	Slug        string `json:"slug"`
	AreaID      int64  `json:"areaId"`
	AreaName    string `json:"areaName"`
	Path        string `json:"path"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Accent      string `json:"accent"`
	Theme       string `json:"theme"`
	Logo        string `json:"logo"`
	Visibility  string `json:"visibility"`
	HasPassword bool   `json:"hasPassword"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
	URL         string `json:"url"`
	CustomCSS   string `json:"customCss"`

	ownerID      int64
	ownerName    string
	passwordHash string
}

func (s site) lock() lock {
	return lock{scope: "site|", id: s.ID, passwordHash: s.passwordHash, cookieName: "fnx_site_" + strconv.FormatInt(s.ID, 10)}
}

const siteSelect = `SELECT s.id, s.slug, s.area_id, a.name, s.path, s.kind, s.title, s.subtitle, s.accent,
		s.theme, s.logo, s.visibility, s.password_hash, s.owner_id, ifnull(u.username, ''), s.created_at, s.updated_at, s.custom_css
	FROM sites s JOIN areas a ON a.id = s.area_id LEFT JOIN users u ON u.id = s.owner_id`

func scanSite(row interface{ Scan(...any) error }) (site, error) {
	var s site
	err := row.Scan(&s.ID, &s.Slug, &s.AreaID, &s.AreaName, &s.Path, &s.Kind, &s.Title, &s.Subtitle, &s.Accent,
		&s.Theme, &s.Logo, &s.Visibility, &s.passwordHash, &s.ownerID, &s.ownerName, &s.CreatedAt, &s.UpdatedAt, &s.CustomCSS)
	if errors.Is(err, sql.ErrNoRows) {
		return site{}, errNotFound
	}
	if err != nil {
		return site{}, err
	}
	s.HasPassword = s.passwordHash != ""
	s.URL = "/p/" + s.Slug
	s.Kind = siteKindDocs
	return s, nil
}

func (m *Module) siteBySlug(ctx context.Context, slug string) (site, error) {
	if !siteSlugPattern.MatchString(slug) {
		return site{}, errNotFound
	}
	return scanSite(m.db.QueryRowContext(ctx, siteSelect+" WHERE s.slug = ?", slug))
}

// siteAt sucht die Veröffentlichung eines Ordners. Gibt es aus früheren Fassungen mehrere, gilt
// die älteste.
func (m *Module) siteAt(ctx context.Context, areaID int64, p string) (site, bool, error) {
	s, err := scanSite(m.db.QueryRowContext(ctx, siteSelect+" WHERE s.area_id = ? AND s.path = ? ORDER BY s.id LIMIT 1", areaID, p))
	if errors.Is(err, errNotFound) {
		return site{}, false, nil
	}
	if err != nil {
		return site{}, false, err
	}
	return s, true, nil
}

func (m *Module) siteByID(ctx context.Context, id int64) (site, error) {
	return scanSite(m.db.QueryRowContext(ctx, siteSelect+" WHERE s.id = ?", id))
}

// siteReq sind die Felder zum Anlegen und Ändern. area und path zählen nur beim Anlegen. Eine
// Art (früher docs oder blog) wird nicht mehr angenommen; ein mitgeschicktes Feld kind überliest
// der Server.
type siteReq struct {
	Area       int64  `json:"area"`
	Path       string `json:"path"`
	Slug       string `json:"slug"`
	Title      string `json:"title"`
	Subtitle   string `json:"subtitle"`
	Accent     string `json:"accent"`
	Theme      string `json:"theme"`
	Logo       string `json:"logo"`
	Visibility string `json:"visibility"`
	Password   string `json:"password"`
	// CustomCSS: eigenes CSS (sites_css.go). Fehlt das Feld, bleibt beim Ändern das bisherige.
	CustomCSS *string `json:"customCss"`
}

// normalize prüft und vereinheitlicht die Angaben. Leere Werte bekommen die Vorgaben.
func (req *siteReq) normalize() error {
	req.Slug = strings.ToLower(strings.TrimSpace(req.Slug))
	if !siteSlugPattern.MatchString(req.Slug) || strings.Contains(req.Slug, "--") {
		return errInvalidSlug
	}
	if req.Theme == "" {
		req.Theme = "auto"
	}
	if req.Theme != "light" && req.Theme != "dark" && req.Theme != "auto" {
		return errInvalidSite
	}
	if req.Accent == "" {
		req.Accent = "#f08a1a"
	}
	if !siteAccent.MatchString(req.Accent) {
		return errInvalidSite
	}
	req.Accent = strings.ToLower(req.Accent)
	if req.Visibility == "" {
		req.Visibility = siteVisPublic
	}
	if req.Visibility != siteVisPublic && req.Visibility != siteVisPassword && req.Visibility != siteVisAccounts {
		return errInvalidSite
	}
	req.Title = strings.TrimSpace(req.Title)
	req.Subtitle = strings.TrimSpace(req.Subtitle)
	if utf8.RuneCountInString(req.Title) > 120 || utf8.RuneCountInString(req.Subtitle) > 200 ||
		strings.ContainsRune(req.Title+req.Subtitle, 0) {
		return errInvalidSite
	}
	if req.Logo != "" {
		clean, err := cleanRel(req.Logo)
		if err != nil || clean == "" || hiddenSitePath(clean) {
			return errInvalidSite
		}
		req.Logo = clean
	}
	if req.CustomCSS != nil {
		if err := checkSiteCSS(*req.CustomCSS); err != nil {
			return err
		}
	}
	return checkSharePassword(req.Password)
}

// hiddenSitePath: ein Pfad, der durch einen Teil mit "." oder "_" am Anfang führt, gehört nicht
// zur veröffentlichten Seite (Entwürfe, Vorlagen, Systemdateien).
func hiddenSitePath(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if strings.HasPrefix(part, ".") || strings.HasPrefix(part, "_") {
			return true
		}
	}
	return false
}

func (m *Module) slugTaken(ctx context.Context, slug string, exceptID int64) bool {
	var id int64
	err := m.db.QueryRowContext(ctx, "SELECT id FROM sites WHERE slug = ?", slug).Scan(&id)
	return err == nil && id != exceptID
}

func (m *Module) handleSiteList(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFrom(r.Context())
	if !ok {
		m.fail(w, errForbidden)
		return
	}
	rows, err := m.db.QueryContext(r.Context(), siteSelect+" WHERE s.owner_id = ? ORDER BY s.created_at DESC, s.id DESC", u.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer rows.Close()
	out := []site{}
	for rows.Next() {
		s, err := scanSite(rows)
		if err != nil {
			m.fail(w, err)
			return
		}
		out = append(out, s)
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Module) handleSiteCheck(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("slug")))
	valid := siteSlugPattern.MatchString(slug) && !strings.Contains(slug, "--")
	writeJSON(w, http.StatusOK, map[string]bool{"valid": valid, "available": valid && !m.slugTaken(r.Context(), slug, 0)})
}

func (m *Module) handleSiteCreate(w http.ResponseWriter, r *http.Request) {
	var req siteReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	if err := req.normalize(); err != nil {
		m.failSiteReq(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	t, err := m.resolve(r.Context(), v, req.Area, req.Path, Manage)
	if err != nil {
		m.fail(w, err)
		return
	}
	if t.path == "" {
		m.fail(w, errShareRootForbidden)
		return
	}
	if err := m.requireDir(t); err != nil {
		m.fail(w, err)
		return
	}
	hash := ""
	if req.Visibility == siteVisPassword {
		if req.Password == "" {
			m.fail(w, errSiteNoPasswd)
			return
		}
		if hash, err = auth.HashPassword(req.Password); err != nil {
			m.fail(w, err)
			return
		}
	}
	if m.slugTaken(r.Context(), req.Slug, 0) {
		m.fail(w, errSlugTaken)
		return
	}
	if _, ok, err := m.siteAt(r.Context(), t.area.ID, t.path); err != nil {
		m.fail(w, err)
		return
	} else if ok {
		m.fail(w, errSiteExists)
		return
	}
	now := m.now().Unix()
	css := ""
	if req.CustomCSS != nil {
		css = *req.CustomCSS
	}
	res, err := m.db.ExecContext(r.Context(), `INSERT INTO sites(slug, area_id, path, kind, title, subtitle, accent, theme, logo,
			visibility, password_hash, owner_id, created_at, updated_at, custom_css) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Slug, t.area.ID, t.path, siteKindDocs, req.Title, req.Subtitle, req.Accent, req.Theme, req.Logo,
		req.Visibility, hash, v.User.ID, now, now, css)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			m.fail(w, errSlugTaken)
			return
		}
		m.fail(w, err)
		return
	}
	id, _ := res.LastInsertId()
	s, err := m.siteByID(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, s)
}

// requireDir prüft, dass ein geprüfter Ort ein Ordner ist.
func (m *Module) requireDir(t target) error {
	root, err := m.areas.Open(t.area)
	if err != nil {
		return err
	}
	defer root.Close()
	st, err := root.Lstat(t.path)
	if err != nil {
		return errNotFound
	}
	if !st.IsDir() {
		return errSiteNotDir
	}
	return nil
}

// ownSite lädt eine Seite des angemeldeten Kontos; fremde gelten als nicht vorhanden.
func (m *Module) ownSite(r *http.Request) (site, error) {
	u, ok := auth.UserFrom(r.Context())
	if !ok {
		return site{}, errForbidden
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	s, err := m.siteByID(r.Context(), id)
	if err != nil || s.ownerID != u.ID {
		return site{}, errNotFound
	}
	return s, nil
}

// handleSiteUpdate ändert eine Seite. Ordner und Bereich bleiben (sie ziehen beim Verschieben des
// Ordners von selbst mit); ein leeres Kennwort lässt ein bestehendes unverändert.
func (m *Module) handleSiteUpdate(w http.ResponseWriter, r *http.Request) {
	s, err := m.ownSite(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var req siteReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	if err := req.normalize(); err != nil {
		m.failSiteReq(w, err)
		return
	}
	if m.slugTaken(r.Context(), req.Slug, s.ID) {
		m.fail(w, errSlugTaken)
		return
	}
	hash := ""
	if req.Visibility == siteVisPassword {
		hash = s.passwordHash
		if req.Password != "" {
			if hash, err = auth.HashPassword(req.Password); err != nil {
				m.fail(w, err)
				return
			}
		}
		if hash == "" {
			m.fail(w, errSiteNoPasswd)
			return
		}
	}
	css := s.CustomCSS
	if req.CustomCSS != nil {
		css = *req.CustomCSS
	}
	_, err = m.db.ExecContext(r.Context(), `UPDATE sites SET slug = ?, kind = ?, title = ?, subtitle = ?, accent = ?, theme = ?,
			logo = ?, visibility = ?, password_hash = ?, custom_css = ?, updated_at = ? WHERE id = ?`,
		req.Slug, siteKindDocs, req.Title, req.Subtitle, req.Accent, req.Theme, req.Logo, req.Visibility, hash, css, m.now().Unix(), s.ID)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			m.fail(w, errSlugTaken)
			return
		}
		m.fail(w, err)
		return
	}
	s, err = m.siteByID(r.Context(), s.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (m *Module) handleSiteDelete(w http.ResponseWriter, r *http.Request) {
	s, err := m.ownSite(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), "DELETE FROM sites WHERE id = ?", s.ID); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
