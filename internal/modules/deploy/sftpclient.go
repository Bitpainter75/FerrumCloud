package deploy

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Zugriff auf einen SFTP-Server für die Zwei-Fenster-Ansicht. Anders als die Übertragungen von
// "Auf Server übertragen" (rclone) läuft das im Programm selbst (github.com/pkg/sftp über
// golang.org/x/crypto/ssh): eine Verbindung dient vielen kleinen Schritten (Liste, Umbenennen,
// Löschen), der private Schlüssel und das Kennwort liegen nur im Speicher (keine Datei, kein
// Argument, keine Umgebung), und Dateien fließen als Strom direkt zwischen der Ablage
// (mit deren Rechten) und dem Server.

// Fristen und Grenzen.
const (
	dialTimeout    = 15 * time.Second
	opTimeout      = 60 * time.Second
	poolIdle       = 3 * time.Minute
	poolMaxAge     = 10 * time.Minute
	maxListEntries = 20000
)

// remoteSpec ist alles, was eine Verbindung braucht. Genau eines von knownHosts (Datei) und
// hostKeys (Fingerabdrücke aus "Verbindung testen") ist gesetzt.
type remoteSpec struct {
	ref        string
	name       string
	host       string
	port       int
	user       string
	keyID      int64
	password   string
	startPath  string
	knownHosts string
	hostKeys   []string
}

// remoteClient ist eine angemeldete Verbindung.
type remoteClient struct {
	ssh  *ssh.Client
	sftp *sftp.Client
	once sync.Once
}

func (c *remoteClient) Close() {
	c.once.Do(func() {
		c.sftp.Close()
		c.ssh.Close()
	})
}

// Fehler beim Verbinden; der Text geht nur an Administratoren.
var (
	errHostKeyChanged = apiError{status: 502, code: "host_key_changed"}
	errHostKeyMissing = apiError{status: 409, code: "host_key_missing"}
)

// errText liefert eine Meldung für die Antwort: Schlüssel bekannter Fehler, sonst den Text.
func remoteErrText(err error) string {
	var ae apiError
	if errors.As(err, &ae) {
		return ae.code
	}
	return err.Error()
}

// hostKeyCallback prüft den Host-Schlüssel gegen die gespeicherte Datei bzw. gegen die
// Fingerabdrücke aus "Verbindung testen". Ein anderer Schlüssel ist immer ein Fehler.
func hostKeyCallback(spec remoteSpec) (ssh.HostKeyCallback, error) {
	if spec.knownHosts != "" {
		if !fileHasContent(spec.knownHosts) {
			return nil, errHostKeyMissing
		}
		cb, err := knownhosts.New(spec.knownHosts)
		if err != nil {
			return nil, err
		}
		return func(host string, remote net.Addr, key ssh.PublicKey) error {
			if err := cb(host, remote, key); err != nil {
				var ke *knownhosts.KeyError
				if errors.As(err, &ke) {
					return errHostKeyChanged
				}
				return err
			}
			return nil
		}, nil
	}
	fps := spec.hostKeys
	return func(_ string, _ net.Addr, key ssh.PublicKey) error {
		if slices.Contains(fps, ssh.FingerprintSHA256(key)) {
			return nil
		}
		return errHostKeyChanged
	}, nil
}

// dialRemote meldet sich am Server an. Der private Schlüssel kommt aus dem Backup und bleibt im
// Speicher. Kein SSH-Agent, keine Konfiguration des Systems.
func (m *Module) dialRemote(ctx context.Context, spec remoteSpec) (*remoteClient, error) {
	cb, err := hostKeyCallback(spec)
	if err != nil {
		return nil, err
	}
	var methods []ssh.AuthMethod
	if spec.keyID > 0 {
		if m.keys == nil {
			return nil, errNoKeys
		}
		pem, err := m.keys.SSHPrivateKey(ctx, spec.keyID)
		if err != nil {
			return nil, apiError{status: 400, code: "invalid_ssh_key"}
		}
		signer, err := ssh.ParsePrivateKey([]byte(pem))
		if err != nil {
			return nil, apiError{status: 400, code: "invalid_ssh_key"}
		}
		methods = append(methods, ssh.PublicKeys(signer))
	} else {
		pw := spec.password
		methods = append(methods, ssh.Password(pw), ssh.KeyboardInteractive(func(_, _ string, qs []string, _ []bool) ([]string, error) {
			// Nur die übliche eine Frage nach dem Kennwort beantworten.
			out := make([]string, len(qs))
			for i := range qs {
				out[i] = pw
			}
			return out, nil
		}))
	}
	addr := net.JoinHostPort(spec.host, strconv.Itoa(spec.port))
	cfg := &ssh.ClientConfig{
		User:            spec.user,
		Auth:            methods,
		HostKeyCallback: cb,
		Timeout:         dialTimeout,
		ClientVersion:   "SSH-2.0-FerrumCloud",
	}
	dctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	raw, err := (&net.Dialer{}).DialContext(dctx, "tcp", addr)
	if err != nil {
		return nil, apiError{status: 502, code: "remote_connect_failed", message: err.Error()}
	}
	// Der Handschlag hält sich an die Frist des Kontexts.
	if dl, ok := dctx.Deadline(); ok {
		raw.SetDeadline(dl)
	}
	conn, chans, reqs, err := ssh.NewClientConn(raw, addr, cfg)
	if err != nil {
		raw.Close()
		if errors.Is(err, errHostKeyChanged) {
			return nil, errHostKeyChanged
		}
		if strings.Contains(err.Error(), "unable to authenticate") {
			return nil, apiError{status: 502, code: "remote_auth_failed"}
		}
		return nil, apiError{status: 502, code: "remote_connect_failed", message: err.Error()}
	}
	raw.SetDeadline(time.Time{})
	sc := ssh.NewClient(conn, chans, reqs)
	fc, err := sftp.NewClient(sc, sftp.UseConcurrentWrites(true))
	if err != nil {
		sc.Close()
		return nil, apiError{status: 502, code: "remote_sftp_failed", message: err.Error()}
	}
	return &remoteClient{ssh: sc, sftp: fc}, nil
}

// runWithTimeout führt fn aus und schließt die Verbindung, wenn ctx endet oder opTimeout
// vergeht (pkg/sftp kennt keinen Kontext; geschlossen kehrt jeder Aufruf zurück).
func runWithTimeout[A, B any](ctx context.Context, cl *remoteClient, fn func() (A, B, error)) (A, B, error) {
	type result struct {
		a   A
		b   B
		err error
	}
	ch := make(chan result, 1)
	go func() {
		a, b, err := fn()
		ch <- result{a, b, err}
	}()
	timer := time.NewTimer(opTimeout)
	defer timer.Stop()
	select {
	case r := <-ch:
		return r.a, r.b, r.err
	case <-ctx.Done():
		cl.Close()
		r := <-ch
		return r.a, r.b, ctx.Err()
	case <-timer.C:
		cl.Close()
		r := <-ch
		return r.a, r.b, apiError{status: 504, code: "remote_timeout"}
	}
}

// startDir ist der Startordner: der gespeicherte, sonst das Heimatverzeichnis des Benutzers.
func startDir(c *sftp.Client, start string) (string, error) {
	if start != "" {
		return start, nil
	}
	wd, err := c.Getwd()
	if err != nil {
		return "/", nil
	}
	if p, ok := cleanRemotePath(wd); ok {
		return p, nil
	}
	return "/", nil
}

// --- Quellen: Verbindungen und Ziele von "Auf Server übertragen" ---

func connRef(id int64) string   { return "c" + strconv.FormatInt(id, 10) }
func targetRef(id int64) string { return "t" + strconv.FormatInt(id, 10) }

// specFor löst eine Quelle ("c12" Verbindung, "t3" Ziel) in die Angaben einer Verbindung auf.
func (m *Module) specFor(ctx context.Context, ref string) (remoteSpec, error) {
	if len(ref) < 2 {
		return remoteSpec{}, errNotFound
	}
	id, err := strconv.ParseInt(ref[1:], 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != ref[1:] {
		return remoteSpec{}, errNotFound
	}
	switch ref[0] {
	case 'c':
		c, err := m.getConnection(ctx, id)
		if err != nil {
			return remoteSpec{}, err
		}
		spec := remoteSpec{ref: ref, name: c.Name, host: c.Host, port: c.Port, user: c.Username, startPath: c.StartPath,
			knownHosts: m.knownHostsForConn(id)}
		if c.Auth == authKey {
			spec.keyID = c.SSHKeyID
		} else {
			if m.box == nil || c.password == "" {
				return spec, errNoKeys
			}
			if spec.password, err = m.box.Open(passwordPurpose, c.password); err != nil {
				return spec, errNoKeys
			}
		}
		return spec, nil
	case 't':
		t, err := m.getTarget(ctx, id)
		if err != nil {
			return remoteSpec{}, err
		}
		return remoteSpec{ref: ref, name: t.Name, host: t.Host, port: t.Port, user: t.Username, keyID: t.SSHKeyID,
			startPath: t.RemotePath, knownHosts: m.knownHostsFor(id)}, nil
	}
	return remoteSpec{}, errNotFound
}

// --- Verbindungen wiederverwenden ---

// pool hält je Quelle eine Verbindung für die Schritte der Oberfläche (Liste, Umbenennen ...).
// Übertragungen bauen eigene auf, damit Abbrechen nur sie trifft.
type pool struct {
	mu    sync.Mutex
	items map[string]*pooled
}

type pooled struct {
	cl      *remoteClient
	created time.Time
	used    time.Time
}

func (p *pool) take(ref string) *remoteClient {
	p.mu.Lock()
	defer p.mu.Unlock()
	it := p.items[ref]
	if it == nil {
		return nil
	}
	if time.Since(it.created) > poolMaxAge {
		delete(p.items, ref)
		go it.cl.Close()
		return nil
	}
	it.used = time.Now()
	return it.cl
}

func (p *pool) put(ref string, cl *remoteClient) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.items == nil {
		p.items = map[string]*pooled{}
	}
	if old := p.items[ref]; old != nil && old.cl != cl {
		go old.cl.Close()
	}
	now := time.Now()
	p.items[ref] = &pooled{cl: cl, created: now, used: now}
}

// drop schließt die Verbindung einer Quelle (geänderte oder entfernte Verbindung, Fehler).
func (p *pool) drop(ref string) {
	p.mu.Lock()
	it := p.items[ref]
	delete(p.items, ref)
	p.mu.Unlock()
	if it != nil {
		it.cl.Close()
	}
}

// dropIf schließt die Verbindung nur, wenn es noch dieselbe ist.
func (p *pool) dropIf(ref string, cl *remoteClient) {
	p.mu.Lock()
	it := p.items[ref]
	if it != nil && it.cl == cl {
		delete(p.items, ref)
	} else {
		it = nil
	}
	p.mu.Unlock()
	if it != nil {
		it.cl.Close()
	}
}

// sweep schließt unbenutzte und zu alte Verbindungen.
func (p *pool) sweep() {
	p.mu.Lock()
	var old []*remoteClient
	for ref, it := range p.items {
		if time.Since(it.used) > poolIdle || time.Since(it.created) > poolMaxAge {
			old = append(old, it.cl)
			delete(p.items, ref)
		}
	}
	p.mu.Unlock()
	for _, c := range old {
		c.Close()
	}
}

func (p *pool) closeAll() {
	p.mu.Lock()
	items := p.items
	p.items = nil
	p.mu.Unlock()
	for _, it := range items {
		it.cl.Close()
	}
}

// withRemote führt fn mit der Verbindung einer Quelle aus (aus dem Pool oder neu). Scheitert
// fn an der Leitung, wird die Verbindung verworfen und einmal neu aufgebaut.
func withRemote[T any](ctx context.Context, m *Module, ref string, fn func(c *sftp.Client, spec remoteSpec) (T, error)) (T, error) {
	var zero T
	spec, err := m.specFor(ctx, ref)
	if err != nil {
		return zero, err
	}
	for attempt := 0; attempt < 2; attempt++ {
		cl := m.pool.take(ref)
		fresh := false
		if cl == nil {
			if cl, err = m.dialRemote(ctx, spec); err != nil {
				return zero, err
			}
			fresh = true
			m.pool.put(ref, cl)
		}
		v, _, err := runWithTimeout(ctx, cl, func() (T, struct{}, error) {
			v, err := fn(cl.sftp, spec)
			return v, struct{}{}, err
		})
		if err != nil && isConnLost(err) {
			m.pool.dropIf(ref, cl)
			if !fresh && ctx.Err() == nil {
				continue
			}
		}
		return v, err
	}
	return zero, apiError{status: 502, code: "remote_connect_failed"}
}

// isConnLost erkennt eine abgerissene Leitung (dann lohnt ein neuer Versuch).
func isConnLost(err error) bool {
	return errors.Is(err, sftp.ErrSSHFxConnectionLost) || errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) ||
		errors.Is(err, io.ErrUnexpectedEOF)
}

// remoteFail übersetzt Fehler des Servers in Codes für die Antwort.
func remoteFail(err error) error {
	var ae apiError
	if errors.As(err, &ae) {
		return ae
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return errNotFound
	case errors.Is(err, fs.ErrPermission):
		return apiError{status: 403, code: "remote_denied"}
	case errors.Is(err, fs.ErrExist):
		return apiError{status: 409, code: "exists"}
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return apiError{status: 504, code: "remote_timeout"}
	}
	var se *sftp.StatusError
	if errors.As(err, &se) {
		return apiError{status: 502, code: "remote_failed", message: se.Error()}
	}
	return apiError{status: 502, code: "remote_failed", message: err.Error()}
}

// rjoin hängt einen Namen an einen Pfad des Servers.
func rjoin(dir, name string) string { return path.Join(dir, name) }

// rparent ist der Ordner über einem Pfad ("/" bleibt "/").
func rparent(p string) string { return path.Dir(p) }

// remoteIsDir sagt, ob ein Eintrag ein Ordner ist; Symlinks werden dafür aufgelöst.
func remoteStat(c *sftp.Client, p string) (os.FileInfo, bool, error) {
	fi, err := c.Lstat(p)
	if err != nil {
		return nil, false, err
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		st, err := c.Stat(p)
		if err != nil {
			return fi, true, nil
		}
		return st, true, nil
	}
	return fi, false, nil
}
