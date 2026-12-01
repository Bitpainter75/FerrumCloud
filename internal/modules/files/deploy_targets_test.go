package files

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Ziele von "Auf Server übertragen" (Modul deploy) ziehen beim Umbenennen mit und bleiben beim
// Löschen stehen: der Lauf scheitert dann mit klarer Meldung. AbsDirFor findet den Ordner unter
// dem neuen Namen und meldet den gelöschten als fehlend.
func TestDeployTargetsFollowMoves(t *testing.T) {
	e := newEnv(t)
	var area adminArea
	e.do(e.admin, "POST", "/admin/areas", map[string]string{"name": "Web", "kind": KindShared}).json(t, &area)
	if r := e.upload(e.admin, area.ID, "Seite", "index.html", "<p>x</p>"); r.code != 200 && r.code != 201 {
		t.Fatalf("upload: %d %s", r.code, r.body)
	}
	if _, err := e.db.Exec("INSERT INTO backup_ssh_keys(id, name, public_key, private_key, fingerprint, created_at) VALUES(1, 'k', 'p', 'x', 'f', 0)"); err != nil {
		t.Fatal(err)
	}
	res, err := e.db.Exec(`INSERT INTO deploy_targets(name, area_id, path, host, username, ssh_key_id, remote_path, created_at)
		VALUES('site', ?, 'Seite', 'example.com', 'deploy', 1, '/var/www', 0)`, area.ID)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	if r := e.do(e.admin, "POST", "/rename", locReq{Area: area.ID, Path: "Seite", Name: "Website"}); r.code != 200 {
		t.Fatalf("rename: %d %s", r.code, r.body)
	}
	var p string
	e.db.QueryRow("SELECT path FROM deploy_targets WHERE id = ?", id).Scan(&p)
	if p != "Website" {
		t.Fatalf("path after rename: %q", p)
	}
	abs, err := e.m.AbsDirFor(context.Background(), e.admin, area.ID, p)
	if err != nil || filepath.Base(abs) != "Website" {
		t.Fatalf("abs %q %v", abs, err)
	}
	if _, err := os.Stat(filepath.Join(abs, "index.html")); err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.admin, "POST", "/delete", deleteReq{Area: area.ID, Paths: []string{"Website"}}); r.code != 200 {
		t.Fatalf("delete: %d %s", r.code, r.body)
	}
	var n int
	e.db.QueryRow("SELECT count(*) FROM deploy_targets WHERE id = ?", id).Scan(&n)
	if n != 1 {
		t.Fatal("deploy target removed with its folder")
	}
	if _, err := e.m.AbsDirFor(context.Background(), e.admin, area.ID, "Website"); err == nil {
		t.Fatal("deleted folder still resolves")
	}
}
