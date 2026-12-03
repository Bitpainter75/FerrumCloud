package files

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type zipItem struct {
	name string
	data string
	mode fs.FileMode
}

func makeZip(t *testing.T, items ...zipItem) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, it := range items {
		h := &zip.FileHeader{Name: it.name, Method: zip.Deflate, Modified: time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)}
		if it.mode != 0 {
			h.SetMode(it.mode)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(it.data))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func makeTarGz(t *testing.T, items ...zipItem) string {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, it := range items {
		h := &tar.Header{Name: it.name, Mode: 0o644, Size: int64(len(it.data)), Typeflag: tar.TypeReg, ModTime: time.Now()}
		if it.mode&fs.ModeSymlink != 0 {
			h.Typeflag, h.Linkname, h.Size = tar.TypeSymlink, "/etc/passwd", 0
		}
		if strings.HasSuffix(it.name, "/") {
			h.Typeflag, h.Size = tar.TypeDir, 0
		}
		tw.WriteHeader(h)
		if h.Typeflag == tar.TypeReg {
			tw.Write([]byte(it.data))
		}
	}
	tw.Close()
	gz.Close()
	return buf.String()
}

type extractResult struct {
	Dir     string         `json:"dir"`
	Files   int            `json:"files"`
	Skipped []skippedEntry `json:"skipped"`
}

func (e *env) extract(t *testing.T, area int64, p string, entries ...string) (resp, extractResult) {
	t.Helper()
	r := e.do(e.anna, "POST", "/archive/extract", extractReq{Area: area, Path: p, Entries: entries})
	var res extractResult
	if r.code == 200 {
		r.json(t, &res)
	}
	return r, res
}

func (e *env) tmpEmpty(t *testing.T, a Area) bool {
	t.Helper()
	ents, _ := os.ReadDir(filepath.Join(e.m.areas.AbsRoot(a), internalDir, "tmp"))
	return len(ents) == 0
}

func TestArchiveListAndFile(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "pack.zip", makeZip(t,
		zipItem{name: "docs/"},
		zipItem{name: "docs/readme.txt", data: "hallo"},
		zipItem{name: "bild.png", data: "\x89PNG\r\n\x1a\n"},
		zipItem{name: "../boese.txt", data: "x"},
	))
	r := e.do(e.anna, "GET", "/archive/list?area="+fmt.Sprint(a.ID)+"&path=pack.zip", nil)
	var res struct {
		Entries []archEntry `json:"entries"`
		Total   int         `json:"total"`
		Skipped int         `json:"skipped"`
	}
	r.json(t, &res)
	if r.code != 200 || res.Total != 3 || res.Skipped != 1 || res.Entries[1].Path != "docs/readme.txt" || res.Entries[1].Size != 5 {
		t.Fatalf("list: %d %s", r.code, r.body)
	}

	q := url.Values{"area": {fmt.Sprint(a.ID)}, "path": {"pack.zip"}, "entry": {"docs/readme.txt"}}
	r = e.do(e.anna, "GET", "/archive/file?"+q.Encode(), nil)
	if r.code != 200 || string(r.body) != "hallo" || !strings.HasPrefix(r.header.Get("Content-Type"), "text/plain") || r.header.Get("Content-Security-Policy") == "" {
		t.Fatalf("file: %d %q %v", r.code, r.body, r.header)
	}
	q.Set("entry", "fehlt.txt")
	if r := e.do(e.anna, "GET", "/archive/file?"+q.Encode(), nil); r.code != 404 {
		t.Fatalf("missing entry: %d", r.code)
	}
	if !e.tmpEmpty(t, a) {
		t.Fatal("temporary file left behind")
	}
	// Fremdes Konto sieht nichts.
	if r := e.do(e.ben, "GET", "/archive/list?area="+fmt.Sprint(a.ID)+"&path=pack.zip", nil); r.code != 404 {
		t.Fatalf("foreign list: %d", r.code)
	}
	// Keine Archivdatei.
	e.upload(e.anna, a.ID, "", "text.txt", "x")
	if r := e.do(e.anna, "GET", "/archive/list?area="+fmt.Sprint(a.ID)+"&path=text.txt", nil); r.code != 400 {
		t.Fatalf("not an archive: %d", r.code)
	}
}

func TestArchiveExtract(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Ablage", "Urlaub.zip", makeZip(t,
		zipItem{name: "Tag 1/a.txt", data: "eins"},
		zipItem{name: "Tag 2/b.txt", data: "zwei"},
		zipItem{name: "../../flucht.txt", data: "x"},
		zipItem{name: "/etc/abs.txt", data: "x"},
		zipItem{name: "C:/win.txt", data: "x"},
		zipItem{name: ".ferrumnix/trash/x", data: "x"},
		zipItem{name: "link", data: "/etc/passwd", mode: fs.ModeSymlink | 0o777},
	))
	r, res := e.extract(t, a.ID, "Ablage/Urlaub.zip")
	if r.code != 200 || res.Dir != "Ablage/Urlaub" || res.Files != 2 || len(res.Skipped) != 5 {
		t.Fatalf("extract: %d %s", r.code, r.body)
	}
	if got := e.readFile(a, "Ablage/Urlaub/Tag 1/a.txt"); got != "eins" {
		t.Fatalf("content: %q", got)
	}
	if _, err := os.Lstat(filepath.Join(e.m.areas.AbsRoot(a), "Ablage/Urlaub/link")); err == nil {
		t.Fatal("symlink was created")
	}
	if _, err := os.Stat(filepath.Join(e.m.areas.AbsRoot(a), "flucht.txt")); err == nil {
		t.Fatal("zip slip")
	}
	// Zweites Entpacken: neuer Ordner, nichts überschrieben; nur ein Teil.
	r, res = e.extract(t, a.ID, "Ablage/Urlaub.zip", "Tag 2")
	if r.code != 200 || res.Dir != "Ablage/Urlaub (2)" || res.Files != 1 {
		t.Fatalf("partial: %d %s", r.code, r.body)
	}
	if _, err := os.Stat(filepath.Join(e.m.areas.AbsRoot(a), "Ablage/Urlaub (2)/Tag 1")); err == nil {
		t.Fatal("unselected entry extracted")
	}
	if !e.tmpEmpty(t, a) {
		t.Fatal("stage left behind")
	}
	// Ohne Schreibrecht: Ben darf Annas Bereich nicht einmal sehen.
	if r := e.do(e.ben, "POST", "/archive/extract", extractReq{Area: a.ID, Path: "Ablage/Urlaub.zip"}); r.code != 404 {
		t.Fatalf("foreign extract: %d", r.code)
	}
	// Ungültige Auswahl.
	if r, _ := e.extract(t, a.ID, "Ablage/Urlaub.zip", "../x"); r.code != 400 {
		t.Fatalf("bad entry: %d", r.code)
	}
}

func TestArchiveExtractTarGz(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "src.tar.gz", makeTarGz(t,
		zipItem{name: "projekt/"},
		zipItem{name: "projekt/main.go", data: "package main"},
		zipItem{name: "projekt/link", mode: fs.ModeSymlink},
	))
	r, res := e.extract(t, a.ID, "src.tar.gz")
	if r.code != 200 || res.Dir != "src" || res.Files != 1 || len(res.Skipped) != 1 || res.Skipped[0].Reason != "link" {
		t.Fatalf("tar.gz: %d %s", r.code, r.body)
	}
	if got := e.readFile(a, "src/projekt/main.go"); got != "package main" {
		t.Fatalf("content: %q", got)
	}
}

func TestArchiveBombs(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	// Verhältnis: 5 MiB Nullen packen sich auf wenige KiB.
	e.upload(e.anna, a.ID, "", "bombe.zip", makeZip(t, zipItem{name: "null.bin", data: strings.Repeat("\x00", 5<<20)}))
	if r, _ := e.extract(t, a.ID, "bombe.zip"); r.code != 422 || r.errCode() != "archive_suspicious" {
		t.Fatalf("ratio: %d %s", r.code, r.body)
	}
	if exists(mustRoot(t, e, a), "bombe") || !e.tmpEmpty(t, a) {
		t.Fatal("aborted extract left something behind")
	}

	// Summe und Anzahl über die Grenzen direkt.
	root := mustRoot(t, e, a)
	e.upload(e.anna, a.ID, "", "viel.zip", makeZip(t,
		zipItem{name: "a.txt", data: strings.Repeat("a", 600)},
		zipItem{name: "b.txt", data: strings.Repeat("b", 600)},
		zipItem{name: "c.txt", data: "c"},
	))
	run := func(lim extractLimits) error {
		f, err := root.Open("viel.zip")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		stage := internalDir + "/tmp/probe"
		root.MkdirAll(stage, 0o750)
		defer root.RemoveAll(stage)
		_, _, err = extractInto(context.Background(), root, f, "zip", stage, nil, lim)
		return err
	}
	if err := run(extractLimits{sum: 1000, entries: 100, ratio: 1000}); err != errArchiveTooBig {
		t.Fatalf("sum: %v", err)
	}
	if err := run(extractLimits{sum: 1 << 20, entries: 2, ratio: 1000}); err != errArchiveBomb {
		t.Fatalf("count: %v", err)
	}
	if err := run(extractLimits{sum: 1 << 20, entries: 100, ratio: 1000}); err != nil {
		t.Fatalf("within limits: %v", err)
	}
}

func mustRoot(t *testing.T, e *env, a Area) *os.Root {
	t.Helper()
	root, err := e.m.areas.Open(a)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return root
}

func TestArchiveCreate(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Fotos", "a.jpg", "AAAA")
	e.upload(e.anna, a.ID, "Fotos/Sub", "b.txt", "bbb")
	r := e.do(e.anna, "POST", "/archive/create", archiveCreateReq{Area: a.ID, Paths: []string{"Fotos/a.jpg", "Fotos/Sub"}, Dir: "", Name: "Paket"})
	var res map[string]string
	r.json(t, &res)
	if r.code != 201 || res["path"] != "Paket.zip" {
		t.Fatalf("create: %d %s", r.code, r.body)
	}
	zr, err := zip.OpenReader(filepath.Join(e.m.areas.AbsRoot(a), "Paket.zip"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range zr.File {
		got = append(got, f.Name)
	}
	zr.Close()
	if strings.Join(got, ",") != "a.jpg,Sub/,Sub/b.txt" {
		t.Fatalf("entries: %v", got)
	}
	// Zweites Mal: freier Name.
	r = e.do(e.anna, "POST", "/archive/create", archiveCreateReq{Area: a.ID, Paths: []string{"Fotos/a.jpg"}, Name: "Paket.zip"})
	r.json(t, &res)
	if res["path"] != "Paket (2).zip" {
		t.Fatalf("second: %s", r.body)
	}
	// Fremdes Konto und fehlende Quelle.
	if r := e.do(e.ben, "POST", "/archive/create", archiveCreateReq{Area: a.ID, Paths: []string{"Fotos/a.jpg"}, Name: "x"}); r.code != 404 {
		t.Fatalf("foreign: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/archive/create", archiveCreateReq{Area: a.ID, Paths: []string{"fehlt"}, Name: "x"}); r.code != 404 {
		t.Fatalf("missing source: %d", r.code)
	}
	// Symlink als Quelle wird nie gefolgt.
	os.Symlink("/etc", filepath.Join(e.m.areas.AbsRoot(a), "Fotos", "etc"))
	if r := e.do(e.anna, "POST", "/archive/create", archiveCreateReq{Area: a.ID, Paths: []string{"Fotos/etc"}, Name: "x"}); r.code != 404 {
		t.Fatalf("symlink source: %d", r.code)
	}
}

func TestArchiveHelpers(t *testing.T) {
	for in, want := range map[string]string{"a.zip": "zip", "A.TAR.GZ": "tgz", "b.tgz": "tgz", "c.tar": "tar", "d.7z": ""} {
		if got := archiveKind(in); got != want {
			t.Errorf("kind %s = %q", in, got)
		}
	}
	if archiveBase("Urlaub.tar.gz") != "Urlaub" || archiveBase(".zip") != ".zip" {
		t.Error("archiveBase")
	}
	cases := map[string]string{"a/b.txt": "", "./a//b": "", "a\\..\\b": "outside", "/x": "absolute", "D:/x": "absolute", "x/.FerrumNix/y": "internal"}
	for in, reason := range cases {
		if _, got := cleanEntryName(in); got != reason {
			t.Errorf("clean %q reason %q, want %q", in, got, reason)
		}
	}
}

// TestArchiveTarGzStreamLimit: bei TAR mit gzip zählt der ganze entpackte Strom, auch
// Einträge, die übersprungen oder nicht gewählt werden; sonst ließe sich mit einem kleinen
// Archiv beliebig viel Rechenzeit verbrauchen.
func TestArchiveTarGzStreamLimit(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	big := strings.Repeat("\x00", 40<<20)
	e.upload(e.anna, a.ID, "", "unsicher.tar.gz", makeTarGz(t,
		zipItem{name: "../weg.bin", data: big},
		zipItem{name: "ok.txt", data: "ok"},
	))
	if r, _ := e.extract(t, a.ID, "unsicher.tar.gz"); r.code != 422 || r.errCode() != "archive_suspicious" {
		t.Fatalf("skipped entry: %d %s", r.code, r.body)
	}
	e.upload(e.anna, a.ID, "", "auswahl.tar.gz", makeTarGz(t,
		zipItem{name: "gross.bin", data: big},
		zipItem{name: "ok.txt", data: "ok"},
	))
	if r, _ := e.extract(t, a.ID, "auswahl.tar.gz", "ok.txt"); r.code != 422 || r.errCode() != "archive_suspicious" {
		t.Fatalf("unselected entry: %d %s", r.code, r.body)
	}
	if !e.tmpEmpty(t, a) {
		t.Fatal("aborted extract left something behind")
	}
	q := url.Values{"area": {fmt.Sprint(a.ID)}, "path": {"unsicher.tar.gz"}}
	if r := e.do(e.anna, "GET", "/archive/list?"+q.Encode(), nil); r.code != 422 || r.errCode() != "archive_suspicious" {
		t.Fatalf("list: %d %s", r.code, r.body)
	}
	q.Set("entry", "ok.txt")
	if r := e.do(e.anna, "GET", "/archive/file?"+q.Encode(), nil); r.code != 422 || r.errCode() != "archive_suspicious" {
		t.Fatalf("file: %d %s", r.code, r.body)
	}

	// Ein beendeter Kontext (Abbruch der Anfrage, Frist) beendet das Lesen.
	root := mustRoot(t, e, a)
	f, err := root.Open("auswahl.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = walkArchive(ctx, f, "tgz", func(archEntry, func() (io.ReadCloser, error)) error { return nil })
	f.Close()
	if err != context.Canceled {
		t.Fatalf("cancelled: %v", err)
	}
	// Innerhalb der Grenzen bleibt TAR mit gzip lesbar.
	e.upload(e.anna, a.ID, "", "klein.tar.gz", makeTarGz(t, zipItem{name: "../weg.txt", data: "x"}, zipItem{name: "ok.txt", data: "ok"}))
	q.Set("path", "klein.tar.gz")
	if r := e.do(e.anna, "GET", "/archive/file?"+q.Encode(), nil); r.code != 200 || string(r.body) != "ok" {
		t.Fatalf("small file: %d %s", r.code, r.body)
	}
}
