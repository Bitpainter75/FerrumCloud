package deploy

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Verbindungen (Migration 40): SFTP-Server, die die rechte Hälfte der Zwei-Fenster-Ansicht der
// Ablage öffnen kann. Anmeldung mit einem SSH-Schlüssel des Backups oder mit Kennwort (nur
// verschlüsselt gespeichert). Den Host-Schlüssel bestätigt der Administrator wie bei den Zielen
// von "Auf Server übertragen": "Verbindung testen" zeigt den Fingerabdruck, gespeichert wird nur
// mit genau diesem.

// passwordPurpose ist der Zweck für internal/secrets.
const passwordPurpose = "deploy.connection.password"

const (
	authKey      = "key"
	authPassword = "password"
)

// Sealer verschlüsselt Kennwörter (internal/secrets.Box).
type Sealer interface {
	Seal(purpose, plain string) (string, error)
	Open(purpose, sealed string) (string, error)
}

// SetSecrets setzt die Verschlüsselung für Kennwörter der Verbindungen.
func (m *Module) SetSecrets(b Sealer) { m.box = b }

// Connection ist eine gespeicherte Verbindung; das Kennwort verlässt den Server nie.
type Connection struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Host               string `json:"host"`
	Port               int    `json:"port"`
	Username           string `json:"username"`
	Auth               string `json:"auth"`
	SSHKeyID           int64  `json:"sshKeyId"`
	HasPassword        bool   `json:"hasPassword"`
	StartPath          string `json:"startPath"`
	HostKeyFingerprint string `json:"hostKeyFingerprint"`
	CreatedAt          int64  `json:"createdAt"`

	password string // verschlüsselt
}

// connInput ist der Körper von Anlegen, Ändern und Prüfen. Ein leeres Kennwort behält beim
// Ändern (und beim Prüfen mit ConnectionID) das gespeicherte.
type connInput struct {
	Name               string `json:"name"`
	Host               string `json:"host"`
	Port               int    `json:"port"`
	Username           string `json:"username"`
	Auth               string `json:"auth"`
	SSHKeyID           int64  `json:"sshKeyId"`
	Password           string `json:"password"`
	StartPath          string `json:"startPath"`
	HostKeyFingerprint string `json:"hostKeyFingerprint"`
	ConnectionID       int64  `json:"connectionId"`
}

const maxRemoteNameLen = 255
const maxRemotePath = 4096

// cleanRemotePath prüft einen Pfad auf dem Server für das Blättern: absolut, bereinigt (ohne
// "." und ".."), ohne Steuerzeichen, gültiges UTF-8. Anders als beim Zielordner eines Ziels ist
// die Wurzel "/" erlaubt.
func cleanRemotePath(p string) (string, bool) {
	if !strings.HasPrefix(p, "/") || len(p) > maxRemotePath || !utf8.ValidString(p) {
		return "", false
	}
	for _, r := range p {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	c := path.Clean(p)
	if c != p && c+"/" != p {
		return "", false
	}
	return c, true
}

// validRemoteName prüft einen Namen (ohne Pfad) auf dem Server.
func validRemoteName(n string) bool {
	if n == "" || n == "." || n == ".." || len(n) > maxRemoteNameLen || strings.ContainsRune(n, '/') || !utf8.ValidString(n) {
		return false
	}
	for _, r := range n {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// normalize prüft die Angaben. check: nur die Felder der Verbindung (Prüfen ohne Speichern).
func (in *connInput) normalize(check bool) error {
	var ok bool
	if in.Host, ok = normalizeHost(in.Host); !ok {
		return badRequest("invalid_host")
	}
	if in.Port == 0 {
		in.Port = defaultSSHPort
	}
	if in.Port < 1 || in.Port > 65535 {
		return badRequest("invalid_port")
	}
	in.Username = strings.TrimSpace(in.Username)
	if !validUser(in.Username) {
		return badRequest("invalid_ssh_user")
	}
	switch in.Auth {
	case authKey:
		if in.SSHKeyID <= 0 {
			return badRequest("invalid_ssh_key")
		}
		in.Password = ""
	case authPassword:
		in.SSHKeyID = 0
		if len(in.Password) > 1024 || strings.ContainsRune(in.Password, 0) {
			return badRequest("invalid_password")
		}
	default:
		return badRequest("invalid_auth")
	}
	in.StartPath = strings.TrimSpace(in.StartPath)
	if in.StartPath != "" {
		if in.StartPath, ok = cleanRemotePath(in.StartPath); !ok {
			return badRequest("invalid_remote_path")
		}
	}
	if check {
		return nil
	}
	in.Name = strings.TrimSpace(in.Name)
	if !validText(in.Name, 200) {
		return badRequest("invalid_name")
	}
	in.HostKeyFingerprint = strings.TrimSpace(in.HostKeyFingerprint)
	return nil
}

// --- Datenbank ---

const connColumns = `id, name, host, port, username, auth, COALESCE(ssh_key_id, 0), password, start_path,
	host_key_fingerprint, created_at`

func scanConn(row interface{ Scan(...any) error }) (Connection, error) {
	var c Connection
	err := row.Scan(&c.ID, &c.Name, &c.Host, &c.Port, &c.Username, &c.Auth, &c.SSHKeyID, &c.password, &c.StartPath,
		&c.HostKeyFingerprint, &c.CreatedAt)
	c.HasPassword = c.password != ""
	return c, err
}

func (m *Module) listConnections(ctx context.Context) ([]Connection, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT "+connColumns+" FROM remote_connections ORDER BY name COLLATE NOCASE, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Connection{}
	for rows.Next() {
		c, err := scanConn(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (m *Module) getConnection(ctx context.Context, id int64) (Connection, error) {
	c, err := scanConn(m.db.QueryRowContext(ctx, "SELECT "+connColumns+" FROM remote_connections WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, errNotFound
	}
	return c, err
}

// knownHostsForConn ist die known_hosts-Datei einer Verbindung.
func (m *Module) knownHostsForConn(id int64) string {
	return filepath.Join(m.dir, "known_hosts", "conn-"+strconv.FormatInt(id, 10))
}

// sealPassword verschlüsselt ein Kennwort; ohne Verschlüsselung wird nichts gespeichert.
func (m *Module) sealPassword(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if m.box == nil {
		return "", errNoKeys
	}
	return m.box.Seal(passwordPurpose, plain)
}

// --- Wege ---

func (m *Module) handleConnections(w http.ResponseWriter, r *http.Request) {
	list, err := m.listConnections(r.Context())
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"connections": list})
}

// readConnInput liest und prüft den Körper; bei Schlüsseln, ob es den Schlüssel gibt.
func (m *Module) readConnInput(w http.ResponseWriter, r *http.Request, check bool) (connInput, auth.User, error) {
	var in connInput
	u, ok := auth.UserFrom(r.Context())
	if !ok {
		return in, u, errForbidden
	}
	if err := readBody(w, r, &in); err != nil {
		return in, u, err
	}
	if err := in.normalize(check); err != nil {
		return in, u, err
	}
	if in.Auth == authKey {
		if err := m.checkKey(r.Context(), in.SSHKeyID); err != nil {
			return in, u, err
		}
	}
	return in, u, nil
}

// confirmConnKey holt die Host-Schlüssel neu und prüft den bestätigten Fingerabdruck.
// Hat "Verbindung testen" die Schlüssel desselben Rechners eben erst geholt (scanCacheTTL) und
// ist der bestätigte Fingerabdruck darunter, gelten diese: der Administrator hat genau sie
// gesehen. Das spart einen zweiten Lauf von ssh-keyscan; OpenSSH ab 9.8 bestraft viele
// Verbindungen ohne Anmeldung von derselben Adresse (PerSourcePenalties) mit einer Sperre.
func (m *Module) confirmConnKey(ctx context.Context, in connInput) (hostKeys, error) {
	if in.HostKeyFingerprint == "" {
		return hostKeys{}, badRequest("host_key_unconfirmed")
	}
	if keys, ok := m.cachedScan(in.Host, in.Port); ok && keys.has(in.HostKeyFingerprint) {
		return keys, nil
	}
	return m.confirmHostKey(ctx, targetInput{Host: in.Host, Port: in.Port, HostKeyFingerprint: in.HostKeyFingerprint})
}

const scanCacheTTL = 10 * time.Minute

type scanEntry struct {
	keys hostKeys
	at   time.Time
}

func scanKey(host string, port int) string { return net.JoinHostPort(host, strconv.Itoa(port)) }

func (m *Module) rememberScan(host string, port int, keys hostKeys) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.scans == nil {
		m.scans = map[string]scanEntry{}
	}
	for k, e := range m.scans {
		if time.Since(e.at) > scanCacheTTL {
			delete(m.scans, k)
		}
	}
	m.scans[scanKey(host, port)] = scanEntry{keys: keys, at: time.Now()}
}

func (m *Module) cachedScan(host string, port int) (hostKeys, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.scans[scanKey(host, port)]
	if !ok || time.Since(e.at) > scanCacheTTL {
		return hostKeys{}, false
	}
	return e.keys, true
}

func (m *Module) handleCreateConnection(w http.ResponseWriter, r *http.Request) {
	in, u, err := m.readConnInput(w, r, false)
	if err != nil {
		m.fail(w, err)
		return
	}
	if in.Auth == authPassword && in.Password == "" {
		m.fail(w, badRequest("invalid_password"))
		return
	}
	keys, err := m.confirmConnKey(r.Context(), in)
	if err != nil {
		m.fail(w, err)
		return
	}
	sealed, err := m.sealPassword(in.Password)
	if err != nil {
		m.fail(w, err)
		return
	}
	var keyID any
	if in.SSHKeyID > 0 {
		keyID = in.SSHKeyID
	}
	res, err := m.db.ExecContext(r.Context(), `INSERT INTO remote_connections(name, host, port, username, auth, ssh_key_id,
		password, start_path, host_key_fingerprint, created_by, created_at) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Name, in.Host, in.Port, in.Username, in.Auth, keyID, sealed, in.StartPath, in.HostKeyFingerprint, u.ID, m.now().Unix())
	if err != nil {
		m.fail(w, err)
		return
	}
	id, _ := res.LastInsertId()
	if err := m.writeKnownHostsFile(m.knownHostsForConn(id), keys); err != nil {
		m.db.ExecContext(context.Background(), "DELETE FROM remote_connections WHERE id = ?", id)
		m.fail(w, err)
		return
	}
	c, err := m.getConnection(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

// handleUpdateConnection ändert eine Verbindung. Neue Host-Schlüssel braucht es wie bei den
// Zielen, wenn sich Rechner oder Port ändern, keine gespeichert sind oder ein anderer
// Fingerabdruck bestätigt wird.
func (m *Module) handleUpdateConnection(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	old, err := m.getConnection(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	in, _, err := m.readConnInput(w, r, false)
	if err != nil {
		m.fail(w, err)
		return
	}
	sealed := old.password
	switch {
	case in.Auth == authKey:
		sealed = ""
	case in.Password != "":
		if sealed, err = m.sealPassword(in.Password); err != nil {
			m.fail(w, err)
			return
		}
	case sealed == "":
		m.fail(w, badRequest("invalid_password"))
		return
	}
	khFile := m.knownHostsForConn(id)
	fp := old.HostKeyFingerprint
	if in.Host != old.Host || in.Port != old.Port || !fileHasContent(khFile) ||
		(in.HostKeyFingerprint != "" && in.HostKeyFingerprint != old.HostKeyFingerprint) {
		keys, err := m.confirmConnKey(r.Context(), in)
		if err != nil {
			m.fail(w, err)
			return
		}
		if err := m.writeKnownHostsFile(khFile, keys); err != nil {
			m.fail(w, err)
			return
		}
		fp = in.HostKeyFingerprint
	}
	var keyID any
	if in.SSHKeyID > 0 {
		keyID = in.SSHKeyID
	}
	if _, err := m.db.ExecContext(r.Context(), `UPDATE remote_connections SET name = ?, host = ?, port = ?, username = ?,
		auth = ?, ssh_key_id = ?, password = ?, start_path = ?, host_key_fingerprint = ? WHERE id = ?`,
		in.Name, in.Host, in.Port, in.Username, in.Auth, keyID, sealed, in.StartPath, fp, id); err != nil {
		m.fail(w, err)
		return
	}
	m.pool.drop(connRef(id))
	c, err := m.getConnection(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (m *Module) handleDeleteConnection(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.getConnection(r.Context(), id); err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), "DELETE FROM remote_connections WHERE id = ?", id); err != nil {
		m.fail(w, err)
		return
	}
	m.pool.drop(connRef(id))
	os.Remove(m.knownHostsForConn(id))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleTestConnection prüft eine Verbindung, ohne etwas zu speichern: Host-Schlüssel holen,
// anmelden (nur mit genau diesen Host-Schlüsseln) und den Startordner auflisten.
func (m *Module) handleTestConnection(w http.ResponseWriter, r *http.Request) {
	in, _, err := m.readConnInput(w, r, true)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), testTimeout)
	defer cancel()
	out := map[string]any{"ok": false, "message": "", "fingerprint": "", "fingerprints": []string{},
		"storedFingerprint": "", "changed": false, "path": "", "entries": []string{}}
	var stored Connection
	if in.ConnectionID > 0 {
		if c, err := m.getConnection(ctx, in.ConnectionID); err == nil {
			stored = c
		}
	}
	if in.Auth == authPassword && in.Password == "" {
		if stored.password == "" || m.box == nil {
			m.fail(w, badRequest("invalid_password"))
			return
		}
		plain, err := m.box.Open(passwordPurpose, stored.password)
		if err != nil {
			m.fail(w, errNoKeys)
			return
		}
		in.Password = plain
	}
	keys, err := m.scanHostKeys(ctx, in.Host, in.Port)
	if err != nil {
		out["message"] = remoteErrText(err)
		writeJSON(w, http.StatusOK, out)
		return
	}
	m.rememberScan(in.Host, in.Port, keys)
	out["fingerprint"] = keys.preferred
	out["fingerprints"] = keys.fingerprints
	if stored.ID > 0 && stored.Host == in.Host && stored.Port == in.Port && stored.HostKeyFingerprint != "" {
		out["storedFingerprint"] = stored.HostKeyFingerprint
		out["changed"] = !keys.has(stored.HostKeyFingerprint)
	}
	spec := remoteSpec{host: in.Host, port: in.Port, user: in.Username, keyID: in.SSHKeyID, password: in.Password,
		startPath: in.StartPath, hostKeys: keys.fingerprints}
	cl, err := m.dialRemote(ctx, spec)
	if err != nil {
		out["message"] = remoteErrText(err)
		writeJSON(w, http.StatusOK, out)
		return
	}
	defer cl.Close()
	dir, entries, err := runWithTimeout(ctx, cl, func() (string, []string, error) {
		dir, err := startDir(cl.sftp, in.StartPath)
		if err != nil {
			return "", nil, err
		}
		infos, err := cl.sftp.ReadDir(dir)
		if err != nil {
			return dir, nil, err
		}
		names := []string{}
		for _, fi := range infos {
			if len(names) >= 50 {
				break
			}
			n := fi.Name()
			if fi.IsDir() {
				n += "/"
			}
			names = append(names, n)
		}
		return dir, names, nil
	})
	out["path"] = dir
	if err != nil {
		out["message"] = remoteErrText(err)
		writeJSON(w, http.StatusOK, out)
		return
	}
	out["ok"] = true
	out["entries"] = entries
	writeJSON(w, http.StatusOK, out)
}

func fileHasContent(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Size() > 0
}
