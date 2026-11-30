package secrets

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func noEnv(string) string { return "" }

func TestSealOpen(t *testing.T) {
	b, err := New(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	s1, _ := b.Seal("mail.password", "geheim")
	s2, _ := b.Seal("mail.password", "geheim")
	if s1 == s2 || !strings.HasPrefix(s1, "v1:") || strings.Contains(s1, "geheim") {
		t.Fatalf("sealed values: %q %q", s1, s2)
	}
	if p, err := b.Open("mail.password", s1); err != nil || p != "geheim" {
		t.Fatalf("open: %q %v", p, err)
	}
	if _, err := b.Open("totp.secret", s1); err == nil {
		t.Fatal("opened with another purpose")
	}
	other, _ := New(append(make([]byte, 31), 1))
	if _, err := other.Open("mail.password", s1); err == nil {
		t.Fatal("opened with another key")
	}
	for _, bad := range []string{"", "geheim", "v1:", "v1:!!!", "v2:" + s1[3:], s1[:len(s1)-2]} {
		if _, err := b.Open("mail.password", bad); err == nil {
			t.Errorf("damaged value %q accepted", bad)
		}
	}
	if _, err := New([]byte("kurz")); err == nil {
		t.Fatal("short key accepted")
	}
}

func TestLoadCreatesAndReusesKeyFile(t *testing.T) {
	dir := t.TempDir()
	b1, err := Load(dir, noEnv)
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(dir, KeyFile))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode %v", st.Mode().Perm())
	}
	sealed, _ := b1.Seal("x", "wert")
	b2, err := Load(dir, noEnv)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := b2.Open("x", sealed); err != nil || p != "wert" {
		t.Fatalf("second load does not use the same key: %v", err)
	}
}

func TestLoadFromEnvironment(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	env := func(k string) string {
		if k == EnvKey {
			return key
		}
		return ""
	}
	dir := t.TempDir()
	if _, err := Load(dir, env); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, KeyFile)); err == nil {
		t.Fatal("key file written although the environment has a key")
	}
	bad := func(k string) string {
		if k == EnvKey {
			return "zu-kurz"
		}
		return ""
	}
	if _, err := Load(dir, bad); err == nil {
		t.Fatal("bad key in environment accepted")
	}
	os.WriteFile(filepath.Join(dir, KeyFile), []byte("kaputt\n"), 0o600)
	if _, err := Load(dir, noEnv); err == nil {
		t.Fatal("damaged key file accepted")
	}
}

func TestMAC(t *testing.T) {
	a, _ := New([]byte("0123456789abcdef0123456789abcdef"))
	b, _ := New([]byte("ffffffffffffffffffffffffffffffff"))
	m := a.MAC("auth.recovery", "1:abc")
	if len(m) != 64 || m != a.MAC("auth.recovery", "1:abc") {
		t.Fatalf("mac not stable: %q", m)
	}
	if m == a.MAC("other", "1:abc") || m == a.MAC("auth.recovery", "2:abc") || m == b.MAC("auth.recovery", "1:abc") {
		t.Fatal("mac must depend on purpose, data and key")
	}
}
