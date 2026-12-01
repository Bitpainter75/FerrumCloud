package deploy

import (
	"context"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/pkg/sftp"
)

// Wege der rechten Hälfte der Zwei-Fenster-Ansicht, wenn sie eine Verbindung zeigt. {ref} ist
// "c<id>" (Verbindung) oder "t<id>" (Ziel von "Auf Server übertragen"). Alle Pfade auf dem
// Server sind absolut und bereinigt (cleanRemotePath), Namen ohne Schrägstrich
// (validRemoteName).

// RemoteEntry ist ein Eintrag einer Liste. Link: ein Symlink auf dem Server; IsDir sagt dann,
// ob sein Ziel ein Ordner ist.
type RemoteEntry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime"`
	Link  bool   `json:"link,omitempty"`
}

// Source ist eine wählbare Quelle für die rechte Hälfte.
type Source struct {
	Ref       string `json:"ref"`
	Kind      string `json:"kind"` // connection oder target
	Name      string `json:"name"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Username  string `json:"username"`
	StartPath string `json:"startPath"`
}

func (m *Module) remoteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /connections", m.handleConnections)
	mux.HandleFunc("POST /connections", m.handleCreateConnection)
	mux.HandleFunc("POST /connections/test", m.handleTestConnection)
	mux.HandleFunc("PUT /connections/{id}", m.handleUpdateConnection)
	mux.HandleFunc("DELETE /connections/{id}", m.handleDeleteConnection)
	mux.HandleFunc("GET /remote/sources", m.handleSources)
	mux.HandleFunc("GET /remote/{ref}/list", m.handleRemoteList)
	mux.HandleFunc("POST /remote/{ref}/mkdir", m.handleRemoteMkdir)
	mux.HandleFunc("POST /remote/{ref}/rename", m.handleRemoteRename)
	mux.HandleFunc("POST /remote/{ref}/move", m.handleRemoteMove)
	mux.HandleFunc("POST /remote/{ref}/delete", m.handleRemoteDelete)
	mux.HandleFunc("POST /remote/{ref}/conflicts", m.handleRemoteConflicts)
	mux.HandleFunc("POST /remote/{ref}/transfer", m.handleTransfer)
	mux.HandleFunc("GET /transfers/{id}", m.handleGetTransfer)
	mux.HandleFunc("POST /transfers/{id}/cancel", m.handleCancelTransfer)
}

func (m *Module) handleSources(w http.ResponseWriter, r *http.Request) {
	conns, err := m.listConnections(r.Context())
	if err != nil {
		m.fail(w, err)
		return
	}
	targets, err := m.listTargets(r.Context())
	if err != nil {
		m.fail(w, err)
		return
	}
	out := []Source{}
	for _, c := range conns {
		out = append(out, Source{Ref: connRef(c.ID), Kind: "connection", Name: c.Name, Host: c.Host, Port: c.Port,
			Username: c.Username, StartPath: c.StartPath})
	}
	for _, t := range targets {
		out = append(out, Source{Ref: targetRef(t.ID), Kind: "target", Name: t.Name, Host: t.Host, Port: t.Port,
			Username: t.Username, StartPath: t.RemotePath})
	}
	writeJSON(w, http.StatusOK, map[string]any{"sources": out})
}

// remotePathParam liest einen Pfad; leer heißt: Startordner der Quelle.
func remotePathParam(p string) (string, bool) {
	if p == "" {
		return "", true
	}
	return cleanRemotePath(p)
}

func (m *Module) handleRemoteList(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	p, ok := remotePathParam(r.URL.Query().Get("path"))
	if !ok {
		m.fail(w, badRequest("invalid_remote_path"))
		return
	}
	type listing struct {
		Path    string        `json:"path"`
		Start   string        `json:"start"`
		Name    string        `json:"name"`
		Entries []RemoteEntry `json:"entries"`
	}
	res, err := withRemote(r.Context(), m, ref, func(c *sftp.Client, spec remoteSpec) (listing, error) {
		start, err := startDir(c, spec.startPath)
		if err != nil {
			return listing{}, err
		}
		dir := p
		if dir == "" {
			dir = start
		}
		infos, err := c.ReadDir(dir)
		if err != nil {
			return listing{}, err
		}
		out := listing{Path: dir, Start: start, Name: spec.name, Entries: []RemoteEntry{}}
		links := 0
		for _, fi := range infos {
			if len(out.Entries) >= maxListEntries {
				break
			}
			e := RemoteEntry{Name: fi.Name(), IsDir: fi.IsDir(), Size: fi.Size(), Mtime: fi.ModTime().Unix()}
			if !validRemoteName(e.Name) {
				continue
			}
			if fi.Mode()&os.ModeSymlink != 0 {
				e.Link = true
				e.Size = 0
				// Ziel nachsehen, höchstens 200 je Liste.
				if links < 200 {
					links++
					if st, err := c.Stat(rjoin(dir, e.Name)); err == nil {
						e.IsDir = st.IsDir()
						if !e.IsDir {
							e.Size = st.Size()
						}
					}
				}
			}
			if e.IsDir {
				e.Size = 0
			}
			out.Entries = append(out.Entries, e)
		}
		return out, nil
	})
	if err != nil {
		m.fail(w, remoteFail(err))
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type remoteNameReq struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

func (m *Module) handleRemoteMkdir(w http.ResponseWriter, r *http.Request) {
	var req remoteNameReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	dir, ok := cleanRemotePath(req.Path)
	if !ok || !validRemoteName(req.Name) {
		m.fail(w, badRequest("invalid_name"))
		return
	}
	target := rjoin(dir, req.Name)
	_, err := withRemote(r.Context(), m, r.PathValue("ref"), func(c *sftp.Client, _ remoteSpec) (struct{}, error) {
		if _, err := c.Lstat(target); err == nil {
			return struct{}{}, fs.ErrExist
		}
		return struct{}{}, c.Mkdir(target)
	})
	if err != nil {
		m.fail(w, remoteFail(err))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"path": target})
}

// handleRemoteRename benennt einen Eintrag in seinem Ordner um; ein belegter Name ergibt exists.
func (m *Module) handleRemoteRename(w http.ResponseWriter, r *http.Request) {
	var req remoteNameReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	from, ok := cleanRemotePath(req.Path)
	if !ok || from == "/" || !validRemoteName(req.Name) {
		m.fail(w, badRequest("invalid_name"))
		return
	}
	to := rjoin(rparent(from), req.Name)
	_, err := withRemote(r.Context(), m, r.PathValue("ref"), func(c *sftp.Client, _ remoteSpec) (struct{}, error) {
		return struct{}{}, remoteRename(c, from, to)
	})
	if err != nil {
		m.fail(w, remoteFail(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": to})
}

// remoteRename benennt um, ohne etwas zu überschreiben. Nur Groß- und Kleinschreibung zu
// ändern geht, wenn der Server dabei denselben Eintrag meldet.
func remoteRename(c *sftp.Client, from, to string) error {
	if from == to {
		return nil
	}
	if _, err := c.Lstat(to); err == nil && !strings.EqualFold(from, to) {
		return fs.ErrExist
	}
	return c.Rename(from, to)
}

type remoteMoveReq struct {
	Paths []string `json:"paths"`
	To    string   `json:"to"`
	// Background: im Hintergrund mit Fortschritt (remoteops.go).
	Background bool `json:"background,omitempty"`
}

type itemError struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// handleRemoteMove verschiebt Einträge in einen anderen Ordner desselben Servers (Ziehen
// innerhalb der Hälfte). Belegte Namen scheitern einzeln mit exists.
func (m *Module) handleRemoteMove(w http.ResponseWriter, r *http.Request) {
	var req remoteMoveReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	to, ok := cleanRemotePath(req.To)
	if !ok || len(req.Paths) == 0 || len(req.Paths) > 1000 {
		m.fail(w, badRequest("invalid_remote_path"))
		return
	}
	paths, ok := cleanRemotePaths(req.Paths)
	if !ok {
		m.fail(w, badRequest("invalid_remote_path"))
		return
	}
	if req.Background {
		m.startRemoteOp(w, r, transferReq{Direction: dirRemoteMove, Paths: paths, RemoteDir: to})
		return
	}
	errs, err := withRemote(r.Context(), m, r.PathValue("ref"), func(c *sftp.Client, _ remoteSpec) ([]itemError, error) {
		out := []itemError{}
		for _, p := range paths {
			if p == to || strings.HasPrefix(to+"/", p+"/") {
				out = append(out, itemError{p, "invalid_target"})
				continue
			}
			if err := remoteRename(c, p, rjoin(to, path.Base(p))); err != nil {
				if isConnLost(err) {
					return out, err
				}
				out = append(out, itemError{p, remoteFail(err).(apiError).code})
			}
		}
		return out, nil
	})
	if err != nil {
		m.fail(w, remoteFail(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"errors": errs})
}

func cleanRemotePaths(list []string) ([]string, bool) {
	out := make([]string, 0, len(list))
	for _, p := range list {
		c, ok := cleanRemotePath(p)
		if !ok || c == "/" {
			return nil, false
		}
		out = append(out, c)
	}
	return out, true
}

// handleRemoteDelete löscht Dateien und Ordner (samt Inhalt) auf dem Server. Einen Papierkorb
// gibt es dort nicht; die Oberfläche fragt vorher. Die Wurzel "/" ist nie erlaubt.
func (m *Module) handleRemoteDelete(w http.ResponseWriter, r *http.Request) {
	var req remoteMoveReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	paths, ok := cleanRemotePaths(req.Paths)
	if !ok || len(paths) == 0 || len(paths) > 1000 {
		m.fail(w, badRequest("invalid_remote_path"))
		return
	}
	if req.Background {
		m.startRemoteOp(w, r, transferReq{Direction: dirDelete, Paths: paths})
		return
	}
	errs, err := withRemote(r.Context(), m, r.PathValue("ref"), func(c *sftp.Client, _ remoteSpec) ([]itemError, error) {
		out := []itemError{}
		for _, p := range paths {
			if err := removeRemote(c, p); err != nil {
				if isConnLost(err) {
					return out, err
				}
				out = append(out, itemError{p, remoteFail(err).(apiError).code})
			}
		}
		return out, nil
	})
	if err != nil {
		m.fail(w, remoteFail(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"errors": errs})
}

// removeRemote löscht eine Datei, einen Symlink (nicht sein Ziel) oder einen Ordner samt Inhalt.
// Symlinks in Ordnern werden als Eintrag gelöscht, nie verfolgt.
func removeRemote(c *sftp.Client, p string) error {
	return removeRemoteCtx(context.Background(), c, p, func(string) {})
}

// conflictSide und remoteConflict haben die Form der Konflikte der Ablage (/m/files/conflicts),
// damit die Oberfläche denselben Dialog nutzt.
type conflictSide struct {
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
	IsDir    bool   `json:"isDir"`
	Remote   bool   `json:"remote,omitempty"`
}

type remoteConflict struct {
	Key        string       `json:"key"`
	Name       string       `json:"name"`
	Existing   conflictSide `json:"existing"`
	Incoming   conflictSide `json:"incoming"`
	Suggestion string       `json:"suggestion"`
}

type conflictsReq struct {
	Dir   string `json:"dir"`
	Items []struct {
		Key      string `json:"key"`
		Name     string `json:"name"`
		Size     int64  `json:"size"`
		Modified int64  `json:"modified"`
		IsDir    bool   `json:"isDir"`
	} `json:"items"`
}

// handleRemoteConflicts nennt die Namen, die im Ordner dir auf dem Server schon belegt sind,
// mit einem freien Namen als Vorschlag (vor dem Hochladen aus der Ablage).
func (m *Module) handleRemoteConflicts(w http.ResponseWriter, r *http.Request) {
	var req conflictsReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	dir, ok := cleanRemotePath(req.Dir)
	if !ok || len(req.Items) > 5000 {
		m.fail(w, badRequest("invalid_remote_path"))
		return
	}
	out, err := withRemote(r.Context(), m, r.PathValue("ref"), func(c *sftp.Client, _ remoteSpec) ([]remoteConflict, error) {
		infos, err := c.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		have := map[string]os.FileInfo{}
		for _, fi := range infos {
			have[fi.Name()] = fi
		}
		taken := func(n string) bool { _, ok := have[n]; return ok }
		out := []remoteConflict{}
		for _, it := range req.Items {
			fi, ok := have[it.Name]
			if !ok || !validRemoteName(it.Name) {
				continue
			}
			ex := conflictSide{Name: it.Name, Modified: fi.ModTime().Unix(), IsDir: fi.IsDir(), Remote: true}
			if !fi.IsDir() {
				ex.Size = fi.Size()
			}
			in := conflictSide{Name: it.Name, Size: it.Size, Modified: it.Modified, IsDir: it.IsDir}
			out = append(out, remoteConflict{Key: it.Key, Name: it.Name, Existing: ex, Incoming: in,
				Suggestion: uniqueRemoteName(it.Name, taken)})
		}
		return out, nil
	})
	if err != nil {
		m.fail(w, remoteFail(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"conflicts": out})
}

// uniqueRemoteName ist der nächste freie Name nach dem Muster der Ablage (uniqueName dort):
// "Name (2).ext".
func uniqueRemoteName(name string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	base, ext := name, ""
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		base, ext = name[:i], name[i:]
	}
	for n := 2; n < 1000000; n++ {
		c := base + " (" + strconv.Itoa(n) + ")" + ext
		if !taken(c) {
			return c
		}
	}
	return name
}
