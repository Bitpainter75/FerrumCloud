package bookmarks

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
)

// Folder, Tag und Bookmark sind die Objekte des Vertrags (docs/lesezeichen-api.md).
type Folder struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID int64  `json:"parentId"`
	Position int64  `json:"position"`
	Count    int64  `json:"count"`
}

type Tag struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type Bookmark struct {
	ID          int64    `json:"id"`
	URL         string   `json:"url"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Note        string   `json:"note"`
	FolderID    int64    `json:"folderId"`
	Tags        []string `json:"tags"`
	HasIcon     bool     `json:"hasIcon"`
	CreatedAt   int64    `json:"createdAt"`
	UpdatedAt   int64    `json:"updatedAt"`
	FetchedAt   int64    `json:"fetchedAt"`
	FetchError  string   `json:"fetchError"`
}

// querier ist das Gemeinsame von *sql.DB und *sql.Tx. Es gibt nur eine Verbindung: innerhalb
// einer Transaktion nur über tx fragen, innerhalb einer Ergebnismenge gar nicht.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// --- Ordner ---

func (m *Module) listFolders(ctx context.Context, uid int64) ([]Folder, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT f.id, f.name, IFNULL(f.parent_id, 0), f.position,
		(SELECT COUNT(*) FROM bookmarks b WHERE b.folder_id = f.id)
		FROM bookmark_folders f WHERE f.user_id = ? ORDER BY IFNULL(f.parent_id, 0), f.position, f.name`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Folder{}
	for rows.Next() {
		var f Folder
		if err := rows.Scan(&f.ID, &f.Name, &f.ParentID, &f.Position, &f.Count); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func getFolder(ctx context.Context, q querier, uid, id int64) (Folder, error) {
	var f Folder
	err := q.QueryRowContext(ctx, `SELECT f.id, f.name, IFNULL(f.parent_id, 0), f.position,
		(SELECT COUNT(*) FROM bookmarks b WHERE b.folder_id = f.id)
		FROM bookmark_folders f WHERE f.id = ? AND f.user_id = ?`, id, uid).
		Scan(&f.ID, &f.Name, &f.ParentID, &f.Position, &f.Count)
	if errors.Is(err, sql.ErrNoRows) {
		return f, errNotFound
	}
	return f, err
}

// checkFolder prüft, dass ein Ordner dem Konto gehört; 0 (oberste Ebene) ist immer erlaubt.
func checkFolder(ctx context.Context, q querier, uid, id int64) error {
	if id == 0 {
		return nil
	}
	if id < 0 {
		return errNotFound
	}
	_, err := getFolder(ctx, q, uid, id)
	return err
}

// folderByName sucht einen Ordner gleichen Namens unter parent (0 wenn keiner).
func folderByName(ctx context.Context, q querier, uid, parent int64, name string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM bookmark_folders WHERE user_id = ? AND IFNULL(parent_id, 0) = ? AND name = ?`,
		uid, parent, name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

var errFolderExists = apiError{status: http.StatusConflict, code: "folder_exists"}

func insertFolder(ctx context.Context, q querier, uid, parent int64, name string, now int64) (int64, error) {
	var pos int64
	if err := q.QueryRowContext(ctx, `SELECT IFNULL(MAX(position), -1) + 1 FROM bookmark_folders WHERE user_id = ? AND IFNULL(parent_id, 0) = ?`,
		uid, parent).Scan(&pos); err != nil {
		return 0, err
	}
	res, err := q.ExecContext(ctx, `INSERT INTO bookmark_folders(user_id, parent_id, name, position, created_at) VALUES (?, ?, ?, ?, ?)`,
		uid, nullID(parent), name, pos, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// isAncestor meldet, ob anc der Ordner id selbst oder einer seiner Vorfahren ist; damit wird
// ein Kreis beim Verschieben erkannt (anc ist der zu verschiebende Ordner, id das neue Ziel).
func isAncestor(ctx context.Context, q querier, uid, anc, id int64) (bool, error) {
	for steps := 0; id != 0 && steps < 10000; steps++ {
		if id == anc {
			return true, nil
		}
		var parent int64
		err := q.QueryRowContext(ctx, `SELECT IFNULL(parent_id, 0) FROM bookmark_folders WHERE id = ? AND user_id = ?`, id, uid).Scan(&parent)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		id = parent
	}
	return false, nil
}

// --- Schlagworte ---

func (m *Module) listTags(ctx context.Context, uid int64) ([]Tag, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT t.id, t.name, (SELECT COUNT(*) FROM bookmark_tag_links l WHERE l.tag_id = t.id)
		FROM bookmark_tags t WHERE t.user_id = ? ORDER BY t.name_key`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Tag{}
	for rows.Next() {
		var t Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.Count); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ensureTag liefert die Nummer eines Schlagworts und legt es bei Bedarf an.
func ensureTag(ctx context.Context, q querier, uid int64, name string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM bookmark_tags WHERE user_id = ? AND name_key = ?`, uid, tagKey(name)).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	res, err := q.ExecContext(ctx, `INSERT INTO bookmark_tags(user_id, name, name_key) VALUES (?, ?, ?)`, uid, name, tagKey(name))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// setTags ersetzt die Schlagworte eines Lesezeichens.
func setTags(ctx context.Context, q querier, uid, bid int64, names []string) error {
	ids := map[int64]bool{}
	for _, n := range names {
		id, err := ensureTag(ctx, q, uid, n)
		if err != nil {
			return err
		}
		ids[id] = true
	}
	current, err := tagIDsOf(ctx, q, bid)
	if err != nil {
		return err
	}
	for _, id := range current {
		if !ids[id] {
			if _, err := q.ExecContext(ctx, `DELETE FROM bookmark_tag_links WHERE bookmark_id = ? AND tag_id = ?`, bid, id); err != nil {
				return err
			}
		}
		delete(ids, id)
	}
	for id := range ids {
		if _, err := q.ExecContext(ctx, `INSERT OR IGNORE INTO bookmark_tag_links(bookmark_id, tag_id) VALUES (?, ?)`, bid, id); err != nil {
			return err
		}
	}
	return nil
}

func tagIDsOf(ctx context.Context, q querier, bid int64) ([]int64, error) {
	rows, err := q.QueryContext(ctx, `SELECT tag_id FROM bookmark_tag_links WHERE bookmark_id = ?`, bid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// cleanupTags entfernt Schlagworte ohne Lesezeichen.
func cleanupTags(ctx context.Context, q querier, uid int64) error {
	_, err := q.ExecContext(ctx, `DELETE FROM bookmark_tags WHERE user_id = ?
		AND NOT EXISTS (SELECT 1 FROM bookmark_tag_links l WHERE l.tag_id = bookmark_tags.id)`, uid)
	return err
}

// --- Lesezeichen ---

const bookmarkCols = `b.id, b.url, b.title, b.description, b.note, IFNULL(b.folder_id, 0), b.icon IS NOT NULL,
	b.created_at, b.updated_at, b.fetched_at, b.fetch_error`

func scanBookmark(sc interface{ Scan(...any) error }) (Bookmark, error) {
	var b Bookmark
	err := sc.Scan(&b.ID, &b.URL, &b.Title, &b.Description, &b.Note, &b.FolderID, &b.HasIcon,
		&b.CreatedAt, &b.UpdatedAt, &b.FetchedAt, &b.FetchError)
	return b, err
}

func getBookmark(ctx context.Context, q querier, uid, id int64) (Bookmark, error) {
	b, err := scanBookmark(q.QueryRowContext(ctx, `SELECT `+bookmarkCols+` FROM bookmarks b WHERE b.id = ? AND b.user_id = ?`, id, uid))
	if errors.Is(err, sql.ErrNoRows) {
		return b, errNotFound
	}
	if err != nil {
		return b, err
	}
	list := []Bookmark{b}
	if err := attachTags(ctx, q, list); err != nil {
		return b, err
	}
	return list[0], nil
}

// attachTags lädt die Schlagworte zu einer Liste (eine Abfrage für alle).
func attachTags(ctx context.Context, q querier, list []Bookmark) error {
	if len(list) == 0 {
		return nil
	}
	idx := map[int64]int{}
	args := make([]any, 0, len(list))
	for i := range list {
		list[i].Tags = []string{}
		idx[list[i].ID] = i
		args = append(args, list[i].ID)
	}
	rows, err := q.QueryContext(ctx, `SELECT l.bookmark_id, t.name FROM bookmark_tag_links l JOIN bookmark_tags t ON t.id = l.tag_id
		WHERE l.bookmark_id IN (`+placeholders(len(args))+`) ORDER BY t.name_key`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var bid int64
		var name string
		if err := rows.Scan(&bid, &name); err != nil {
			return err
		}
		if i, ok := idx[bid]; ok {
			list[i].Tags = append(list[i].Tags, name)
		}
	}
	return rows.Err()
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

// duplicateOf liefert ein anderes Lesezeichen des Kontos mit derselben Adresse (0 wenn keins).
func duplicateOf(ctx context.Context, q querier, uid int64, url string, except int64) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM bookmarks WHERE user_id = ? AND url = ? AND id <> ? ORDER BY id LIMIT 1`, uid, url, except).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// listQuery sind die Filter von GET /bookmarks.
type listQuery struct {
	folder    int64
	hasFolder bool
	tags      []string
	q         string
	sort      string
	desc      bool
	offset    int
	limit     int
}

// ftsQuery baut aus der Eingabe eine FTS5-Abfrage: jedes Wort als Präfix, alle müssen passen.
// Anführungszeichen werden verdoppelt, damit die Eingabe nie als Syntax gilt.
func ftsQuery(s string) string {
	var parts []string
	for _, w := range strings.Fields(s) {
		w = strings.ReplaceAll(w, `"`, `""`)
		parts = append(parts, `"`+w+`"*`)
		if len(parts) == 20 {
			break
		}
	}
	return strings.Join(parts, " ")
}

func (m *Module) listBookmarks(ctx context.Context, uid int64, lq listQuery) ([]Bookmark, int64, error) {
	where := []string{"b.user_id = ?"}
	args := []any{uid}
	if lq.hasFolder {
		if lq.folder == 0 {
			where = append(where, "b.folder_id IS NULL")
		} else {
			where = append(where, "b.folder_id = ?")
			args = append(args, lq.folder)
		}
	}
	if len(lq.tags) > 0 {
		keys := []any{uid}
		for _, t := range lq.tags {
			keys = append(keys, tagKey(t))
		}
		where = append(where, `b.id IN (SELECT l.bookmark_id FROM bookmark_tag_links l JOIN bookmark_tags t ON t.id = l.tag_id
			WHERE t.user_id = ? AND t.name_key IN (`+placeholders(len(lq.tags))+`)
			GROUP BY l.bookmark_id HAVING COUNT(DISTINCT t.id) = ?)`)
		args = append(args, keys...)
		args = append(args, len(lq.tags))
	}
	if fq := ftsQuery(lq.q); fq != "" {
		where = append(where, "b.id IN (SELECT rowid FROM bookmarks_fts WHERE bookmarks_fts MATCH ?)")
		args = append(args, fq)
	}
	cond := strings.Join(where, " AND ")

	var total int64
	if err := m.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM bookmarks b WHERE "+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := "b.created_at"
	switch lq.sort {
	case "title":
		order = "b.title COLLATE NOCASE"
	case "url":
		order = "b.url"
	}
	dir := " ASC"
	if lq.desc {
		dir = " DESC"
	}
	rows, err := m.db.QueryContext(ctx, "SELECT "+bookmarkCols+" FROM bookmarks b WHERE "+cond+
		" ORDER BY "+order+dir+", b.id"+dir+" LIMIT ? OFFSET ?", append(args, lq.limit, lq.offset)...)
	if err != nil {
		return nil, 0, err
	}
	list := []Bookmark{}
	for rows.Next() {
		b, err := scanBookmark(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		list = append(list, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := attachTags(ctx, m.db, list); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
