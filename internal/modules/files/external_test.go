package files

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFileAs(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a, err := e.m.areas.EnsurePersonal(ctx, e.anna.ID, e.anna.Username)
	if err != nil {
		t.Fatal(err)
	}
	root := e.m.areas.AbsRoot(a)
	if err := os.MkdirAll(filepath.Join(root, "Releases"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := e.m.CheckWritable(ctx, e.anna, a.ID, "Releases"); err != nil {
		t.Fatal(err)
	}
	// Unterordner je Version wird angelegt.
	p, err := e.m.WriteFileAs(ctx, e.anna, a.ID, "Releases", "v1.0/app.tar.gz", strings.NewReader("eins"))
	if err != nil || p != "Releases/v1.0/app.tar.gz" {
		t.Fatalf("write %q %v", p, err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "Releases", "v1.0", "app.tar.gz")); string(b) != "eins" {
		t.Fatalf("content %q", b)
	}
	// Belegter Name bekommt "Name (2)".
	p, err = e.m.WriteFileAs(ctx, e.anna, a.ID, "Releases", "v1.0/app.tar.gz", strings.NewReader("zwei"))
	if err != nil || p != "Releases/v1.0/app.tar (2).gz" {
		t.Fatalf("second %q %v", p, err)
	}
	// Fremdes Konto: kein Recht, Fehler wie in der Ablage.
	if err := e.m.CheckWritable(ctx, e.ben, a.ID, "Releases"); err == nil {
		t.Fatal("ben may write")
	} else if status, _, _ := ErrorStatus(err); status != 404 {
		t.Fatalf("ben status %d", status)
	}
	if _, err := e.m.WriteFileAs(ctx, e.ben, a.ID, "Releases", "x", strings.NewReader("x")); err == nil {
		t.Fatal("ben wrote")
	}
	// Fehlender Ordner, Datei als Ordner, Symlink, interner Ordner.
	if err := e.m.CheckWritable(ctx, e.anna, a.ID, "Fehlt"); err == nil {
		t.Fatal("missing folder accepted")
	}
	os.WriteFile(filepath.Join(root, "datei.txt"), []byte("x"), 0o640)
	if err := e.m.CheckWritable(ctx, e.anna, a.ID, "datei.txt"); err == nil {
		t.Fatal("file accepted as folder")
	}
	os.Symlink(filepath.Join(root, "Releases"), filepath.Join(root, "link"))
	if _, err := e.m.WriteFileAs(ctx, e.anna, a.ID, "link", "x", strings.NewReader("x")); err == nil {
		t.Fatal("symlink accepted")
	}
	if _, err := e.m.WriteFileAs(ctx, e.anna, a.ID, "Releases", ".ferrumnix/x", strings.NewReader("x")); err == nil {
		t.Fatal("internal folder accepted")
	}
}

func TestSafeFileName(t *testing.T) {
	cases := map[string]string{
		"app-linux.tar.gz": "app-linux.tar.gz",
		"v1.2/beta":        "v1.2_beta",
		"..":               "_..",
		"":                 "fb",
		"  ":               "fb",
		".ferrumnix":       "_.ferrumnix",
		"a\x00b":           "a_b",
	}
	for in, want := range cases {
		if got := SafeFileName(in, "fb"); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	if got := SafeFileName(strings.Repeat("x", 300)+".zip", "fb"); len(got) != 200 || !strings.HasSuffix(got, ".zip") {
		t.Errorf("long name %d", len(got))
	}
}

func TestListTreeAndTrashAs(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a, err := e.m.areas.EnsurePersonal(ctx, e.anna.ID, e.anna.Username)
	if err != nil {
		t.Fatal(err)
	}
	root := e.m.areas.AbsRoot(a)
	os.MkdirAll(filepath.Join(root, "Spiegel", "Album"), 0o750)
	os.WriteFile(filepath.Join(root, "Spiegel", "Album", "01.flac"), []byte("abc"), 0o640)
	os.WriteFile(filepath.Join(root, "Spiegel", "lose.txt"), []byte("x"), 0o640)
	os.Symlink(filepath.Join(root, "Spiegel", "lose.txt"), filepath.Join(root, "Spiegel", "link.txt"))
	list, err := e.m.ListTreeAs(ctx, e.anna, a.ID, "Spiegel", 100)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, f := range list {
		got[f.Path] = f.Size
	}
	if len(got) != 2 || got["Album/01.flac"] != 3 || got["lose.txt"] != 1 {
		t.Fatalf("tree %v", got)
	}
	if _, err := e.m.ListTreeAs(ctx, e.anna, a.ID, "Spiegel", 1); err != ErrTreeTooLarge {
		t.Fatalf("limit %v", err)
	}
	// Fehlender Ordner: leere Liste.
	if l, err := e.m.ListTreeAs(ctx, e.anna, a.ID, "Fehlt", 10); err != nil || len(l) != 0 {
		t.Fatalf("missing %v %v", l, err)
	}
	// Fremdes Konto: weder lesen noch löschen.
	if _, err := e.m.ListTreeAs(ctx, e.ben, a.ID, "Spiegel", 10); err == nil {
		t.Fatal("ben may list")
	}
	if err := e.m.TrashAs(ctx, e.ben, a.ID, "Spiegel/lose.txt"); err == nil {
		t.Fatal("ben may trash")
	}
	if err := e.m.TrashAs(ctx, e.anna, a.ID, "Spiegel/lose.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "Spiegel", "lose.txt")); !os.IsNotExist(err) {
		t.Fatal("still there")
	}
}
