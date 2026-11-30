package music

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

// item ist ein Eintrag einer Wiedergabeliste oder der Warteschlange.
type item struct {
	AreaID  int64  `json:"area"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
}

// UnmarshalJSON setzt enabled auf true, wenn es fehlt.
func (it *item) UnmarshalJSON(b []byte) error {
	type raw struct {
		AreaID  int64  `json:"area"`
		Path    string `json:"path"`
		Enabled *bool  `json:"enabled"`
	}
	var r raw
	if err := json.Unmarshal(b, &r); err != nil {
		return err
	}
	it.AreaID, it.Path, it.Enabled = r.AreaID, r.Path, r.Enabled == nil || *r.Enabled
	return nil
}

// validItemPath prüft einen Pfad im Bereich: relativ, ohne "..", ohne internen Ordner, eine
// Musikdatei. Rechte prüft erst das Abspielen (die Ablage); eine Liste darf auf Dateien zeigen,
// die später fehlen.
func validItemPath(p string) (string, bool) {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.ContainsRune(p, 0) {
		return "", false
	}
	clean := path.Clean(p)
	if clean != p || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", false
	}
	for _, part := range strings.Split(clean, "/") {
		if strings.EqualFold(part, ".ferrumnix") {
			return "", false
		}
	}
	if !isAudio(clean) {
		return "", false
	}
	return clean, true
}

func validItems(items []item, limit int) ([]item, error) {
	if len(items) > limit {
		return nil, apiError{http.StatusBadRequest, "too_many_items"}
	}
	out := make([]item, 0, len(items))
	for _, it := range items {
		p, ok := validItemPath(it.Path)
		if !ok || it.AreaID <= 0 {
			return nil, apiError{http.StatusBadRequest, "invalid_item"}
		}
		out = append(out, item{AreaID: it.AreaID, Path: p, Enabled: it.Enabled})
	}
	return out, nil
}

func validName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 120 || strings.ContainsAny(name, "\x00\r\n") {
		return "", false
	}
	return name, true
}

type playlistSummary struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Count     int    `json:"count"`
	Items     []item `json:"items"`
	UpdatedAt int64  `json:"updatedAt"`
}

type playlist struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Items     []item `json:"items"`
	UpdatedAt int64  `json:"updatedAt"`
}

func (m *Module) handlePlaylists(w http.ResponseWriter, r *http.Request) {
	rows, err := m.db.QueryContext(r.Context(), `SELECT p.id, p.name, p.updated_at,
		(SELECT COUNT(*) FROM music_playlist_items i WHERE i.playlist_id = p.id)
		FROM music_playlists p WHERE p.user_id = ? ORDER BY lower(p.name), p.id`, userOf(r).ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer rows.Close()
	out := []playlistSummary{}
	for rows.Next() {
		var s playlistSummary
		if err := rows.Scan(&s.ID, &s.Name, &s.UpdatedAt, &s.Count); err != nil {
			m.fail(w, err)
			return
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		m.fail(w, err)
		return
	}
	rows.Close()
	// Einträge erst nach dem Schließen der Ergebnismenge laden (nur eine Verbindung).
	for i := range out {
		pl, err := m.ownPlaylist(r.Context(), userOf(r).ID, strconv.FormatInt(out[i].ID, 10))
		if err != nil {
			m.fail(w, err)
			return
		}
		out[i].Items = pl.Items
	}
	writeJSON(w, http.StatusOK, out)
}

type playlistBody struct {
	Name  *string `json:"name"`
	Items *[]item `json:"items"`
}

func (m *Module) handlePlaylistCreate(w http.ResponseWriter, r *http.Request) {
	var b playlistBody
	if err := readJSON(w, r, &b, 4<<20); err != nil {
		m.fail(w, err)
		return
	}
	if b.Name == nil {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_name"})
		return
	}
	var items []item
	if b.Items != nil {
		items = *b.Items
	}
	pl, err := m.createPlaylist(r.Context(), userOf(r).ID, *b.Name, items)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, pl)
}

func (m *Module) createPlaylist(ctx context.Context, userID int64, name string, items []item) (playlist, error) {
	n, ok := validName(name)
	if !ok {
		return playlist{}, apiError{http.StatusBadRequest, "invalid_name"}
	}
	items, err := validItems(items, maxPlaylistLen)
	if err != nil {
		return playlist{}, err
	}
	var count int
	if err := m.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM music_playlists WHERE user_id = ?", userID).Scan(&count); err != nil {
		return playlist{}, err
	}
	if count >= maxPlaylists {
		return playlist{}, apiError{http.StatusConflict, "too_many_playlists"}
	}
	now := m.now().Unix()
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return playlist{}, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "INSERT INTO music_playlists(user_id, name, created_at, updated_at) VALUES(?, ?, ?, ?)",
		userID, n, now, now)
	if err != nil {
		return playlist{}, err
	}
	id, _ := res.LastInsertId()
	if err := insertItems(ctx, tx, id, items); err != nil {
		return playlist{}, err
	}
	if err := tx.Commit(); err != nil {
		return playlist{}, err
	}
	return playlist{ID: id, Name: n, Items: items, UpdatedAt: now}, nil
}

func insertItems(ctx context.Context, tx *sql.Tx, id int64, items []item) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM music_playlist_items WHERE playlist_id = ?", id); err != nil {
		return err
	}
	for i, it := range items {
		enabled := 0
		if it.Enabled {
			enabled = 1
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO music_playlist_items(playlist_id, pos, area_id, path, enabled) VALUES(?, ?, ?, ?, ?)",
			id, i, it.AreaID, it.Path, enabled); err != nil {
			return err
		}
	}
	return nil
}

// ownPlaylist lädt eine eigene Liste; fremde und unbekannte ergeben 404.
func (m *Module) ownPlaylist(ctx context.Context, userID int64, idStr string) (playlist, error) {
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return playlist{}, errNotFound
	}
	pl := playlist{ID: id, Items: []item{}}
	if err := m.db.QueryRowContext(ctx, "SELECT name, updated_at FROM music_playlists WHERE id = ? AND user_id = ?",
		id, userID).Scan(&pl.Name, &pl.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return playlist{}, errNotFound
		}
		return playlist{}, err
	}
	rows, err := m.db.QueryContext(ctx, "SELECT area_id, path, enabled FROM music_playlist_items WHERE playlist_id = ? ORDER BY pos", id)
	if err != nil {
		return playlist{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var it item
		var enabled int
		if err := rows.Scan(&it.AreaID, &it.Path, &enabled); err != nil {
			return playlist{}, err
		}
		it.Enabled = enabled == 1
		pl.Items = append(pl.Items, it)
	}
	return pl, rows.Err()
}

func (m *Module) handlePlaylistGet(w http.ResponseWriter, r *http.Request) {
	pl, err := m.ownPlaylist(r.Context(), userOf(r).ID, r.PathValue("id"))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pl)
}

func (m *Module) handlePlaylistUpdate(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	pl, err := m.ownPlaylist(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		m.fail(w, err)
		return
	}
	var b playlistBody
	if err := readJSON(w, r, &b, 4<<20); err != nil {
		m.fail(w, err)
		return
	}
	if b.Name != nil {
		n, ok := validName(*b.Name)
		if !ok {
			m.fail(w, apiError{http.StatusBadRequest, "invalid_name"})
			return
		}
		pl.Name = n
	}
	if b.Items != nil {
		items, err := validItems(*b.Items, maxPlaylistLen)
		if err != nil {
			m.fail(w, err)
			return
		}
		pl.Items = items
	}
	pl.UpdatedAt = m.now().Unix()
	tx, err := m.db.BeginTx(r.Context(), nil)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(r.Context(), "UPDATE music_playlists SET name = ?, updated_at = ? WHERE id = ? AND user_id = ?",
		pl.Name, pl.UpdatedAt, pl.ID, u.ID); err != nil {
		m.fail(w, err)
		return
	}
	if b.Items != nil {
		if err := insertItems(r.Context(), tx, pl.ID, pl.Items); err != nil {
			m.fail(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pl)
}

func (m *Module) handlePlaylistDelete(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	pl, err := m.ownPlaylist(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), "DELETE FROM music_playlists WHERE id = ? AND user_id = ?", pl.ID, u.ID); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handlePlaylistImport liest eine M3U- oder M3U8-Datei (Körper). Relative Pfade gelten relativ
// zum Ordner dir, Pfade mit "/" am Anfang relativ zum Bereich. Pfade, die den Bereich verlassen,
// Adressen und Nicht-Musik werden übersprungen und gezählt.
func (m *Module) handlePlaylistImport(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	area, _ := strconv.ParseInt(q.Get("area"), 10, 64)
	u := userOf(r)
	dir, err := m.lib.ReadableDir(r.Context(), u, area, q.Get("dir"))
	if err != nil {
		m.fail(w, err)
		return
	}
	name := q.Get("name")
	if strings.TrimSpace(name) == "" {
		name = "Import"
	}
	items, skipped, err := parseM3U(http.MaxBytesReader(w, r.Body, 2<<20), area, dir)
	if err != nil {
		m.fail(w, apiError{http.StatusRequestEntityTooLarge, "too_large"})
		return
	}
	pl, err := m.createPlaylist(r.Context(), u.ID, name, items)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": pl.ID, "name": pl.Name, "items": pl.Items,
		"updatedAt": pl.UpdatedAt, "skipped": skipped})
}

func parseM3U(rd io.Reader, area int64, dir string) ([]item, int, error) {
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 64<<10), 64<<10)
	var items []item
	skipped := 0
	first := true
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if first {
			line = strings.TrimPrefix(line, "\ufeff")
			first = false
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, "://") {
			skipped++
			continue
		}
		line = strings.ReplaceAll(line, "\\", "/")
		if escapesArea(dir, line) {
			skipped++
			continue
		}
		var full string
		if strings.HasPrefix(line, "/") {
			full = path.Clean(strings.TrimLeft(line, "/"))
		} else {
			full = path.Clean(path.Join(dir, line))
		}
		p, ok := validItemPath(full)
		if !ok {
			skipped++
			continue
		}
		items = append(items, item{AreaID: area, Path: p, Enabled: true})
		if len(items) > maxPlaylistLen {
			break
		}
	}
	if err := sc.Err(); err != nil {
		return nil, 0, err
	}
	return items, skipped, nil
}

// escapesArea meldet, ob ein Eintrag über ".." oberhalb der Wurzel des Bereichs landet.
func escapesArea(dir, line string) bool {
	depth := 0
	base := dir
	if strings.HasPrefix(line, "/") {
		base = ""
	}
	for _, part := range strings.Split(base, "/") {
		if part != "" {
			depth++
		}
	}
	for _, part := range strings.Split(strings.TrimLeft(line, "/"), "/") {
		switch part {
		case "", ".":
		case "..":
			depth--
			if depth < 0 {
				return true
			}
		default:
			depth++
		}
	}
	return false
}

// handlePlaylistExport liefert die Liste als M3U8, Pfade relativ zum Bereich. Liegen Einträge in
// mehreren Bereichen, steht vor jedem Wechsel eine Zeile "#FERRUMNIX-AREA:<nummer>".
func (m *Module) handlePlaylistExport(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	pl, err := m.ownPlaylist(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		m.fail(w, err)
		return
	}
	meta := map[string]track{}
	if lib, _, err := m.libraryFor(r.Context(), u); err == nil {
		for _, a := range lib.albums {
			for _, t := range a.tracks {
				meta[metaKey(t.AreaID, t.Path)] = t
			}
		}
	}
	var sb strings.Builder
	sb.WriteString("#EXTM3U\n")
	areas := map[int64]bool{}
	for _, it := range pl.Items {
		areas[it.AreaID] = true
	}
	var lastArea int64
	for _, it := range pl.Items {
		if len(areas) > 1 && it.AreaID != lastArea {
			fmt.Fprintf(&sb, "#FERRUMNIX-AREA:%d\n", it.AreaID)
			lastArea = it.AreaID
		}
		if t, ok := meta[metaKey(it.AreaID, it.Path)]; ok {
			title := t.Title
			if title == "" {
				title = strings.TrimSuffix(t.Name, path.Ext(t.Name))
			}
			label := title
			if t.Artist != "" {
				label = t.Artist + " - " + title
			}
			fmt.Fprintf(&sb, "#EXTINF:%d,%s\n", int(math.Round(t.Duration)), strings.NewReplacer("\n", " ", "\r", " ").Replace(label))
		}
		sb.WriteString(it.Path)
		sb.WriteString("\n")
	}
	w.Header().Set("Content-Type", "audio/x-mpegurl; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": pl.Name + ".m3u8"}))
	io.WriteString(w, sb.String())
}
