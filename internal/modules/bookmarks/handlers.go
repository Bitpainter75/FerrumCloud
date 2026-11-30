package bookmarks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// --- Ordner ---

func (m *Module) handleFolders(w http.ResponseWriter, r *http.Request) {
	list, err := m.listFolders(r.Context(), userID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (m *Module) handleFolderCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		ParentID int64  `json:"parentId"`
	}
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	name, err := folderName(in.Name)
	if err != nil {
		m.fail(w, err)
		return
	}
	var f Folder
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		if err := checkFolder(ctx, tx, uid, in.ParentID); err != nil {
			return err
		}
		if id, err := folderByName(ctx, tx, uid, in.ParentID, name); err != nil {
			return err
		} else if id != 0 {
			return errFolderExists
		}
		id, err := insertFolder(ctx, tx, uid, in.ParentID, name, m.now().Unix())
		if err != nil {
			return err
		}
		f, err = getFolder(ctx, tx, uid, id)
		return err
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (m *Module) handleFolderUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var in struct {
		Name     *string `json:"name"`
		ParentID *int64  `json:"parentId"`
		Position *int64  `json:"position"`
	}
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	var f Folder
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		cur, err := getFolder(ctx, tx, uid, id)
		if err != nil {
			return err
		}
		name, parent, pos := cur.Name, cur.ParentID, cur.Position
		if in.Name != nil {
			if name, err = folderName(*in.Name); err != nil {
				return err
			}
		}
		if in.ParentID != nil && *in.ParentID != parent {
			parent = *in.ParentID
			if err := checkFolder(ctx, tx, uid, parent); err != nil {
				return err
			}
			cyc, err := isAncestor(ctx, tx, uid, id, parent)
			if err != nil {
				return err
			}
			if cyc {
				return badRequest("folder_cycle")
			}
		}
		if in.Position != nil {
			pos = *in.Position
		}
		if other, err := folderByName(ctx, tx, uid, parent, name); err != nil {
			return err
		} else if other != 0 && other != id {
			return errFolderExists
		}
		if _, err := tx.ExecContext(ctx, `UPDATE bookmark_folders SET name = ?, parent_id = ?, position = ? WHERE id = ? AND user_id = ?`,
			name, nullID(parent), pos, id, uid); err != nil {
			return err
		}
		f, err = getFolder(ctx, tx, uid, id)
		return err
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (m *Module) handleFolderDelete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	var deleted int64
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := getFolder(ctx, tx, uid, id); err != nil {
			return err
		}
		// Lesezeichen im ganzen Teilbaum zählen; das Löschen selbst erledigen die Fremdschlüssel.
		if err := tx.QueryRowContext(ctx, `WITH RECURSIVE sub(id) AS (
				SELECT ? UNION ALL SELECT f.id FROM bookmark_folders f JOIN sub ON f.parent_id = sub.id)
			SELECT COUNT(*) FROM bookmarks WHERE folder_id IN (SELECT id FROM sub)`, id).Scan(&deleted); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM bookmark_folders WHERE id = ? AND user_id = ?`, id, uid); err != nil {
			return err
		}
		return cleanupTags(ctx, tx, uid)
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": deleted})
}

// --- Schlagworte ---

func (m *Module) handleTags(w http.ResponseWriter, r *http.Request) {
	list, err := m.listTags(r.Context(), userID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleTagUpdate benennt um. Gibt es den neuen Namen schon (ohne Groß/Klein), werden beide
// zusammengeführt: die Lesezeichen wandern zum vorhandenen, das umbenannte verschwindet.
func (m *Module) handleTagUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	name := tagName(in.Name)
	if name == "" {
		m.fail(w, badRequest("invalid_name"))
		return
	}
	ctx, uid := r.Context(), userID(r)
	var out Tag
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		var exists int64
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookmark_tags WHERE id = ? AND user_id = ?`, id, uid).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return errNotFound
		}
		var other int64
		err := tx.QueryRowContext(ctx, `SELECT id FROM bookmark_tags WHERE user_id = ? AND name_key = ? AND id <> ?`, uid, tagKey(name), id).Scan(&other)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		target := id
		if other != 0 {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO bookmark_tag_links(bookmark_id, tag_id)
				SELECT bookmark_id, ? FROM bookmark_tag_links WHERE tag_id = ?`, other, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM bookmark_tags WHERE id = ?`, id); err != nil {
				return err
			}
			target = other
		}
		if _, err := tx.ExecContext(ctx, `UPDATE bookmark_tags SET name = ?, name_key = ? WHERE id = ?`, name, tagKey(name), target); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `SELECT t.id, t.name, (SELECT COUNT(*) FROM bookmark_tag_links l WHERE l.tag_id = t.id)
			FROM bookmark_tags t WHERE t.id = ?`, target).Scan(&out.ID, &out.Name, &out.Count)
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Module) handleTagDelete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	res, err := m.db.ExecContext(r.Context(), `DELETE FROM bookmark_tags WHERE id = ? AND user_id = ?`, id, userID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		m.fail(w, errNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- Lesezeichen ---

func (m *Module) handleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lq := listQuery{sort: q.Get("sort"), desc: true, limit: defaultLimit}
	switch lq.sort {
	case "", "created":
		lq.sort = "created"
	case "title", "url":
		lq.desc = false
	default:
		m.fail(w, badRequest("invalid_sort"))
		return
	}
	switch q.Get("order") {
	case "asc":
		lq.desc = false
	case "desc":
		lq.desc = true
	case "":
	default:
		m.fail(w, badRequest("invalid_order"))
		return
	}
	if v, ok := q["folder"]; ok {
		n, err := strconv.ParseInt(v[0], 10, 64)
		if err != nil || n < 0 {
			m.fail(w, badRequest("invalid_folder"))
			return
		}
		lq.folder, lq.hasFolder = n, true
	}
	for _, t := range q["tag"] {
		if t = tagName(t); t != "" {
			lq.tags = append(lq.tags, t)
		}
	}
	if len(lq.tags) > maxTagsPerItem {
		m.fail(w, badRequest("too_many_tags"))
		return
	}
	lq.q = strings.TrimSpace(q.Get("q"))
	if len(lq.q) > 500 {
		lq.q = lq.q[:500]
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			m.fail(w, badRequest("invalid_offset"))
			return
		}
		lq.offset = n
	}
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			m.fail(w, badRequest("invalid_limit"))
			return
		}
		lq.limit = min(n, maxLimit)
	}
	items, total, err := m.listBookmarks(r.Context(), userID(r), lq)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

// bookmarkInput ist der Körper von POST und PUT; bei PUT ändern sich nur übergebene Felder.
type bookmarkInput struct {
	URL         *string   `json:"url"`
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	Note        *string   `json:"note"`
	FolderID    *int64    `json:"folderId"`
	Tags        *[]string `json:"tags"`
	Fetch       *bool     `json:"fetch"`
}

// withDuplicate ist die Antwort von POST: das Lesezeichen und, falls es die Adresse schon gab,
// die Nummer des älteren.
type withDuplicate struct {
	Bookmark
	DuplicateOf int64 `json:"duplicateOf,omitempty"`
}

func strOr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (m *Module) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in bookmarkInput
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	u, err := normalizeURL(strOr(in.URL))
	if err != nil {
		m.fail(w, err)
		return
	}
	title := cleanLine(strOr(in.Title), maxTitleLen)
	desc := cleanLine(strOr(in.Description), maxDescriptionLen)
	note := cleanText(strOr(in.Note), maxNoteLen)
	var folder int64
	if in.FolderID != nil {
		folder = *in.FolderID
	}
	var tags []string
	if in.Tags != nil {
		if tags, err = cleanTags(*in.Tags); err != nil {
			m.fail(w, err)
			return
		}
	}
	if err := checkFolder(ctx, m.db, uid, folder); err != nil {
		m.fail(w, err)
		return
	}

	// Abruf vor der Transaktion: er dauert, und die Datenbank hat nur eine Verbindung.
	var meta pageMeta
	var fetchErr string
	var fetchedAt int64
	fetchedTitle, fetchedDesc := "", ""
	if (in.Fetch == nil || *in.Fetch) && (title == "" || desc == "") {
		meta, err = m.fetcher.fetch(ctx, u)
		fetchedAt = m.now().Unix()
		if err != nil {
			fetchErr = shortError(err)
		} else {
			if title == "" {
				title, fetchedTitle = meta.Title, meta.Title
			}
			if desc == "" {
				desc, fetchedDesc = meta.Description, meta.Description
			}
		}
	}
	if title == "" {
		// Rückfall: der Host. Er gilt als geholter Wert, damit "neu holen" ihn ersetzen darf.
		title = hostOf(u)
		if in.Title == nil || strings.TrimSpace(*in.Title) == "" {
			fetchedTitle = title
		}
	}

	now := m.now().Unix()
	var out withDuplicate
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		if err := checkFolder(ctx, tx, uid, folder); err != nil {
			return err
		}
		dup, err := duplicateOf(ctx, tx, uid, u, 0)
		if err != nil {
			return err
		}
		var icon any
		if len(meta.Icon) > 0 {
			icon = meta.Icon
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO bookmarks(user_id, folder_id, url, title, description, note, fetched_title,
			fetched_description, icon, icon_type, created_at, updated_at, fetched_at, fetch_error)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			uid, nullID(folder), u, title, desc, note, fetchedTitle, fetchedDesc, icon, meta.IconType, now, now, fetchedAt, fetchErr)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		if err := setTags(ctx, tx, uid, id, tags); err != nil {
			return err
		}
		b, err := getBookmark(ctx, tx, uid, id)
		out = withDuplicate{Bookmark: b, DuplicateOf: dup}
		return err
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

// shortError macht aus einem Abruffehler eine kurze Meldung ohne Adresse im Heimnetz.
func shortError(err error) string {
	switch {
	case errors.Is(err, errTargetRefused):
		return "address not allowed"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	}
	s := err.Error()
	if i := strings.LastIndex(s, ": "); i >= 0 {
		s = s[i+2:]
	}
	return truncate(s, 200)
}

func (m *Module) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var in bookmarkInput
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	var out Bookmark
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		cur, err := getBookmark(ctx, tx, uid, id)
		if err != nil {
			return err
		}
		// Eine unveränderte Adresse wird nicht neu geprüft: aus dem Abgleich mit Floccus gibt es
		// auch javascript: und ftp:, die sich sonst nicht mehr bearbeiten ließen.
		if in.URL != nil && strings.TrimSpace(*in.URL) != cur.URL {
			if cur.URL, err = normalizeURL(*in.URL); err != nil {
				return err
			}
		}
		if in.Title != nil {
			cur.Title = cleanLine(*in.Title, maxTitleLen)
			if cur.Title == "" {
				cur.Title = hostOf(cur.URL)
			}
		}
		if in.Description != nil {
			cur.Description = cleanLine(*in.Description, maxDescriptionLen)
		}
		if in.Note != nil {
			cur.Note = cleanText(*in.Note, maxNoteLen)
		}
		if in.FolderID != nil {
			if err := checkFolder(ctx, tx, uid, *in.FolderID); err != nil {
				return err
			}
			cur.FolderID = *in.FolderID
		}
		if _, err := tx.ExecContext(ctx, `UPDATE bookmarks SET url = ?, title = ?, description = ?, note = ?, folder_id = ?,
			updated_at = ? WHERE id = ? AND user_id = ?`,
			cur.URL, cur.Title, cur.Description, cur.Note, nullID(cur.FolderID), m.now().Unix(), id, uid); err != nil {
			return err
		}
		if in.Tags != nil {
			tags, err := cleanTags(*in.Tags)
			if err != nil {
				return err
			}
			if err := setTags(ctx, tx, uid, id, tags); err != nil {
				return err
			}
			if err := cleanupTags(ctx, tx, uid); err != nil {
				return err
			}
		}
		out, err = getBookmark(ctx, tx, uid, id)
		return err
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Module) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	b, err := getBookmark(r.Context(), m.db, userID(r), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (m *Module) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM bookmarks WHERE id = ? AND user_id = ?`, id, uid)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errNotFound
		}
		return cleanupTags(ctx, tx, uid)
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (m *Module) handleBatch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs      []int64  `json:"ids"`
		Action   string   `json:"action"`
		FolderID *int64   `json:"folderId"`
		Tags     []string `json:"tags"`
	}
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	if len(in.IDs) == 0 || len(in.IDs) > maxBatch {
		m.fail(w, badRequest("invalid_ids"))
		return
	}
	ctx, uid := r.Context(), userID(r)
	tags, err := cleanTags(in.Tags)
	if err != nil {
		m.fail(w, err)
		return
	}
	var count int64
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		// Nur eigene Lesezeichen; fremde Nummern fallen still heraus.
		args := []any{uid}
		for _, id := range in.IDs {
			args = append(args, id)
		}
		rows, err := tx.QueryContext(ctx, `SELECT id FROM bookmarks WHERE user_id = ? AND id IN (`+placeholders(len(in.IDs))+`)`, args...)
		if err != nil {
			return err
		}
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		count = int64(len(ids))
		now := m.now().Unix()
		switch in.Action {
		case "move":
			if in.FolderID == nil {
				return badRequest("invalid_folder")
			}
			if err := checkFolder(ctx, tx, uid, *in.FolderID); err != nil {
				return err
			}
			for _, id := range ids {
				if _, err := tx.ExecContext(ctx, `UPDATE bookmarks SET folder_id = ?, updated_at = ? WHERE id = ?`, nullID(*in.FolderID), now, id); err != nil {
					return err
				}
			}
		case "delete":
			for _, id := range ids {
				if _, err := tx.ExecContext(ctx, `DELETE FROM bookmarks WHERE id = ?`, id); err != nil {
					return err
				}
			}
		case "addTags", "removeTags":
			if len(tags) == 0 {
				return badRequest("invalid_tags")
			}
			for _, t := range tags {
				if in.Action == "addTags" {
					tid, err := ensureTag(ctx, tx, uid, t)
					if err != nil {
						return err
					}
					for _, id := range ids {
						if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO bookmark_tag_links(bookmark_id, tag_id) VALUES (?, ?)`, id, tid); err != nil {
							return err
						}
					}
					continue
				}
				for _, id := range ids {
					if _, err := tx.ExecContext(ctx, `DELETE FROM bookmark_tag_links WHERE bookmark_id = ?
						AND tag_id = (SELECT id FROM bookmark_tags WHERE user_id = ? AND name_key = ?)`, id, uid, tagKey(t)); err != nil {
						return err
					}
				}
			}
			// Mehr als maxTagsPerItem Schlagworte je Lesezeichen sind auch hier nicht erlaubt.
			if in.Action == "addTags" {
				var over int64
				if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM (SELECT bookmark_id FROM bookmark_tag_links
					WHERE bookmark_id IN (SELECT id FROM bookmarks WHERE user_id = ?) GROUP BY bookmark_id HAVING COUNT(*) > ?)`,
					uid, maxTagsPerItem).Scan(&over); err != nil {
					return err
				}
				if over > 0 {
					return badRequest("too_many_tags")
				}
			}
			if len(ids) > 0 {
				if _, err := tx.ExecContext(ctx, `UPDATE bookmarks SET updated_at = ? WHERE id IN (`+placeholders(len(ids))+`)`,
					append([]any{now}, toAny(ids)...)...); err != nil {
					return err
				}
			}
		default:
			return badRequest("invalid_action")
		}
		return cleanupTags(ctx, tx, uid)
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": count})
}

func toAny(ids []int64) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// handleRefresh holt Titel, Beschreibung und Symbol neu. Titel und Beschreibung werden nur
// ersetzt, wenn sie noch dem zuletzt geholten Wert entsprechen (oder leer sind): von Hand
// Geändertes bleibt.
func (m *Module) handleRefresh(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	var url, title, desc, fTitle, fDesc string
	err = m.db.QueryRowContext(ctx, `SELECT url, title, description, fetched_title, fetched_description FROM bookmarks
		WHERE id = ? AND user_id = ?`, id, uid).Scan(&url, &title, &desc, &fTitle, &fDesc)
	if errors.Is(err, sql.ErrNoRows) {
		m.fail(w, errNotFound)
		return
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	// Nur http und https werden abgerufen (javascript: und ftp: kommen aus dem Abgleich).
	if _, err := normalizeURL(url); err != nil {
		m.fail(w, errInvalidURL)
		return
	}
	meta, ferr := m.fetcher.fetch(ctx, url)
	now := m.now().Unix()
	if ferr != nil {
		_, err = m.db.ExecContext(ctx, `UPDATE bookmarks SET fetched_at = ?, fetch_error = ? WHERE id = ? AND user_id = ?`,
			now, shortError(ferr), id, uid)
	} else {
		newTitle, newDesc := title, desc
		if (title == fTitle || title == "") && meta.Title != "" {
			newTitle, fTitle = meta.Title, meta.Title
		}
		if desc == fDesc || desc == "" {
			newDesc, fDesc = meta.Description, meta.Description
		}
		if len(meta.Icon) > 0 {
			_, err = m.db.ExecContext(ctx, `UPDATE bookmarks SET title = ?, description = ?, fetched_title = ?, fetched_description = ?,
				icon = ?, icon_type = ?, fetched_at = ?, fetch_error = '' WHERE id = ? AND user_id = ?`,
				newTitle, newDesc, fTitle, fDesc, meta.Icon, meta.IconType, now, id, uid)
		} else {
			_, err = m.db.ExecContext(ctx, `UPDATE bookmarks SET title = ?, description = ?, fetched_title = ?, fetched_description = ?,
				fetched_at = ?, fetch_error = '' WHERE id = ? AND user_id = ?`,
				newTitle, newDesc, fTitle, fDesc, now, id, uid)
		}
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	b, err := getBookmark(ctx, m.db, uid, id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// handleMeta holt die Angaben einer Adresse für den Dialog, ohne etwas zu speichern.
func (m *Module) handleMeta(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL string `json:"url"`
	}
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	u, err := normalizeURL(in.URL)
	if err != nil {
		m.fail(w, err)
		return
	}
	meta, err := m.fetcher.fetch(r.Context(), u)
	if err != nil {
		m.fail(w, apiError{status: http.StatusUnprocessableEntity, code: "fetch_failed", message: shortError(err)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"url": meta.URL, "title": meta.Title, "description": meta.Description,
		"hasIcon": len(meta.Icon) > 0})
}

func (m *Module) handleIcon(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var data []byte
	var typ string
	err = m.db.QueryRowContext(r.Context(), `SELECT icon, icon_type FROM bookmarks WHERE id = ? AND user_id = ? AND icon IS NOT NULL`,
		id, userID(r)).Scan(&data, &typ)
	if errors.Is(err, sql.ErrNoRows) {
		m.fail(w, errNotFound)
		return
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	// Nur die erlaubten Typen, erneut an den Bytes geprüft; SVG nie.
	if sniffIcon(data) == "" || sniffIcon(data) != typ {
		m.fail(w, errNotFound)
		return
	}
	h := w.Header()
	h.Set("Content-Type", typ)
	h.Set("Cache-Control", "private, max-age=86400")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// --- Import und Export ---

func (m *Module) handleImport(w http.ResponseWriter, r *http.Request) {
	ctx, uid := r.Context(), userID(r)
	var target int64
	if v := r.URL.Query().Get("folder"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			m.fail(w, badRequest("invalid_folder"))
			return
		}
		target = n
		if target == 0 {
			m.fail(w, badRequest("invalid_folder"))
			return
		}
		if err := checkFolder(ctx, m.db, uid, target); err != nil {
			m.fail(w, err)
			return
		}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes+1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			m.fail(w, apiError{status: http.StatusRequestEntityTooLarge, code: "file_too_large"})
		} else {
			m.fail(w, badRequest("missing_file"))
		}
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, hdr, err := r.FormFile("file")
	if err != nil {
		m.fail(w, badRequest("missing_file"))
		return
	}
	defer file.Close()
	if hdr.Size > maxImportBytes {
		m.fail(w, apiError{status: http.StatusRequestEntityTooLarge, code: "file_too_large"})
		return
	}
	data, err := io.ReadAll(io.LimitReader(file, maxImportBytes+1))
	if err != nil {
		m.fail(w, err)
		return
	}
	if len(data) > maxImportBytes {
		m.fail(w, apiError{status: http.StatusRequestEntityTooLarge, code: "file_too_large"})
		return
	}
	root := parseNetscape(data)
	var res importResult
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		now := m.now()
		if target == 0 {
			base := "Import " + now.Format("2006-01-02")
			name := base
			for n := 2; ; n++ {
				id, err := folderByName(ctx, tx, uid, 0, name)
				if err != nil {
					return err
				}
				if id == 0 {
					break
				}
				name = fmt.Sprintf("%s (%d)", base, n)
			}
			id, err := insertFolder(ctx, tx, uid, 0, name, now.Unix())
			if err != nil {
				return err
			}
			target = id
			res.Folders++
		}
		imp := importer{ctx: ctx, tx: tx, uid: uid, now: now.Unix(), res: &res}
		return imp.folder(root, target)
	})
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type importResult struct {
	Folders   int64 `json:"folders"`
	Bookmarks int64 `json:"bookmarks"`
	Skipped   int64 `json:"skipped"`
}

type importer struct {
	ctx context.Context
	tx  *sql.Tx
	uid int64
	now int64
	res *importResult
}

// folder legt den Inhalt eines eingelesenen Ordners unter parent an. Ordner gleichen Namens
// werden zusammengeführt statt verdoppelt.
func (imp importer) folder(f *impFolder, parent int64) error {
	for _, it := range f.items {
		if imp.res.Bookmarks+imp.res.Skipped >= maxImportItems {
			imp.res.Skipped++
			continue
		}
		u, err := normalizeURL(it.url)
		if err != nil {
			imp.res.Skipped++
			continue
		}
		title := it.title
		if title == "" {
			title = hostOf(u)
		}
		added := it.added
		if added == 0 {
			added = imp.now
		}
		var icon any
		iconType := ""
		if data, typ, ok := decodeDataIcon(it.icon); ok {
			icon, iconType = data, typ
		}
		res, err := imp.tx.ExecContext(imp.ctx, `INSERT INTO bookmarks(user_id, folder_id, url, title, note, icon, icon_type, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, imp.uid, nullID(parent), u, title, it.note, icon, iconType, added, imp.now)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		tags, err := cleanTags(it.tags)
		if err != nil {
			tags = tags[:0]
		}
		if err := setTags(imp.ctx, imp.tx, imp.uid, id, tags); err != nil {
			return err
		}
		imp.res.Bookmarks++
	}
	for _, sub := range f.folders {
		name, err := folderName(sub.name)
		if err != nil {
			name = "Folder"
		}
		id, err := folderByName(imp.ctx, imp.tx, imp.uid, parent, name)
		if err != nil {
			return err
		}
		if id == 0 {
			if id, err = insertFolder(imp.ctx, imp.tx, imp.uid, parent, name, imp.now); err != nil {
				return err
			}
			imp.res.Folders++
		}
		if err := imp.folder(sub, id); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) handleExport(w http.ResponseWriter, r *http.Request) {
	ctx, uid := r.Context(), userID(r)
	root, err := m.exportTree(ctx, uid)
	if err != nil {
		m.fail(w, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="ferrumcloud-lesezeichen-`+m.now().Format("20060102")+`.html"`)
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	if err := writeNetscape(w, root); err != nil {
		m.log.Warn("bookmarks: export", "error", err)
	}
}

// exportTree lädt alle Ordner und Lesezeichen des Kontos als Baum.
func (m *Module) exportTree(ctx context.Context, uid int64) (*expFolder, error) {
	root := &expFolder{}
	byID := map[int64]*expFolder{0: root}
	type frow struct {
		id, parent, created int64
		name                string
	}
	var frows []frow
	rows, err := m.db.QueryContext(ctx, `SELECT id, IFNULL(parent_id, 0), name, created_at FROM bookmark_folders
		WHERE user_id = ? ORDER BY position, name`, uid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var f frow
		if err := rows.Scan(&f.id, &f.parent, &f.name, &f.created); err != nil {
			rows.Close()
			return nil, err
		}
		frows = append(frows, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, f := range frows {
		byID[f.id] = &expFolder{id: f.id, name: f.name, created: f.created}
	}
	for _, f := range frows {
		parent := byID[f.parent]
		if parent == nil {
			parent = root
		}
		parent.children = append(parent.children, byID[f.id])
	}

	type brow struct {
		id, folder int64
		item       expItem
	}
	var brows []brow
	rows, err = m.db.QueryContext(ctx, `SELECT id, IFNULL(folder_id, 0), url, title, note, created_at, icon, icon_type
		FROM bookmarks WHERE user_id = ? ORDER BY created_at, id`, uid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var b brow
		if err := rows.Scan(&b.id, &b.folder, &b.item.url, &b.item.title, &b.item.note, &b.item.added, &b.item.icon, &b.item.iconType); err != nil {
			rows.Close()
			return nil, err
		}
		brows = append(brows, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tagsOf := map[int64][]string{}
	rows, err = m.db.QueryContext(ctx, `SELECT l.bookmark_id, t.name FROM bookmark_tag_links l JOIN bookmark_tags t ON t.id = l.tag_id
		WHERE t.user_id = ? ORDER BY t.name_key`, uid)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var bid int64
		var name string
		if err := rows.Scan(&bid, &name); err != nil {
			rows.Close()
			return nil, err
		}
		tagsOf[bid] = append(tagsOf[bid], name)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, b := range brows {
		b.item.tags = tagsOf[b.id]
		if sniffIcon(b.item.icon) != b.item.iconType {
			b.item.icon, b.item.iconType = nil, ""
		}
		f := byID[b.folder]
		if f == nil {
			f = root
		}
		f.items = append(f.items, b.item)
	}
	return root, nil
}

// inTx führt fn in einer Transaktion aus.
func (m *Module) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}
