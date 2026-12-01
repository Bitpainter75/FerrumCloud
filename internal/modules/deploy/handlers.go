package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

func (m *Module) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /targets", m.handleTargets)
	mux.HandleFunc("POST /targets", m.handleCreate)
	mux.HandleFunc("POST /targets/test", m.handleTest)
	mux.HandleFunc("PUT /targets/{id}", m.handleUpdate)
	mux.HandleFunc("DELETE /targets/{id}", m.handleDelete)
	mux.HandleFunc("POST /targets/{id}/preview", m.handlePreview)
	mux.HandleFunc("POST /targets/{id}/run", m.handleRun)
	mux.HandleFunc("GET /targets/{id}/runs", m.handleRuns)
	mux.HandleFunc("GET /runs/{id}", m.handleGetRun)
	mux.HandleFunc("POST /runs/{id}/cancel", m.handleCancel)
	m.remoteRoutes(mux)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// fail schreibt einen Fehler. Unbekannte Fehler werden protokolliert und als "internal"
// gemeldet.
func (m *Module) fail(w http.ResponseWriter, err error) {
	var ae apiError
	if errors.As(err, &ae) {
		body := map[string]string{"error": ae.code}
		if ae.message != "" {
			body["message"] = ae.message
		}
		writeJSON(w, ae.status, body)
		return
	}
	m.log.Error("deploy", "error", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
}

// readBody liest JSON. Unbekannte Felder sind erlaubt: die Oberfläche darf ein gelesenes Ziel
// samt Nur-Lese-Feldern zurückschicken.
func readBody(w http.ResponseWriter, r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		return badRequest("bad_request")
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errNotFound
	}
	return id, nil
}

func (m *Module) handleTargets(w http.ResponseWriter, r *http.Request) {
	list, err := m.listTargets(r.Context())
	if err != nil {
		m.fail(w, err)
		return
	}
	v := m.rcloneVersion(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"targets": list, "rcloneFound": v != "", "rcloneVersion": v})
}

// checkKey prüft, ob es den gewählten SSH-Schlüssel gibt.
func (m *Module) checkKey(ctx context.Context, id int64) error {
	if m.keys == nil {
		return errNoKeys
	}
	ok, err := m.keys.SSHKeyExists(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return badRequest("invalid_ssh_key")
	}
	return nil
}

// checkSource prüft, ob das Konto den Ordner lesen darf und ob es ihn gibt.
func (m *Module) checkSource(ctx context.Context, u auth.User, in targetInput) error {
	if m.folders == nil {
		return badRequest("invalid_source")
	}
	if _, err := m.folders.AbsDirFor(ctx, u, in.AreaID, in.Path); err != nil {
		if m.folderError != nil {
			if _, _, ok := m.folderError(err); ok {
				return badRequest("invalid_source")
			}
		}
		if errors.Is(err, os.ErrNotExist) {
			return badRequest("invalid_source")
		}
		return err
	}
	return nil
}

// confirmHostKey holt die Host-Schlüssel erneut und prüft, ob der bestätigte Fingerabdruck
// darunter ist. Ohne Bestätigung wird nichts gespeichert.
func (m *Module) confirmHostKey(ctx context.Context, in targetInput) (hostKeys, error) {
	if in.HostKeyFingerprint == "" {
		return hostKeys{}, badRequest("host_key_unconfirmed")
	}
	keys, err := m.scanHostKeys(ctx, in.Host, in.Port)
	if err != nil {
		return keys, err
	}
	if !keys.has(in.HostKeyFingerprint) {
		return keys, apiError{status: http.StatusConflict, code: "host_key_changed", message: keys.preferred}
	}
	return keys, nil
}

func (m *Module) readInput(w http.ResponseWriter, r *http.Request) (targetInput, auth.User, error) {
	var in targetInput
	u, ok := auth.UserFrom(r.Context())
	if !ok {
		return in, u, errForbidden
	}
	if err := readBody(w, r, &in); err != nil {
		return in, u, err
	}
	if err := in.normalize(false); err != nil {
		return in, u, err
	}
	if err := m.checkKey(r.Context(), in.SSHKeyID); err != nil {
		return in, u, err
	}
	if err := m.checkSource(r.Context(), u, in); err != nil {
		return in, u, err
	}
	return in, u, nil
}

func (m *Module) handleCreate(w http.ResponseWriter, r *http.Request) {
	in, u, err := m.readInput(w, r)
	if err != nil {
		m.fail(w, err)
		return
	}
	keys, err := m.confirmHostKey(r.Context(), in)
	if err != nil {
		m.fail(w, err)
		return
	}
	id, err := m.insertTarget(r.Context(), in, u.ID, in.HostKeyFingerprint)
	if err != nil {
		m.fail(w, err)
		return
	}
	if err := m.writeKnownHosts(id, keys); err != nil {
		m.db.ExecContext(context.Background(), "DELETE FROM deploy_targets WHERE id = ?", id)
		m.fail(w, err)
		return
	}
	t, err := m.getTarget(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// handleUpdate ändert ein Ziel. Neue Host-Schlüssel braucht es, wenn sich Rechner oder Port
// ändern, wenn noch keine gespeichert sind, oder wenn ein anderer Fingerabdruck bestätigt wird
// (der Server hat einen neuen Schlüssel). Sonst bleiben die gespeicherten.
func (m *Module) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	old, err := m.getTarget(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	if old.RunID != 0 {
		m.fail(w, errRunning)
		return
	}
	in, u, err := m.readInput(w, r)
	if err != nil {
		m.fail(w, err)
		return
	}
	fp := old.HostKeyFingerprint
	needKeys := in.Host != old.Host || in.Port != old.Port || !m.hasKnownHosts(id) ||
		(in.HostKeyFingerprint != "" && in.HostKeyFingerprint != old.HostKeyFingerprint)
	if needKeys {
		keys, err := m.confirmHostKey(r.Context(), in)
		if err != nil {
			m.fail(w, err)
			return
		}
		if err := m.writeKnownHosts(id, keys); err != nil {
			m.fail(w, err)
			return
		}
		fp = in.HostKeyFingerprint
	}
	if err := m.updateTarget(r.Context(), id, in, old, u.ID, fp); err != nil {
		m.fail(w, err)
		return
	}
	m.pool.drop(targetRef(id))
	t, err := m.getTarget(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (m *Module) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	t, err := m.getTarget(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	if t.RunID != 0 {
		m.fail(w, errRunning)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), "DELETE FROM deploy_targets WHERE id = ?", id); err != nil {
		m.fail(w, err)
		return
	}
	os.Remove(m.knownHostsFor(id))
	m.pool.drop(targetRef(id))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleTest prüft eine Verbindung, ohne etwas zu speichern: Host-Schlüssel holen, dann den
// Zielordner eine Ebene tief auflisten (mit genau diesen Host-Schlüsseln).
func (m *Module) handleTest(w http.ResponseWriter, r *http.Request) {
	var in targetInput
	if err := readBody(w, r, &in); err != nil {
		m.fail(w, err)
		return
	}
	if err := in.normalize(true); err != nil {
		m.fail(w, err)
		return
	}
	if err := m.checkKey(r.Context(), in.SSHKeyID); err != nil {
		m.fail(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), testTimeout)
	defer cancel()
	out := map[string]any{"ok": false, "message": "", "fingerprint": "", "fingerprints": []string{},
		"storedFingerprint": "", "changed": false, "missing": false, "entries": []string{}}
	keys, err := m.scanHostKeys(ctx, in.Host, in.Port)
	if err != nil {
		out["message"] = err.Error()
		writeJSON(w, http.StatusOK, out)
		return
	}
	out["fingerprint"] = keys.preferred
	out["fingerprints"] = keys.fingerprints
	if in.TargetID > 0 {
		if t, err := m.getTarget(ctx, in.TargetID); err == nil && t.Host == in.Host && t.Port == in.Port && t.HostKeyFingerprint != "" {
			out["storedFingerprint"] = t.HostKeyFingerprint
			out["changed"] = !keys.has(t.HostKeyFingerprint)
		}
	}
	key, err := m.keys.SSHPrivateKey(ctx, in.SSHKeyID)
	if err != nil {
		m.fail(w, badRequest("invalid_ssh_key"))
		return
	}
	keyFile, cleanupKey, err := m.writeKeyFile(key)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer cleanupKey()
	kh, err := os.CreateTemp(filepath.Dir(keyFile), "known_hosts-*")
	if err != nil {
		m.fail(w, err)
		return
	}
	khName := kh.Name()
	defer os.Remove(khName)
	kh.WriteString(strings.Join(keys.lines, "\n") + "\n")
	kh.Close()
	c := conn{host: in.Host, port: in.Port, user: in.Username, remotePath: in.RemotePath, keyFile: keyFile, knownHosts: khName}
	res, err := m.rclone(ctx, rcloneOpts{timeout: testTimeout}, lsfArgs(c)...)
	switch {
	case err != nil:
		out["message"] = errText(err)
	case res.rc == 3:
		// Rückgabewert 3 heißt bei rclone "Ordner nicht gefunden": die Verbindung steht, den
		// Zielordner legt die erste Übertragung an (copy und sync tun das selbst).
		out["ok"] = true
		out["missing"] = true
	case res.rc != 0:
		out["message"] = res.message()
	default:
		out["ok"] = true
		entries := []string{}
		for _, l := range strings.Split(strings.TrimSpace(string(res.stdout)), "\n") {
			if l = strings.TrimSpace(l); l != "" && len(entries) < 50 {
				entries = append(entries, l)
			}
		}
		out["entries"] = entries
	}
	writeJSON(w, http.StatusOK, out)
}

func (m *Module) handlePreview(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	runID, err := m.runPreview(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	run, err := m.getRun(r.Context(), runID)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (m *Module) handleRun(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	runID, err := m.startSync(id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]int64{"runId": runID})
}

func (m *Module) handleRuns(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.getTarget(r.Context(), id); err != nil {
		m.fail(w, err)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	runs, err := m.listRuns(r.Context(), id, limit)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, runs)
}

func (m *Module) handleGetRun(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	run, err := m.getRun(r.Context(), id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, run)
}

func (m *Module) handleCancel(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		err = m.cancelRun(id)
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
