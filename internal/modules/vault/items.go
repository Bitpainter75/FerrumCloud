package vault

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Item ist ein Eintrag, wie ihn der Server kennt: Nummer, Gruppe, Art und Zeitpunkte im
// Klartext, alles andere (auch der Titel) verschlüsselt in data. keyWrap ist der Schlüssel des
// Eintrags, verpackt mit dem Tresor-Schlüssel des Besitzers oder dem Schlüssel der Gruppe.
type Item struct {
	ID        string `json:"id"`
	GroupID   string `json:"groupId"`
	Type      string `json:"type"`
	KeyWrap   string `json:"keyWrap"`
	Data      string `json:"data"`
	Revision  int64  `json:"revision"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type itemInput struct {
	ID       string `json:"id"`
	GroupID  string `json:"groupId"`
	Type     string `json:"type"`
	KeyWrap  string `json:"keyWrap"`
	Data     string `json:"data"`
	Revision int64  `json:"revision"`
}

func (in itemInput) valid(withID bool) bool {
	if withID && !validID(in.ID) {
		return false
	}
	if in.GroupID != "" && !validID(in.GroupID) {
		return false
	}
	return (in.Type == "login" || in.Type == "note") && validBlob(in.KeyWrap, maxKeyBlob) &&
		validBlob(in.Data, MaxItemData)
}

const itemCols = "id, COALESCE(group_id, ''), type, key_wrap, data, revision, created_at, updated_at"

func scanItem(row interface{ Scan(...any) error }) (Item, error) {
	var it Item
	err := row.Scan(&it.ID, &it.GroupID, &it.Type, &it.KeyWrap, &it.Data, &it.Revision, &it.CreatedAt, &it.UpdatedAt)
	return it, err
}

func nullID(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// ownsGroup sagt, ob die Gruppe dem Konto gehört.
func ownsGroup(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, uid int64, gid string) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, "SELECT COUNT(*) FROM vault_groups WHERE id = ? AND owner_id = ?", gid, uid).Scan(&n)
	return n > 0, err
}

func (m *Module) requireVault(w http.ResponseWriter, r *http.Request, uid int64) bool {
	ok, err := m.HasVault(r.Context(), uid)
	if err != nil {
		m.internal(w, "has vault", err)
		return false
	}
	if !ok {
		writeError(w, http.StatusNotFound, "vault_missing")
		return false
	}
	return true
}

func (m *Module) handleItems(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	rows, err := m.db.QueryContext(r.Context(), "SELECT "+itemCols+" FROM vault_items WHERE owner_id = ? ORDER BY created_at, id", u.ID)
	if err != nil {
		m.internal(w, "list items", err)
		return
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			m.internal(w, "scan item", err)
			return
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		m.internal(w, "list items", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}

// insertItems legt Einträge in einer Transaktion an: alle oder keiner.
func (m *Module) insertItems(w http.ResponseWriter, r *http.Request, uid int64, list []itemInput) ([]Item, bool) {
	tx, err := m.db.BeginTx(r.Context(), nil)
	if err != nil {
		m.internal(w, "begin", err)
		return nil, false
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM vault_items WHERE owner_id = ?", uid).Scan(&n); err != nil {
		m.internal(w, "count items", err)
		return nil, false
	}
	if n+len(list) > MaxItems {
		writeError(w, http.StatusConflict, "too_many_items")
		return nil, false
	}
	now := m.now().Unix()
	out := make([]Item, 0, len(list))
	for _, in := range list {
		if in.GroupID != "" {
			ok, err := ownsGroup(r.Context(), tx, uid, in.GroupID)
			if err != nil {
				m.internal(w, "group", err)
				return nil, false
			}
			if !ok {
				writeError(w, http.StatusNotFound, "group_not_found")
				return nil, false
			}
		}
		_, err := tx.ExecContext(r.Context(), `INSERT INTO vault_items(id, owner_id, group_id, type, key_wrap, data,
			revision, created_at, updated_at) VALUES(?, ?, ?, ?, ?, ?, 1, ?, ?)`,
			in.ID, uid, nullID(in.GroupID), in.Type, in.KeyWrap, in.Data, now, now)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "PRIMARY KEY") {
				writeError(w, http.StatusConflict, "exists")
				return nil, false
			}
			m.internal(w, "insert item", err)
			return nil, false
		}
		out = append(out, Item{ID: in.ID, GroupID: in.GroupID, Type: in.Type, KeyWrap: in.KeyWrap, Data: in.Data,
			Revision: 1, CreatedAt: now, UpdatedAt: now})
	}
	if err := tx.Commit(); err != nil {
		m.internal(w, "commit", err)
		return nil, false
	}
	return out, true
}

func (m *Module) handleItemCreate(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in itemInput
	if !readJSON(w, r, &in, maxBody) {
		return
	}
	if !in.valid(true) {
		writeError(w, http.StatusBadRequest, "invalid_item")
		return
	}
	if !m.requireVault(w, r, u.ID) {
		return
	}
	out, ok := m.insertItems(w, r, u.ID, []itemInput{in})
	if ok {
		writeJSON(w, http.StatusOK, out[0])
	}
}

// handleItemBatch legt viele Einträge auf einmal an (Import), höchstens batchItems je Anfrage.
func (m *Module) handleItemBatch(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var req struct {
		Items []itemInput `json:"items"`
	}
	if !readJSON(w, r, &req, maxBatchBody) {
		return
	}
	if len(req.Items) == 0 || len(req.Items) > batchItems {
		writeError(w, http.StatusBadRequest, "invalid_batch")
		return
	}
	seen := map[string]bool{}
	for _, in := range req.Items {
		if !in.valid(true) || seen[in.ID] {
			writeError(w, http.StatusBadRequest, "invalid_item")
			return
		}
		seen[in.ID] = true
	}
	if !m.requireVault(w, r, u.ID) {
		return
	}
	out, ok := m.insertItems(w, r, u.ID, req.Items)
	if ok {
		writeJSON(w, http.StatusOK, map[string]any{"items": out})
	}
}

// ownItem liest einen eigenen Eintrag; fremde und unbekannte ergeben sql.ErrNoRows.
func (m *Module) ownItem(ctx context.Context, uid int64, id string) (Item, error) {
	return scanItem(m.db.QueryRowContext(ctx, "SELECT "+itemCols+" FROM vault_items WHERE id = ? AND owner_id = ?", id, uid))
}

// handleItemUpdate ersetzt einen Eintrag. revision muss dem gespeicherten Stand entsprechen,
// sonst 409 mit dem aktuellen Stand (anderes Gerät hat inzwischen gespeichert).
func (m *Module) handleItemUpdate(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id := r.PathValue("id")
	var in itemInput
	if !readJSON(w, r, &in, maxBody) {
		return
	}
	if !validID(id) || (in.ID != "" && in.ID != id) || !in.valid(false) {
		writeError(w, http.StatusBadRequest, "invalid_item")
		return
	}
	cur, err := m.ownItem(r.Context(), u.ID, id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		m.internal(w, "load item", err)
		return
	}
	if cur.Revision != in.Revision {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "conflict", "item": cur})
		return
	}
	if in.GroupID != "" {
		ok, err := ownsGroup(r.Context(), m.db, u.ID, in.GroupID)
		if err != nil {
			m.internal(w, "group", err)
			return
		}
		if !ok {
			writeError(w, http.StatusNotFound, "group_not_found")
			return
		}
	}
	now := m.now().Unix()
	res, err := m.db.ExecContext(r.Context(), `UPDATE vault_items SET group_id = ?, type = ?, key_wrap = ?, data = ?,
		revision = revision + 1, updated_at = ? WHERE id = ? AND owner_id = ? AND revision = ?`,
		nullID(in.GroupID), in.Type, in.KeyWrap, in.Data, now, id, u.ID, in.Revision)
	if err != nil {
		m.internal(w, "update item", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		cur, _ = m.ownItem(r.Context(), u.ID, id)
		writeJSON(w, http.StatusConflict, map[string]any{"error": "conflict", "item": cur})
		return
	}
	cur, err = m.ownItem(r.Context(), u.ID, id)
	if err != nil {
		m.internal(w, "load item", err)
		return
	}
	writeJSON(w, http.StatusOK, cur)
}

// handleItemDelete löscht einen eigenen Eintrag, für alle Empfänger mit (Trigger). Mit
// ?revision= nur, wenn er sich seitdem nicht geändert hat.
func (m *Module) handleItemDelete(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id := r.PathValue("id")
	q := "DELETE FROM vault_items WHERE id = ? AND owner_id = ?"
	args := []any{id, u.ID}
	if rv := r.URL.Query().Get("revision"); rv != "" {
		n, err := strconv.ParseInt(rv, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request")
			return
		}
		q += " AND revision = ?"
		args = append(args, n)
	}
	attIDs := m.itemAttachmentIDs(r.Context(), u.ID, id)
	res, err := m.db.ExecContext(r.Context(), q, args...)
	if err != nil {
		m.internal(w, "delete item", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if _, err := m.ownItem(r.Context(), u.ID, id); err == nil {
			writeError(w, http.StatusConflict, "conflict")
			return
		}
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	m.removeAttachmentFiles(u.ID, attIDs)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
