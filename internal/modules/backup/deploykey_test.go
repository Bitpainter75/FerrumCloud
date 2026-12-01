package backup

import "testing"

// Ein Schlüssel, den ein Ziel von "Auf Server übertragen" verwendet, lässt sich nicht löschen.
func TestKeyUsedByDeployTarget(t *testing.T) {
	e := newEnv(t)
	var k SSHKey
	e.mustDo("POST", "/keys", map[string]string{"name": "web"}, 201).json(t, &k)
	if _, err := e.db.Exec("INSERT INTO areas(id, name, kind, root, created_at) VALUES(1, 'Web', 'shared', '/x', 0)"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.Exec(`INSERT INTO deploy_targets(name, area_id, path, host, username, ssh_key_id, remote_path, created_at)
		VALUES('site', 1, 'site', 'example.com', 'deploy', ?, '/var/www', 0)`, k.ID); err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.admin, "DELETE", "/keys/"+itoa(int(k.ID)), nil); r.code != 409 || r.errCode() != "in_use" {
		t.Fatalf("delete key of deploy target: %d %s", r.code, r.body)
	}
	if ok, err := e.m.SSHKeyExists(t.Context(), k.ID); !ok || err != nil {
		t.Fatalf("exists %v %v", ok, err)
	}
	if ok, _ := e.m.SSHKeyExists(t.Context(), 999); ok {
		t.Fatal("unknown key exists")
	}
	if key, err := e.m.SSHPrivateKey(t.Context(), k.ID); err != nil || len(key) < 20 {
		t.Fatalf("private key %v", err)
	}
}
