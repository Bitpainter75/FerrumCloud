package files

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeQPDF ersetzt qpdf: --show-npages liefert eine feste Seitenzahl, sonst schreibt es ein
// "PDF" aus den Argumenten und den Inhalten der übergebenen Dateien. So lässt sich prüfen, was
// das Modul aufruft, ohne das Programm zu brauchen.
type fakeQPDF struct {
	mu     sync.Mutex
	pages  int
	broken bool
	calls  [][]string
	inputs []int
}

func (f *fakeQPDF) run(_ context.Context, args []string, inputs []*os.File, out io.Writer) error {
	f.mu.Lock()
	f.calls = append(f.calls, args)
	f.inputs = append(f.inputs, len(inputs))
	f.mu.Unlock()
	if len(args) > 0 && args[0] == "--show-npages" {
		fmt.Fprintf(out, "%d\n", f.pages)
		return nil
	}
	if f.broken {
		io.WriteString(out, "kein pdf")
		return nil
	}
	io.WriteString(out, "%PDF-1.7\n"+strings.Join(args, " ")+"\n")
	for _, in := range inputs {
		io.Copy(out, in)
	}
	return nil
}

func (f *fakeQPDF) last() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls[len(f.calls)-1]
}

func pdfEnv(t *testing.T) (*env, *fakeQPDF, Area) {
	e := newEnv(t)
	fake := &fakeQPDF{pages: 5}
	e.m.qpdfPath = "qpdf"
	e.m.runQPDF = fake.run
	a := e.personal(e.anna)
	if r := e.upload(e.anna, a.ID, "", "scan.pdf", "%PDF-original"); r.code != 201 {
		t.Fatalf("upload: %d %s", r.code, r.body)
	}
	return e, fake, a
}

func readArea(t *testing.T, e *env, a Area, p string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(e.m.areas.AbsRoot(a), p))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestPDFToolsMissing(t *testing.T) {
	e, _, a := pdfEnv(t)
	e.m.qpdfPath = ""
	r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 1}}})
	if r.code != 501 || !strings.Contains(string(r.body), "pdf_tools_missing") {
		t.Fatalf("edit ohne qpdf: %d %s", r.code, r.body)
	}
	var tools map[string]bool
	e.do(e.anna, "GET", "/pdf/tools", nil).json(t, &tools)
	if tools["available"] {
		t.Fatal("available ohne qpdf")
	}
}

func TestPDFEditNew(t *testing.T) {
	e, fake, a := pdfEnv(t)
	var info map[string]int
	e.do(e.anna, "GET", fmt.Sprintf("/pdf/info?area=%d&path=scan.pdf", a.ID), nil).json(t, &info)
	if info["pages"] != 5 {
		t.Fatalf("pages: %v", info)
	}
	r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf",
		Pages: []pdfPage{{N: 3, Rotate: 90}, {N: 1}, {N: 2, Rotate: 270}, {N: 5, Rotate: 90}}})
	if r.code != 200 {
		t.Fatalf("edit: %d %s", r.code, r.body)
	}
	var out map[string]string
	r.json(t, &out)
	if out["path"] != "scan (bearbeitet).pdf" {
		t.Fatalf("path: %v", out)
	}
	got := strings.Join(fake.last(), " ")
	want := "--rotate=+90:1,4 --rotate=+270:3 /proc/self/fd/3 --pages . 3,1,2,5 -- -"
	if got != want {
		t.Fatalf("args:\n%s\nwant\n%s", got, want)
	}
	if !strings.HasSuffix(readArea(t, e, a, out["path"]), "%PDF-original") {
		t.Fatal("neue Datei hat den Inhalt der Quelle nicht bekommen")
	}
	if readArea(t, e, a, "scan.pdf") != "%PDF-original" {
		t.Fatal("Original verändert")
	}
	// Ein zweites Mal: freier Name.
	r = e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 1}}, Name: "Brief"})
	r.json(t, &out)
	if out["path"] != "Brief.pdf" {
		t.Fatalf("eigener Name: %v", out)
	}
}

func TestPDFEditInvalid(t *testing.T) {
	e, _, a := pdfEnv(t)
	for _, pages := range [][]pdfPage{nil, {{N: 0}}, {{N: 6}}, {{N: 1, Rotate: 45}}} {
		if r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: pages}); r.code != 400 {
			t.Fatalf("pages %v: %d", pages, r.code)
		}
	}
	if r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 1}}, Mode: "kaputt"}); r.code != 400 {
		t.Fatalf("mode: %d", r.code)
	}
	e.upload(e.anna, a.ID, "", "notiz.txt", "hallo")
	if r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "notiz.txt", Pages: []pdfPage{{N: 1}}}); r.code != 400 {
		t.Fatalf("kein PDF: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 1}}, Name: "a/b"}); r.code != 400 {
		t.Fatalf("Name mit Schrägstrich: %d", r.code)
	}
}

func TestPDFEditReplaceKeepsTrashCopy(t *testing.T) {
	e, _, a := pdfEnv(t)
	r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 2}}, Mode: "replace"})
	if r.code != 200 {
		t.Fatalf("replace: %d %s", r.code, r.body)
	}
	if got := readArea(t, e, a, "scan.pdf"); !strings.HasPrefix(got, "%PDF-1.7") {
		t.Fatalf("nicht ersetzt: %q", got)
	}
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 1 || items[0].OrigPath != "scan.pdf" {
		t.Fatalf("Papierkorb: %+v", items)
	}
	if r := e.do(e.anna, "POST", fmt.Sprintf("/trash/%d/restore", items[0].ID), nil); r.code != 200 {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	if readArea(t, e, a, "scan (2).pdf") != "%PDF-original" {
		t.Fatal("alte Fassung nicht wiederhergestellt")
	}
}

func TestPDFBrokenOutputDiscarded(t *testing.T) {
	e, fake, a := pdfEnv(t)
	fake.broken = true
	r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 1}}, Mode: "replace"})
	if r.code != 422 {
		t.Fatalf("kaputte Ausgabe: %d %s", r.code, r.body)
	}
	if readArea(t, e, a, "scan.pdf") != "%PDF-original" {
		t.Fatal("Original trotz Fehler ersetzt")
	}
	_, entries := e.list(e.anna, a.ID, "")
	if len(entries) != 1 {
		t.Fatalf("Reste: %+v", entries)
	}
	tmp, _ := os.ReadDir(filepath.Join(e.m.areas.AbsRoot(a), internalDir, "tmp"))
	if len(tmp) != 0 {
		t.Fatalf("Zwischendateien liegen noch: %d", len(tmp))
	}
}

func TestPDFSplit(t *testing.T) {
	e, fake, a := pdfEnv(t)
	r := e.do(e.anna, "POST", "/pdf/split", pdfSplitReq{Area: a.ID, Path: "scan.pdf", Ranges: [][2]int{{1, 2}, {3, 5}}})
	if r.code != 200 {
		t.Fatalf("split: %d %s", r.code, r.body)
	}
	var out struct{ Paths []string }
	r.json(t, &out)
	if strings.Join(out.Paths, "|") != "scan (Teil 1).pdf|scan (Teil 2).pdf" {
		t.Fatalf("paths: %v", out.Paths)
	}
	if got := strings.Join(fake.last(), " "); got != "/proc/self/fd/3 --pages . 3-5 -- -" {
		t.Fatalf("args: %s", got)
	}
	for _, bad := range [][][2]int{{}, {{0, 1}}, {{2, 1}}, {{1, 6}}} {
		if r := e.do(e.anna, "POST", "/pdf/split", pdfSplitReq{Area: a.ID, Path: "scan.pdf", Ranges: bad}); r.code != 400 {
			t.Fatalf("ranges %v: %d", bad, r.code)
		}
	}
}

func TestPDFMergeAndRights(t *testing.T) {
	e, fake, a := pdfEnv(t)
	e.upload(e.anna, a.ID, "", "zwei.pdf", "%PDF-zwei")
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Ziel"})
	r := e.do(e.anna, "POST", "/pdf/merge", pdfMergeReq{Area: a.ID, Paths: []string{"zwei.pdf", "scan.pdf"}, Dir: "Ziel", Name: "Alles"})
	if r.code != 200 {
		t.Fatalf("merge: %d %s", r.code, r.body)
	}
	var out map[string]string
	r.json(t, &out)
	if out["path"] != "Ziel/Alles.pdf" {
		t.Fatalf("path: %v", out)
	}
	if got := strings.Join(fake.last(), " "); got != "--empty --pages /proc/self/fd/3 /proc/self/fd/4 -- -" {
		t.Fatalf("args: %s", got)
	}
	content := readArea(t, e, a, "Ziel/Alles.pdf")
	if !strings.Contains(content, "%PDF-zwei%PDF-original") {
		t.Fatalf("Reihenfolge der Quellen: %q", content)
	}
	if r := e.do(e.anna, "POST", "/pdf/merge", pdfMergeReq{Area: a.ID, Paths: []string{"scan.pdf"}, Dir: ""}); r.code != 400 {
		t.Fatalf("eine Quelle: %d", r.code)
	}

	// Ben darf in Annas Bereich nichts: not_found, nicht forbidden.
	if r := e.do(e.ben, "POST", "/pdf/merge", pdfMergeReq{Area: a.ID, Paths: []string{"zwei.pdf", "scan.pdf"}, Dir: ""}); r.code != 404 {
		t.Fatalf("fremd merge: %d", r.code)
	}
	if r := e.do(e.ben, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 1}}}); r.code != 404 {
		t.Fatalf("fremd edit: %d", r.code)
	}

	// Mit Leserecht auf "Ziel": lesen ja, dort neue Dateien anlegen nein.
	if err := e.m.access.Set(context.Background(), a.ID, "Ziel", PrincipalUser, e.ben.ID, Read); err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.ben, "POST", "/pdf/split", pdfSplitReq{Area: a.ID, Path: "Ziel/Alles.pdf", Ranges: [][2]int{{1, 1}}}); r.code != 403 {
		t.Fatalf("split nur lesend: %d %s", r.code, r.body)
	}
	if r := e.do(e.ben, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "Ziel/Alles.pdf", Pages: []pdfPage{{N: 1}}, Mode: "replace"}); r.code != 403 {
		t.Fatalf("replace nur lesend: %d", r.code)
	}
	var info map[string]int
	if r := e.do(e.ben, "GET", fmt.Sprintf("/pdf/info?area=%d&path=Ziel/Alles.pdf", a.ID), nil); r.code != 200 {
		t.Fatalf("info lesend: %d", r.code)
	} else {
		r.json(t, &info)
	}
}

func TestPDFSymlinkSource(t *testing.T) {
	e, _, a := pdfEnv(t)
	root := e.m.areas.AbsRoot(a)
	if err := os.Symlink(filepath.Join(root, "scan.pdf"), filepath.Join(root, "link.pdf")); err != nil {
		t.Skip(err)
	}
	r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "link.pdf", Pages: []pdfPage{{N: 1}}})
	if r.code == 200 {
		t.Fatal("Symlink als Quelle angenommen")
	}
}

// TestPDFRealQPDF prüft die Argumente gegen das echte Programm, wenn es installiert ist.
func TestPDFRealQPDF(t *testing.T) {
	q, err := exec.LookPath("qpdf")
	if err != nil || !toolsSupported() {
		t.Skip("qpdf nicht installiert")
	}
	e := newEnv(t)
	e.m.qpdfPath = q
	a := e.personal(e.anna)
	// Eine PDF mit drei leeren Seiten aus qpdf selbst.
	dir := t.TempDir()
	one := filepath.Join(dir, "one.pdf")
	if out, err := exec.Command(q, "--empty", "--pages", "--", one).CombinedOutput(); err != nil {
		// Manche Fassungen wollen mindestens eine Quelle; dann eine minimale PDF von Hand.
		_ = out
		os.WriteFile(one, []byte(minimalPDF), 0o644)
	}
	three := filepath.Join(dir, "three.pdf")
	// Die Notlösung oben ist ohne gültige Querverweistabelle; qpdf repariert sie und warnt nur.
	if out, err := exec.Command(q, "--warning-exit-0", "--empty", "--pages", one, one, one, "--", three).CombinedOutput(); err != nil {
		t.Fatalf("drei Seiten: %v %s", err, out)
	}
	data, _ := os.ReadFile(three)
	e.do(e.anna, "PUT", fmt.Sprintf("/upload?area=%d&path=&name=drei.pdf", a.ID), data)
	var info map[string]int
	e.do(e.anna, "GET", fmt.Sprintf("/pdf/info?area=%d&path=drei.pdf", a.ID), nil).json(t, &info)
	if info["pages"] != 3 {
		t.Fatalf("pages: %v", info)
	}
	r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "drei.pdf", Pages: []pdfPage{{N: 3, Rotate: 90}, {N: 1}}})
	if r.code != 200 {
		t.Fatalf("edit: %d %s", r.code, r.body)
	}
	var out map[string]string
	r.json(t, &out)
	e.do(e.anna, "GET", fmt.Sprintf("/pdf/info?area=%d&path=%s", a.ID, strings.ReplaceAll(out["path"], " ", "%20")), nil).json(t, &info)
	if info["pages"] != 2 {
		t.Fatalf("pages nach edit: %v", info)
	}
	got, _ := os.ReadFile(filepath.Join(e.m.areas.AbsRoot(a), out["path"]))
	if !bytes.Contains(got, []byte("/Rotate 90")) {
		t.Log("Drehung nicht als /Rotate 90 im Klartext gefunden (Objektströme möglich)")
	}
}

func TestPDFReplaceKeepsPermissions(t *testing.T) {
	e, _, a := pdfEnv(t)
	if err := e.m.access.Set(context.Background(), a.ID, "scan.pdf", PrincipalUser, e.ben.ID, Read); err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.anna, "POST", "/pdf/edit", pdfEditReq{Area: a.ID, Path: "scan.pdf", Pages: []pdfPage{{N: 1}}, Mode: "replace"}); r.code != 200 {
		t.Fatalf("replace: %d %s", r.code, r.body)
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/pdf/info?area=%d&path=scan.pdf", a.ID), nil); r.code != 200 {
		t.Fatalf("Recht nach dem Ersetzen verloren: %d", r.code)
	}
}

func TestPDFPageBadRequest(t *testing.T) {
	e, _, a := pdfEnv(t)
	for _, q := range []string{"page=0", "page=x", "page=1&size=99", "page=1&size=2048"} {
		if r := e.do(e.anna, "GET", fmt.Sprintf("/pdfpage?area=%d&path=scan.pdf&%s", a.ID, q), nil); r.code != 400 {
			t.Fatalf("%s: %d", q, r.code)
		}
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/pdfpage?area=%d&path=scan.pdf&page=1", a.ID), nil); r.code != 404 {
		t.Fatalf("fremd: %d", r.code)
	}
}
