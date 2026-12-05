package files

import (
	"context"
	"database/sql"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// Ansicht je Ordner: Raster oder Liste und Sortierung, je Konto auf dem Server gemerkt, damit
// sie auf jedem Gerät gilt. Ein Eintrag gilt für seinen Ordner und alle Unterordner ohne eigenen
// Eintrag; das Auflösen (nächster Vorfahr gewinnt) macht die Oberfläche aus der Liste aller
// Einträge eines Bereichs. Ansichten ohne Ordner (Schnellfilter, Suche, Freigaben) liegen unter
// dem Bereich 0 mit einem festen Schlüssel wie "kind:image".

const maxViewPrefs = 2000

// specialViewKey sind die erlaubten Schlüssel der Ablage für Ansichten ohne Ordner (Bereich 0);
// sie nehmen dieselben Werte wie Ordner. Die Schlüssel der übrigen Bereiche mit eigenen Werten
// stehen in viewkeys.go (sectionViewKeys).
var specialViewKey = regexp.MustCompile(`^(kind:[a-z]{1,16}|search|shares|sites)$`)

type viewPref struct {
	Area int64  `json:"area"`
	Path string `json:"path"`
	View string `json:"view"`
	Sort string `json:"sort"`
	Desc bool   `json:"desc"`
}

func validView(v string) bool { return v == "grid" || v == "list" }
func validSort(s string) bool { return s == "name" || s == "mtime" || s == "size" }

// viewPrefTarget prüft Bereich und Pfad: Bereich 0 nur mit festem Schlüssel, sonst muss das
// Konto den Ordner lesen dürfen. Liefert den bereinigten Pfad.
func (m *Module) viewPrefTarget(ctx context.Context, v *Viewer, area int64, p string) (string, error) {
	if area == 0 {
		if _, ok := sectionViewKeys[p]; !ok && !specialViewKey.MatchString(p) {
			return "", errBadRequest
		}
		return p, nil
	}
	t, err := m.resolve(ctx, v, area, p, Read)
	if err != nil {
		return "", err
	}
	return t.path, nil
}

// handleViewPrefs liefert alle eigenen Einträge eines Bereichs (nur die des Kontos selbst,
// deshalb ohne weitere Rechteprüfung).
func (m *Module) handleViewPrefs(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	area, err := strconv.ParseInt(r.URL.Query().Get("area"), 10, 64)
	if err != nil || area < 0 {
		m.fail(w, errBadRequest)
		return
	}
	rows, err := m.db.QueryContext(r.Context(),
		"SELECT area_id, path, view, sort, sort_desc FROM folder_views WHERE user_id = ? AND area_id = ? ORDER BY path",
		v.User.ID, area)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer rows.Close()
	out := []viewPref{}
	for rows.Next() {
		var p viewPref
		var desc int
		if err := rows.Scan(&p.Area, &p.Path, &p.View, &p.Sort, &desc); err != nil {
			m.fail(w, err)
			return
		}
		p.Desc = desc != 0
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Module) handleViewPrefSet(w http.ResponseWriter, r *http.Request) {
	var req viewPref
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	if req.Area < 0 {
		m.fail(w, errBadRequest)
		return
	}
	if _, section := sectionViewKeys[req.Path]; section && req.Area == 0 {
		if !validSectionPref(req.Path, req.View, req.Sort) {
			m.fail(w, errBadRequest)
			return
		}
	} else if !validView(req.View) || !validSort(req.Sort) {
		m.fail(w, errBadRequest)
		return
	}
	p, err := m.viewPrefTarget(r.Context(), v, req.Area, req.Path)
	if err != nil {
		m.fail(w, err)
		return
	}
	if err := m.setViewPref(r.Context(), v.User.ID, req.Area, p, req.View, req.Sort, req.Desc); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewPref{Area: req.Area, Path: p, View: req.View, Sort: req.Sort, Desc: req.Desc})
}

// setViewPref speichert einen Eintrag und hält höchstens maxViewPrefs je Konto (die ältesten
// fallen weg).
func (m *Module) setViewPref(ctx context.Context, userID, area int64, p, view, sort string, desc bool) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	d := 0
	if desc {
		d = 1
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO folder_views(user_id, area_id, path, view, sort, sort_desc, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id, area_id, path) DO UPDATE SET view = excluded.view, sort = excluded.sort,
			sort_desc = excluded.sort_desc, updated_at = excluded.updated_at`,
		userID, area, p, view, sort, d, time.Now().UnixNano()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM folder_views WHERE user_id = ? AND rowid NOT IN (
		SELECT rowid FROM folder_views WHERE user_id = ? ORDER BY updated_at DESC LIMIT ?)`,
		userID, userID, maxViewPrefs); err != nil {
		return err
	}
	return tx.Commit()
}

// handleViewPrefDelete entfernt den Eintrag eines Ordners, mit recursive=1 auch alle darunter
// ("auf Vorgabe zurücksetzen" bzw. "für Unterordner übernehmen").
func (m *Module) handleViewPrefDelete(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	q := r.URL.Query()
	area, err := strconv.ParseInt(q.Get("area"), 10, 64)
	if err != nil || area < 0 {
		m.fail(w, errBadRequest)
		return
	}
	p, err := m.viewPrefTarget(r.Context(), v, area, q.Get("path"))
	if err != nil {
		m.fail(w, err)
		return
	}
	recursive := q.Get("recursive") == "1" && area != 0
	only := q.Get("below") == "1" && area != 0
	var res sql.Result
	switch {
	case only:
		// Nur die Unterordner: der Ordner selbst behält seinen Eintrag, damit er für alle gilt.
		res, err = m.db.ExecContext(r.Context(), `DELETE FROM folder_views WHERE user_id = ? AND area_id = ?
			AND path != ? AND (? = '' OR substr(path, 1, length(?) + 1) = ? || '/')`, v.User.ID, area, p, p, p, p)
	case recursive:
		res, err = m.db.ExecContext(r.Context(), `DELETE FROM folder_views WHERE user_id = ? AND area_id = ?
			AND (path = ? OR ? = '' OR substr(path, 1, length(?) + 1) = ? || '/')`, v.User.ID, area, p, p, p, p)
	default:
		res, err = m.db.ExecContext(r.Context(), "DELETE FROM folder_views WHERE user_id = ? AND area_id = ? AND path = ?",
			v.User.ID, area, p)
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	n, _ := res.RowsAffected()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": n})
}
