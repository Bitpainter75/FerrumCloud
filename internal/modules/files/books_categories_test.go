package files

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
)

type categoryLib struct {
	Items         []Book         `json:"items"`
	Categories    []BookCategory `json:"categories"`
	Uncategorized int            `json:"uncategorized"`
}

func (e *env) catLib(t *testing.T, u auth.User, query string) categoryLib {
	t.Helper()
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	var out categoryLib
	r := e.do(u, "GET", "/books"+query, nil)
	if r.code != 200 {
		t.Fatalf("books: %d %s", r.code, r.body)
	}
	r.json(t, &out)
	return out
}

func (e *env) newCategory(t *testing.T, u auth.User, name string) BookCategory {
	t.Helper()
	var c BookCategory
	r := e.do(u, "POST", "/books/categories", map[string]any{"name": name})
	if r.code != http.StatusCreated {
		t.Fatalf("create %q: %d %s", name, r.code, r.body)
	}
	r.json(t, &c)
	return c
}

func bookByPath(items []Book, p string) *Book {
	for i := range items {
		if items[i].Path == p {
			return &items[i]
		}
	}
	return nil
}

// TestBookCategoriesPrivateAndFilter: Kategorien sind privat, Namen eindeutig ohne Groß/Klein,
// der Filter category=<id> und category=none, Zahlen über die Bibliothek, fremde Nummern 404.
func TestBookCategoriesPrivateAndFilter(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Bücher", "hobbit.epub", string(makeEPUB(t, "Der Hobbit", "Tolkien", "", "", nil)))
	e.upload(e.anna, a.ID, "Bücher", "heft.cbz", string(makeCBZ(t)))
	e.upload(e.anna, a.ID, "Bücher", "Handbuch.pdf", "%PDF-1.4\n%%EOF\n")
	e.setBookRoots(e.anna, a.ID, "Bücher")
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Bücher", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.setBookRoots(e.ben, a.ID, "Bücher")

	fantasy := e.newCategory(t, e.anna, "Fantasy")
	krimi := e.newCategory(t, e.anna, "Krimi")
	for _, bad := range []string{"", "  ", strings.Repeat("x", 81), "a\nb"} {
		if r := e.do(e.anna, "POST", "/books/categories", map[string]any{"name": bad}); r.code != http.StatusBadRequest {
			t.Fatalf("bad name %q: %d", bad, r.code)
		}
	}
	if r := e.do(e.anna, "POST", "/books/categories", map[string]any{"name": "FANTASY"}); r.code != http.StatusConflict {
		t.Fatalf("duplicate: %d", r.code)
	}
	// Umlaute zählen ohne Groß/Klein ebenso.
	e.newCategory(t, e.anna, "Übersetzt")
	if r := e.do(e.anna, "POST", "/books/categories", map[string]any{"name": "übersetzt"}); r.code != http.StatusConflict {
		t.Fatalf("duplicate umlaut: %d", r.code)
	}
	// Ben darf denselben Namen für sich haben.
	benCat := e.newCategory(t, e.ben, "Fantasy")

	set := func(u auth.User, p string, ids ...int64) resp {
		return e.do(u, "PUT", "/books/item-categories", map[string]any{"area": a.ID, "path": p, "categoryIds": ids})
	}
	if r := set(e.anna, "Bücher/hobbit.epub", fantasy.ID, krimi.ID, fantasy.ID); r.code != 200 {
		t.Fatalf("set: %d %s", r.code, r.body)
	}
	if r := set(e.anna, "Bücher/Handbuch.pdf", krimi.ID); r.code != 200 {
		t.Fatalf("set pdf: %d %s", r.code, r.body)
	}
	// Fremde Kategorie: 404, auch an einem lesbaren Buch.
	if r := set(e.ben, "Bücher/hobbit.epub", fantasy.ID); r.code != http.StatusNotFound {
		t.Fatalf("foreign category: %d", r.code)
	}
	if r := set(e.ben, "Bücher/hobbit.epub", benCat.ID); r.code != 200 {
		t.Fatalf("ben own: %d", r.code)
	}
	// Ohne Leserecht kein Zuordnen.
	carl, err := e.users.Create(context.Background(), "carl", "kennwort-1234", false)
	if err != nil {
		t.Fatal(err)
	}
	carlCat := e.newCategory(t, carl, "X")
	if r := set(carl, "Bücher/hobbit.epub", carlCat.ID); r.code != http.StatusNotFound {
		t.Fatalf("no read: %d", r.code)
	}
	// Kein Buch.
	e.upload(e.anna, a.ID, "Bücher", "notiz.txt", "x")
	if r := set(e.anna, "Bücher/notiz.txt", fantasy.ID); r.code != http.StatusBadRequest {
		t.Fatalf("not a book: %d", r.code)
	}

	lib := e.catLib(t, e.anna, "")
	if len(lib.Items) != 3 || lib.Uncategorized != 1 {
		t.Fatalf("library: %+v", lib)
	}
	counts := map[string]int{}
	for _, c := range lib.Categories {
		counts[c.Name] = c.Count
	}
	if counts["Fantasy"] != 1 || counts["Krimi"] != 2 || counts["Übersetzt"] != 0 {
		t.Fatalf("counts: %+v", lib.Categories)
	}
	if b := bookByPath(lib.Items, "Bücher/hobbit.epub"); b == nil || len(b.Categories) != 2 || !b.CanDelete {
		t.Fatalf("hobbit: %+v", b)
	}
	if l := e.catLib(t, e.anna, fmt.Sprintf("?category=%d", krimi.ID)); len(l.Items) != 2 {
		t.Fatalf("filter krimi: %+v", l.Items)
	}
	if l := e.catLib(t, e.anna, "?category=none"); len(l.Items) != 1 || l.Items[0].Name != "heft.cbz" {
		t.Fatalf("filter none: %+v", l.Items)
	}
	// Ben sieht nur seine Zuordnung und darf nicht löschen (nur Leserecht).
	bl := e.catLib(t, e.ben, "")
	if b := bookByPath(bl.Items, "Bücher/hobbit.epub"); b == nil || len(b.Categories) != 1 || b.Categories[0] != benCat.ID || b.CanDelete {
		t.Fatalf("ben hobbit: %+v", b)
	}
	if len(bl.Categories) != 1 || bl.Uncategorized != 2 {
		t.Fatalf("ben categories: %+v", bl)
	}

	// Umbenennen, Reihenfolge, Löschen nur eigene.
	if r := e.do(e.ben, "PUT", fmt.Sprintf("/books/categories/%d", fantasy.ID), map[string]any{"name": "Y"}); r.code != http.StatusNotFound {
		t.Fatalf("ben rename: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/books/categories/%d", fantasy.ID), map[string]any{"name": "krimi"}); r.code != http.StatusConflict {
		t.Fatalf("rename taken: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", fmt.Sprintf("/books/categories/%d", fantasy.ID), map[string]any{"name": "Fantastisch"}); r.code != 200 {
		t.Fatalf("rename: %d", r.code)
	}
	var cats struct {
		Categories []BookCategory `json:"categories"`
	}
	e.do(e.anna, "GET", "/books/categories", nil).json(t, &cats)
	ids := []int64{}
	for i := len(cats.Categories) - 1; i >= 0; i-- {
		ids = append(ids, cats.Categories[i].ID)
	}
	if r := e.do(e.anna, "PUT", "/books/categories/order", map[string]any{"ids": ids[:2]}); r.code != http.StatusBadRequest {
		t.Fatalf("partial order: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/books/categories/order", map[string]any{"ids": append(ids[:len(ids):len(ids)], benCat.ID)}); r.code != http.StatusBadRequest {
		t.Fatalf("foreign order: %d", r.code)
	}
	r := e.do(e.anna, "PUT", "/books/categories/order", map[string]any{"ids": ids})
	r.json(t, &cats)
	if r.code != 200 || cats.Categories[0].ID != ids[0] {
		t.Fatalf("order: %d %+v", r.code, cats)
	}
	if r := e.do(e.ben, "DELETE", fmt.Sprintf("/books/categories/%d", krimi.ID), nil); r.code != http.StatusNotFound {
		t.Fatalf("ben delete: %d", r.code)
	}
	if r := e.do(e.anna, "DELETE", fmt.Sprintf("/books/categories/%d", krimi.ID), nil); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	lib = e.catLib(t, e.anna, "")
	if len(lib.Items) != 3 || lib.Uncategorized != 2 {
		t.Fatalf("after delete: %+v", lib)
	}

	// Mehrere auf einmal: hinzufügen und wegnehmen, Fehler je Buch.
	var bulk struct {
		Done   int `json:"done"`
		Errors []struct {
			Path  string `json:"path"`
			Error string `json:"error"`
		} `json:"errors"`
	}
	items := []map[string]any{{"area": a.ID, "path": "Bücher/heft.cbz"}, {"area": a.ID, "path": "Bücher/Handbuch.pdf"}, {"area": a.ID, "path": "Bücher/fehlt.epub"}}
	r = e.do(e.anna, "POST", "/books/item-categories/bulk", map[string]any{"items": items, "add": []int64{fantasy.ID}})
	r.json(t, &bulk)
	if r.code != 200 || bulk.Done != 2 || len(bulk.Errors) != 1 {
		t.Fatalf("bulk add: %d %+v", r.code, bulk)
	}
	if l := e.catLib(t, e.anna, fmt.Sprintf("?category=%d", fantasy.ID)); len(l.Items) != 3 {
		t.Fatalf("after bulk add: %+v", l.Items)
	}
	r = e.do(e.anna, "POST", "/books/item-categories/bulk", map[string]any{"items": items[:1], "remove": []int64{fantasy.ID}})
	if r.code != 200 {
		t.Fatalf("bulk remove: %d", r.code)
	}
	if l := e.catLib(t, e.anna, fmt.Sprintf("?category=%d", fantasy.ID)); len(l.Items) != 2 {
		t.Fatalf("after bulk remove: %+v", l.Items)
	}
	if r := e.do(e.anna, "POST", "/books/item-categories/bulk", map[string]any{"items": items, "add": []int64{benCat.ID}}); r.code != http.StatusNotFound {
		t.Fatalf("bulk foreign: %d", r.code)
	}

	// Konto löschen räumt Kategorien und Zuordnungen ab.
	if err := e.users.Delete(context.Background(), e.ben.ID); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM book_category_items i JOIN book_categories c ON c.id = i.category_id WHERE c.name = 'Fantasy'"); n != 0 {
		t.Fatalf("ben rows left: %d", n)
	}
}

// TestBookCategoriesFollowFile: Verschieben zieht die Zuordnung mit, der Papierkorb parkt sie,
// ein neues Buch gleichen Namens erbt nichts, Wiederherstellen bringt sie zurück, endgültiges
// Löschen räumt ab.
func TestBookCategoriesFollowFile(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Regal", "b.epub", string(makeEPUB(t, "B", "X", "", "", nil)))
	e.setBookRoots(e.anna, a.ID, "")
	c := e.newCategory(t, e.anna, "Lieblinge")
	if r := e.do(e.anna, "PUT", "/books/item-categories", map[string]any{"area": a.ID, "path": "Regal/b.epub", "categoryIds": []int64{c.ID}}); r.code != 200 {
		t.Fatalf("set: %d %s", r.code, r.body)
	}
	inCat := func() []Book { return e.catLib(t, e.anna, fmt.Sprintf("?category=%d", c.ID)).Items }

	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "Regal", Name: "Bücherregal"}); r.code != 200 {
		t.Fatalf("rename: %d", r.code)
	}
	if l := inCat(); len(l) != 1 || l[0].Path != "Bücherregal/b.epub" {
		t.Fatalf("after rename: %+v", l)
	}
	if r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Bücherregal/b.epub"}, ToArea: a.ID, ToPath: ""}); r.code != 200 {
		t.Fatalf("move: %d %s", r.code, r.body)
	}
	if l := inCat(); len(l) != 1 || l[0].Path != "b.epub" {
		t.Fatalf("after move: %+v", l)
	}
	if r := e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{"b.epub"}}); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM book_category_items WHERE trash_id IS NOT NULL"); n != 1 {
		t.Fatalf("parked: %d", n)
	}
	e.upload(e.anna, a.ID, "", "b.epub", string(makeEPUB(t, "Neu", "X", "", "", nil)))
	if l := inCat(); len(l) != 0 {
		t.Fatalf("new book inherits: %+v", l)
	}
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 1 {
		t.Fatalf("trash: %+v", items)
	}
	r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", items[0].ID), nil)
	var res struct {
		Path string `json:"path"`
	}
	r.json(t, &res)
	if l := inCat(); r.code != 200 || len(l) != 1 || l[0].Path != res.Path || res.Path == "b.epub" {
		t.Fatalf("restore: %d %q %+v", r.code, res.Path, l)
	}
	e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: []string{res.Path}})
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	e.do(e.anna, "DELETE", fmt.Sprintf("/trash/%d", items[0].ID), nil)
	if n := e.count(t, "SELECT COUNT(*) FROM book_category_items"); n != 0 {
		t.Fatalf("rows after purge: %d", n)
	}
}
