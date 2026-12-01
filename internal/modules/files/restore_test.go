package files

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPrepareRestoreTarget(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a, err := e.m.areas.EnsurePersonal(ctx, e.anna.ID, e.anna.Username)
	if err != nil {
		t.Fatal(err)
	}
	root := e.m.areas.AbsRoot(a)
	if err := os.MkdirAll(filepath.Join(root, "Sicherung"), 0o750); err != nil {
		t.Fatal(err)
	}

	abs, rel, err := e.m.PrepareRestoreTarget(ctx, e.anna, a.ID, "Sicherung", "Wiederhergestellt x")
	if err != nil {
		t.Fatal(err)
	}
	if rel != "Sicherung/Wiederhergestellt x" || abs != filepath.Join(root, "Sicherung", "Wiederhergestellt x") {
		t.Fatalf("got %q %q", abs, rel)
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		t.Fatal("folder not created")
	}
	// Belegter Name: nie denselben Ordner wiederverwenden.
	_, rel2, err := e.m.PrepareRestoreTarget(ctx, e.anna, a.ID, "Sicherung", "Wiederhergestellt x")
	if err != nil || rel2 != "Sicherung/Wiederhergestellt x (2)" {
		t.Fatalf("second: %q %v", rel2, err)
	}

	// Ohne Recht: ben sieht annas Bereich nicht.
	if _, _, err := e.m.PrepareRestoreTarget(ctx, e.ben, a.ID, "", "x"); err == nil {
		t.Fatal("ben may restore into anna's area")
	} else if status, code, ok := ErrorStatus(err); !ok || status != 404 || code != "not_found" {
		t.Fatalf("ben: %d %s %v", status, code, ok)
	}
	// Ungültige Namen und Pfade.
	for _, bad := range []struct{ parent, name string }{{"", "a/b"}, {"../x", "a"}, {"", ".ferrumnix"}} {
		if _, _, err := e.m.PrepareRestoreTarget(ctx, e.anna, a.ID, bad.parent, bad.name); err == nil {
			t.Errorf("accepted %q %q", bad.parent, bad.name)
		}
	}
	// Symlink als Elternordner wird abgewiesen.
	if err := os.Symlink(filepath.Join(root, "Sicherung"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.m.PrepareRestoreTarget(ctx, e.anna, a.ID, "link", "y"); err == nil {
		t.Fatal("symlink parent accepted")
	}
	// Ziel ist eine Datei, kein Ordner.
	os.WriteFile(filepath.Join(root, "datei.txt"), []byte("x"), 0o640)
	if _, _, err := e.m.PrepareRestoreTarget(ctx, e.anna, a.ID, "datei.txt", "y"); err == nil {
		t.Fatal("file as parent accepted")
	}
}

func TestAbsDirFor(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a, err := e.m.areas.EnsurePersonal(ctx, e.anna.ID, e.anna.Username)
	if err != nil {
		t.Fatal(err)
	}
	root := e.m.areas.AbsRoot(a)
	if err := os.MkdirAll(filepath.Join(root, "Fotos", "2024"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "x.txt"), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	if got, err := e.m.AbsDirFor(ctx, e.anna, a.ID, "Fotos/2024"); err != nil || got != filepath.Join(root, "Fotos", "2024") {
		t.Fatalf("got %q %v", got, err)
	}
	if got, err := e.m.AbsDirFor(ctx, e.anna, a.ID, ""); err != nil || got != root {
		t.Fatalf("root: %q %v", got, err)
	}
	if _, err := e.m.AbsDirFor(ctx, e.anna, a.ID, "x.txt"); err == nil {
		t.Fatal("file accepted as folder")
	}
	if _, err := e.m.AbsDirFor(ctx, e.anna, a.ID, "fehlt"); err == nil {
		t.Fatal("missing folder accepted")
	}
	if err := os.Symlink(filepath.Join(root, "Fotos"), filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.AbsDirFor(ctx, e.anna, a.ID, "link/2024"); err == nil {
		t.Fatal("symlink followed")
	}
	if _, err := e.m.AbsDirFor(ctx, e.ben, a.ID, "Fotos"); err == nil {
		t.Fatal("ben sees anna's folder")
	}
}
