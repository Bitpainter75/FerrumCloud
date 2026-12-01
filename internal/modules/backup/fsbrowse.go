package backup

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Ordnerwahl auf dem Server: Administratoren wählen Quellen, lokale Repositorys und
// Serverordner der Ablage, ohne den Pfad tippen zu müssen. Gelistet werden nur Namen von
// Ordnern, nie Dateien oder Inhalte. Symlinks werden gezeigt und markiert, aber nie betreten.

// Grenzen der Ordnerwahl.
const (
	fsMaxEntries = 2000   // Ordner je Antwort
	fsMaxScanned = 200000 // gelesene Einträge je Ordner (Ordner mit sehr vielen Dateien)
	fsMaxPath    = 4096
)

// fsSystemDirs sind Pseudo-Dateisysteme und Laufzeitordner; sie werden markiert und nie gelistet.
var fsSystemDirs = []string{"/proc", "/sys", "/dev", "/run"}

// FolderRoot ist ein Einstieg der Ordnerwahl (Datenverzeichnis, Serverordner der Ablage).
type FolderRoot struct {
	Kind string `json:"kind"` // data, area, nas, root
	Name string `json:"name,omitempty"`
	Path string `json:"path"`
}

type fsEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Symlink bool   `json:"symlink,omitempty"`
	System  bool   `json:"system,omitempty"`
}

type fsListing struct {
	Path      string       `json:"path"`
	Parent    string       `json:"parent"`
	Roots     []FolderRoot `json:"roots"`
	Entries   []fsEntry    `json:"entries"`
	Truncated bool         `json:"truncated,omitempty"`
	// Error: der Ordner selbst ist da, sein Inhalt aber nicht lesbar (fs_unreadable).
	Error string `json:"error,omitempty"`
}

// SetFolderRoots nennt die Serverordner der Ablage (Bereiche vom Typ mount) für die Ordnerwahl.
func (m *Module) SetFolderRoots(f func(ctx context.Context) []FolderRoot) { m.folderRoots = f }

// cleanServerPath bereinigt einen absoluten Pfad. Leer heißt "/".
func cleanServerPath(p string) (string, error) {
	if p == "" {
		return "/", nil
	}
	if len(p) > fsMaxPath || strings.ContainsRune(p, 0) || !strings.HasPrefix(p, "/") {
		return "", badRequest("invalid_path")
	}
	return filepath.Clean(p), nil
}

// isSystemDir: der Pfad ist eines der Pseudo-Dateisysteme oder liegt darunter.
func isSystemDir(p string) bool {
	for _, s := range fsSystemDirs {
		if p == s || strings.HasPrefix(p, s+"/") {
			return true
		}
	}
	return false
}

// fsRoots sammelt die Einstiege: Datenverzeichnis, Serverordner der Ablage, /nas, "/".
func (m *Module) fsRoots(ctx context.Context) []FolderRoot {
	out := []FolderRoot{{Kind: "data", Path: filepath.Dir(m.dir)}}
	if m.folderRoots != nil {
		out = append(out, m.folderRoots(ctx)...)
	}
	if st, err := os.Lstat("/nas"); err == nil && st.IsDir() {
		out = append(out, FolderRoot{Kind: "nas", Path: "/nas"})
	}
	out = append(out, FolderRoot{Kind: "root", Path: "/"})
	seen := map[string]bool{}
	res := out[:0]
	for _, r := range out {
		if r.Path == "" || seen[r.Path] {
			continue
		}
		seen[r.Path] = true
		res = append(res, r)
	}
	return res
}

// listServerDir listet die Unterordner eines Ordners auf dem Server.
func (m *Module) listServerDir(ctx context.Context, raw string) (*fsListing, error) {
	p, err := cleanServerPath(raw)
	if err != nil {
		return nil, err
	}
	if isSystemDir(p) {
		return nil, badRequest("fs_system")
	}
	st, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, errNotFound
	case errors.Is(err, fs.ErrPermission):
		return nil, apiError{status: http.StatusForbidden, code: "fs_unreadable"}
	case err != nil:
		return nil, err
	}
	if st.Mode()&fs.ModeSymlink != 0 {
		return nil, badRequest("fs_symlink")
	}
	if !st.IsDir() {
		return nil, badRequest("not_a_directory")
	}
	out := &fsListing{Path: p, Roots: m.fsRoots(ctx), Entries: []fsEntry{}}
	if p != "/" {
		out.Parent = filepath.Dir(p)
	}
	f, err := os.Open(p)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			out.Error = "fs_unreadable"
			return out, nil
		}
		return nil, err
	}
	defer f.Close()
	scanned := 0
	for scanned < fsMaxScanned && len(out.Entries) <= fsMaxEntries {
		batch, err := f.ReadDir(512)
		for _, d := range batch {
			scanned++
			e, ok := fsEntryOf(p, d)
			if ok {
				out.Entries = append(out.Entries, e)
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				if errors.Is(err, fs.ErrPermission) {
					out.Error = "fs_unreadable"
				} else {
					return nil, err
				}
			}
			break
		}
	}
	if scanned >= fsMaxScanned {
		out.Truncated = true
	}
	sort.Slice(out.Entries, func(i, j int) bool { return naturalLess(out.Entries[i].Name, out.Entries[j].Name) })
	if len(out.Entries) > fsMaxEntries {
		out.Entries = out.Entries[:fsMaxEntries]
		out.Truncated = true
	}
	return out, nil
}

// fsEntryOf nimmt Ordner und Symlinks auf Ordner auf; Dateien fallen weg. Der Typ kommt aus dem
// Verzeichniseintrag (wie Lstat), einem Symlink wird nur für die Frage "zeigt er auf einen
// Ordner" gefolgt.
func fsEntryOf(dir string, d fs.DirEntry) (fsEntry, bool) {
	full := filepath.Join(dir, d.Name())
	e := fsEntry{Name: d.Name(), Path: full, System: isSystemDir(full)}
	t := d.Type()
	switch {
	case t.IsDir():
		return e, true
	case t&fs.ModeSymlink != 0:
		st, err := os.Stat(full)
		if err != nil || !st.IsDir() {
			return e, false
		}
		e.Symlink = true
		return e, true
	}
	return e, false
}

// naturalLess vergleicht Namen mit Zahlen nach ihrem Wert ("2" vor "10").
func naturalLess(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	x, y := la, lb
	for x != "" && y != "" {
		ca, cb := x[0], y[0]
		if isDigit(ca) && isDigit(cb) {
			na, ra := leadingDigits(x)
			nb, rb := leadingDigits(y)
			ia := strings.TrimLeft(na, "0")
			ib := strings.TrimLeft(nb, "0")
			if len(ia) != len(ib) {
				return len(ia) < len(ib)
			}
			if ia != ib {
				return ia < ib
			}
			x, y = ra, rb
			continue
		}
		if ca != cb {
			return ca < cb
		}
		x, y = x[1:], y[1:]
	}
	if len(x) != len(y) {
		return len(x) < len(y)
	}
	return a < b
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func leadingDigits(s string) (string, string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

// handleFSList: GET /fs/list?path= (nur Administratoren, geprüft in Routes).
func (m *Module) handleFSList(w http.ResponseWriter, r *http.Request) {
	out, err := m.listServerDir(r.Context(), r.URL.Query().Get("path"))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
