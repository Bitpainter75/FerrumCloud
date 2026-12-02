package files

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Öffentliche Wege einer veröffentlichten Seite unter /api/p/files/site/<slug>. Gezeigt wird
// nur, was zur Seite gehört: Markdown-Dateien im Ordner ohne Entwürfe und ohne Teile, deren Name
// mit "." oder "_" beginnt, und der Ordner "assets" nur als Quelle für eingebundene Dateien. Der
// Seitenbaum folgt der Reihenfolge des Wikis (.order.json, sonst Titel von A bis Z), damit die
// veröffentlichte Seite genauso aussieht wie die Wiki-Ansicht der App.

const (
	maxSitePages     = 2000
	maxSiteListBytes = 1 << 20 // gelesen je Seite für Baum und Liste
	maxSitePageBytes = 5 << 20 // gelesen für eine angezeigte Seite
)

// siteLocked meldet eine Seite, die erst nach Kennwort oder Anmeldung lesbar ist. Der Titel geht
// mit, damit die Oberfläche das Kennwortfeld beschriften kann.
type siteLocked struct {
	code  string
	title string
}

func (e siteLocked) Error() string { return e.code }

func (m *Module) failSite(w http.ResponseWriter, err error) {
	var l siteLocked
	if errors.As(err, &l) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": l.code, "title": l.title})
		return
	}
	m.fail(w, err)
}

func (s site) displayTitle() string {
	if s.Title != "" {
		return s.Title
	}
	return lastSegment(s.Path)
}

// openSiteBase prüft die Seite ohne Sichtbarkeit: es gibt sie, der Ordner ist da, und der
// Besitzer darf ihn noch lesen. userRead sagt, ob ein angemeldetes Konto den Ordner selbst lesen
// darf.
func (m *Module) openSiteBase(r *http.Request) (s site, a Area, userRead bool, err error) {
	s, err = m.siteBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		return site{}, Area{}, false, errNotFound
	}
	a, err = m.areas.Get(r.Context(), s.AreaID)
	if err != nil {
		return site{}, Area{}, false, errNotFound
	}
	owner, err := auth.NewUsers(m.db).ByID(r.Context(), s.ownerID)
	if err != nil {
		return site{}, Area{}, false, errNotFound
	}
	// Veröffentlichen gehört zum Wiki; ist es (oder die Ablage) für den Besitzer aus, gilt die
	// Seite wie bei verlorenem Leserecht als weg.
	if !owner.SectionOn(auth.SectionWiki) {
		return site{}, Area{}, false, errNotFound
	}
	ov, err := m.access.ViewerFor(r.Context(), owner)
	if err != nil {
		return site{}, Area{}, false, err
	}
	if ov.Level(a, s.Path) < Read || m.noSymlink(a, s.Path) != nil {
		return site{}, Area{}, false, errNotFound
	}
	if u, ok := auth.UserFrom(r.Context()); ok {
		uv, err := m.access.ViewerFor(r.Context(), u)
		if err != nil {
			return site{}, Area{}, false, err
		}
		userRead = uv.Level(a, s.Path) >= Read
	}
	return s, a, userRead, nil
}

// openSite prüft zusätzlich die Sichtbarkeit. Ein angemeldetes Konto mit Leserecht auf den Ordner
// liest auch eine Seite mit Kennwort ohne Kennwort: es sieht die Dateien ohnehin in der Ablage.
func (m *Module) openSite(r *http.Request) (site, Area, error) {
	s, a, userRead, err := m.openSiteBase(r)
	if err != nil {
		return site{}, Area{}, err
	}
	switch s.Visibility {
	case siteVisAccounts:
		if _, ok := auth.UserFrom(r.Context()); !ok {
			return site{}, Area{}, siteLocked{"login_required", s.displayTitle()}
		}
		if !userRead {
			return site{}, Area{}, errNotFound
		}
	case siteVisPassword:
		if !userRead && !m.isUnlocked(r, s.lock()) {
			return site{}, Area{}, siteLocked{"password_required", s.displayTitle()}
		}
	}
	return s, a, nil
}

// sitePage ist eine veröffentlichte Markdown-Seite. File ist der Pfad der Datei relativ zum
// Ordner der Seite, Path die Adresse ohne Endung (die Seite eines Ordners hat dessen Pfad, die
// Startseite ""), Dir der Ordner der Datei (für relative Bilder und Links).
type sitePage struct {
	File     string
	Path     string
	Dir      string
	Title    string
	Date     string
	Tags     []string
	sortName string
	isIndex  bool
	indexRk  int // 0 Datei, 1 index.md, 2 README.md: bei gleicher Adresse gewinnt der kleinere

	// Reihenfolge aus .order.json (wie in der Wiki-Ansicht): Stelle der Seite in ihrem Ordner
	// bzw. bei index.md die Stelle des Ordners in seinem Elternordner. ranks hält dasselbe für
	// Ordner ohne eigene Seite; alle Seiten teilen dieselbe Tabelle.
	rank   int
	ranked bool
	ranks  map[string]int
}

func isMarkdownName(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return ext == ".md" || ext == ".markdown"
}

// collectPages liest alle veröffentlichten Seiten eines Ordners. Teile mit "." oder "_" am
// Anfang, der Ordner "assets", der interne Ordner, Symlinks und Seiten mit draft fallen weg.
// Belegen zwei Dateien dieselbe Adresse (etwa "Kapitel.md" und "Kapitel/index.md"), gewinnt die
// gewöhnliche Datei vor index.md vor README.md.
func (m *Module) collectPages(root *os.Root, sitePath string) ([]sitePage, error) {
	byPath := map[string]sitePage{}
	count := 0
	orders := map[string]orderFile{}
	orderOf := func(dir string) orderFile {
		of, ok := orders[dir]
		if !ok {
			of = readOrder(root, dir)
			orders[dir] = of
		}
		return of
	}
	ranks := map[string]int{}
	err := fs.WalkDir(root.FS(), sitePath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if p == sitePath {
			return nil
		}
		name := d.Name()
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || strings.EqualFold(name, "assets") || isHiddenName(name) {
				return fs.SkipDir
			}
			// Stelle des Ordners in seinem Elternordner; die leafwiki_id steht in seiner index.md.
			_, id := pageHead(root, join(p, "index.md"))
			if r, ok := orderOf(parentOf(p)).rank(name, id); ok {
				ranks[strings.TrimPrefix(p, sitePath+"/")] = r
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || !isMarkdownName(name) {
			return nil
		}
		if count >= maxSitePages {
			return fs.SkipAll
		}
		count++
		info, err := d.Info()
		if err != nil {
			return nil
		}
		f, err := root.Open(p)
		if err != nil {
			return nil
		}
		data, _ := io.ReadAll(io.LimitReader(f, maxSiteListBytes))
		f.Close()
		fm, body := parseFrontMatter(string(data))
		if fm.Draft {
			return nil
		}
		rel := strings.TrimPrefix(p, sitePath+"/")
		base := strings.TrimSuffix(name, path.Ext(name))
		pg := sitePage{File: rel, Dir: parentOf(rel), Date: fm.Date, Tags: fm.Tags, sortName: name}
		switch strings.ToLower(base) {
		case "index":
			pg.isIndex, pg.indexRk = true, 1
		case "readme":
			pg.isIndex, pg.indexRk = true, 2
		}
		if pg.isIndex {
			pg.Path = pg.Dir
		} else {
			pg.Path = join(pg.Dir, base)
		}
		pg.Title = fm.Title
		if pg.Title == "" {
			pg.Title = fm.LeafWikiTitle
		}
		if pg.Title == "" {
			pg.Title = firstHeading(body)
		}
		if !pg.isIndex {
			pg.rank, pg.ranked = orderOf(parentOf(p)).rank(name, fm.LeafWikiID)
		}
		pg.ranks = ranks
		if pg.Title == "" {
			if pg.isIndex && pg.Dir != "" {
				pg.Title = lastSegment(pg.Dir)
			} else {
				pg.Title = base
			}
		}
		if pg.Date == "" {
			pg.Date = info.ModTime().Format("2006-01-02")
		}
		if pg.Tags == nil {
			pg.Tags = []string{}
		}
		if old, ok := byPath[pg.Path]; !ok || pg.indexRk < old.indexRk {
			byPath[pg.Path] = pg
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]sitePage, 0, len(byPath))
	for _, pg := range byPath {
		out = append(out, pg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// navNode ist ein Eintrag im Seitenbaum. Path ist nil für Ordner ohne eigene Seite. File ist die
// Markdown-Datei relativ zum Ordner der Seite (leer ohne eigene Seite); die Oberfläche braucht sie,
// um absolute Ziele aus LeafWiki ("/kapitel/seite") wie die Wiki-Ansicht aufzulösen.
type navNode struct {
	Title    string     `json:"title"`
	Path     *string    `json:"path"`
	File     string     `json:"file,omitempty"`
	Children []*navNode `json:"children"`

	sortName string
	rank     int
	ranked   bool
}

func strPtr(s string) *string { return &s }

// buildNav baut den Seitenbaum einer Dokumentation. Die Startseite (index.md oder README.md der
// Wurzel) steht vorn; Ordner werden zu Kapiteln mit ihrer eigenen Seite, falls es eine gibt.
func buildNav(pages []sitePage) []*navNode {
	root := &navNode{Children: []*navNode{}}
	folders := map[string]*navNode{"": root}
	var ranks map[string]int
	if len(pages) > 0 {
		ranks = pages[0].ranks
	}
	var start *navNode
	var folder func(dir string) *navNode
	folder = func(dir string) *navNode {
		if n, ok := folders[dir]; ok {
			return n
		}
		parent := folder(parentOf(dir))
		n := &navNode{Title: lastSegment(dir), Children: []*navNode{}, sortName: lastSegment(dir)}
		n.rank, n.ranked = ranks[dir]
		parent.Children = append(parent.Children, n)
		folders[dir] = n
		return n
	}
	for _, pg := range pages {
		switch {
		case pg.isIndex && pg.Path == "":
			start = &navNode{Title: pg.Title, Path: strPtr(""), File: pg.File, Children: []*navNode{}}
		case pg.isIndex:
			n := folder(pg.Path)
			n.Title, n.Path, n.File = pg.Title, strPtr(pg.Path), pg.File
		default:
			parent := folder(pg.Dir)
			parent.Children = append(parent.Children, &navNode{Title: pg.Title, Path: strPtr(pg.Path), File: pg.File,
				Children: []*navNode{}, sortName: pg.sortName, rank: pg.rank, ranked: pg.ranked})
		}
	}
	var sortTree func(n *navNode)
	sortTree = func(n *navNode) {
		sort.SliceStable(n.Children, func(i, j int) bool {
			a, b := n.Children[i], n.Children[j]
			// Wie sortWikiNodes in der Wiki-Ansicht: zuerst die Reihenfolge aus .order.json
			// (von Hand im Wiki gesetzt), dann der Titel von A bis Z, dann der Name.
			if a.ranked != b.ranked {
				return a.ranked
			}
			if a.ranked && a.rank != b.rank {
				return a.rank < b.rank
			}
			ta, tb := strings.ToLower(a.Title), strings.ToLower(b.Title)
			if ta != tb {
				return naturalLess(ta, tb)
			}
			return a.sortName < b.sortName
		})
		for _, c := range n.Children {
			sortTree(c)
		}
	}
	sortTree(root)
	if start != nil {
		return append([]*navNode{start}, root.Children...)
	}
	return root.Children
}

// flattenNav gibt die Seiten in Lesereihenfolge zurück (Baum von oben nach unten).
func flattenNav(nodes []*navNode) []string {
	var out []string
	var walk func(ns []*navNode)
	walk = func(ns []*navNode) {
		for _, n := range ns {
			if n.Path != nil {
				out = append(out, *n.Path)
			}
			walk(n.Children)
		}
	}
	walk(nodes)
	return out
}

func (m *Module) loadSitePages(s site, a Area) ([]sitePage, error) {
	root, err := m.areas.Open(a)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	st, err := root.Lstat(s.Path)
	if err != nil || !st.IsDir() {
		return nil, errNotFound
	}
	return m.collectPages(root, s.Path)
}

func (m *Module) handlePublicSite(w http.ResponseWriter, r *http.Request) {
	s, a, err := m.openSite(r)
	if err != nil {
		m.failSite(w, err)
		return
	}
	pages, err := m.loadSitePages(s, a)
	if err != nil {
		m.failSite(w, err)
		return
	}
	out := map[string]any{
		"slug": s.Slug, "kind": siteKindDocs, "title": s.displayTitle(), "subtitle": s.Subtitle,
		"accent": s.Accent, "theme": s.Theme, "logo": s.Logo, "nav": buildNav(pages),
	}
	// Eigenes CSS liegt unter style.css; die Version ändert sich mit jeder Änderung der Seite.
	if s.CustomCSS != "" {
		out["css"] = s.UpdatedAt
	}
	// Angemeldet mit Leserecht auf den Ordner: zu welchem Wiki die Seite gehört und ob das Konto
	// darin schreiben darf (dann zeigt die Seite "Bearbeiten"). Ohne Anmeldung nichts davon.
	if id, canEdit, ok := m.siteWikiFor(r, a, s); ok {
		out["wikiId"], out["canEdit"] = id, canEdit
	}
	writeJSON(w, http.StatusOK, out)
}

// siteWikiFor nennt das Wiki zum Ordner einer Seite, wenn ein angemeldetes Konto den Ordner lesen
// darf und der Ordner als Wiki markiert ist.
func (m *Module) siteWikiFor(r *http.Request, a Area, s site) (int64, bool, bool) {
	u, ok := auth.UserFrom(r.Context())
	if !ok {
		return 0, false, false
	}
	v, err := m.access.ViewerFor(r.Context(), u)
	if err != nil {
		return 0, false, false
	}
	lvl := v.Level(a, s.Path)
	if lvl < Read {
		return 0, false, false
	}
	var id int64
	if err := m.db.QueryRowContext(r.Context(), "SELECT id FROM wikis WHERE area_id = ? AND path = ?", a.ID, s.Path).Scan(&id); err != nil {
		return 0, false, false
	}
	return id, lvl >= Write, true
}

func (m *Module) handlePublicSiteUnlock(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	s, _, _, err := m.openSiteBase(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	if s.Visibility != siteVisPassword {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	if err := m.tryUnlock(w, r, s.lock(), "site:"+s.Slug, req.Password); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type pageRef struct {
	Title string `json:"title"`
	Path  string `json:"path"`
}

// sitePagePath macht aus der Angabe der Oberfläche eine Adresse: ohne Schrägstriche am Rand und
// ohne Endung .md, damit auch kopierte Dateinamen funktionieren.
func sitePagePath(p string) (string, error) {
	p = strings.Trim(p, "/")
	if isMarkdownName(p) {
		p = strings.TrimSuffix(p, path.Ext(p))
		if strings.EqualFold(lastSegment(p), "index") || strings.EqualFold(lastSegment(p), "readme") {
			p = parentOf(p)
		}
	}
	return cleanRel(p)
}

func (m *Module) handlePublicSitePage(w http.ResponseWriter, r *http.Request) {
	s, a, err := m.openSite(r)
	if err != nil {
		m.failSite(w, err)
		return
	}
	want, err := sitePagePath(r.URL.Query().Get("path"))
	if err != nil {
		m.fail(w, errNotFound)
		return
	}
	pages, err := m.loadSitePages(s, a)
	if err != nil {
		m.failSite(w, err)
		return
	}
	byPath := map[string]sitePage{}
	for _, pg := range pages {
		byPath[pg.Path] = pg
	}

	// Lesereihenfolge für vor und zurück: der Baum von oben nach unten.
	order := flattenNav(buildNav(pages))
	pg, ok := byPath[want]
	if !ok && want == "" && len(order) > 0 {
		pg, ok = byPath[order[0]]
	}
	if !ok {
		m.fail(w, errNotFound)
		return
	}

	file := join(s.Path, pg.File)
	if err := m.noSymlink(a, file); err != nil {
		m.fail(w, errNotFound)
		return
	}
	root, err := m.areas.Open(a)
	if err != nil {
		m.fail(w, err)
		return
	}
	f, err := root.Open(file)
	if err != nil {
		root.Close()
		m.fail(w, errNotFound)
		return
	}
	data, _ := io.ReadAll(io.LimitReader(f, maxSitePageBytes))
	f.Close()
	root.Close()
	_, body := parseFrontMatter(string(data))

	var prev, next *pageRef
	for i, p := range order {
		if p != pg.Path {
			continue
		}
		ref := func(k int) *pageRef {
			if k < 0 || k >= len(order) {
				return nil
			}
			o := byPath[order[k]]
			return &pageRef{Title: o.Title, Path: o.Path}
		}
		prev, next = ref(i-1), ref(i+1)
		break
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"title": pg.Title, "path": pg.Path, "file": pg.File, "dir": pg.Dir, "date": pg.Date, "tags": pg.Tags,
		"markdown": body, "prev": prev, "next": next,
	})
}

// handlePublicSiteAsset liefert eine Datei aus dem Ordner der Seite, die eine Seite einbindet
// (Bilder, PDF, Video). Nur was der Browser selbst anzeigt; Markdown-Dateien nie direkt, damit
// Entwürfe nicht über diesen Weg lesbar werden, und nichts aus verborgenen Teilen.
func (m *Module) handlePublicSiteAsset(w http.ResponseWriter, r *http.Request) {
	s, a, err := m.openSite(r)
	if err != nil {
		m.failSite(w, err)
		return
	}
	clean, err := cleanRel(r.URL.Query().Get("path"))
	if err != nil || clean == "" || hiddenSitePath(clean) {
		m.fail(w, errNotFound)
		return
	}
	if isMarkdownName(clean) || !viewableInline(clean) {
		m.fail(w, errForbidden)
		return
	}
	if r.URL.Query().Get("leaf") == "1" {
		m.serveLeafAsset(w, r, s, a, clean)
		return
	}
	p := join(s.Path, clean)
	if err := m.noSymlink(a, p); err != nil {
		m.fail(w, errNotFound)
		return
	}
	m.serveFile(w, r, target{area: a, path: p, level: Read}, false)
}

// serveLeafAsset liefert ein absolutes Ziel aus LeafWiki ("/assets/<id>/bild.png"). LeafWiki legt
// die Seiten (root/) und die Anhänge (assets/) nebeneinander; die Wiki-Ansicht sucht solche Ziele
// deshalb im Ordner "assets" NEBEN dem Wiki-Ordner. Das ist die einzige Stelle, an der eine
// veröffentlichte Seite etwas außerhalb ihres Ordners zeigt, und sie ist eng begrenzt: nur unter
// "assets" neben dem Ordner, nur was der Browser selbst anzeigt (geprüft vom Aufrufer), kein
// Symlink, der Besitzer darf die Datei lesen, und eine veröffentlichte Seite verweist wörtlich
// darauf. Eine Datei, auf die keine Seite zeigt, bleibt also unerreichbar.
func (m *Module) serveLeafAsset(w http.ResponseWriter, r *http.Request, s site, a Area, clean string) {
	parts := strings.Split(clean, "/")
	if len(parts) < 2 || !strings.EqualFold(parts[0], "assets") {
		m.fail(w, errNotFound)
		return
	}
	p := join(parentOf(s.Path), clean)
	if err := m.noSymlink(a, p); err != nil {
		m.fail(w, errNotFound)
		return
	}
	owner, err := auth.NewUsers(m.db).ByID(r.Context(), s.ownerID)
	if err != nil {
		m.fail(w, errNotFound)
		return
	}
	ov, err := m.access.ViewerFor(r.Context(), owner)
	if err != nil {
		m.fail(w, err)
		return
	}
	if ov.Level(a, p) < Read {
		m.fail(w, errNotFound)
		return
	}
	ok, err := m.sitePagesReference(s, a, clean)
	if err != nil {
		m.failSite(w, err)
		return
	}
	if !ok {
		m.fail(w, errNotFound)
		return
	}
	m.serveFile(w, r, target{area: a, path: p, level: Read}, false)
}

// sitePagesReference sagt, ob eine veröffentlichte Seite das absolute Ziel "/<rel>" nennt, so wie
// geschrieben oder mit kodierten Zeichen (Leerzeichen als %20).
func (m *Module) sitePagesReference(s site, a Area, rel string) (bool, error) {
	pages, err := m.loadSitePages(s, a)
	if err != nil {
		return false, err
	}
	enc := make([]string, 0, 4)
	for _, part := range strings.Split(rel, "/") {
		enc = append(enc, url.PathEscape(part))
	}
	needles := []string{"/" + rel, "/" + strings.Join(enc, "/")}
	root, err := m.areas.Open(a)
	if err != nil {
		return false, err
	}
	defer root.Close()
	for _, pg := range pages {
		file := join(s.Path, pg.File)
		if checkNoSymlink(root, file) != nil {
			continue
		}
		f, err := root.Open(file)
		if err != nil {
			continue
		}
		data, _ := io.ReadAll(io.LimitReader(f, maxSitePageBytes))
		f.Close()
		text := string(data)
		for _, n := range needles {
			if strings.Contains(text, n) {
				return true, nil
			}
		}
	}
	return false, nil
}

type siteHit struct {
	Title   string `json:"title"`
	Path    string `json:"path"`
	Snippet string `json:"snippet"`
}

// handlePublicSiteSearch sucht im Suchindex, beschränkt auf die Markdown-Dateien im Ordner der
// Seite, und gibt nur veröffentlichte Seiten zurück.
func (m *Module) handlePublicSiteSearch(w http.ResponseWriter, r *http.Request) {
	s, a, err := m.openSite(r)
	if err != nil {
		m.failSite(w, err)
		return
	}
	q := ftsQuery(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, []siteHit{})
		return
	}
	pages, err := m.loadSitePages(s, a)
	if err != nil {
		m.failSite(w, err)
		return
	}
	byFile := map[string]sitePage{}
	for _, pg := range pages {
		byFile[join(s.Path, pg.File)] = pg
	}
	hits, err := m.searchFolder(r.Context(), a.ID, s.Path, q, 200)
	if err != nil {
		m.fail(w, err)
		return
	}
	out := []siteHit{}
	for _, h := range hits {
		pg, ok := byFile[h.path]
		if !ok {
			continue
		}
		out = append(out, siteHit{Title: pg.Title, Path: pg.Path, Snippet: h.snippet})
		if len(out) >= 30 {
			break
		}
	}
	writeJSON(w, http.StatusOK, out)
}

type folderHit struct {
	path    string
	snippet string
}

// searchFolder sucht mit einer fertigen FTS-Abfrage nur in einem Ordner eines Bereichs.
func (m *Module) searchFolder(ctx context.Context, areaID int64, folder, ftsQ string, limit int) ([]folderHit, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT f.path, snippet(files_fts, 1, ?, ?, '...', 16)
		FROM files_fts JOIN files f ON f.id = files_fts.rowid
		WHERE files_fts MATCH ? AND f.area_id = ? AND f.is_dir = 0 AND substr(f.path, 1, length(?) + 1) = ? || '/'
		ORDER BY bm25(files_fts, 10.0, 1.0) LIMIT ?`, markStart, markEnd, ftsQ, areaID, folder, folder, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []folderHit
	for rows.Next() {
		var h folderHit
		if err := rows.Scan(&h.path, &h.snippet); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
