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
