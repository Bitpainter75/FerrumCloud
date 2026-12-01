package backup

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func fsList(e *env, p string) resp {
	return e.do(e.admin, "GET", "/fs/list?path="+url.QueryEscape(p), nil)
}

func TestFSListAdminOnly(t *testing.T) {
	e := newEnv(t)
	if r := e.do(e.user, "GET", "/fs/list?path=/", nil); r.code != 403 {
		t.Fatalf("non-admin: %d", r.code)
	}
}

func TestFSListDirsOnlyNaturalSymlinks(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	for _, n := range []string{"b10", "b2", "A"} {
		os.Mkdir(filepath.Join(dir, n), 0o755)
	}
	os.WriteFile(filepath.Join(dir, "datei.txt"), []byte("geheim"), 0o644)
	os.Symlink(filepath.Join(dir, "A"), filepath.Join(dir, "link"))
	os.Symlink(filepath.Join(dir, "datei.txt"), filepath.Join(dir, "filelink"))
	os.Symlink(filepath.Join(dir, "fehlt"), filepath.Join(dir, "dangling"))
	e.m.SetFolderRoots(func(context.Context) []FolderRoot {
		return []FolderRoot{{Kind: "area", Name: "Fotos", Path: dir}, {Kind: "area", Name: "Doppelt", Path: dir}}
	})

	var out fsListing
	fsList(e, dir+"/./").json(t, &out)
	if out.Path != dir || out.Parent != filepath.Dir(dir) {
		t.Fatalf("path %q parent %q", out.Path, out.Parent)
	}
	var names []string
	for _, en := range out.Entries {
		names = append(names, en.Name)
		if en.Symlink != (en.Name == "link") {
			t.Fatalf("symlink flag on %+v", en)
		}
	}
	if got := len(names); got != 4 || names[0] != "A" || names[1] != "b2" || names[2] != "b10" || names[3] != "link" {
		t.Fatalf("entries %v", names)
	}
	// Einstiege: Datenverzeichnis zuerst, Bereich einmal, "/" am Ende.
	if out.Roots[0].Kind != "data" || out.Roots[len(out.Roots)-1].Path != "/" {
		t.Fatalf("roots %+v", out.Roots)
	}
	areas := 0
	for _, r := range out.Roots {
		if r.Path == dir {
			areas++
		}
	}
	if areas != 1 {
		t.Fatalf("roots not deduplicated: %+v", out.Roots)
	}

	// Ein Symlink wird nicht betreten, eine Datei ist kein Ordner.
	if r := fsList(e, filepath.Join(dir, "link")); r.code != 400 || r.errCode() != "fs_symlink" {
		t.Fatalf("symlink: %d %s", r.code, r.body)
	}
	if r := fsList(e, filepath.Join(dir, "datei.txt")); r.code != 400 || r.errCode() != "not_a_directory" {
		t.Fatalf("file: %d %s", r.code, r.body)
	}
	if r := fsList(e, filepath.Join(dir, "fehlt")); r.code != 404 {
		t.Fatalf("missing: %d %s", r.code, r.body)
	}
}

func TestFSListPathChecks(t *testing.T) {
	e := newEnv(t)
	for _, p := range []string{"relativ/pfad", "./x", "a/../b"} {
		if r := fsList(e, p); r.code != 400 || r.errCode() != "invalid_path" {
			t.Fatalf("%q: %d %s", p, r.code, r.body)
		}
	}
	if r := e.do(e.admin, "GET", "/fs/list?path=/tmp%00x", nil); r.code != 400 {
		t.Fatalf("nul: %d", r.code)
	}
	for _, p := range []string{"/proc", "/sys/kernel", "/dev", "/run/../proc/1"} {
		if r := fsList(e, p); r.code != 400 || r.errCode() != "fs_system" {
			t.Fatalf("%q: %d %s", p, r.code, r.body)
		}
	}
	// Leer heißt "/"; die Pseudo-Dateisysteme sind dort markiert.
	var out fsListing
	fsList(e, "").json(t, &out)
	if out.Path != "/" || out.Parent != "" {
		t.Fatalf("root: %+v", out)
	}
	for _, en := range out.Entries {
		if en.Name == "proc" && !en.System {
			t.Fatal("proc not marked")
		}
		if en.Name == "home" && en.System {
			t.Fatal("home marked as system")
		}
	}
}

func TestFSListPermissionDenied(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	e := newEnv(t)
	dir := filepath.Join(t.TempDir(), "zu")
	os.MkdirAll(filepath.Join(dir, "innen"), 0o755)
	os.Chmod(dir, 0o311) // betretbar, aber nicht lesbar
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
	var out fsListing
	r := fsList(e, dir)
	if r.code != 200 {
		t.Fatalf("denied: %d %s", r.code, r.body)
	}
	r.json(t, &out)
	if out.Error != "fs_unreadable" || len(out.Entries) != 0 {
		t.Fatalf("denied listing: %+v", out)
	}
}

func TestFSListTruncates(t *testing.T) {
	e := newEnv(t)
	dir := t.TempDir()
	for i := 0; i < fsMaxEntries+5; i++ {
		os.Mkdir(filepath.Join(dir, "d"+strconv.Itoa(i)), 0o755)
	}
	var out fsListing
	fsList(e, dir).json(t, &out)
	if !out.Truncated || len(out.Entries) != fsMaxEntries {
		t.Fatalf("truncated %v, %d entries", out.Truncated, len(out.Entries))
	}
}
