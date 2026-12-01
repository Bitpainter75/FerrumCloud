package backup

import "testing"

// Die Zeile von ssh macht die nichtssagende Meldung von Borg verständlich.
func TestMessageAddsSSHError(t *testing.T) {
	m := &Module{}
	var res borgResult
	m.handleStderr([]byte("Warning: Permanently added '[h]:23' (ED25519) to the list of known hosts."), &res, borgOpts{})
	m.handleStderr([]byte("ssh: Could not resolve hostname u1.your-storagebox.de: Try again"), &res, borgOpts{})
	m.handleStderr([]byte(`{"type":"log_message","levelname":"ERROR","message":"Connection closed by remote host. Is borg working on the server?"}`), &res, borgOpts{})
	want := "Connection closed by remote host. Is borg working on the server? (ssh: Could not resolve hostname u1.your-storagebox.de: Try again)"
	if got := res.message(); got != want {
		t.Fatalf("got %q", got)
	}
	// Borg 1.4 mit --log-json: die Zeile von ssh kommt als Warnung mit "Remote: ".
	var j borgResult
	m.handleStderr([]byte(`{"type":"log_message","message":"Remote: ssh: connect to host h port 23: Connection refused","levelname":"WARNING","name":"root"}`), &j, borgOpts{})
	m.handleStderr([]byte(`{"type":"log_message","message":"Connection closed by remote host. Is borg working on the server?","levelname":"ERROR"}`), &j, borgOpts{})
	if got := j.message(); got != "Connection closed by remote host. Is borg working on the server? (ssh: connect to host h port 23: Connection refused)" {
		t.Fatalf("got %q", got)
	}
	plain := borgResult{lastError: "Repository does not exist.", sshError: "irgendwas"}
	if plain.message() != "Repository does not exist." {
		t.Fatalf("got %q", plain.message())
	}
}

// Vorgaben eines Repositorys: ohne Angabe die der Installation, gespeichert geprüft.
func TestRepoPlanDefaults(t *testing.T) {
	if s, err := defaultsJSON(nil); err != nil || s != "" {
		t.Fatalf("nil: %q %v", s, err)
	}
	d := &PlanDefaults{Prune: Prune{Daily: 30}, Excludes: []string{" sh:**/.cache ", ""}}
	s, err := defaultsJSON(d)
	if err != nil || d.Compression != "zlib" || len(d.Excludes) != 1 || d.Excludes[0] != "sh:**/.cache" {
		t.Fatalf("got %q %+v %v", s, d, err)
	}
	if _, err := defaultsJSON(&PlanDefaults{Compression: "gzip"}); err == nil {
		t.Fatal("bad compression accepted")
	}
	if _, err := defaultsJSON(&PlanDefaults{Prune: Prune{Daily: -1}}); err == nil {
		t.Fatal("negative prune accepted")
	}
	// Alles 0 ist hier erlaubt (das Repository gibt dann nichts vor).
	if _, err := defaultsJSON(&PlanDefaults{}); err != nil {
		t.Fatal(err)
	}
	def := defaultPlanDefaults()
	if def.Prune.Daily != 30 || def.Compression != "zlib" || len(def.Excludes) == 0 {
		t.Fatalf("defaults %+v", def)
	}
}
