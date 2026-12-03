package backup

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Zwischenspeicher der Archivlisten und Archivinhalte (Patrick, 2026-12-03). Jeder Abruf bei
// einer Storage Box kostet eine SSH-Verbindung und oft Sekunden bis Minuten; ändern kann sich
// die Liste aber nur durch einen Lauf von FerrumNix (create, prune, delete, init) oder von
// außen (ein anderer Rechner sichert in dasselbe Repository).
//
// Ablage unter <data>/backup/listcache/<hash der Adresse>/ (von der Selbstsicherung
// ausgenommen):
//   - archives.json.gz: die Liste mit Repository-Nummer, Adresse und Zeitpunkt. Gilt
//     listCacheMaxAge lang; jeder Borg-Aufruf, der Archive anlegt oder entfernt, löscht sie
//     (borg in borg.go ruft invalidateArchives nach dem Ende, auch bei Fehler oder Abbruch).
//   - content/<hash des Archivnamens>/: Inhalte eines Archivs. Archive ändern sich nie, die
//     Einträge gelten also, solange eine gültige Liste das Archiv mit derselben ID nennt. Eine
//     frisch geholte Liste räumt Inhalte von Archiven weg, die es nicht mehr gibt.
//     t-<hash des Ordners>.json.gz hält alle Ebenen unterhalb eines Ordners (ein Aufruf von borg
//     list liefert ohnehin den ganzen Teilbaum), l-<hash>.json.gz nur eine Ebene, wenn der
//     Teilbaum größer als treeBudget Einträge war.
//
// Alles zusammen höchstens listCacheMax Byte; darüber fallen die am längsten nicht gelesenen
// Dateien weg (Lesen frischt die Änderungszeit auf).

const (
	listCacheMaxAge     = 24 * time.Hour
	listCacheMaxDefault = 500 << 20
	treeBudgetDefault   = 200000
	listCacheMemTrees   = 2
)

// mutatingBorgCmds ändern die Liste der Archive. compact, check, extract, list, info, diff und
// break-lock ändern sie nicht.
var mutatingBorgCmds = map[string]bool{
	"create": true, "prune": true, "delete": true, "init": true, "rename": true, "recreate": true, "import-tar": true,
}

type archiveCache struct {
	RepoID    int64     `json:"repoId"`
	URL       string    `json:"url"`
	FetchedAt int64     `json:"fetchedAt"`
	Archives  []Archive `json:"archives"`
}

type contentMeta struct {
	Archive string `json:"archive"`
	ID      string `json:"id"`
}

type contentFile struct {
	Archive string             `json:"archive"`
	ID      string             `json:"id"`
	Root    string             `json:"root"`
	Levels  map[string][]Entry `json:"levels"`
	SavedAt int64              `json:"savedAt"`
}

type treeMem struct {
	path  string
	mtime time.Time
	f     *contentFile
}

// listCache hält den Zustand des Zwischenspeichers im Speicher.
type listCache struct {
	mu    sync.Mutex
	trees []*treeMem // zuletzt gelesene Teilbäume, neuester zuletzt
	max   int64      // Grenze in Byte, austauschbar für Tests
}

func shortHash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:12])
}

func (m *Module) listCacheDir() string { return filepath.Join(m.dir, "listcache") }

func (m *Module) repoCacheDir(url string) string {
	return filepath.Join(m.listCacheDir(), shortHash(url))
}

func (m *Module) archiveContentDir(url, archive string) string {
	return filepath.Join(m.repoCacheDir(url), "content", shortHash(archive))
}

// writeGzJSON schreibt v gepackt und atomar (erst Zwischenname, dann umbenannt).
func writeGzJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".part-*")
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	zw := gzip.NewWriter(tmp)
	if err := json.NewEncoder(zw).Encode(v); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	ok = true
	return nil
}

// readGzJSON liest eine Datei des Zwischenspeichers; kaputte Dateien werden entfernt.
func readGzJSON(path string, v any) bool {
	fh, err := os.Open(path)
	if err != nil {
		return false
	}
	defer fh.Close()
	zr, err := gzip.NewReader(fh)
	if err != nil {
		os.Remove(path)
		return false
	}
	if err := json.NewDecoder(zr).Decode(v); err != nil {
		os.Remove(path)
		return false
	}
	return true
}

func (m *Module) touch(path string) {
	now := m.now()
	os.Chtimes(path, now, now)
}

// --- Archivliste ---

// cachedArchives liefert die gültige Liste eines Repositorys, sonst ok = false.
func (m *Module) cachedArchives(repo Repository) (archiveCache, bool) {
	var c archiveCache
	path := filepath.Join(m.repoCacheDir(repo.URL), "archives.json.gz")
	if !readGzJSON(path, &c) {
		return c, false
	}
	now := m.now()
	age := now.Sub(time.Unix(c.FetchedAt, 0))
	if c.RepoID != repo.ID || c.URL != repo.URL || age >= listCacheMaxAge || age < -time.Minute {
		return c, false
	}
	m.touch(path)
	return c, true
}

// storeArchives legt eine frisch geholte Liste ab und räumt Inhalte verschwundener Archive.
func (m *Module) storeArchives(repo Repository, list []Archive) archiveCache {
	c := archiveCache{RepoID: repo.ID, URL: repo.URL, FetchedAt: m.now().Unix(), Archives: list}
	if err := writeGzJSON(filepath.Join(m.repoCacheDir(repo.URL), "archives.json.gz"), c); err != nil {
		m.log.Warn("backup: write archive list cache", "repo", repo.ID, "error", err)
	}
	m.pruneContent(repo.URL, list)
	m.trimListCache()
	return c
}

// invalidateArchives verwirft die Liste eines Repositorys (nach einem ändernden Borg-Aufruf).
// Inhalte bleiben; sie gelten erst wieder mit einer frischen Liste, die das Archiv nennt.
func (m *Module) invalidateArchives(url string) {
	os.Remove(filepath.Join(m.repoCacheDir(url), "archives.json.gz"))
	// Nach einer Änderung darf das Vorausladen es gleich wieder versuchen.
	m.mu.Lock()
	clear(m.prefetchFailed)
	m.mu.Unlock()
}

// dropRepoCache entfernt alles eines Repositorys (Repository gelöscht oder Adresse geändert).
func (m *Module) dropRepoCache(url string) {
	m.forgetTrees(m.repoCacheDir(url))
	os.RemoveAll(m.repoCacheDir(url))
}

// dropArchiveContent entfernt die Inhalte eines Archivs (Archiv gelöscht).
func (m *Module) dropArchiveContent(url, archive string) {
	dir := m.archiveContentDir(url, archive)
	m.forgetTrees(dir)
	os.RemoveAll(dir)
}

// pruneContent behält nur Inhalte von Archiven, die die Liste mit derselben ID nennt.
func (m *Module) pruneContent(url string, list []Archive) {
	ids := map[string]string{}
	for _, a := range list {
		ids[a.Name] = a.ID
	}
	base := filepath.Join(m.repoCacheDir(url), "content")
	dirs, err := os.ReadDir(base)
	if err != nil {
		return
	}
	for _, d := range dirs {
		dir := filepath.Join(base, d.Name())
		var meta contentMeta
		data, err := os.ReadFile(filepath.Join(dir, "meta.json"))
		keep := err == nil && json.Unmarshal(data, &meta) == nil
		if keep {
			id, ok := ids[meta.Archive]
			keep = ok && id == meta.ID && shortHash(meta.Archive) == d.Name()
		}
		if !keep {
			m.forgetTrees(dir)
			os.RemoveAll(dir)
		}
	}
}

// fetchArchives fragt die Archive mit borg info ab (mit Zahlen je Archiv), neueste zuerst.
func (m *Module) fetchArchives(ctx context.Context, acc access) ([]Archive, error) {
	// borg info liefert je Archiv auch die Zahlen; die letzten 500 Archive reichen für jede
	// sinnvolle Aufbewahrung.
	res, err := m.borgUnlocked(ctx, nil, acc, borgOpts{}, "info", "--log-json", "--json", "--last", "500", acc.url)
	if err != nil {
		return nil, apiError{status: 502, code: "borg_failed", message: errText(err)}
	}
	if res.rc >= 2 {
		return nil, apiError{status: 502, code: "borg_failed", message: res.message(), msgid: res.lastMsgID()}
	}
	var info struct {
		Archives []struct {
			ID    string `json:"id"`
			Name  string `json:"name"`
			Start string `json:"start"`
			End   string `json:"end"`
			Stats struct {
				OriginalSize     int64 `json:"original_size"`
				DeduplicatedSize int64 `json:"deduplicated_size"`
				NFiles           int64 `json:"nfiles"`
			} `json:"stats"`
		} `json:"archives"`
	}
	json.Unmarshal(res.stdout, &info)
	out := make([]Archive, 0, len(info.Archives))
	for i := len(info.Archives) - 1; i >= 0; i-- {
		a := info.Archives[i]
		out = append(out, Archive{ID: a.ID, Name: a.Name, Start: parseBorgTime(a.Start), End: parseBorgTime(a.End),
			Stats: ArchiveStats{OriginalSize: a.Stats.OriginalSize, DeduplicatedSize: a.Stats.DeduplicatedSize, Files: a.Stats.NFiles}})
	}
	return out, nil
}

// --- Inhalt eines Archivs ---

// archiveID ist die ID eines Archivs laut gültiger Liste; ok = false ohne gültige Liste oder
// wenn die Liste das Archiv nicht kennt.
func (m *Module) archiveID(repo Repository, archive string) (string, bool) {
	c, ok := m.cachedArchives(repo)
	if !ok {
		return "", false
	}
	for _, a := range c.Archives {
		if a.Name == archive {
			return a.ID, true
		}
	}
	return "", false
}

// cachedArchiveDir liefert eine Ebene aus dem Zwischenspeicher samt Zeitpunkt.
func (m *Module) cachedArchiveDir(repo Repository, archive, dir string) ([]Entry, int64, bool) {
	id, ok := m.archiveID(repo, archive)
	if !ok {
		return nil, 0, false
	}
	base := m.archiveContentDir(repo.URL, archive)
	try := func(path string) ([]Entry, int64, bool) {
		f := m.loadContent(path)
		if f == nil || f.Archive != archive || f.ID != id {
			return nil, 0, false
		}
		if es, ok := f.Levels[dir]; ok {
			return es, f.SavedAt, true
		}
		// Ein vollständiger Teilbaum ohne diesen Ordner: den Ordner gibt es nicht.
		if f.Root != dir {
			return []Entry{}, f.SavedAt, true
		}
		return nil, 0, false
	}
	if es, at, ok := try(filepath.Join(base, "l-"+shortHash(dir)+".json.gz")); ok {
		return es, at, true
	}
	for d := dir; ; d = parentDir(d) {
		if es, at, ok := try(filepath.Join(base, "t-"+shortHash(d)+".json.gz")); ok {
			return es, at, true
		}
		if d == "" {
			break
		}
	}
	return nil, 0, false
}

func parentDir(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[:i]
	}
	return ""
}

// loadContent liest eine Inhaltsdatei, die zuletzt gelesenen Teilbäume aus dem Speicher.
func (m *Module) loadContent(path string) *contentFile {
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	lc := m.listCache()
	lc.mu.Lock()
	for _, t := range lc.trees {
		if t.path == path && t.mtime.Equal(st.ModTime()) {
			// Zuletzt gelesen auch auf der Platte vermerken (Aufräumen nach letztem Lesen).
			m.touch(path)
			if st2, err := os.Stat(path); err == nil {
				t.mtime = st2.ModTime()
			}
			lc.mu.Unlock()
			return t.f
		}
	}
	lc.mu.Unlock()
	var f contentFile
	if !readGzJSON(path, &f) {
		return nil
	}
	m.touch(path)
	if st2, err := os.Stat(path); err == nil {
		lc.mu.Lock()
		lc.trees = append(lc.trees, &treeMem{path: path, mtime: st2.ModTime(), f: &f})
		if len(lc.trees) > listCacheMemTrees {
			lc.trees = lc.trees[len(lc.trees)-listCacheMemTrees:]
		}
		lc.mu.Unlock()
	}
	return &f
}

// forgetTrees vergisst Teilbäume im Speicher unterhalb eines Ordners.
func (m *Module) forgetTrees(dir string) {
	lc := m.listCache()
	lc.mu.Lock()
	defer lc.mu.Unlock()
	keep := lc.trees[:0]
	for _, t := range lc.trees {
		if !strings.HasPrefix(t.path, dir+string(filepath.Separator)) {
			keep = append(keep, t)
		}
	}
	lc.trees = keep
}

func (m *Module) listCache() *listCache {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lc == nil {
		m.lc = &listCache{max: listCacheMaxDefault}
	}
	return m.lc
}

// storeArchiveTree legt das Ergebnis eines borg list ab, wenn eine gültige Liste das Archiv
// kennt (sonst ließe sich später nicht prüfen, ob es noch dasselbe Archiv ist).
func (m *Module) storeArchiveTree(repo Repository, archive, root string, levels map[string][]Entry, full bool) int64 {
	now := m.now().Unix()
	id, ok := m.archiveID(repo, archive)
	if !ok {
		return now
	}
	base := m.archiveContentDir(repo.URL, archive)
	meta, _ := json.Marshal(contentMeta{Archive: archive, ID: id})
	if err := os.MkdirAll(base, 0o700); err != nil {
		return now
	}
	if err := os.WriteFile(filepath.Join(base, "meta.json"), meta, 0o600); err != nil {
		return now
	}
	f := contentFile{Archive: archive, ID: id, Root: root, Levels: levels, SavedAt: now}
	name := "t-"
	if !full {
		name = "l-"
		f.Levels = map[string][]Entry{root: levels[root]}
	}
	path := filepath.Join(base, name+shortHash(root)+".json.gz")
	m.forgetTrees(base)
	if err := writeGzJSON(path, f); err != nil {
		m.log.Warn("backup: write archive content cache", "repo", repo.ID, "error", err)
	}
	m.trimListCache()
	return now
}

// trimListCache hält den Zwischenspeicher unter seiner Grenze: die am längsten nicht gelesenen
// Dateien fallen zuerst weg. Liegengebliebene Zwischendateien älter als eine Stunde ebenso.
func (m *Module) trimListCache() {
	type file struct {
		path string
		size int64
		mod  time.Time
	}
	var files []file
	var total int64
	old := m.now().Add(-time.Hour)
	filepath.WalkDir(m.listCacheDir(), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".part-") {
			if info.ModTime().Before(old) {
				os.Remove(p)
			}
			return nil
		}
		if d.Name() == "meta.json" {
			return nil
		}
		files = append(files, file{p, info.Size(), info.ModTime()})
		total += info.Size()
		return nil
	})
	max := m.listCache().max
	if total <= max {
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].mod.Before(files[j].mod) })
	for _, f := range files {
		if total <= max {
			break
		}
		if os.Remove(f.path) == nil {
			total -= f.size
			m.forgetTrees(filepath.Dir(f.path))
		}
	}
}

// collectArchiveTree ruft borg list für einen Ordner des Archivs auf und baut daraus alle
// Ebenen darunter. Borg 1.x speichert Ordner oberhalb der gesicherten Quellen nicht als
// Einträge; solche Zwischenordner werden aus den tieferen Pfaden gebildet. Je Ebene höchstens
// 10000 Einträge. Wird der Teilbaum größer als treeBudget, bleibt nur die verlangte Ebene
// (full = false).
func (m *Module) collectArchiveTree(ctx context.Context, acc access, archive, dir string) (map[string][]Entry, bool, error) {
	args := []string{"list", "--log-json", "--json-lines", acc.url + "::" + archive}
	if dir != "" {
		args = append(args, "pp:"+dir)
	}
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	const maxEntries = 10000
	budget := m.treeBudget
	if budget <= 0 {
		budget = treeBudgetDefault
	}
	levels := map[string]map[string]*Entry{dir: {}}
	total := 0
	overflow := false
	join := func(a, b string) string {
		if a == "" {
			return b
		}
		return a + "/" + b
	}
	opt := borgOpts{timeout: 30 * time.Minute, onStdout: func(line []byte) {
		var it struct {
			Type  string `json:"type"`
			Path  string `json:"path"`
			Size  int64  `json:"size"`
			MTime string `json:"mtime"`
		}
		if json.Unmarshal(line, &it) != nil {
			return
		}
		p := strings.Trim(it.Path, "/")
		if p == "" || p == dir || !strings.HasPrefix(p, prefix) {
			return
		}
		parts := strings.Split(p[len(prefix):], "/")
		parent := dir
		for i, part := range parts {
			if overflow && parent != dir {
				return
			}
			lvl := levels[parent]
			if lvl == nil {
				lvl = map[string]*Entry{}
				levels[parent] = lvl
			}
			child := join(parent, part)
			last := i == len(parts)-1
			e, ok := lvl[part]
			if !ok {
				if len(lvl) >= maxEntries {
					return
				}
				e = &Entry{Path: child, Type: "d"}
				lvl[part] = e
				total++
				if total > budget && !overflow {
					overflow = true
					for k := range levels {
						if k != dir {
							delete(levels, k)
						}
					}
				}
			}
			if last {
				switch it.Type {
				case "d":
					e.Type = "d"
				case "l":
					e.Type = "l"
				default:
					e.Type = "f"
				}
				e.Size = it.Size
				e.MTime = parseBorgTime(it.MTime)
			}
			if !overflow && e.Type == "d" && levels[child] == nil {
				levels[child] = map[string]*Entry{}
			}
			parent = child
		}
	}}
	res, err := m.borg(ctx, acc, opt, args...)
	if err != nil {
		return nil, false, err
	}
	if res.rc >= 2 {
		return nil, false, apiError{status: 502, code: "borg_failed", message: res.message()}
	}
	out := make(map[string][]Entry, len(levels))
	for k, lvl := range levels {
		list := make([]Entry, 0, len(lvl))
		for _, e := range lvl {
			list = append(list, *e)
		}
		sortEntries(list)
		out[k] = list
	}
	return out, !overflow, nil
}

func sortEntries(out []Entry) {
	sort.Slice(out, func(i, j int) bool {
		if (out[i].Type == "d") != (out[j].Type == "d") {
			return out[i].Type == "d"
		}
		return strings.ToLower(out[i].Path) < strings.ToLower(out[j].Path)
	})
}
