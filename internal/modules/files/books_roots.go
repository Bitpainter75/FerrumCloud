package files

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Bücherordner je Konto (wie die Musikordner): welche Ordner der Ablage die Bibliothek zeigt,
// Unterordner gehören dazu. Ohne Auswahl ist die Bibliothek leer. In diesen Ordnern zählen neben
// den E-Books auch PDF-Dateien als Buch. Gespeichert als JSON in settings unter
// books.roots.<Konto> mit dem Anlagezeitpunkt des Kontos: eine wiederverwendete Kontonummer erbt
// nichts. Lesestand und Markierungen hängen weiter an der Datei, nicht an den Ordnern.

const maxBookRoots = 50

type bookRoot struct {
	Area int64  `json:"area"`
	Path string `json:"path"`
}

type bookRootList struct {
	Owner int64      `json:"owner"`
	Roots []bookRoot `json:"roots"`
}

type bookRootView struct {
	Area int64  `json:"area"`
	Path string `json:"path"`
	OK   bool   `json:"ok"`
}

func bookRootsKey(uid int64) string { return "books.roots." + strconv.FormatInt(uid, 10) }

func (m *Module) loadBookRoots(ctx context.Context, u auth.User) ([]bookRoot, error) {
	var raw string
	err := m.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", bookRootsKey(u.ID)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return []bookRoot{}, nil
	}
	if err != nil {
		return nil, err
	}
	var l bookRootList
	if json.Unmarshal([]byte(raw), &l) != nil || l.Owner != u.CreatedAt.Unix() || l.Roots == nil {
		return []bookRoot{}, nil
	}
	return l.Roots, nil
}

func (m *Module) saveBookRoots(ctx context.Context, u auth.User, roots []bookRoot) error {
	if len(roots) == 0 {
		_, err := m.db.ExecContext(ctx, "DELETE FROM settings WHERE key = ?", bookRootsKey(u.ID))
		return err
	}
	b, err := json.Marshal(bookRootList{Owner: u.CreatedAt.Unix(), Roots: roots})
	if err != nil {
		return err
	}
	_, err = m.db.ExecContext(ctx, `INSERT INTO settings(key, value) VALUES(?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, bookRootsKey(u.ID), string(b))
	return err
}

// activeBookRoots sind die Ordner, die es gibt und die das Konto lesen darf.
func (m *Module) activeBookRoots(ctx context.Context, u auth.User) ([]bookRoot, error) {
	roots, err := m.loadBookRoots(ctx, u)
	if err != nil {
		return nil, err
	}
	out := make([]bookRoot, 0, len(roots))
	for _, r := range roots {
		if clean, err := m.ReadableDir(ctx, u, r.Area, r.Path); err == nil {
			out = append(out, bookRoot{Area: r.Area, Path: clean})
		}
	}
	return out, nil
}

func (m *Module) bookRootViews(ctx context.Context, u auth.User) ([]bookRootView, error) {
	roots, err := m.loadBookRoots(ctx, u)
	if err != nil {
		return nil, err
	}
	out := make([]bookRootView, 0, len(roots))
	for _, r := range roots {
		_, err := m.ReadableDir(ctx, u, r.Area, r.Path)
		out = append(out, bookRootView{Area: r.Area, Path: r.Path, OK: err == nil})
	}
	return out, nil
}

func (m *Module) handleBookRootsGet(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	views, err := m.bookRootViews(r.Context(), v.User)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roots": views})
}

// handleBookRootsPut ersetzt die Liste. Neue Ordner müssen lesbar sein; schon gespeicherte, die
// es nicht mehr gibt, dürfen bleiben (sie zählen nur nicht).
func (m *Module) handleBookRootsPut(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var req struct {
		Roots []bookRoot `json:"roots"`
	}
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	if len(req.Roots) > maxBookRoots {
		m.fail(w, apiError{http.StatusBadRequest, "too_many_roots"})
		return
	}
	ctx := r.Context()
	old, err := m.loadBookRoots(ctx, v.User)
	if err != nil {
		m.fail(w, err)
		return
	}
	known := map[bookRoot]bool{}
	for _, o := range old {
		known[o] = true
	}
	seen := map[bookRoot]bool{}
	roots := make([]bookRoot, 0, len(req.Roots))
	for _, rt := range req.Roots {
		rt.Path = strings.Trim(rt.Path, "/")
		if clean, err := m.ReadableDir(ctx, v.User, rt.Area, rt.Path); err == nil {
			rt.Path = clean
		} else if !known[rt] {
			m.fail(w, err)
			return
		}
		if seen[rt] {
			continue
		}
		seen[rt] = true
		roots = append(roots, rt)
	}
	if err := m.saveBookRoots(ctx, v.User, roots); err != nil {
		m.fail(w, err)
		return
	}
	views, err := m.bookRootViews(ctx, v.User)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"roots": views})
}

// bookRootsClause grenzt die Abfrage des Index auf die Ordner ein.
func bookRootsClause(roots []bookRoot) (string, []any) {
	var places []string
	var args []any
	for _, r := range roots {
		if r.Path == "" {
			places = append(places, "f.area_id = ?")
			args = append(args, r.Area)
			continue
		}
		places = append(places, `(f.area_id = ? AND f.path LIKE ? ESCAPE '\')`)
		args = append(args, r.Area, likeEscape(r.Path)+"/%")
	}
	return "(" + strings.Join(places, " OR ") + ")", args
}

// --- PDF als Buch ---

// readPDFMeta liest Titel und Autor über pdfinfo (Datei als Dateideskriptor 3 wie bei den übrigen
// Hilfsprogrammen). Titel, die nur ein Programm- oder Dateiname sind, zählen nicht; dann gilt
// der Dateiname.
func (m *Module) readPDFMeta(f *os.File) bookMeta {
	var meta bookMeta
	if m.pdfInfo == "" || !toolsSupported() {
		return meta
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.pdfInfo, "-enc", "UTF-8", toolInputPath)
	cmd.ExtraFiles = []*os.File{f}
	var out bytes.Buffer
	cmd.Stdout = &limitWriter{w: &out, n: 64 << 10}
	if cmd.Run() != nil {
		return meta
	}
	return parsePDFInfo(out.Bytes())
}

func parsePDFInfo(data []byte) bookMeta {
	var meta bookMeta
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch k {
		case "Title":
			if usefulPDFTitle(v) {
				meta.Title = v
			}
		case "Author":
			meta.Author = v
		}
	}
	return meta
}

// usefulPDFTitle verwirft Titel wie "Microsoft Word - brief.docx", "untitled" oder Dateinamen.
func usefulPDFTitle(s string) bool {
	l := strings.ToLower(strings.TrimSpace(s))
	if l == "" || l == "untitled" || l == "unbenannt" || strings.HasPrefix(l, "microsoft word - ") {
		return false
	}
	for _, ext := range []string{".doc", ".docx", ".odt", ".pdf", ".indd", ".tex", ".dvi", ".rtf", ".txt", ".qxd"} {
		if strings.HasSuffix(l, ext) {
			return false
		}
	}
	return true
}

// limitWriter schreibt höchstens n Bytes und verwirft den Rest.
type limitWriter struct {
	w *bytes.Buffer
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.n > 0 {
		k := min(len(p), l.n)
		l.w.Write(p[:k])
		l.n -= k
	}
	return len(p), nil
}
