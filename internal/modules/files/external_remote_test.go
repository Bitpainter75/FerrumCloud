package files

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// Hilfen für Verbindungen in der Zwei-Fenster-Ansicht (Modul deploy): Rechte und Symlinks
// prüft die Ablage selbst.
func TestRemoteHelpers(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	os.MkdirAll(filepath.Join(root, "site", "leer"), 0o750)
	os.WriteFile(filepath.Join(root, "site", "index.html"), []byte("hallo"), 0o640)
	os.MkdirAll(filepath.Join(root, ".ferrumnix", "tmp"), 0o750)
	os.Symlink(filepath.Join(root, "site"), filepath.Join(root, "link"))
	os.Symlink(filepath.Join(root, "site", "index.html"), filepath.Join(root, "site", "zeiger.html"))

	st, err := e.m.StatAs(ctx, e.anna, a.ID, "site")
	if err != nil || !st.IsDir || st.Name != "site" {
		t.Fatalf("stat dir: %+v %v", st, err)
	}
	if _, err := e.m.StatAs(ctx, e.anna, a.ID, "link"); err == nil {
		t.Fatal("symlink must not be stat-able")
	}
	if _, err := e.m.StatAs(ctx, e.ben, a.ID, "site"); err == nil {
		t.Fatal("foreign personal area")
	}
	f, fi, err := e.m.OpenFileAs(ctx, e.anna, a.ID, "site/index.html")
	if err != nil || fi.Size() != 5 {
		t.Fatalf("open: %v", err)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if string(b) != "hallo" {
		t.Fatal("content")
	}
	if _, _, err := e.m.OpenFileAs(ctx, e.anna, a.ID, "site/zeiger.html"); err == nil {
		t.Fatal("symlinked file opened")
	}
	if _, _, err := e.m.OpenFileAs(ctx, e.anna, a.ID, "link/index.html"); err == nil {
		t.Fatal("file below symlinked folder opened")
	}
	tree, err := e.m.ListTreeAllAs(ctx, e.anna, a.ID, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, x := range tree {
		got[x.Path] = x.Dir
	}
	if len(got) != 3 || !got["site"] || !got["site/leer"] || got["site/index.html"] {
		t.Fatalf("tree = %+v", tree)
	}
	if _, err := e.m.ListTreeAllAs(ctx, e.anna, a.ID, "", 2); !errors.Is(err, ErrTreeTooLarge) {
		t.Fatalf("limit: %v", err)
	}
	if p, err := e.m.MkdirAs(ctx, e.anna, a.ID, "", "site", true); err != nil || p != "site (2)" {
		t.Fatalf("mkdir unique: %q %v", p, err)
	}
	if _, err := e.m.MkdirAs(ctx, e.anna, a.ID, "", "site", false); err == nil {
		t.Fatal("mkdir onto existing")
	}
	if _, err := e.m.MkdirAs(ctx, e.anna, a.ID, "", ".ferrumnix", false); err == nil {
		t.Fatal("internal name")
	}
	if _, err := e.m.MkdirAs(ctx, e.ben, a.ID, "", "x", false); err == nil {
		t.Fatal("mkdir without right")
	}
	if _, err := e.m.MkdirAs(ctx, e.anna, a.ID, "link", "x", false); err == nil {
		t.Fatal("mkdir below symlink")
	}
}
