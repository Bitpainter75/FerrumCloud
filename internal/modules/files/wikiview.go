package files

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

// Wiki-Ansicht (Migration 19): Ordner, die ausdrücklich als Wiki markiert sind, erscheinen unter
// "Wikis" in der linken Leiste, mit einem frei wählbaren Anzeigenamen. Die Seiten bleiben
// gewöhnliche Markdown-Dateien in der Ablage und unterliegen deren Rechten.
//
// Reihenfolge je Ordner in der Datei .order.json, im Format von LeafWiki: "ordered_ids" nennt die
// leafwiki_id der Kinder (bei Ordnern die von deren index.md). FerrumCloud schreibt zusätzlich
// "ferrumnix_order" mit den Dateinamen, weil Seiten, die hier entstehen, keine leafwiki_id haben.
// LeafWiki überliest das fremde Feld; beide Programme können also weiter mit denselben Ordnern
// arbeiten, und die Reihenfolge liegt bei den Dateien (damit auch in jeder Sicherung).

const (
	orderFileName = ".order.json"
	maxWikiNodes  = 5000
	maxWikiHead   = 64 << 10
)

var (
	errWikiExists = apiError{409, "wiki_exists"}
	errWikiNotDir = apiError{400, "not_a_folder"}
)

// Wiki ist ein markierter Ordner.
type Wiki struct {
	ID        int64  `json:"id"`
	AreaID    int64  `json:"areaId"`
	AreaName  string `json:"areaName"`
	AreaKind  string `json:"areaKind"`
	Path      string `json:"path"`
	Alias     string `json:"alias"`
	CanWrite  bool   `json:"canWrite"`
	CanManage bool   `json:"canManage"`
	// Site ist die Veröffentlichung des Wiki-Ordners (unter /p/<slug>), sonst null.
	Site *WikiSite `json:"site"`
}

// WikiSite fasst die Veröffentlichung eines Wikis für Liste und Ansicht zusammen. Own sagt, ob das
// Konto sie verwaltet (nur der Besitzer ändert oder beendet sie).
type WikiSite struct {
	ID         int64  `json:"id"`
	Slug       string `json:"slug"`
	Visibility string `json:"visibility"`
	URL        string `json:"url"`
	Own        bool   `json:"own"`
}

func wikiSiteOf(s site, userID int64) *WikiSite {
	return &WikiSite{ID: s.ID, Slug: s.Slug, Visibility: s.Visibility, URL: s.URL, Own: s.ownerID == userID}
}

// sitesByPlace lädt alle Veröffentlichungen, je Bereich und Ordner die älteste.
func (m *Module) sitesByPlace(ctx context.Context) (map[string]site, error) {
	rows, err := m.db.QueryContext(ctx, siteSelect+" ORDER BY s.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]site{}
	for rows.Next() {
		s, err := scanSite(rows)
		if err != nil {
			return nil, err
		}
		key := placeKey(s.AreaID, s.Path)
		if _, ok := out[key]; !ok {
			out[key] = s
		}
	}
	return out, rows.Err()
}

func placeKey(areaID int64, p string) string {
	return strconv.FormatInt(areaID, 10) + "\x00" + p
}

// orderFile ist der Inhalt einer .order.json.
type orderFile struct {
	OrderedIDs []string `json:"ordered_ids"`
	Names      []string `json:"ferrumnix_order,omitempty"`
}

// readOrder liest die Reihenfolge eines Ordners; fehlt die Datei oder ist sie kaputt, gibt es
// keine Reihenfolge (dann gilt A bis Z).
func readOrder(root *os.Root, dir string) orderFile {
	p := join(dir, orderFileName)
	if checkNoSymlink(root, p) != nil {
		return orderFile{}
	}
	f, err := root.Open(p)
	if err != nil {
		return orderFile{}
	}
	defer f.Close()
	var of orderFile
	if json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&of) != nil {
		return orderFile{}
	}
	return of
}

// rank gibt die Stelle eines Kindes in der Reihenfolge zurück: zuerst nach Namen (von FerrumCloud
// geschrieben), sonst nach leafwiki_id. ok ist false für Kinder, die nicht genannt sind.
func (of orderFile) rank(name, id string) (int, bool) {
	if len(of.Names) > 0 {
		for i, n := range of.Names {
			if n == name {
				return i, true
			}
		}
		return 0, false
	}
	if id == "" {
		return 0, false
	}
	for i, x := range of.OrderedIDs {
		if x == id {
			return i, true
		}
	}
	return 0, false
}

// WikiNode ist ein Eintrag im Seitenbaum: eine Seite oder ein Kapitel (Ordner). Page ist der Pfad
// der Markdown-Datei, die angezeigt wird (bei Kapiteln deren index.md oder README.md, sonst leer).
type WikiNode struct {
	Name     string      `json:"name"`
	Path     string      `json:"path"`
	Title    string      `json:"title"`
	IsDir    bool        `json:"isDir"`
	Page     string      `json:"page"`
	Mtime    int64       `json:"mtime,omitempty"`
	Children []*WikiNode `json:"children,omitempty"`

	leafID string
}

// pageHead liest Titel und leafwiki_id einer Markdown-Datei aus Kopfzeilen oder erster
// Überschrift.
func pageHead(root *os.Root, p string) (title, leafID string) {
	f, err := root.Open(p)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, maxWikiHead))
	fm, body := parseFrontMatter(string(data))
	title = fm.Title
	if title == "" {
		title = fm.LeafWikiTitle
	}
	if title == "" {
		title = firstHeading(body)
	}
	return title, fm.LeafWikiID
}

// wikiHidden: Einträge, die nicht in den Baum gehören (versteckte Teile, assets, interner Ordner).
func wikiHidden(name string, isDir bool) bool {
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || isHiddenName(name) {
		return true
	}
	return isDir && strings.EqualFold(name, "assets")
}

// isIndexPage: index.md oder README.md ist die Seite des Ordners selbst.
func isIndexPage(name string) bool {
	base := strings.ToLower(strings.TrimSuffix(name, path.Ext(name)))
	return isMarkdownName(name) && (base == "index" || base == "readme")
}

// buildWikiTree liest den Baum unter dir. count begrenzt die Zahl der Einträge.
func buildWikiTree(root *os.Root, dir string, count *int) []*WikiNode {
	name := dir
	if name == "" {
		name = "."
	}
	f, err := root.Open(name)
	if err != nil {
		return nil
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return nil
	}
	var out []*WikiNode
	for _, e := range entries {
		if *count >= maxWikiNodes {
			break
		}
		if e.Type()&fs.ModeSymlink != 0 || wikiHidden(e.Name(), e.IsDir()) {
			continue
		}
		p := join(dir, e.Name())
		if e.IsDir() {
			*count++
			n := &WikiNode{Name: e.Name(), Path: p, IsDir: true, Title: e.Name()}
			n.Children = buildWikiTree(root, p, count)
			// Seite des Kapitels: index.md vor README.md.
			for _, cand := range []string{"index.md", "README.md", "readme.md", "Index.md"} {
				cp := join(p, cand)
				if st, err := root.Lstat(cp); err == nil && st.Mode().IsRegular() {
					n.Page = cp
					n.Mtime = st.ModTime().Unix()
					t, id := pageHead(root, cp)
					if t != "" {
						n.Title = t
					}
					n.leafID = id
					break
				}
			}
			out = append(out, n)
			continue
		}
		if !isMarkdownName(e.Name()) || isIndexPage(e.Name()) || !e.Type().IsRegular() {
			continue
		}
		*count++
		t, id := pageHead(root, p)
		if t == "" {
			t = strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
		}
		var mtime int64
		if info, err := e.Info(); err == nil {
			mtime = info.ModTime().Unix()
		}
		out = append(out, &WikiNode{Name: e.Name(), Path: p, Title: t, Page: p, Mtime: mtime, leafID: id})
	}
	sortWikiNodes(out, readOrder(root, dir))
	return out
}

// sortWikiNodes ordnet Kinder: zuerst die in der Reihenfolge genannten, dann alle übrigen von A
// bis Z nach Titel.
func sortWikiNodes(nodes []*WikiNode, of orderFile) {
	sort.SliceStable(nodes, func(i, j int) bool {
		a, b := nodes[i], nodes[j]
		ra, oka := of.rank(a.Name, a.leafID)
		rb, okb := of.rank(b.Name, b.leafID)
		switch {
		case oka && okb:
			return ra < rb
		case oka != okb:
			return oka
		}
		ta, tb := strings.ToLower(a.Title), strings.ToLower(b.Title)
		if ta != tb {
			return naturalLess(ta, tb)
		}
		return a.Name < b.Name
	})
}

const wikiSelect = `SELECT w.id, w.area_id, a.name, a.kind, w.path, w.alias FROM wikis w JOIN areas a ON a.id = w.area_id`

func scanWiki(row interface{ Scan(...any) error }) (Wiki, error) {
	var w Wiki
	err := row.Scan(&w.ID, &w.AreaID, &w.AreaName, &w.AreaKind, &w.Path, &w.Alias)
	if errors.Is(err, sql.ErrNoRows) {
		return w, errNotFound
	}
	return w, err
}

// visibleWiki lädt ein Wiki und prüft, dass das Konto den Ordner lesen darf; sonst not_found.
func (m *Module) visibleWiki(ctx context.Context, v *Viewer, id int64) (Wiki, Area, error) {
	w, err := scanWiki(m.db.QueryRowContext(ctx, wikiSelect+" WHERE w.id = ?", id))
	if err != nil {
		return w, Area{}, err
	}
	a, err := m.areas.Get(ctx, w.AreaID)
	if err != nil {
		return w, Area{}, errNotFound
	}
	lvl := v.Level(a, w.Path)
	if lvl < Read {
		return w, Area{}, errNotFound
	}
	w.CanWrite, w.CanManage = lvl >= Write, lvl >= Manage
	if st, ok, err := m.siteAt(ctx, w.AreaID, w.Path); err != nil {
		return w, Area{}, err
	} else if ok {
		w.Site = wikiSiteOf(st, v.User.ID)
	}
	return w, a, nil
}

func (m *Module) routesWiki(mux *http.ServeMux) {
	mux.HandleFunc("GET /wikis", m.handleWikiList)
	mux.HandleFunc("POST /wikis", m.handleWikiCreate)
	mux.HandleFunc("GET /wikis/{id}", m.handleWikiGet)
	mux.HandleFunc("PUT /wikis/{id}", m.handleWikiUpdate)
	mux.HandleFunc("DELETE /wikis/{id}", m.handleWikiDelete)
	mux.HandleFunc("GET /wikis/{id}/tree", m.handleWikiTree)
	mux.HandleFunc("PUT /wikis/{id}/order", m.handleWikiOrder)
	mux.HandleFunc("GET /wikis/{id}/broken", m.handleWikiBroken)
	mux.HandleFunc("GET /wikis/{id}/pages", m.handleWikiPages)
	mux.HandleFunc("GET /wikiat", m.handleWikiAt)
}

func (m *Module) handleWikiList(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	rows, err := m.db.QueryContext(r.Context(), wikiSelect+" ORDER BY w.alias COLLATE NOCASE")
	if err != nil {
		m.fail(w, err)
		return
	}
	var all []Wiki
	for rows.Next() {
		wk, err := scanWiki(rows)
		if err != nil {
			rows.Close()
			m.fail(w, err)
			return
		}
		all = append(all, wk)
	}
	rows.Close()
	sites, err := m.sitesByPlace(r.Context())
	if err != nil {
		m.fail(w, err)
		return
	}
	out := []Wiki{}
	for _, wk := range all {
		a, err := m.areas.Get(r.Context(), wk.AreaID)
		if err != nil {
			continue
		}
		lvl := v.Level(a, wk.Path)
		if lvl < Read {
			continue
		}
		wk.CanWrite, wk.CanManage = lvl >= Write, lvl >= Manage
		if st, ok := sites[placeKey(wk.AreaID, wk.Path)]; ok {
			wk.Site = wikiSiteOf(st, v.User.ID)
		}
		out = append(out, wk)
	}
	writeJSON(w, http.StatusOK, out)
}

type wikiReq struct {
	Area  int64  `json:"area"`
	Path  string `json:"path"`
	Alias string `json:"alias"`
}

func (m *Module) handleWikiCreate(w http.ResponseWriter, r *http.Request) {
	var req wikiReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	t, err := m.resolve(r.Context(), v, req.Area, req.Path, Manage)
	if err != nil {
		m.fail(w, err)
		return
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		m.fail(w, err)
		return
	}
	dir := t.path
	if dir == "" {
		dir = "."
	}
	st, err := root.Lstat(dir)
	root.Close()
	if err != nil {
		m.fail(w, errNotFound)
		return
	}
	if !st.IsDir() {
		m.fail(w, errWikiNotDir)
		return
	}
	alias := strings.TrimSpace(req.Alias)
	if alias == "" {
		alias = lastSegment(t.path)
		if alias == "" {
			alias = t.area.Name
		}
	}
	if !validLabel(alias) {
		m.fail(w, errInvalidLabel)
		return
	}
	res, err := m.db.ExecContext(r.Context(), "INSERT INTO wikis(area_id, path, alias, owner_id, created_at) VALUES(?, ?, ?, ?, ?)",
		t.area.ID, t.path, alias, nullID(v.User.ID), m.now().Unix())
	if err != nil {
		m.fail(w, uniqueErr(err, errWikiExists))
		return
	}
	id, _ := res.LastInsertId()
	wk, _, err := m.visibleWiki(r.Context(), v, id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, wk)
}

func (m *Module) handleWikiGet(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	wk, _, err := m.visibleWiki(r.Context(), v, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, wk)
}

// handleWikiAt sagt, ob ein Ordner als Wiki markiert ist (für das Kontextmenü der Ablage).
func (m *Module) handleWikiAt(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	t, err := m.resolve(r.Context(), v, queryArea(r), r.URL.Query().Get("path"), Read)
	if err != nil {
		m.fail(w, err)
		return
	}
	var id int64
	err = m.db.QueryRowContext(r.Context(), "SELECT id FROM wikis WHERE area_id = ? AND path = ?", t.area.ID, t.path).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"wiki": nil})
		return
	}
	wk, _, err := m.visibleWiki(r.Context(), v, id)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"wiki": wk})
}

func (m *Module) handleWikiUpdate(w http.ResponseWriter, r *http.Request) {
	var req wikiReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	wk, _, err := m.visibleWiki(r.Context(), v, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	if !wk.CanManage {
		m.fail(w, errForbidden)
		return
	}
	alias := strings.TrimSpace(req.Alias)
	if !validLabel(alias) {
		m.fail(w, errInvalidLabel)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), "UPDATE wikis SET alias = ? WHERE id = ?", alias, wk.ID); err != nil {
		m.fail(w, err)
		return
	}
	wk.Alias = alias
	writeJSON(w, http.StatusOK, wk)
}

func (m *Module) handleWikiDelete(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	wk, _, err := m.visibleWiki(r.Context(), v, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	if !wk.CanManage {
		m.fail(w, errForbidden)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), "DELETE FROM wikis WHERE id = ?", wk.ID); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleWikiTree liefert den Seitenbaum. Pfade sind relativ zum Bereich, wie überall in der
// Ablage. Startseite ist index.md oder README.md des Wiki-Ordners.
func (m *Module) handleWikiTree(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	wk, a, err := m.visibleWiki(r.Context(), v, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	root, err := m.areas.Open(a)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer root.Close()
	if err := checkNoSymlink(root, wk.Path); err != nil {
		m.fail(w, errNotFound)
		return
	}
	count := 0
	nodes := buildWikiTree(root, wk.Path, &count)
	if nodes == nil {
		nodes = []*WikiNode{}
	}
	home, homeTitle := "", ""
	var homeMtime int64
	for _, cand := range []string{"index.md", "README.md", "readme.md", "Index.md"} {
		cp := join(wk.Path, cand)
		if st, err := root.Lstat(cp); err == nil && st.Mode().IsRegular() {
			home, homeMtime = cp, st.ModTime().Unix()
			homeTitle, _ = pageHead(root, cp)
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"wiki": wk, "home": home, "homeTitle": homeTitle, "homeMtime": homeMtime,
		"nodes": nodes, "truncated": count >= maxWikiNodes})
}

type wikiOrderReq struct {
	Dir   string   `json:"dir"`
	Names []string `json:"names"`
}

// handleWikiOrder speichert die Reihenfolge der Kinder eines Ordners im Wiki. Schreibrecht auf
// den Ordner ist nötig; Namen, die es dort nicht gibt, fallen weg.
func (m *Module) handleWikiOrder(w http.ResponseWriter, r *http.Request) {
	var req wikiOrderReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	wk, _, err := m.visibleWiki(r.Context(), v, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	dir, err := cleanRel(req.Dir)
	if err != nil || !(dir == wk.Path || isWithin(dir, wk.Path)) {
		m.fail(w, errBadPath)
		return
	}
	t, err := m.resolve(r.Context(), v, wk.AreaID, dir, Write)
	if err != nil {
		m.fail(w, err)
		return
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer root.Close()
	if err := checkNoSymlink(root, t.path); err != nil {
		m.fail(w, err)
		return
	}
	count := 0
	children := buildWikiTree(root, t.path, &count)
	byName := map[string]*WikiNode{}
	for _, c := range children {
		byName[c.Name] = c
	}
	of := orderFile{OrderedIDs: []string{}, Names: []string{}}
	seen := map[string]bool{}
	for _, n := range req.Names {
		c, ok := byName[n]
		if !ok || seen[n] {
			continue
		}
		seen[n] = true
		of.Names = append(of.Names, n)
		if c.leafID != "" {
			of.OrderedIDs = append(of.OrderedIDs, c.leafID)
		}
	}
	data, _ := json.MarshalIndent(of, "", "  ")
	if _, err := writeUpload(root, t.path, orderFileName, bytes.NewReader(append(data, '\n')), true); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"names": of.Names})
}

// brokenLink ist ein relativer Link, dessen Ziel es im Bereich nicht gibt.
type brokenLink struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// handleWikiBroken nennt defekte Links: mit page nur die dieser Seite, sonst die des ganzen
// Wikis. Grundlage ist der Linkgraph (relative Links); ein Ziel fehlt, wenn der Index den Pfad
// nicht kennt.
func (m *Module) handleWikiBroken(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	wk, a, err := m.visibleWiki(r.Context(), v, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	q := `SELECT l.from_path, l.to_path FROM md_links l WHERE l.area_id = ?
		AND NOT EXISTS (SELECT 1 FROM files f WHERE f.area_id = l.area_id AND f.path = l.to_path)`
	args := []any{wk.AreaID}
	if page := r.URL.Query().Get("page"); page != "" {
		p, err := cleanRel(page)
		if err != nil {
			m.fail(w, errBadPath)
			return
		}
		q += " AND l.from_path = ?"
		args = append(args, p)
	} else if wk.Path != "" {
		q += " AND substr(l.from_path, 1, length(?) + 1) = ? || '/'"
		args = append(args, wk.Path, wk.Path)
	}
	q += " ORDER BY l.from_path, l.to_path LIMIT 1000"
	rows, err := m.db.QueryContext(r.Context(), q, args...)
	if err != nil {
		m.fail(w, err)
		return
	}
	var all []brokenLink
	for rows.Next() {
		var b brokenLink
		if err := rows.Scan(&b.From, &b.To); err != nil {
			rows.Close()
			m.fail(w, err)
			return
		}
		all = append(all, b)
	}
	rows.Close()
	// Nur Quellen, die das Konto lesen darf (Rechte können unterhalb des Wikis enger sein). Der
	// Index kann hinter der Platte zurück sein (gerade angelegt, Änderung von außen): was es auf
	// der Platte gibt, ist nicht defekt.
	root, err := m.areas.Open(a)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer root.Close()
	out := []brokenLink{}
	for _, b := range all {
		if v.Level(a, b.From) < Read {
			continue
		}
		if _, err := root.Lstat(b.To); err == nil {
			continue
		}
		out = append(out, b)
	}
	writeJSON(w, http.StatusOK, out)
}

// wikiPage ist ein Treffer für Linkvorschläge.
type wikiPage struct {
	Path  string `json:"path"`
	Title string `json:"title"`
}

// handleWikiPages liefert Seiten des Wikis für Linkvorschläge im Editor: Titel oder Pfad enthält
// q (ohne Groß/Klein), Treffer am Wortanfang zuerst, höchstens 20.
func (m *Module) handleWikiPages(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	wk, a, err := m.visibleWiki(r.Context(), v, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	root, err := m.areas.Open(a)
	if err != nil {
		m.fail(w, err)
		return
	}
	defer root.Close()
	if err := checkNoSymlink(root, wk.Path); err != nil {
		m.fail(w, errNotFound)
		return
	}
	count := 0
	nodes := buildWikiTree(root, wk.Path, &count)
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	type hit struct {
		p     wikiPage
		score int
	}
	var hits []hit
	var walk func(ns []*WikiNode)
	walk = func(ns []*WikiNode) {
		for _, n := range ns {
			if n.Page != "" && v.Level(a, n.Page) >= Read {
				title, p := strings.ToLower(n.Title), strings.ToLower(n.Page)
				score := -1
				switch {
				case q == "":
					score = 2
				case strings.HasPrefix(title, q):
					score = 0
				case strings.Contains(title, " "+q) || strings.HasPrefix(lastSegment(p), q):
					score = 1
				case strings.Contains(title, q) || strings.Contains(p, q):
					score = 2
				}
				if score >= 0 {
					hits = append(hits, hit{wikiPage{Path: n.Page, Title: n.Title}, score})
				}
			}
			walk(n.Children)
		}
	}
	walk(nodes)
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score < hits[j].score })
	out := []wikiPage{}
	for i, h := range hits {
		if i >= 20 {
			break
		}
		out = append(out, h.p)
	}
	writeJSON(w, http.StatusOK, out)
}
