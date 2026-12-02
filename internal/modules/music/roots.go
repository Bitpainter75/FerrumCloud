package music

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// Musikordner je Konto: welche Ordner der Ablage die Bibliothek einliest (Unterordner gehören
// dazu). Ohne Auswahl ist die Bibliothek leer. Gespeichert als JSON in der Tabelle settings unter
// music.roots.<Konto>, mit dem Anlagezeitpunkt des Kontos: eine wiederverwendete Kontonummer erbt
// so nichts (wie bei Lyrion). Wiedergabelisten und der Zustand des Players dürfen Titel von
// außerhalb behalten; Abspielen prüft nur das Leserecht.

const maxRoots = 50

// maxHiddenRoots: so viele zentral zugewiesene Ordner darf ein Konto ausblenden.
const maxHiddenRoots = 200

type musicRoot struct {
	Area int64  `json:"area"`
	Path string `json:"path"`
}

type rootList struct {
	Owner int64       `json:"owner"`
	Roots []musicRoot `json:"roots"`
	// Hidden sind die Kennungen zentral zugewiesener Ordner (Ablage, library_roots), die das
	// Konto für sich ausblendet.
	Hidden []int64 `json:"hidden,omitempty"`
}

func rootsKey(uid int64) string { return "music.roots." + strconv.FormatInt(uid, 10) }

// loadRootList liest eigene Ordner und ausgeblendete Zuweisungen des Kontos.
func (m *Module) loadRootList(ctx context.Context, u auth.User) (rootList, error) {
	empty := rootList{Roots: []musicRoot{}}
	var raw string
	err := m.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", rootsKey(u.ID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, nil
	}
	if err != nil {
		return empty, err
	}
	var l rootList
	if json.Unmarshal([]byte(raw), &l) != nil || l.Owner != u.CreatedAt.Unix() {
		return empty, nil
	}
	if l.Roots == nil {
		l.Roots = []musicRoot{}
	}
	return l, nil
}

func (m *Module) saveRoots(ctx context.Context, u auth.User, roots []musicRoot, hidden []int64) error {
	if len(roots) == 0 && len(hidden) == 0 {
		_, err := m.db.ExecContext(ctx, "DELETE FROM settings WHERE key = ?", rootsKey(u.ID))
		return err
	}
	b, err := json.Marshal(rootList{Owner: u.CreatedAt.Unix(), Roots: roots, Hidden: hidden})
	if err != nil {
		return err
	}
	_, err = m.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, rootsKey(u.ID), string(b))
	if err == nil {
		// Neue Ordner gleich einlesen, nicht erst beim nächsten Takt.
		m.kickMetaNow()
	}
	return err
}

// activeRoots sind die Ordner, die es gibt und die das Konto lesen darf: die eigenen und die
// zentral zugewiesenen, die es nicht ausgeblendet hat.
func (m *Module) activeRoots(ctx context.Context, u auth.User) ([]musicRoot, error) {
	l, err := m.loadRootList(ctx, u)
	if err != nil {
		return nil, err
	}
	out := make([]musicRoot, 0, len(l.Roots))
	seen := map[musicRoot]bool{}
	add := func(r musicRoot) {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	for _, r := range l.Roots {
		if clean, err := m.lib.ReadableDir(ctx, u, r.Area, r.Path); err == nil {
			add(musicRoot{Area: r.Area, Path: clean})
		}
	}
	assigned, err := m.lib.ActiveAssignedRoots(ctx, u, files.LibraryMusic, l.Hidden)
	if err != nil {
		return nil, err
	}
	for _, p := range assigned {
		add(musicRoot{Area: p.AreaID, Path: p.Path})
	}
	return out, nil
}

// LibraryRootsChanged: die Ablage meldet geänderte Zuweisungen von Musikordnern. Die
// Bibliotheken im Speicher gelten nicht mehr, neue Ordner werden gleich eingelesen.
func (m *Module) LibraryRootsChanged() {
	m.dropLibCache()
	m.kickMetaNow()
}

// inRoots sagt, ob ein Pfad in einem der Ordner liegt (der Ordner selbst oder darunter).
func inRoots(area int64, p string, roots []musicRoot) bool {
	for _, r := range roots {
		if r.Area != area {
			continue
		}
		if r.Path == "" || p == r.Path || strings.HasPrefix(p, r.Path+"/") {
			return true
		}
	}
	return false
}

// filterRoots behält die Dateien, die in einem der Ordner liegen.
// rootPlaces übersetzt die Musikordner in Grenzen für die Abfrage der Ablage.
func rootPlaces(roots []musicRoot) []files.MediaPlace {
	out := make([]files.MediaPlace, 0, len(roots))
	for _, r := range roots {
		out = append(out, files.MediaPlace{AreaID: r.Area, Path: r.Path})
	}
	return out
}

func filterRoots(list []files.MediaFile, roots []musicRoot) []files.MediaFile {
	out := make([]files.MediaFile, 0, len(list))
	for _, f := range list {
		if inRoots(f.AreaID, f.Path, roots) {
			out = append(out, f)
		}
	}
	return out
}

// allRoots sammelt die Ordner aller Konten für den Hintergrund-Job (ohne Rechteprüfung; der Job
// liest nur Angaben und antwortet niemandem). Einträge gelöschter Konten zählen nicht.
func (m *Module) allRoots(ctx context.Context) ([]musicRoot, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT key, value FROM settings WHERE key LIKE 'music.roots.%'")
	if err != nil {
		return nil, err
	}
	type entry struct {
		uid int64
		l   rootList
	}
	var entries []entry
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			rows.Close()
			return nil, err
		}
		uid, err := strconv.ParseInt(strings.TrimPrefix(k, "music.roots."), 10, 64)
		var l rootList
		if err == nil && json.Unmarshal([]byte(v), &l) == nil {
			entries = append(entries, entry{uid, l})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Erst alle Zeilen lesen, dann weiter fragen (SQLite hat nur eine Verbindung).
	// Konten, deren Musik oder Ablage abgeschaltet ist (Bereiche je Konto), lesen nichts ein.
	off, err := auth.UsersWithSectionOff(ctx, m.db, auth.SectionMusic)
	if err != nil {
		return nil, err
	}
	noFiles, err := auth.UsersWithSectionOff(ctx, m.db, auth.SectionFiles)
	if err != nil {
		return nil, err
	}
	var out []musicRoot
	for _, e := range entries {
		if off[e.uid] || noFiles[e.uid] {
			continue
		}
		var created int64
		if err := m.db.QueryRowContext(ctx, "SELECT created_at FROM users WHERE id = ?", e.uid).Scan(&created); err != nil {
			continue
		}
		if created == e.l.Owner {
			out = append(out, e.l.Roots...)
		}
	}
	// Zentral zugewiesene Ordner zählen mit (ob ein Konto sie ausblendet, spielt für das
	// Einlesen keine Rolle).
	assigned, err := m.lib.AllAssignedRoots(ctx, files.LibraryMusic)
	if err != nil {
		return nil, err
	}
	for _, p := range assigned {
		out = append(out, musicRoot{Area: p.AreaID, Path: p.Path})
	}
	return out, nil
}

type rootView struct {
	Area int64  `json:"area"`
	Path string `json:"path"`
	OK   bool   `json:"ok"` // es gibt den Ordner und das Konto darf ihn lesen
}

func (m *Module) rootViews(ctx context.Context, u auth.User) ([]rootView, []files.AssignedRootView, error) {
	l, err := m.loadRootList(ctx, u)
	if err != nil {
		return nil, nil, err
	}
	out := make([]rootView, 0, len(l.Roots))
	for _, r := range l.Roots {
		_, err := m.lib.ReadableDir(ctx, u, r.Area, r.Path)
		out = append(out, rootView{Area: r.Area, Path: r.Path, OK: err == nil})
	}
	assigned, err := m.lib.AssignedRootViews(ctx, u, files.LibraryMusic, l.Hidden)
	if err != nil {
		return nil, nil, err
	}
	return out, assigned, nil
}

// handleRootsGet liefert die Musikordner des Kontos.
func (m *Module) handleRootsGet(w http.ResponseWriter, r *http.Request) {
	views, assigned, err := m.rootViews(r.Context(), userOf(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roots": views, "assigned": assigned})
}

// handleRootsPut ersetzt die Liste. Neue Ordner müssen lesbar sein; schon gespeicherte, die es
// nicht mehr gibt, dürfen bleiben (sie zählen nur nicht). hidden (Kennungen zugewiesener Ordner)
// ersetzt die Ausblendungen; fehlt es, bleiben sie.
func (m *Module) handleRootsPut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Roots  []musicRoot `json:"roots"`
		Hidden *[]int64    `json:"hidden"`
	}
	if err := readJSON(w, r, &req, 64<<10); err != nil {
		m.fail(w, err)
		return
	}
	if len(req.Roots) > maxRoots {
		m.fail(w, apiError{http.StatusBadRequest, "too_many_roots"})
		return
	}
	u := userOf(r)
	ctx := r.Context()
	oldList, err := m.loadRootList(ctx, u)
	if err != nil {
		m.fail(w, err)
		return
	}
	hidden := oldList.Hidden
	if req.Hidden != nil {
		if len(*req.Hidden) > maxHiddenRoots {
			m.fail(w, apiError{http.StatusBadRequest, "too_many_roots"})
			return
		}
		if hidden, err = m.lib.KeepAssignedHidden(ctx, u, files.LibraryMusic, *req.Hidden); err != nil {
			m.fail(w, err)
			return
		}
	}
	known := map[musicRoot]bool{}
	for _, o := range oldList.Roots {
		known[o] = true
	}
	seen := map[musicRoot]bool{}
	roots := make([]musicRoot, 0, len(req.Roots))
	for _, rt := range req.Roots {
		rt.Path = strings.Trim(rt.Path, "/")
		if clean, err := m.lib.ReadableDir(ctx, u, rt.Area, rt.Path); err == nil {
			rt.Path = clean
		} else if !known[rt] {
			m.fail(w, err)
			return
		}
		if seen[rt] {
			continue
		}
		seen[rt] = true
		roots = append(roots, rt)
	}
	if err := m.saveRoots(ctx, u, roots, hidden); err != nil {
		m.fail(w, err)
		return
	}
	m.dropLibCache()
	views, assigned, err := m.rootViews(ctx, u)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roots": views, "assigned": assigned})
}
