package files

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/url"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// makeEPUB baut ein kleines EPUB mit OPF-Angaben und optionalem Cover.
func makeEPUB(t *testing.T, title, author, series, idx string, cover []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, body string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	add("mimetype", "application/epub+zip")
	add("META-INF/container.xml", `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
<rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	meta := fmt.Sprintf(`<dc:title>%s</dc:title><dc:creator>%s</dc:creator><dc:language>de</dc:language>`, title, author)
	if series != "" {
		meta += fmt.Sprintf(`<meta name="calibre:series" content="%s"/><meta name="calibre:series_index" content="%s"/>`, series, idx)
	}
	manifest := `<item id="c1" href="Text/c1.xhtml" media-type="application/xhtml+xml"/>`
	if cover != nil {
		meta += `<meta name="cover" content="cov"/>`
		manifest += `<item id="cov" href="Images/Titel%20Bild.png" media-type="image/png"/>`
	}
	add("OEBPS/content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="2.0">
<metadata xmlns:dc="http://purl.org/dc/elements/1.1/">`+meta+`</metadata><manifest>`+manifest+`</manifest>
<spine><itemref idref="c1"/></spine></package>`)
	add("OEBPS/Text/c1.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Hallo</p></body></html>`)
	if cover != nil {
		w, _ := zw.Create("OEBPS/Images/Titel Bild.png")
		w.Write(cover)
	}
	zw.Close()
	return buf.Bytes()
}

func makePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{200, 80, 20, 255})
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func makeCBZ(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range []string{"page10.png", "page2.png", "__MACOSX/._page1.png"} {
		w, _ := zw.Create(n)
		w.Write(makePNG(t, 4, 6))
	}
	w, _ := zw.Create("ComicInfo.xml")
	w.Write([]byte(`<ComicInfo><Title>Heft</Title><Series>Reihe</Series><Number>3</Number><Writer>Zeichnerin</Writer></ComicInfo>`))
	zw.Close()
	return buf.Bytes()
}

// makeMOBI baut den Kopf einer MOBI-Datei mit vollem Titel und EXTH-Angaben.
func makeMOBI(fullName, exthTitle, author string) []byte {
	rec0 := 78 + 8 + 2
	header := make([]byte, rec0)
	copy(header[0:], "Kurz")
	copy(header[60:], "BOOKMOBI")
	binary.BigEndian.PutUint16(header[76:], 1)
	binary.BigEndian.PutUint32(header[78:], uint32(rec0))
	r := make([]byte, 16+232)
	copy(r[16:], "MOBI")
	binary.BigEndian.PutUint32(r[20:], 232)
	binary.BigEndian.PutUint32(r[128:], 0x40)
	var exth bytes.Buffer
	recs := [][2]any{{uint32(100), author}, {uint32(503), exthTitle}}
	var body bytes.Buffer
	for _, x := range recs {
		v := x[1].(string)
		binary.Write(&body, binary.BigEndian, x[0].(uint32))
		binary.Write(&body, binary.BigEndian, uint32(8+len(v)))
		body.WriteString(v)
	}
	exth.WriteString("EXTH")
	binary.Write(&exth, binary.BigEndian, uint32(12+body.Len()))
	binary.Write(&exth, binary.BigEndian, uint32(len(recs)))
	exth.Write(body.Bytes())
	r = append(r, exth.Bytes()...)
	nameOff := len(r)
	r = append(r, fullName...)
	binary.BigEndian.PutUint32(r[84:], uint32(nameOff))
	binary.BigEndian.PutUint32(r[88:], uint32(len(fullName)))
	out := append(header, r...)
	return append(out, make([]byte, 300)...)
}

func TestBookMeta(t *testing.T) {
	epub := makeEPUB(t, "Der Hobbit", "J. R. R. Tolkien", "Mittelerde", "1", makePNG(t, 30, 45))
	m, err := readBookMeta(bytes.NewReader(epub), int64(len(epub)), "epub", "hobbit.epub")
	if err != nil || m.Title != "Der Hobbit" || m.Author != "J. R. R. Tolkien" || m.Series != "Mittelerde" ||
		m.SeriesIndex != "1" || m.Language != "de" || m.Cover != "OEBPS/Images/Titel Bild.png" {
		t.Fatalf("epub: %+v %v", m, err)
	}
	cover, err := readBookCover(bytes.NewReader(epub), int64(len(epub)), m.Cover)
	if err != nil || len(cover) == 0 {
		t.Fatalf("cover: %v", err)
	}

	cbz := makeCBZ(t)
	m, _ = readBookMeta(bytes.NewReader(cbz), int64(len(cbz)), "cbz", "heft.cbz")
	if m.Title != "Heft" || m.Series != "Reihe" || m.SeriesIndex != "3" || m.Author != "Zeichnerin" || m.Cover != "page2.png" {
		t.Fatalf("cbz: %+v", m)
	}

	mobi := makeMOBI("Voller Titel", "Titel aus EXTH", "Autorin")
	m, err = readBookMeta(bytes.NewReader(mobi), int64(len(mobi)), "mobi", "x.azw3")
	if err != nil || m.Title != "Titel aus EXTH" || m.Author != "Autorin" {
		t.Fatalf("mobi: %+v %v", m, err)
	}

	// Kaputte Dateien: Titel aus dem Dateinamen, kein Absturz.
	for _, kind := range []string{"epub", "cbz", "mobi"} {
		m, _ = readBookMeta(bytes.NewReader([]byte("kaputt")), 6, kind, "Mein Buch."+kind)
		if m.Title != "Mein Buch" || m.Cover != "" {
			t.Fatalf("%s broken: %+v", kind, m)
		}
	}
}

func TestBookCoverThumb(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "hobbit.epub", string(makeEPUB(t, "Hobbit", "Tolkien", "", "", makePNG(t, 60, 90))))
	e.upload(e.anna, a.ID, "", "ohne.epub", string(makeEPUB(t, "Ohne", "X", "", "", nil)))
	rec := e.thumb(e.anna, a.ID, "hobbit.epub", "128", nil)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("thumb: %d %s", rec.Code, rec.Body.String())
	}
	if w, h := decodeSize(t, rec.Body.Bytes()); w != 60 || h != 90 {
		t.Fatalf("size %dx%d", w, h)
	}
	if rec := e.thumb(e.anna, a.ID, "ohne.epub", "128", nil); rec.Code == 200 {
		t.Fatalf("thumb without cover: %d", rec.Code)
	}
	if rec := e.thumb(e.ben, a.ID, "hobbit.epub", "128", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("ben reads cover: %d", rec.Code)
	}
}

type libraryResp struct {
	Items   []Book   `json:"items"`
	Authors []string `json:"authors"`
	Series  []string `json:"series"`
}

func (e *env) books(t *testing.T, query string, asBen bool) libraryResp {
	t.Helper()
	u := e.anna
	if asBen {
		u = e.ben
	}
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	var out libraryResp
	r := e.do(u, "GET", "/books"+query, nil)
	if r.code != 200 {
		t.Fatalf("books: %d %s", r.code, r.body)
	}
	r.json(t, &out)
	return out
}

// setBookRoots legt die Bücherordner eines Kontos fest.
func (e *env) setBookRoots(u auth.User, area int64, paths ...string) {
	e.t.Helper()
	roots := []map[string]any{}
	for _, p := range paths {
		roots = append(roots, map[string]any{"area": area, "path": p})
	}
	if r := e.do(u, "PUT", "/books/roots", map[string]any{"roots": roots}); r.code != 200 {
		e.t.Fatalf("book roots: %d %s", r.code, r.body)
	}
}

func progressQ(area int64, p string) string {
	return "?" + url.Values{"area": {fmt.Sprint(area)}, "path": {p}}.Encode()
}

func TestLibraryProgressAndRights(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Bücher", "hobbit.epub", string(makeEPUB(t, "Der Hobbit", "Tolkien", "Mittelerde", "1", makePNG(t, 6, 9))))
	e.upload(e.anna, a.ID, "Bücher", "heft.cbz", string(makeCBZ(t)))
	e.upload(e.anna, a.ID, "", "notiz.txt", "kein Buch")
	e.setBookRoots(e.anna, a.ID, "")

	lib := e.books(t, "", false)
	if len(lib.Items) != 2 || lib.Items[0].Title != "Der Hobbit" || !lib.Items[0].HasCover || lib.Items[1].Title != "Heft" {
		t.Fatalf("library: %+v", lib.Items)
	}
	if len(lib.Series) != 2 || lib.Authors[0] != "Tolkien" {
		t.Fatalf("facets: %+v %+v", lib.Authors, lib.Series)
	}
	// Zweiter Abruf kommt aus dem Zwischenspeicher.
	if n := e.count(t, "SELECT COUNT(*) FROM book_meta"); n != 2 {
		t.Fatalf("meta cache rows: %d", n)
	}
	// Ben sieht nichts und darf nichts.
	if lib := e.books(t, "", true); len(lib.Items) != 0 {
		t.Fatalf("ben sees: %+v", lib.Items)
	}
	if r := e.do(e.ben, "GET", "/books/progress"+progressQ(a.ID, "Bücher/hobbit.epub"), nil); r.code != http.StatusNotFound {
		t.Fatalf("ben progress: %d", r.code)
	}

	// Lesestand speichern und lesen.
	body := map[string]any{"area": a.ID, "path": "Bücher/hobbit.epub", "location": "epubcfi(/6/4!/4/2)", "fraction": 0.42}
	if r := e.do(e.anna, "PUT", "/books/progress", body); r.code != 200 {
		t.Fatalf("put progress: %d %s", r.code, r.body)
	}
	var bp BookProgress
	e.do(e.anna, "GET", "/books/progress"+progressQ(a.ID, "Bücher/hobbit.epub"), nil).json(t, &bp)
	if bp.Location != "epubcfi(/6/4!/4/2)" || bp.Fraction != 0.42 || bp.Finished {
		t.Fatalf("progress: %+v", bp)
	}
	if lib := e.books(t, "?status=reading", false); len(lib.Items) != 1 || lib.Items[0].Fraction != 0.42 {
		t.Fatalf("reading: %+v", lib.Items)
	}
	if lib := e.books(t, "?status=unread", false); len(lib.Items) != 1 || lib.Items[0].Name != "heft.cbz" {
		t.Fatalf("unread: %+v", lib.Items)
	}
	if lib := e.books(t, "?q=hob&author=tolkien", false); len(lib.Items) != 1 {
		t.Fatalf("search: %+v", lib.Items)
	}
	// Bis zum Ende gelesen gilt als gelesen.
	body["fraction"] = 1.0
	e.do(e.anna, "PUT", "/books/progress", body)
	if lib := e.books(t, "?status=finished", false); len(lib.Items) != 1 {
		t.Fatalf("finished: %+v", lib.Items)
	}

	// Ungültiges und kein Buch.
	if r := e.do(e.anna, "PUT", "/books/progress", map[string]any{"area": a.ID, "path": "notiz.txt", "location": "x", "fraction": 0.1}); r.code != http.StatusBadRequest {
		t.Fatalf("not a book: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/books/progress", map[string]any{"area": a.ID, "path": "Bücher/hobbit.epub", "fraction": 2}); r.code != http.StatusBadRequest {
		t.Fatalf("bad fraction: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/books/progress", map[string]any{"area": a.ID, "path": "Bücher/fehlt.epub", "fraction": 0.1}); r.code != http.StatusNotFound {
		t.Fatalf("missing book: %d", r.code)
	}

	// Mit Leserecht sieht Ben das Buch, hat aber seinen eigenen Lesestand.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Bücher", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	e.setBookRoots(e.ben, a.ID, "Bücher")
	lib = e.books(t, "", true)
	if len(lib.Items) != 2 || lib.Items[0].Fraction != 0 || lib.Items[0].LastRead != 0 {
		t.Fatalf("ben library: %+v", lib.Items)
	}
	if r := e.do(e.ben, "PUT", "/books/progress", map[string]any{"area": a.ID, "path": "Bücher/hobbit.epub", "location": "b", "fraction": 0.1}); r.code != 200 {
		t.Fatalf("ben put: %d", r.code)
	}
	e.do(e.anna, "GET", "/books/progress"+progressQ(a.ID, "Bücher/hobbit.epub"), nil).json(t, &bp)
	if bp.Location != "epubcfi(/6/4!/4/2)" {
		t.Fatalf("anna progress overwritten: %+v", bp)
	}
}

func TestAnnotationsPrivate(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "b.epub", string(makeEPUB(t, "B", "X", "", "", nil)))
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})

	var an BookAnnotation
	r := e.do(e.anna, "POST", "/books/annotations", map[string]any{"area": a.ID, "path": "b.epub", "kind": "highlight",
		"location": "epubcfi(/6/2!/4/2,/1:0,/1:5)", "color": "green", "excerpt": "Hallo"})
	if r.code != http.StatusCreated {
		t.Fatalf("create: %d %s", r.code, r.body)
	}
	r.json(t, &an)
	for _, bad := range []map[string]any{
		{"area": a.ID, "path": "b.epub", "kind": "other", "location": "x"},
		{"area": a.ID, "path": "b.epub", "kind": "bookmark", "location": ""},
		{"area": a.ID, "path": "b.epub", "kind": "highlight", "location": "x", "color": "lila"},
	} {
		if r := e.do(e.anna, "POST", "/books/annotations", bad); r.code != http.StatusBadRequest {
			t.Fatalf("bad %v: %d", bad, r.code)
		}
	}
	// Ben sieht und ändert Annas Markierungen nicht.
	var list []BookAnnotation
	e.do(e.ben, "GET", "/books/annotations"+progressQ(a.ID, "b.epub"), nil).json(t, &list)
	if len(list) != 0 {
		t.Fatalf("ben sees %+v", list)
	}
	if r := e.do(e.ben, "PUT", fmt.Sprintf("/books/annotations/%d", an.ID), map[string]any{"note": "fremd"}); r.code != http.StatusNotFound {
		t.Fatalf("ben update: %d", r.code)
	}
	if r := e.do(e.ben, "DELETE", fmt.Sprintf("/books/annotations/%d", an.ID), nil); r.code != http.StatusNotFound {
		t.Fatalf("ben delete: %d", r.code)
	}
	// Anna ändert Notiz und Farbe und löscht.
	r = e.do(e.anna, "PUT", fmt.Sprintf("/books/annotations/%d", an.ID), map[string]any{"note": "Wichtig", "color": "pink"})
	r.json(t, &an)
	if r.code != 200 || an.Note != "Wichtig" || an.Color != "pink" || an.Excerpt != "Hallo" {
		t.Fatalf("update: %d %+v", r.code, an)
	}
	if r := e.do(e.anna, "DELETE", fmt.Sprintf("/books/annotations/%d", an.ID), nil); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	e.do(e.anna, "GET", "/books/annotations"+progressQ(a.ID, "b.epub"), nil).json(t, &list)
	if len(list) != 0 {
		t.Fatalf("left: %+v", list)
	}
	// Konto löschen räumt Lesestände und Markierungen ab.
	e.do(e.anna, "POST", "/books/annotations", map[string]any{"area": a.ID, "path": "b.epub", "kind": "bookmark", "location": "x"})
	e.do(e.anna, "PUT", "/books/progress", map[string]any{"area": a.ID, "path": "b.epub", "location": "x", "fraction": 0.3})
	if err := e.users.Delete(context.Background(), e.anna.ID); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, "SELECT (SELECT COUNT(*) FROM book_progress) + (SELECT COUNT(*) FROM book_annotations)"); n != 0 {
		t.Fatalf("rows after account delete: %d", n)
	}
}

func TestBookRecordsFollowFile(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	shared, err := e.m.areas.CreateShared(context.Background(), "Familie")
	if err != nil {
		t.Fatal(err)
	}
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, Path: "", PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Write})
	e.upload(e.anna, a.ID, "Regal", "b.epub", string(makeEPUB(t, "B", "X", "", "", nil)))
	e.do(e.anna, "PUT", "/books/progress", map[string]any{"area": a.ID, "path": "Regal/b.epub", "location": "loc", "fraction": 0.5})
	e.do(e.anna, "POST", "/books/annotations", map[string]any{"area": a.ID, "path": "Regal/b.epub", "kind": "bookmark", "location": "loc"})

	where := func() (int64, string) {
		var area int64
		var p string
		if err := e.db.QueryRow("SELECT area_id, path FROM book_progress WHERE trash_id IS NULL").Scan(&area, &p); err != nil {
			return 0, ""
		}
		return area, p
	}
	// Umbenennen des Ordners.
	if r := e.do(e.anna, "POST", "/rename", locReq{Area: a.ID, Path: "Regal", Name: "Bücherregal"}); r.code != 200 {
		t.Fatalf("rename: %d %s", r.code, r.body)
	}
	if ar, p := where(); ar != a.ID || p != "Bücherregal/b.epub" {
		t.Fatalf("after rename: %d %q", ar, p)
	}
	// Verschieben in einen anderen Bereich.
	if r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Bücherregal/b.epub"}, ToArea: shared.ID, ToPath: ""}); r.code != 200 {
		t.Fatalf("move: %d %s", r.code, r.body)
	}
	if ar, p := where(); ar != shared.ID || p != "b.epub" {
		t.Fatalf("after move: %d %q", ar, p)
	}
	if n := e.count(t, "SELECT COUNT(*) FROM book_annotations WHERE area_id = ? AND path = 'b.epub'", shared.ID); n != 1 {
		t.Fatalf("annotation not moved")
	}
	// Löschen: im Papierkorb wirkt nichts, ein neues Buch gleichen Namens erbt nichts.
	if r := e.do(e.anna, "POST", "/delete", deleteReq{Area: shared.ID, Paths: []string{"b.epub"}}); r.code != 200 {
		t.Fatalf("delete: %d", r.code)
	}
	e.upload(e.anna, shared.ID, "", "b.epub", string(makeEPUB(t, "Neu", "X", "", "", nil)))
	var bp BookProgress
	e.do(e.anna, "GET", "/books/progress"+progressQ(shared.ID, "b.epub"), nil).json(t, &bp)
	if bp.Location != "" {
		t.Fatalf("new book inherits progress: %+v", bp)
	}
	// Wiederherstellen bringt den Lesestand an den tatsächlichen Pfad zurück.
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", shared.ID), nil).json(t, &items)
	if len(items) != 1 {
		t.Fatalf("trash: %+v", items)
	}
	r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", items[0].ID), nil)
	var res struct {
		Path string `json:"path"`
	}
	r.json(t, &res)
	e.do(e.anna, "GET", "/books/progress"+progressQ(shared.ID, res.Path), nil).json(t, &bp)
	if r.code != 200 || res.Path == "b.epub" || bp.Location != "loc" {
		t.Fatalf("restore: %d %q %+v", r.code, res.Path, bp)
	}
	// Endgültig löschen räumt ab.
	e.do(e.anna, "POST", "/delete", deleteReq{Area: shared.ID, Paths: []string{res.Path}})
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", shared.ID), nil).json(t, &items)
	e.do(e.anna, "DELETE", fmt.Sprintf("/trash/%d", items[0].ID), nil)
	if n := e.count(t, "SELECT (SELECT COUNT(*) FROM book_progress) + (SELECT COUNT(*) FROM book_annotations)"); n != 0 {
		t.Fatalf("rows after purge: %d", n)
	}
}

// TestBookRootsAndPDF: ohne Bücherordner ist die Bibliothek leer; in den Ordnern zählen auch PDF,
// außerhalb nichts. Fremde Ordner ohne Leserecht lassen sich nicht wählen.
func TestBookRootsAndPDF(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Bücher", "hobbit.epub", string(makeEPUB(t, "Der Hobbit", "Tolkien", "", "", nil)))
	e.upload(e.anna, a.ID, "Bücher/Fach", "Handbuch.pdf", "%PDF-1.4\n%%EOF\n")
	e.upload(e.anna, a.ID, "Rechnungen", "rechnung.pdf", "%PDF-1.4\n%%EOF\n")
	e.upload(e.anna, a.ID, "", "lose.epub", string(makeEPUB(t, "Lose", "", "", "", nil)))

	var raw map[string]any
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.do(e.anna, "GET", "/books", nil).json(t, &raw)
	if items, _ := raw["items"].([]any); len(items) != 0 || raw["rootsSet"] != false {
		t.Fatalf("without roots: %+v", raw)
	}

	e.setBookRoots(e.anna, a.ID, "Bücher")
	lib := e.books(t, "?sort=title", false)
	if len(lib.Items) != 2 {
		t.Fatalf("library: %+v", lib.Items)
	}
	var pdf Book
	for _, b := range lib.Items {
		if b.Kind == "pdf" {
			pdf = b
		}
	}
	if pdf.Path != "Bücher/Fach/Handbuch.pdf" || pdf.Title != "Handbuch" {
		t.Fatalf("pdf: %+v", lib.Items)
	}

	var roots struct {
		Roots []bookRootView `json:"roots"`
	}
	e.do(e.anna, "GET", "/books/roots", nil).json(t, &roots)
	if len(roots.Roots) != 1 || !roots.Roots[0].OK || roots.Roots[0].Path != "Bücher" {
		t.Fatalf("roots: %+v", roots)
	}
	// Ben darf Annas Ordner nicht wählen.
	if r := e.do(e.ben, "PUT", "/books/roots", map[string]any{"roots": []map[string]any{{"area": a.ID, "path": "Bücher"}}}); r.code != http.StatusNotFound {
		t.Fatalf("ben root: %d", r.code)
	}
}

func TestUsefulPDFTitle(t *testing.T) {
	for in, want := range map[string]bool{"Handbuch Heizung": true, "Microsoft Word - brief.docx": false,
		"untitled": false, "scan0001.pdf": false, "": false} {
		if usefulPDFTitle(in) != want {
			t.Errorf("%q: want %v", in, want)
		}
	}
	m := parsePDFInfo([]byte("Title:          Mein Buch\nAuthor:         Anna\nPages:          3\n"))
	if m.Title != "Mein Buch" || m.Author != "Anna" {
		t.Fatalf("parse: %+v", m)
	}
}
