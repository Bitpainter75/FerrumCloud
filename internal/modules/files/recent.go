package files

import (
	"context"
	"net/http"
	"path"
	"strconv"
	"strings"
)

// RecentHit ist eine zuletzt geänderte Datei für die Kachel der Übersicht.
type RecentHit struct {
	AreaID   int64  `json:"area"`
	AreaName string `json:"areaName"`
	Path     string `json:"path"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
	Kind     string `json:"kind"`
}

// handleRecent liefert die zuletzt geänderten Dateien (keine Ordner), neueste zuerst. Gezählt
// werden der eigene persönliche Bereich, gemeinsame und eingebundene Bereiche, soweit das Konto
// lesen darf. Persönliche Bereiche anderer bleiben draußen, auch wenn etwas daraus geteilt ist:
// die Kachel zeigt "deine" Dateien, nicht die Arbeit anderer.
func (m *Module) handleRecent(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 10
	}
	limit = min(limit, 50)
	hits, err := m.recent(r.Context(), v, limit)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, hits)
}

// recent lädt seitenweise aus dem Index und prüft die Rechte erst nach dem Lesen jeder Seite
// (SQLite hat nur eine Verbindung), bis genug zusammen ist oder der Index erschöpft ist.
func (m *Module) recent(ctx context.Context, v *Viewer, limit int) ([]RecentHit, error) {
	areas, err := m.areas.List(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]Area{}
	for _, a := range areas {
		if a.Kind == "personal" && a.OwnerID != v.User.ID {
			continue
		}
		byID[a.ID] = a
	}
	const page = 500
	// Höchstens zehn Runden wie bei der Suche, damit ein großer Index ohne Leserecht die
	// Anfrage nicht beliebig lang macht.
	const rounds = 10
	out := []RecentHit{}
	for round := 0; round < rounds; round++ {
		rows, err := m.db.QueryContext(ctx, `SELECT area_id, path, name, size, mtime FROM files
			WHERE is_dir = 0 ORDER BY mtime DESC, id DESC LIMIT ? OFFSET ?`, page, round*page)
		if err != nil {
			return nil, err
		}
		var batch []RecentHit
		for rows.Next() {
			var h RecentHit
			if err := rows.Scan(&h.AreaID, &h.Path, &h.Name, &h.Size, &h.Modified); err != nil {
				rows.Close()
				return nil, err
			}
			batch = append(batch, h)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
		for _, h := range batch {
			a, ok := byID[h.AreaID]
			if !ok || hasInternalPart(h.Path) || v.Level(a, h.Path) < Read {
				continue
			}
			h.AreaName = a.Name
			h.Kind = kindOfName(h.Name)
			out = append(out, h)
			if len(out) >= limit {
				return out, nil
			}
		}
		if len(batch) < page {
			break
		}
	}
	return out, nil
}

// hasInternalPart: liegt der Pfad im internen Ordner (Papierkorb, Zwischenablage)?
func hasInternalPart(p string) bool {
	for _, part := range strings.Split(p, "/") {
		if isHiddenName(part) {
			return true
		}
	}
	return false
}

// kindOfName ordnet eine Datei nach Endung den Schnellfiltern zu (image, video, audio,
// document), sonst "".
func kindOfName(name string) string {
	ext := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
	if ext == "" {
		return ""
	}
	for kind, exts := range kindExts {
		for _, e := range exts {
			if e == ext {
				return kind
			}
		}
	}
	return ""
}

// Volume ist ein Ort, dessen freier Platz die Systemkachel zeigt: die Datenablage (AreaID 0,
// Name leer) und jeder eingebundene Bereich (Typ mount).
type Volume struct {
	AreaID int64
	Name   string
	Dir    string
}

// Volumes nennt die Datenablage und alle eingebundenen Bereiche für die Systemkachel.
func (m *Module) Volumes(ctx context.Context) ([]Volume, error) {
	areas, err := m.areas.List(ctx)
	if err != nil {
		return nil, err
	}
	out := []Volume{{Dir: m.areas.filesDir}}
	for _, a := range areas {
		if a.Kind == "mount" {
			out = append(out, Volume{AreaID: a.ID, Name: a.Name, Dir: m.areas.AbsRoot(a)})
		}
	}
	return out, nil
}
