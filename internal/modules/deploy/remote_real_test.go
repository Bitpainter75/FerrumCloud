package deploy

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// TestRealSFTP prüft die Verbindungen gegen einen echten OpenSSH-Server. Nur mit
// FNX_REAL_SFTP_PORT (Port auf 127.0.0.1), FNX_REAL_SFTP_KEY (privater Schlüssel des Benutzers
// "web"), FNX_REAL_SFTP_PASSWORD (sein Kennwort) und FNX_REAL_SFTP_DIR (beschreibbarer Ordner auf
// dem Server). Mit FNX_REAL_SFTP_CONTAINER (Name eines Podman-Containers) erzeugt der Test dort
// am Ende neue Host-Schlüssel und startet ihn neu, um einen geänderten Host-Schlüssel zu prüfen.
// Aufbau etwa: alpine mit openssh-server, Benutzer web mit Schlüssel und Kennwort,
// "Subsystem sftp internal-sftp".
func TestRealSFTP(t *testing.T) {
	portText := os.Getenv("FNX_REAL_SFTP_PORT")
	keyFile := os.Getenv("FNX_REAL_SFTP_KEY")
	if portText == "" || keyFile == "" {
		t.Skip("FNX_REAL_SFTP_PORT and FNX_REAL_SFTP_KEY not set")
	}
	port, _ := strconv.Atoi(portText)
	pemData, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	dir := os.Getenv("FNX_REAL_SFTP_DIR")
	e := newEnv(t)
	if p, err := exec.LookPath("ssh-keyscan"); err == nil {
		e.m.keyscanPath = p
	} else {
		t.Skip("ssh-keyscan missing")
	}
	e.m.SetKeys(realKeys{pem: string(pemData)})
	e.m.SetSecrets(fakeSealer{})
	local := &fakeLocal{root: t.TempDir()}
	e.m.SetLocal(local)
	re := &remoteEnv{env: e, local: local}

	body := func(extra map[string]any) map[string]any {
		b := map[string]any{"name": "Echt", "host": "127.0.0.1", "port": port, "username": "web", "auth": "key", "sshKeyId": 1, "startPath": dir}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	// Verbindung testen: Fingerabdruck und Startordner.
	r := e.do(e.admin, "POST", "/connections/test", body(nil))
	var test struct {
		OK          bool
		Fingerprint string
		Path        string
		Message     string
	}
	r.json(t, &test)
	if !test.OK || !strings.HasPrefix(test.Fingerprint, "SHA256:") || test.Path != dir {
		t.Fatalf("test: %s", r.body)
	}
	r = e.do(e.admin, "POST", "/connections/test", body(map[string]any{"startPath": "", "auth": "password", "sshKeyId": 0,
		"password": os.Getenv("FNX_REAL_SFTP_PASSWORD")}))
	r.json(t, &test)
	if !test.OK || test.Path != "/home/web" {
		t.Fatalf("test password: %s", r.body)
	}
	r = e.do(e.admin, "POST", "/connections", body(map[string]any{"hostKeyFingerprint": test.Fingerprint}))
	if r.code != 201 {
		t.Fatalf("create: %s", r.body)
	}
	var c Connection
	r.json(t, &c)
	ref := "c" + strconv.FormatInt(c.ID, 10)
	pw := e.do(e.admin, "POST", "/connections", body(map[string]any{"name": "Kennwort", "auth": "password", "sshKeyId": 0,
		"password": os.Getenv("FNX_REAL_SFTP_PASSWORD"), "hostKeyFingerprint": test.Fingerprint}))
	if pw.code != 201 {
		t.Fatalf("create password: %s", pw.body)
	}
	var pc Connection
	pw.json(t, &pc)

	// Hochladen: Datei und Ordner mit Unterordner und leerem Ordner, 3 MB als Strom.
	L := local.root
	re.write(L, "site/index.html", "<h1>Hallo</h1>")
	re.write(L, "site/css/a.css", "body{}")
	re.write(L, "site/big.bin", strings.Repeat("0123456789abcdef", 3<<16))
	os.MkdirAll(filepath.Join(L, "site", "leer"), 0o755)
	re.write(L, "note.txt", "eins")
	tr := re.transfer(ref, map[string]any{"direction": "upload", "paths": []string{"site", "note.txt"}, "area": 1, "remoteDir": dir})
	if tr.Status != statusOK || tr.Files != 4 || tr.Bytes != tr.TotalBytes {
		t.Fatalf("upload: %+v", tr)
	}
	list := func(p string) map[string]RemoteEntry {
		t.Helper()
		r := e.do(e.admin, "GET", "/remote/"+ref+"/list?path="+p, nil)
		if r.code != 200 {
			t.Fatalf("list %s: %s", p, r.body)
		}
		var l struct{ Entries []RemoteEntry }
		r.json(t, &l)
		out := map[string]RemoteEntry{}
		for _, x := range l.Entries {
			out[x.Name] = x
		}
		return out
	}
	top := list(dir)
	if !top["site"].IsDir || top["note.txt"].Size != 4 {
		t.Fatalf("list after upload: %+v", top)
	}
	sub := list(dir + "/site")
	if !sub["leer"].IsDir || sub["big.bin"].Size != 3<<20 || len(sub) != 4 {
		t.Fatalf("site: %+v", sub)
	}
	for name := range sub {
		if strings.HasPrefix(name, ".fnx-") {
			t.Fatal("temp file left")
		}
	}
	// Änderungszeit übernommen.
	st, _ := os.Stat(filepath.Join(L, "note.txt"))
	if top["note.txt"].Mtime != st.ModTime().Unix() {
		t.Fatalf("mtime %d vs %d", top["note.txt"].Mtime, st.ModTime().Unix())
	}

	// Konflikte beim Hochladen: Prüfung, dann beide behalten, überspringen, ersetzen, umbenennen.
	r = e.do(e.admin, "POST", "/remote/"+ref+"/conflicts", map[string]any{"dir": dir, "items": []map[string]any{{"key": "note.txt", "name": "note.txt"}}})
	if !strings.Contains(string(r.body), `"suggestion":"note (2).txt"`) {
		t.Fatalf("conflicts: %s", r.body)
	}
	re.write(L, "note.txt", "zwei!")
	for _, step := range []struct {
		res  map[string]any
		want string
	}{
		{nil, "note (2).txt"},
		{map[string]any{"action": "skip"}, ""},
		{map[string]any{"action": "replace"}, "note.txt"},
		{map[string]any{"action": "rename", "name": "anders.txt"}, "anders.txt"},
	} {
		b := map[string]any{"direction": "upload", "paths": []string{"note.txt"}, "area": 1, "remoteDir": dir}
		if step.res != nil {
			b["resolutions"] = map[string]any{"note.txt": step.res}
		}
		tr := re.transfer(ref, b)
		if tr.Status != statusOK {
			t.Fatalf("upload %v: %+v", step.res, tr)
		}
		if step.want == "" {
			if tr.Skipped != 1 {
				t.Fatalf("skip: %+v", tr)
			}
			continue
		}
		if list(dir)[step.want].Size != 5 {
			t.Fatalf("%v: %v", step.res, list(dir))
		}
	}

	// Herunterladen: Ordner samt Inhalt und eine Datei; dann noch einmal mit Konflikten.
	os.MkdirAll(filepath.Join(L, "in"), 0o755)
	tr = re.transfer(ref, map[string]any{"direction": "download", "paths": []string{dir + "/site", dir + "/anders.txt"}, "area": 1, "localDir": "in"})
	if tr.Status != statusOK || tr.Files != 4 {
		t.Fatalf("download: %+v", tr)
	}
	if readFile(t, filepath.Join(L, "in", "site", "css", "a.css")) != "body{}" || len(readFile(t, filepath.Join(L, "in", "site", "big.bin"))) != 3<<20 {
		t.Fatal("downloaded content")
	}
	tr = re.transfer(ref, map[string]any{"direction": "download", "paths": []string{dir + "/site", dir + "/anders.txt"}, "area": 1, "localDir": "in",
		"resolutions": map[string]any{dir + "/site": map[string]string{"action": "skip"}, dir + "/anders.txt": map[string]string{"action": "replace"}}})
	if tr.Status != statusOK || tr.Skipped != 1 || tr.Files != 1 {
		t.Fatalf("download conflicts: %+v", tr)
	}

	// Umbenennen, neuer Ordner, Verschieben auf dem Server, Löschen.
	if r := e.do(e.admin, "POST", "/remote/"+ref+"/mkdir", map[string]any{"path": dir, "name": "archiv"}); r.code != 201 {
		t.Fatalf("mkdir: %s", r.body)
	}
	if r := e.do(e.admin, "POST", "/remote/"+ref+"/rename", map[string]any{"path": dir + "/anders.txt", "name": "note.txt"}); r.errCode() != "exists" {
		t.Fatalf("rename onto existing: %s", r.body)
	}
	if r := e.do(e.admin, "POST", "/remote/"+ref+"/rename", map[string]any{"path": dir + "/anders.txt", "name": "umbenannt.txt"}); r.code != 200 {
		t.Fatalf("rename: %s", r.body)
	}
	if r := e.do(e.admin, "POST", "/remote/"+ref+"/move", map[string]any{"paths": []string{dir + "/umbenannt.txt"}, "to": dir + "/archiv"}); r.code != 200 || strings.Contains(string(r.body), `"path"`) {
		t.Fatalf("move: %s", r.body)
	}
	if _, ok := list(dir + "/archiv")["umbenannt.txt"]; !ok {
		t.Fatal("moved file missing")
	}
	// Verschieben in die Ablage: die Quelle auf dem Server verschwindet.
	tr = re.transfer(ref, map[string]any{"direction": "download", "move": true, "paths": []string{dir + "/archiv"}, "area": 1, "localDir": "in"})
	if _, ok := list(dir)["archiv"]; tr.Status != statusOK || ok {
		t.Fatalf("move down: %+v", tr)
	}
	if r := e.do(e.admin, "POST", "/remote/"+ref+"/delete", map[string]any{"paths": []string{dir + "/site", dir + "/note.txt", dir + "/note (2).txt"}}); r.code != 200 || strings.Contains(string(r.body), `"path"`) {
		t.Fatalf("delete: %s", r.body)
	}
	if len(list(dir)) != 0 {
		t.Fatalf("left on server: %v", list(dir))
	}
	// Ohne Recht auf dem Server: Fehler je Eintrag.
	if r := e.do(e.admin, "POST", "/remote/"+ref+"/mkdir", map[string]any{"path": "/etc", "name": "x"}); r.errCode() != "remote_denied" {
		t.Fatalf("denied: %s", r.body)
	}
	// Mit Kennwort.
	if r := e.do(e.admin, "GET", "/remote/c"+strconv.FormatInt(pc.ID, 10)+"/list", nil); r.code != 200 {
		t.Fatalf("password list: %s", r.body)
	}

	// Geänderter Host-Schlüssel: gespeicherte Datei mit fremdem Schlüssel.
	kh := e.m.knownHostsForConn(c.ID)
	saved, _ := os.ReadFile(kh)
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	sp, _ := ssh.NewPublicKey(pub)
	os.WriteFile(kh, []byte(knownhosts.Line([]string{knownhosts.Normalize("127.0.0.1:" + portText)}, sp)+"\n"), 0o600)
	e.m.pool.closeAll()
	if r := e.do(e.admin, "GET", "/remote/"+ref+"/list", nil); r.errCode() != "host_key_changed" {
		t.Fatalf("changed key file: %s", r.body)
	}
	os.WriteFile(kh, saved, 0o600)

	if name := os.Getenv("FNX_REAL_SFTP_CONTAINER"); name != "" {
		// Echte neue Host-Schlüssel auf dem Server.
		if out, err := exec.Command("podman", "exec", name, "sh", "-c", "rm -f /etc/ssh/ssh_host_* && ssh-keygen -A").CombinedOutput(); err != nil {
			t.Fatalf("rekey: %v %s", err, out)
		}
		if out, err := exec.Command("podman", "restart", name).CombinedOutput(); err != nil {
			t.Fatalf("restart: %v %s", err, out)
		}
		time.Sleep(2 * time.Second)
		e.m.pool.closeAll()
		if r := e.do(e.admin, "GET", "/remote/"+ref+"/list", nil); r.errCode() != "host_key_changed" {
			t.Fatalf("rekeyed server: %s", r.body)
		}
		tr := re.transfer(ref, map[string]any{"direction": "upload", "paths": []string{"note.txt"}, "area": 1, "remoteDir": dir})
		if tr.Status != statusFailed || tr.Message != "host_key_changed" {
			t.Fatalf("transfer after rekey: %+v", tr)
		}
		// Neu testen zeigt den neuen Fingerabdruck als geändert.
		r := e.do(e.admin, "POST", "/connections/test", body(map[string]any{"connectionId": c.ID}))
		var t2 struct {
			Changed     bool
			Fingerprint string
		}
		r.json(t, &t2)
		if !t2.Changed || t2.Fingerprint == test.Fingerprint {
			t.Fatalf("test after rekey: %s", r.body)
		}
	}
}
