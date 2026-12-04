package files

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kategorien der Bücher (Migration 45): privat je Konto wie der Lesestand. Eine Familie teilt
// die Bücher, aber jede Person ordnet sie für sich. Ein Buch kann in mehreren Kategorien
// stehen; die Zuordnung hängt an Bereich und Pfad und zieht mit der Datei (movePaths,
// Papierkorb, dropPaths). Fremde Kategorien ergeben auf jedem Weg 404.

const (
	maxBookCategories    = 200
	maxBookCategoryName  = 80
	maxBookCategoryBatch = 500
)

var (
	errCategoryName     = apiError{http.StatusBadRequest, "invalid_name"}
	errCategoryTaken    = apiError{http.StatusConflict, "category_name_taken"}
	errTooManyCategory  = apiError{http.StatusConflict, "too_many_categories"}
	errCategoryOrder    = apiError{http.StatusBadRequest, "invalid_order"}
	errTooManyBookItems = apiError{http.StatusBadRequest, "too_many_items"}
)

// BookCategory ist eine Kategorie des Kontos; Count zählt die Bücher seiner Bibliothek darin.
type BookCategory struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
	Count    int    `json:"count"`
}

func (m *Module) routesBookCategories(mux *http.ServeMux) {
	mux.HandleFunc("GET /books/categories", m.handleBookCategories)
	mux.HandleFunc("POST /books/categories", m.handleBookCategoryCreate)
	mux.HandleFunc("PUT /books/categories/order", m.handleBookCategoryOrder)
	mux.HandleFunc("PUT /books/categories/{id}", m.handleBookCategoryRename)
	mux.HandleFunc("DELETE /books/categories/{id}", m.handleBookCategoryDelete)
	mux.HandleFunc("PUT /books/item-categories", m.handleBookItemCategories)
	mux.HandleFunc("POST /books/item-categories/bulk", m.handleBookItemCategoriesBulk)
}

// cleanCategoryName prüft und bereinigt einen Namen: getrimmt, 1 bis 80 Zeichen, gültiges
// UTF-8 ohne Steuerzeichen.
func cleanCategoryName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxBookCategoryName {
		return "", errCategoryName
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return "", errCategoryName
		}
	}
	return s, nil
}

func categoryKey(name string) string { return strings.ToLower(name) }

// bookCategories liest die Kategorien eines Kontos in ihrer Reihenfolge (ohne Zahlen).
func (m *Module) bookCategories(ctx context.Context, userID int64) ([]BookCategory, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT id, name, position FROM book_categories WHERE user_id = ?
		ORDER BY position, name_key, id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BookCategory{}
	for rows.Next() {
		var c BookCategory
		if err := rows.Scan(&c.ID, &c.Name, &c.Position); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// bookCategoryMap nennt je Buch (bookKey) die Kategorien des Kontos.
func (m *Module) bookCategoryMap(ctx context.Context, userID int64) (map[string][]int64, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT i.area_id, i.path, i.category_id FROM book_category_items i
		JOIN book_categories c ON c.id = i.category_id
		WHERE c.user_id = ? AND i.trash_id IS NULL ORDER BY c.position, c.name_key, c.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]int64{}
	for rows.Next() {
		var area, id int64
		var p string
		if err := rows.Scan(&area, &p, &id); err != nil {
			return nil, err
		}
		k := bookKey(area, p)
		out[k] = append(out[k], id)
	}
	return out, rows.Err()
}

// countCategories zählt die Bücher der Bibliothek je Kategorie und die ohne Kategorie.
func countCategories(cats []BookCategory, books []Book) ([]BookCategory, int) {
	n := map[int64]int{}
	none := 0
	for _, b := range books {
		if len(b.Categories) == 0 {
			none++
		}
		for _, id := range b.Categories {
			n[id]++
		}
	}
	for i := range cats {
		cats[i].Count = n[cats[i].ID]
	}
	return cats, none
}

// filterCategory: "" alle, "none" ohne Kategorie, sonst die Nummer einer Kategorie.
func filterCategory(in []Book, cat string) []Book {
	if cat == "" {
		return in
	}
	want := int64(-1)
	if cat != "none" {
		if id, err := strconv.ParseInt(cat, 10, 64); err == nil {
			want = id
		}
	}
	out := in[:0:0]
	for _, b := range in {
		if cat == "none" {
			if len(b.Categories) == 0 {
				out = append(out, b)
			}
			continue
		}
		for _, id := range b.Categories {
			if id == want {
				out = append(out, b)
				break
			}
		}
	}
	return out
}

func (m *Module) handleBookCategories(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	cats, err := m.bookCategories(r.Context(), v.User.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

type categoryReq struct {
	Name string `json:"name"`
}

func isUniqueErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE")
}

func (m *Module) handleBookCategoryCreate(w http.ResponseWriter, r *http.Request) {
	var req categoryReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	name, err := cleanCategoryName(req.Name)
	if err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx := r.Context()
	var n, maxPos int
	if err := m.db.QueryRowContext(ctx, "SELECT count(*), coalesce(max(position), 0) FROM book_categories WHERE user_id = ?",
		v.User.ID).Scan(&n, &maxPos); err != nil {
		m.fail(w, err)
		return
	}
	if n >= maxBookCategories {
		m.fail(w, errTooManyCategory)
		return
	}
	c := BookCategory{Name: name, Position: maxPos + 1}
	res, err := m.db.ExecContext(ctx, `INSERT INTO book_categories(user_id, name, name_key, position, created_at)
		VALUES(?, ?, ?, ?, ?)`, v.User.ID, name, categoryKey(name), c.Position, m.now().Unix())
	if isUniqueErr(err) {
		m.fail(w, errCategoryTaken)
		return
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	c.ID, _ = res.LastInsertId()
	writeJSON(w, http.StatusCreated, c)
}

// ownCategory liefert die Nummer einer Kategorie des Kontos; fremde und unbekannte 404.
func (m *Module) ownCategory(r *http.Request, userID int64) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, errNotFound
	}
	var found int64
	err = m.db.QueryRowContext(r.Context(), "SELECT id FROM book_categories WHERE id = ? AND user_id = ?", id, userID).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errNotFound
	}
	return found, err
}

func (m *Module) handleBookCategoryRename(w http.ResponseWriter, r *http.Request) {
	var req categoryReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	name, err := cleanCategoryName(req.Name)
	if err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	id, err := m.ownCategory(r, v.User.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	_, err = m.db.ExecContext(r.Context(), "UPDATE book_categories SET name = ?, name_key = ? WHERE id = ?", name, categoryKey(name), id)
	if isUniqueErr(err) {
		m.fail(w, errCategoryTaken)
		return
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	var c BookCategory
	if err := m.db.QueryRowContext(r.Context(), "SELECT id, name, position FROM book_categories WHERE id = ?", id).
		Scan(&c.ID, &c.Name, &c.Position); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// handleBookCategoryDelete löscht die Kategorie samt Zuordnungen (Fremdschlüssel); die Bücher
// bleiben, wie sie sind.
func (m *Module) handleBookCategoryDelete(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	id, err := m.ownCategory(r, v.User.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), "DELETE FROM book_categories WHERE id = ?", id); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type categoryOrderReq struct {
	IDs []int64 `json:"ids"`
}

// handleBookCategoryOrder setzt die Reihenfolge; die Liste muss genau die eigenen Kategorien
// nennen, jede einmal.
func (m *Module) handleBookCategoryOrder(w http.ResponseWriter, r *http.Request) {
	var req categoryOrderReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx := r.Context()
	cats, err := m.bookCategories(ctx, v.User.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	own := map[int64]bool{}
	for _, c := range cats {
		own[c.ID] = true
	}
	seen := map[int64]bool{}
	for _, id := range req.IDs {
		if !own[id] || seen[id] {
			m.fail(w, errCategoryOrder)
			return
		}
		seen[id] = true
	}
	if len(seen) != len(own) {
		m.fail(w, errCategoryOrder)
		return
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		m.fail(w, err)
		return
	}
	for i, id := range req.IDs {
		if _, err := tx.ExecContext(ctx, "UPDATE book_categories SET position = ? WHERE id = ? AND user_id = ?", i+1, id, v.User.ID); err != nil {
			tx.Rollback()
			m.fail(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		m.fail(w, err)
		return
	}
	cats, err = m.bookCategories(ctx, v.User.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

// libraryFile prüft Leserecht auf eine Datei der Bibliothek (E-Book oder PDF), die es gibt.
func (m *Module) libraryFile(ctx context.Context, v *Viewer, area int64, p string) (target, error) {
	t, err := m.resolve(ctx, v, area, p, Read)
	if err != nil {
		return target{}, err
	}
	if t.path == "" || libraryKind(t.path) == "" {
		return target{}, errNotABook
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		return target{}, err
	}
	defer root.Close()
	if st, err := root.Stat(t.path); err != nil || st.IsDir() {
		return target{}, errNoSuchArea
	}
	return t, nil
}

// checkOwnCategories prüft, dass alle Nummern Kategorien des Kontos sind (sonst 404), und
// liefert sie ohne Doppelte.
func (m *Module) checkOwnCategories(ctx context.Context, userID int64, ids []int64) ([]int64, error) {
	cats, err := m.bookCategories(ctx, userID)
	if err != nil {
		return nil, err
	}
	own := map[int64]bool{}
	for _, c := range cats {
		own[c.ID] = true
	}
	seen := map[int64]bool{}
	out := []int64{}
	for _, id := range ids {
		if !own[id] {
			return nil, errNotFound
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, nil
}

type itemCategoriesReq struct {
	Area        int64   `json:"area"`
	Path        string  `json:"path"`
	CategoryIDs []int64 `json:"categoryIds"`
}

// setItemCategories ersetzt die Kategorien des Kontos an einem Buch (fremde Zuordnungen
// anderer Konten bleiben unberührt).
func setItemCategories(ctx context.Context, tx *sql.Tx, userID, area int64, p string, ids []int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM book_category_items WHERE trash_id IS NULL AND area_id = ? AND path = ?
		AND category_id IN (SELECT id FROM book_categories WHERE user_id = ?)`, area, p, userID); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO book_category_items(category_id, area_id, path) VALUES(?, ?, ?)`,
			id, area, p); err != nil {
			return err
		}
	}
	return nil
}

func (m *Module) handleBookItemCategories(w http.ResponseWriter, r *http.Request) {
	var req itemCategoriesReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx := r.Context()
	t, err := m.libraryFile(ctx, v, req.Area, req.Path)
	if err != nil {
		m.fail(w, err)
		return
	}
	ids, err := m.checkOwnCategories(ctx, v.User.ID, req.CategoryIDs)
	if err != nil {
		m.fail(w, err)
		return
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		m.fail(w, err)
		return
	}
	if err := setItemCategories(ctx, tx, v.User.ID, t.area.ID, t.path, ids); err != nil {
		tx.Rollback()
		m.fail(w, err)
		return
	}
	if err := tx.Commit(); err != nil {
		m.fail(w, err)
		return
	}
	cur, err := m.bookCategoryMap(ctx, v.User.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	out := cur[bookKey(t.area.ID, t.path)]
	if out == nil {
		out = []int64{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"categoryIds": out})
}

type bulkCategoriesReq struct {
	Items []struct {
		Area int64  `json:"area"`
		Path string `json:"path"`
	} `json:"items"`
	Add    []int64 `json:"add"`
	Remove []int64 `json:"remove"`
}

// handleBookItemCategoriesBulk fügt mehreren Büchern Kategorien hinzu bzw. nimmt sie weg.
// Rechte je Buch wie beim einzelnen Weg; Fehler je Buch in errors.
func (m *Module) handleBookItemCategoriesBulk(w http.ResponseWriter, r *http.Request) {
	var req bulkCategoriesReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	if len(req.Items) > maxBookCategoryBatch {
		m.fail(w, errTooManyBookItems)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx := r.Context()
	add, err := m.checkOwnCategories(ctx, v.User.ID, req.Add)
	if err != nil {
		m.fail(w, err)
		return
	}
	remove, err := m.checkOwnCategories(ctx, v.User.ID, req.Remove)
	if err != nil {
		m.fail(w, err)
		return
	}
	type itemErr struct {
		Area  int64  `json:"area"`
		Path  string `json:"path"`
		Error string `json:"error"`
	}
	errs := []itemErr{}
	var ok []target
	for _, it := range req.Items {
		t, err := m.libraryFile(ctx, v, it.Area, it.Path)
		if err != nil {
			errs = append(errs, itemErr{it.Area, it.Path, errorCode(err)})
			continue
		}
		ok = append(ok, t)
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		m.fail(w, err)
		return
	}
	for _, t := range ok {
		for _, id := range remove {
			if _, err := tx.ExecContext(ctx, `DELETE FROM book_category_items WHERE trash_id IS NULL AND category_id = ? AND area_id = ? AND path = ?`,
				id, t.area.ID, t.path); err != nil {
				tx.Rollback()
				m.fail(w, err)
				return
			}
		}
		for _, id := range add {
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO book_category_items(category_id, area_id, path) VALUES(?, ?, ?)`,
				id, t.area.ID, t.path); err != nil {
				tx.Rollback()
				m.fail(w, err)
				return
			}
		}
	}
	if err := tx.Commit(); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"done": len(ok), "errors": errs})
}
