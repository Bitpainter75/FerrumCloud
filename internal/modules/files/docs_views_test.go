package files

import (
	"context"
	"fmt"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

func (e *env) createView(t *testing.T, u auth.User, body map[string]any) (resp, DocView) {
	t.Helper()
	r := e.do(u, "POST", "/docs/views", body)
	var dv DocView
	if r.code == 201 {
		r.json(t, &dv)
	}
	return r, dv
}

func TestDocViews(t *testing.T) {
	e, _ := docsEnv(t)
	shared := e.createTag(e.admin, "Steuer", false)
	private := e.createTag(e.ben, "Geheim", true)
	corr := e.createCorr(e.admin, "Finanzamt")

	r, dv := e.createView(t, e.anna, map[string]any{
		"name":   "Steuer 2026",
		"filter": map[string]any{"status": "filed", "tags": []int64{shared.ID, shared.ID}, "correspondent": corr.ID, "q": " rechnung "},
		"sort":   map[string]any{"key": "title", "desc": false},
	})
	if r.code != 201 || dv.Name != "Steuer 2026" || len(dv.Filter.Tags) != 1 || dv.Filter.Q != "rechnung" || dv.Sort.Key != "title" || !dv.ShowInSidebar {
		t.Fatalf("create: %d %s", r.code, r.body)
	}

	// Ungültig: privates Schlagwort eines anderen, unbekanntes Feld, falscher Status, Sortierung.
	bad := []map[string]any{
		{"name": "x", "filter": map[string]any{"tags": []int64{private.ID}}},
		{"name": "x", "filter": map[string]any{"owner": 1}},
		{"name": "x", "filter": map[string]any{"status": "alles"}},
		{"name": "x", "filter": map[string]any{"correspondent": 9999}},
		{"name": "x", "filter": map[string]any{"inbox": 9999}},
		{"name": "x", "sort": map[string]any{"key": "size"}},
		{"name": "  "},
	}
	for i, b := range bad {
		if r, _ := e.createView(t, e.anna, b); r.code != 400 {
			t.Errorf("bad %d: %d %s", i, r.code, r.body)
		}
	}
	// Ben darf sein privates Schlagwort nutzen.
	if r, _ := e.createView(t, e.ben, map[string]any{"name": "Meins", "filter": map[string]any{"tags": []int64{private.ID}}}); r.code != 201 {
		t.Fatalf("own private tag: %d %s", r.code, r.body)
	}

	_, second := e.createView(t, e.anna, map[string]any{"name": "Eingang"})
	var list []DocView
	e.do(e.anna, "GET", "/docs/views?count=1", nil).json(t, &list)
	if len(list) != 2 || list[0].ID != dv.ID || list[0].Count == nil {
		t.Fatalf("list: %+v", list)
	}

	// Reihenfolge: nur genau die eigenen.
	if r := e.do(e.anna, "PUT", "/docs/views/order", map[string]any{"ids": []int64{second.ID}}); r.code != 400 {
		t.Fatalf("incomplete order: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/docs/views/order", map[string]any{"ids": []int64{second.ID, dv.ID}}); r.code != 200 {
		t.Fatalf("order: %d %s", r.code, r.body)
	}
	e.do(e.anna, "GET", "/docs/views", nil).json(t, &list)
	if list[0].ID != second.ID {
		t.Fatalf("order not applied: %+v", list)
	}

	// Ändern nur übergebener Felder.
	r = e.do(e.anna, "PUT", fmt.Sprintf("/docs/views/%d", dv.ID), map[string]any{"name": "Steuer"})
	var changed DocView
	r.json(t, &changed)
	if r.code != 200 || changed.Name != "Steuer" || changed.Filter.Correspondent != corr.ID {
		t.Fatalf("update: %d %s", r.code, r.body)
	}

	// Fremde Ansichten gibt es nicht, auch nicht für Administratoren.
	for _, u := range []auth.User{e.ben, e.admin} {
		if r := e.do(u, "PUT", fmt.Sprintf("/docs/views/%d", dv.ID), map[string]any{"name": "x"}); r.code != 404 {
			t.Errorf("foreign update: %d", r.code)
		}
		if r := e.do(u, "DELETE", fmt.Sprintf("/docs/views/%d", dv.ID), nil); r.code != 404 {
			t.Errorf("foreign delete: %d", r.code)
		}
	}
	var benList []DocView
	e.do(e.ben, "GET", "/docs/views", nil).json(t, &benList)
	if len(benList) != 1 {
		t.Fatalf("ben sees: %+v", benList)
	}

	if r := e.do(e.anna, "DELETE", fmt.Sprintf("/docs/views/%d", second.ID), nil); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	// Konto löschen räumt die Ansichten ab.
	if _, err := e.db.ExecContext(context.Background(), "DELETE FROM users WHERE id = ?", e.anna.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	e.db.QueryRow("SELECT count(*) FROM doc_views WHERE user_id = ?", e.anna.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("views left after account deletion: %d", n)
	}
}

func TestDocViewCount(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	tag := e.createTag(e.anna, "Rechnung", false)
	e.upload(e.anna, a.ID, "Eingang", "r1.pdf", "%PDF-1.4 eins")
	e.upload(e.anna, a.ID, "Eingang", "r2.pdf", "%PDF-1.4 zwei")
	e.inboxes(e.anna)
	e.intake()
	_, docs := e.docs(e.anna, "")
	if len(docs) == 0 {
		t.Skip("no documents created in this environment")
	}
	e.do(e.anna, "POST", "/docs/item", map[string]any{"area": a.ID, "path": docs[0].Path, "tagIds": []int64{tag.ID}})
	_, dv := e.createView(t, e.anna, map[string]any{"name": "Rechnungen", "filter": map[string]any{"tags": []int64{tag.ID}}})
	var list []DocView
	e.do(e.anna, "GET", "/docs/views?count=1", nil).json(t, &list)
	total, _ := e.docs(e.anna, fmt.Sprintf("tag=%d", tag.ID))
	if len(list) != 1 || list[0].ID != dv.ID || *list[0].Count != total {
		t.Fatalf("count %v, docs total %d", list, total)
	}
}
