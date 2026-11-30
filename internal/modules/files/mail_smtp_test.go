package files

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// testSMTP ist ein kleiner SMTP-Server für Tests: implizites TLS oder STARTTLS (wahlweise ohne
// Angebot), AUTH PLAIN und LOGIN, merkt sich Absender, Empfänger und Nachricht.
type testSMTP struct {
	addr      string
	port      int
	mode      string // "tls", "starttls", "plain" (bietet kein STARTTLS an)
	user, pw  string
	cert      tls.Certificate
	mu        sync.Mutex
	from      string
	rcpts     []string
	data      string
	authed    bool
	authPlain bool // sonst nur LOGIN anbieten
}

func testCert(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(c)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
}

func startTestSMTP(t *testing.T, mode string, cert tls.Certificate) *testSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	s := &testSMTP{addr: ln.Addr().String(), mode: mode, user: "anna@example.org", pw: "smtp-geheim", cert: cert, authPlain: true}
	s.port = ln.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

func (s *testSMTP) serve(c net.Conn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	secure := false
	if s.mode == "tls" {
		tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{s.cert}})
		if err := tc.Handshake(); err != nil {
			return
		}
		c, secure = tc, true
	}
	r := bufio.NewReader(c)
	w := func(line string) { c.Write([]byte(line + "\r\n")) }
	w("220 test ESMTP")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		cmd := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(cmd, "EHLO"):
			w("250-test")
			if !secure && s.mode == "starttls" {
				w("250-STARTTLS")
			}
			if secure {
				if s.authPlain {
					w("250-AUTH PLAIN LOGIN")
				} else {
					w("250-AUTH LOGIN")
				}
			}
			w("250 8BITMIME")
		case cmd == "STARTTLS":
			w("220 go ahead")
			tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{s.cert}})
			if err := tc.Handshake(); err != nil {
				return
			}
			c, secure = tc, true
			r = bufio.NewReader(c)
		case strings.HasPrefix(cmd, "AUTH PLAIN"):
			raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(line[len("AUTH PLAIN"):]))
			parts := strings.Split(string(raw), "\x00")
			if secure && len(parts) == 3 && parts[1] == s.user && parts[2] == s.pw {
				s.mu.Lock()
				s.authed = true
				s.mu.Unlock()
				w("235 ok")
			} else {
				w("535 bad")
			}
		case cmd == "AUTH LOGIN":
			w("334 " + base64.StdEncoding.EncodeToString([]byte("Username:")))
			u, _ := r.ReadString('\n')
			w("334 " + base64.StdEncoding.EncodeToString([]byte("Password:")))
			p, _ := r.ReadString('\n')
			du, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(u))
			dp, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(p))
			if secure && string(du) == s.user && string(dp) == s.pw {
				s.mu.Lock()
				s.authed = true
				s.mu.Unlock()
				w("235 ok")
			} else {
				w("535 bad")
			}
		case strings.HasPrefix(cmd, "MAIL FROM:"):
			s.mu.Lock()
			from := strings.Fields(line[len("MAIL FROM:"):])
			if len(from) > 0 {
				s.from = strings.Trim(from[0], "<>")
			}
			s.mu.Unlock()
			w("250 ok")
		case strings.HasPrefix(cmd, "RCPT TO:"):
			s.mu.Lock()
			s.rcpts = append(s.rcpts, strings.Trim(line[len("RCPT TO:"):], "<> "))
			s.mu.Unlock()
			w("250 ok")
		case cmd == "DATA":
			w("354 go")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				b.WriteString(l)
			}
			s.mu.Lock()
			s.data = b.String()
			s.mu.Unlock()
			w("250 queued")
		case cmd == "QUIT":
			w("221 bye")
			return
		default:
			w("250 ok")
		}
	}
}

func (e *mailEnv) smtpMailbox(t *testing.T, s *testSMTP, extra map[string]any) Mailbox {
	t.Helper()
	body := map[string]any{"address": "anna@example.org", "smtpHost": "127.0.0.1", "smtpPort": s.port,
		"smtpTls": map[bool]string{true: "tls", false: "starttls"}[s.mode == "tls"], "smtpPassword": "smtp-geheim"}
	for k, v := range extra {
		body[k] = v
	}
	return e.createMailbox(t, body)
}

func TestSMTPSendImplicitTLSAndSTARTTLS(t *testing.T) {
	e := newMailEnv(t)
	cert, pool := testCert(t)
	e.m.smtpTLS = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
	e.m.smtpAllowed = func(net.IP, int, bool) bool { return true }
	for _, mode := range []string{"tls", "starttls"} {
		s := startTestSMTP(t, mode, cert)
		mb := e.smtpMailbox(t, s, nil)
		msg := []byte("Subject: Hallo\r\n\r\nText\r\n")
		if err := e.m.SendMail(context.Background(), e.anna.ID, mb.ID, false, "anna@example.org", []string{"ben@example.org", "cara@example.org"}, msg); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		s.mu.Lock()
		if !s.authed || s.from != "anna@example.org" || len(s.rcpts) != 2 || !strings.Contains(s.data, "Subject: Hallo") {
			t.Fatalf("%s: auth %v from %q rcpts %v data %q", mode, s.authed, s.from, s.rcpts, s.data)
		}
		s.mu.Unlock()
		if err := e.m.TestSMTP(context.Background(), e.anna.ID, mb.ID, false); err != nil {
			t.Fatalf("%s test: %v", mode, err)
		}
	}
}

func TestSMTPLoginAuthAndIMAPPassword(t *testing.T) {
	e := newMailEnv(t)
	cert, pool := testCert(t)
	e.m.smtpTLS = &tls.Config{RootCAs: pool}
	e.m.smtpAllowed = func(net.IP, int, bool) bool { return true }
	s := startTestSMTP(t, "tls", cert)
	s.authPlain = false
	s.pw = "imap-geheim" // ohne eigenes SMTP-Kennwort gilt das des IMAP-Zugangs
	mb := e.smtpMailbox(t, s, map[string]any{"smtpPassword": ""})
	if err := e.m.SendMail(context.Background(), e.anna.ID, mb.ID, false, "anna@example.org", []string{"ben@example.org"}, []byte("Subject: x\r\n\r\ny\r\n")); err != nil {
		t.Fatal(err)
	}
}

func TestSMTPRequiresTLSBeforeAuth(t *testing.T) {
	e := newMailEnv(t)
	cert, pool := testCert(t)
	e.m.smtpTLS = &tls.Config{RootCAs: pool}
	e.m.smtpAllowed = func(net.IP, int, bool) bool { return true }
	s := startTestSMTP(t, "plain", cert) // kein STARTTLS im Angebot
	mb := e.createMailbox(t, map[string]any{"address": "anna@example.org", "smtpHost": "127.0.0.1",
		"smtpPort": s.port, "smtpTls": "starttls", "smtpPassword": "smtp-geheim"})
	err := e.m.SendMail(context.Background(), e.anna.ID, mb.ID, false, "anna@example.org", []string{"ben@example.org"}, []byte("x"))
	if err == nil || s.authed {
		t.Fatalf("expected refusal without STARTTLS, got %v (authed %v)", err, s.authed)
	}
	// Falsches Zertifikat: abgewiesen.
	e.m.smtpTLS = &tls.Config{RootCAs: x509.NewCertPool()}
	s2 := startTestSMTP(t, "tls", cert)
	mb2 := e.smtpMailbox(t, s2, nil)
	if err := e.m.SendMail(context.Background(), e.anna.ID, mb2.ID, false, "anna@example.org", []string{"ben@example.org"}, []byte("x")); err == nil {
		t.Fatal("untrusted certificate accepted")
	}
}

func TestSMTPAddressRules(t *testing.T) {
	cases := []struct {
		ip    string
		port  int
		admin bool
		want  bool
	}{
		{"127.0.0.1", 587, true, false},
		{"169.254.169.254", 465, true, false},
		{"192.168.1.10", 587, false, true},
		{"192.168.1.10", 465, false, true},
		{"192.168.1.10", 25, false, true},
		{"192.168.1.10", 22, false, false},
		{"192.168.1.10", 22, true, true},
		{"10.0.0.5", 993, false, false},
		{"8.8.8.8", 2525, false, true},
	}
	for _, c := range cases {
		if got := smtpAddrAllowed(net.ParseIP(c.ip), c.port, c.admin); got != c.want {
			t.Errorf("%s:%d admin=%v: got %v", c.ip, c.port, c.admin, got)
		}
	}
	// Ohne Freigabe für Tests wird 127.0.0.1 schon beim Verbinden abgewiesen, einheitlich für
	// Nicht-Administratoren.
	e := newMailEnv(t)
	cert, _ := testCert(t)
	s := startTestSMTP(t, "tls", cert)
	mb := e.smtpMailbox(t, s, nil)
	err := e.m.SendMail(context.Background(), e.anna.ID, mb.ID, false, "anna@example.org", []string{"b@example.org"}, []byte("x"))
	if err == nil || mailErrorFor(err, false) != mailConnectFailed {
		t.Fatalf("loopback not refused uniformly: %v", err)
	}
}

func TestSMTPNotConfiguredAndForeign(t *testing.T) {
	e := newMailEnv(t)
	mb := e.createMailbox(t, nil)
	if err := e.m.SendMail(context.Background(), e.anna.ID, mb.ID, false, "a@example.org", []string{"b@example.org"}, []byte("x")); err != ErrNoSMTP {
		t.Fatalf("want ErrNoSMTP, got %v", err)
	}
	if err := e.m.SendMail(context.Background(), e.ben.ID, mb.ID, false, "a@example.org", []string{"b@example.org"}, []byte("x")); err != errNotFound {
		t.Fatalf("foreign mailbox: %v", err)
	}
}

func TestMailboxSignatureAndDisplayName(t *testing.T) {
	e := newMailEnv(t)
	mb := e.createMailbox(t, map[string]any{"displayName": "Anna A.", "signatureText": "Gruß\nAnna", "signatureHtml": "<p>Gruß</p>"})
	if mb.DisplayName != "Anna A." || mb.SignatureText != "Gruß\nAnna" || mb.SignatureHTML != "<p>Gruß</p>" {
		t.Fatalf("got %+v", mb)
	}
	acc, err := e.m.MailAccount(context.Background(), e.anna.ID, mb.ID)
	if err != nil || acc.DisplayName != "Anna A." || acc.CanSend {
		t.Fatalf("account %+v %v", acc, err)
	}
	if r := e.do(e.anna, "POST", "/mail", map[string]any{"host": "imap.example.org", "username": "a", "password": "x",
		"displayName": "a\nb"}); r.code != 400 {
		t.Fatalf("display name with newline: %d", r.code)
	}
}

var _ = strconv.Itoa
