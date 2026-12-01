package backup

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Unterschied zwischen zwei Archiven eines Repositorys (borg diff --json-lines). Ein Vergleich
// läuft im Hintergrund mit Fortschritt und lässt sich abbrechen; das Ergebnis liegt danach als
// gepackte JSON-Datei unter <data>/backup/diff/<Repository>/<Kennung>.json.gz. Archive ändern
// sich nie, deshalb gilt ein Ergebnis, bis das Repository oder eines seiner Archive gelöscht
// wird oder es zu alt ist. Pfade von Dateien kommen nie ins Log.

// Grenzen und Aufbewahrung.
const (
	diffMaxEntriesDefault = 200000
	diffMaxRunning        = 2
	diffTimeout           = 6 * time.Hour
	diffKeepDays          = 30
	diffKeepFiles         = 50
	diffMemResults        = 3
	diffFailedTTL         = time.Hour
	diffPageMax           = 1000
	diffTreeMax           = 500
)

// Arten einer Änderung, nach Vorrang: added und removed vor modified (Inhalt oder Ziel eines
// Links), dann mode, owner, time (nur ctime oder mtime), other.
const (
	chAdded    = "added"
	chRemoved  = "removed"
	chModified = "modified"
	chMode     = "mode"
	chOwner    = "owner"
	chTime     = "time"
	chOther    = "other"
)

var diffChanges = []string{chAdded, chRemoved, chModified, chMode, chOwner, chTime, chOther}

// DiffEntry ist ein geänderter Eintrag. Größen in Byte; sizeOld und sizeNew nur, wo Borg sie
// nennt (hinzugefügt, entfernt), added und removed bei geändertem Inhalt.
type DiffEntry struct {
	Path     string   `json:"path"`
	Change   string   `json:"change"`
	Kinds    []string `json:"kinds,omitempty"`
	IsDir    bool     `json:"isDir,omitempty"`
	IsLink   bool     `json:"isLink,omitempty"`
	SizeOld  *int64   `json:"sizeOld,omitempty"`
	SizeNew  *int64   `json:"sizeNew,omitempty"`
	Added    int64    `json:"added,omitempty"`
	Removed  int64    `json:"removed,omitempty"`
	OldMode  string   `json:"oldMode,omitempty"`
	NewMode  string   `json:"newMode,omitempty"`
	OldOwner string   `json:"oldOwner,omitempty"`
	NewOwner string   `json:"newOwner,omitempty"`
}

// DiffSummary zählt Dateien (ohne Ordner) je Art, dazu Ordner und Byte.
type DiffSummary struct {
	Added        int   `json:"added"`
	Removed      int   `json:"removed"`
	Modified     int   `json:"modified"`
	Mode         int   `json:"mode"`
	Owner        int   `json:"owner"`
	Time         int   `json:"time"`
	Other        int   `json:"other"`
	DirsAdded    int   `json:"dirsAdded"`
	DirsRemoved  int   `json:"dirsRemoved"`
	BytesAdded   int64 `json:"bytesAdded"`
	BytesRemoved int64 `json:"bytesRemoved"`
}

// Diff ist der Stand eines Vergleichs.
type Diff struct {
	ID         string      `json:"id"`
	RepoID     int64       `json:"repoId"`
	RepoName   string      `json:"repoName"`
	Older      string      `json:"older"`
	Newer      string      `json:"newer"`
	Status     string      `json:"status"` // running, ok, failed, cancelled
	Message    string      `json:"message,omitempty"`
	StartedAt  int64       `json:"startedAt"`
	FinishedAt int64       `json:"finishedAt,omitempty"`
	Elapsed    int64       `json:"elapsed"`
	Entries    int         `json:"entries"`
	Truncated  bool        `json:"truncated"`
	Summary    DiffSummary `json:"summary"`
	Cached     bool        `json:"cached,omitempty"`
}

const (
	diffRunning   = "running"
	diffOK        = "ok"
	diffFailed    = "failed"
	diffCancelled = "cancelled"
)

// diffJob ist ein laufender oder gerade gescheiterter Vergleich im Speicher.
type diffJob struct {
	mu      sync.Mutex
	d       Diff
	count   atomic.Int64
	cancel  context.CancelFunc
	endedAt time.Time
}

func (j *diffJob) snapshot(now time.Time) Diff {
	j.mu.Lock()
	d := j.d
	j.mu.Unlock()
	if d.Status == diffRunning {
		d.Entries = int(j.count.Load())
		d.Elapsed = now.Unix() - d.StartedAt
	}
	return d
}

// diffFile ist der Inhalt der Datei im Zwischenspeicher.
type diffFile struct {
	Diff  Diff        `json:"diff"`
	Items []DiffEntry `json:"items"`
}

// diffState hält die Vergleiche des Moduls.
type diffState struct {
	mu     sync.Mutex
	jobs   map[string]*diffJob
	loaded []*diffFile // zuletzt gelesene Ergebnisse, neuestes zuletzt
	max    int         // Grenze der Einträge, austauschbar für Tests
}

func (m *Module) diffs() *diffState {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.diffState == nil {
		m.diffState = &diffState{jobs: map[string]*diffJob{}, max: diffMaxEntriesDefault}
	}
	return m.diffState
}

// diffID ist die Kennung eines Vergleichs: gleich für dasselbe Paar im selben Repository.
func diffID(repoID int64, url, older, newer string) string {
	h := sha256.Sum256([]byte(strconv.FormatInt(repoID, 10) + "\x00" + url + "\x00" + older + "\x00" + newer))
	return hex.EncodeToString(h[:16])
}

func validDiffID(id string) bool {
	if len(id) != 32 {
		return false
	}
	for _, r := range id {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}

func (m *Module) diffDir() string { return filepath.Join(m.dir, "diff") }

func (m *Module) diffPath(repoID int64, id string) string {
	return filepath.Join(m.diffDir(), strconv.FormatInt(repoID, 10), id+".json.gz")
}

// findDiffFile sucht die Datei eines Ergebnisses ohne Kenntnis des Repositorys.
func (m *Module) findDiffFile(id string) string {
	list, _ := filepath.Glob(filepath.Join(m.diffDir(), "*", id+".json.gz"))
	if len(list) == 0 {
		return ""
	}
	return list[0]
}

// startDiff startet einen Vergleich oder liefert ein vorhandenes Ergebnis bzw. den laufenden.
func (m *Module) startDiff(ctx context.Context, repoID int64, older, newer string) (Diff, error) {
	if !validArchiveName(older) || !validArchiveName(newer) || older == newer {
		return Diff{}, badRequest("invalid_archive")
	}
	repo, err := m.getRepo(ctx, repoID)
	if err != nil {
		return Diff{}, err
	}
	id := diffID(repo.ID, repo.URL, older, newer)
	st := m.diffs()
	now := m.now()
	st.mu.Lock()
	if j, ok := st.jobs[id]; ok {
		snap := j.snapshot(now)
		if snap.Status == diffRunning {
			st.mu.Unlock()
			return snap, nil
		}
		// Ein gescheiterter oder abgebrochener Versuch wird neu gestartet.
		delete(st.jobs, id)
	}
	st.mu.Unlock()
	if f, err := m.loadDiff(id); err == nil {
		d := f.Diff
		d.Cached = true
		return d, nil
	}
	acc, err := m.repoAccess(ctx, repoID)
	if err != nil {
		return Diff{}, err
	}
	unlock, ok := m.tryLockRepo(repo.URL)
	if !ok {
		return Diff{}, errBusy
	}
	st.mu.Lock()
	running := 0
	for _, j := range st.jobs {
		if j.snapshot(now).Status == diffRunning {
			running++
		}
	}
	if running >= diffMaxRunning {
		st.mu.Unlock()
		unlock()
		return Diff{}, apiError{status: 409, code: "too_many_diffs"}
	}
	jctx, cancel := context.WithTimeout(m.runContext(), diffTimeout)
	j := &diffJob{cancel: cancel, d: Diff{ID: id, RepoID: repo.ID, RepoName: repo.Name, Older: older, Newer: newer,
		Status: diffRunning, StartedAt: now.Unix()}}
	st.jobs[id] = j
	max := st.max
	st.mu.Unlock()

	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer cancel()
		var once sync.Once
		release := func() { once.Do(unlock) }
		defer release()
		m.execDiff(jctx, j, acc, max, release)
	}()
	return j.snapshot(now), nil
}

// execDiff ruft borg diff auf, liest die Zeilen und schreibt das Ergebnis in den
// Zwischenspeicher.
// release gibt das Repository frei, sobald Borg fertig ist (vor dem Veröffentlichen des
// Ergebnisses, damit ein gemeldeter Abschluss nie mehr an der Sperre hängt).
func (m *Module) execDiff(ctx context.Context, j *diffJob, acc access, max int, release func()) {
	j.mu.Lock()
	older, newer, id, repoID := j.d.Older, j.d.Newer, j.d.ID, j.d.RepoID
	j.mu.Unlock()
	// Eigener Kontext, damit das Erreichen der Grenze Borg beenden kann, ohne als Abbruch zu
	// gelten.
	bctx, stop := context.WithCancel(ctx)
	defer stop()
	var items []DiffEntry
	truncated := false
	opt := borgOpts{onStdout: func(line []byte) {
		if truncated {
			return
		}
		e, ok := parseDiffLine(line)
		if !ok {
			return
		}
		if len(items) >= max {
			truncated = true
			stop()
			return
		}
		items = append(items, e)
		j.count.Store(int64(len(items)))
	}}
	res, err := m.borg(bctx, acc, opt, "diff", "--log-json", "--json-lines", acc.url+"::"+older, newer)
	release()
	finish := func(status, msg string) {
		j.mu.Lock()
		j.d.Status, j.d.Message, j.d.FinishedAt = status, msg, m.now().Unix()
		j.d.Elapsed = j.d.FinishedAt - j.d.StartedAt
		j.d.Entries = len(items)
		j.endedAt = m.now()
		j.mu.Unlock()
	}
	switch {
	case err != nil && !(truncated && ctx.Err() == nil):
		if ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled) {
			finish(diffCancelled, "cancelled")
		} else {
			finish(diffFailed, errText(err))
		}
		return
	case err == nil && res.rc >= 2:
		msg := res.message()
		if res.hasMsgID("Archive.DoesNotExist") {
			msg = "archive_missing"
		}
		finish(diffFailed, msg)
		return
	}
	items = finishDiffEntries(items)
	j.mu.Lock()
	d := j.d
	j.mu.Unlock()
	d.Status, d.FinishedAt, d.Entries, d.Truncated = diffOK, m.now().Unix(), len(items), truncated
	d.Elapsed = d.FinishedAt - d.StartedAt
	d.Summary = summarizeDiff(items)
	f := &diffFile{Diff: d, Items: items}
	if err := m.saveDiff(repoID, f); err != nil {
		m.log.Warn("backup: save diff", "diff", id, "error", err)
		finish(diffFailed, "save failed")
		return
	}
	m.rememberDiff(f)
	st := m.diffs()
	st.mu.Lock()
	delete(st.jobs, id)
	st.mu.Unlock()
	m.cleanupDiffs()
}

// parseDiffLine liest eine Zeile von borg diff --json-lines (Borg 1.4):
// {"path": "...", "changes": [{"type": "modified", "added": 9, "removed": 4}, ...]}.
func parseDiffLine(line []byte) (DiffEntry, bool) {
	var it struct {
		Path    string `json:"path"`
		Changes []struct {
			Type     string `json:"type"`
			Size     *int64 `json:"size"`
			Added    *int64 `json:"added"`
			Removed  *int64 `json:"removed"`
			OldMode  string `json:"old_mode"`
			NewMode  string `json:"new_mode"`
			OldUser  string `json:"old_user"`
			OldGroup string `json:"old_group"`
			NewUser  string `json:"new_user"`
			NewGroup string `json:"new_group"`
		} `json:"changes"`
	}
	if len(line) == 0 || line[0] != '{' || json.Unmarshal(line, &it) != nil {
		return DiffEntry{}, false
	}
	p := strings.Trim(it.Path, "/")
	if p == "" || len(it.Changes) == 0 {
		return DiffEntry{}, false
	}
	e := DiffEntry{Path: p}
	kinds := map[string]bool{}
	for _, c := range it.Changes {
		t := c.Type
		switch {
		case strings.HasPrefix(t, "added"):
			kinds[chAdded] = true
			e.SizeNew = c.Size
			e.IsDir = e.IsDir || t == "added directory"
			e.IsLink = e.IsLink || t == "added link"
		case strings.HasPrefix(t, "removed"):
			kinds[chRemoved] = true
			e.SizeOld = c.Size
			e.IsDir = e.IsDir || t == "removed directory"
			e.IsLink = e.IsLink || t == "removed link"
		case t == "modified":
			kinds[chModified] = true
			if c.Added != nil {
				e.Added = *c.Added
			}
			if c.Removed != nil {
				e.Removed = *c.Removed
			}
		case t == "changed link":
			kinds[chModified] = true
			e.IsLink = true
		case t == "mode":
			kinds[chMode] = true
			e.OldMode, e.NewMode = c.OldMode, c.NewMode
			e.IsDir = e.IsDir || strings.HasPrefix(c.NewMode, "d")
		case t == "owner":
			kinds[chOwner] = true
			e.OldOwner = ownerText(c.OldUser, c.OldGroup)
			e.NewOwner = ownerText(c.NewUser, c.NewGroup)
		case t == "ctime" || t == "mtime":
			kinds[chTime] = true
		default:
			kinds[chOther] = true
		}
	}
	for _, k := range diffChanges {
		if kinds[k] {
			if e.Change == "" {
				e.Change = k
			}
			e.Kinds = append(e.Kinds, k)
		}
	}
	return e, true
}

func ownerText(user, group string) string {
	if user == "" && group == "" {
		return ""
	}
	return user + ":" + group
}

// finishDiffEntries erkennt Ordner (Pfade mit geänderten Einträgen darunter), lässt Ordner
// weg, an denen sich nur die Zeiten geändert haben (das folgt aus den Einträgen darin), und
// sortiert nach Pfad.
func finishDiffEntries(items []DiffEntry) []DiffEntry {
	parents := map[string]bool{}
	for _, e := range items {
		p := e.Path
		for {
			i := strings.LastIndexByte(p, '/')
			if i < 0 {
				break
			}
			p = p[:i]
			if parents[p] {
				break
			}
			parents[p] = true
		}
	}
	out := items[:0]
	for _, e := range items {
		if parents[e.Path] {
			e.IsDir = true
		}
		if e.IsDir && e.Change == chTime && len(e.Kinds) == 1 {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, k int) bool { return out[i].Path < out[k].Path })
	return out
}

// changedBytes ist der Umfang einer Änderung zum Sortieren.
func (e DiffEntry) changedBytes() int64 {
	var n int64
	if e.SizeNew != nil {
		n += *e.SizeNew
	}
	if e.SizeOld != nil {
		n += *e.SizeOld
	}
	return n + e.Added + e.Removed
}

func (e DiffEntry) bytesAdded() int64 {
	if e.SizeNew != nil {
		return *e.SizeNew + e.Added
	}
	return e.Added
}

func (e DiffEntry) bytesRemoved() int64 {
	if e.SizeOld != nil {
		return *e.SizeOld + e.Removed
	}
	return e.Removed
}

func summarizeDiff(items []DiffEntry) DiffSummary {
	var s DiffSummary
	for _, e := range items {
		s.BytesAdded += e.bytesAdded()
		s.BytesRemoved += e.bytesRemoved()
		if e.IsDir {
			switch e.Change {
			case chAdded:
				s.DirsAdded++
			case chRemoved:
				s.DirsRemoved++
			}
			continue
		}
		switch e.Change {
		case chAdded:
			s.Added++
		case chRemoved:
			s.Removed++
		case chModified:
			s.Modified++
		case chMode:
			s.Mode++
		case chOwner:
			s.Owner++
		case chTime:
			s.Time++
		default:
			s.Other++
		}
	}
	return s
}

// --- Zwischenspeicher ---

func (m *Module) saveDiff(repoID int64, f *diffFile) error {
	path := m.diffPath(repoID, f.Diff.ID)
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
	if err := json.NewEncoder(zw).Encode(f); err != nil {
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

func (m *Module) rememberDiff(f *diffFile) {
	st := m.diffs()
	st.mu.Lock()
	defer st.mu.Unlock()
	for i, x := range st.loaded {
		if x.Diff.ID == f.Diff.ID {
			st.loaded = append(st.loaded[:i], st.loaded[i+1:]...)
			break
		}
	}
	st.loaded = append(st.loaded, f)
	if len(st.loaded) > diffMemResults {
		st.loaded = st.loaded[len(st.loaded)-diffMemResults:]
	}
}

// loadDiff liefert ein fertiges Ergebnis aus dem Speicher oder von der Platte.
func (m *Module) loadDiff(id string) (*diffFile, error) {
	st := m.diffs()
	st.mu.Lock()
	for _, f := range st.loaded {
		if f.Diff.ID == id {
			st.mu.Unlock()
			return f, nil
		}
	}
	st.mu.Unlock()
	path := m.findDiffFile(id)
	if path == "" {
		return nil, errNotFound
	}
	fh, err := os.Open(path)
	if err != nil {
		return nil, errNotFound
	}
	defer fh.Close()
	zr, err := gzip.NewReader(fh)
	if err != nil {
		return nil, err
	}
	var f diffFile
	if err := json.NewDecoder(zr).Decode(&f); err != nil || f.Diff.ID != id {
		// Kaputte Datei: weg damit, der Vergleich lässt sich neu starten.
		os.Remove(path)
		return nil, errNotFound
	}
	// Zuletzt benutzt: Zeit auffrischen, damit das Aufräumen sie behält.
	now := m.now()
	os.Chtimes(path, now, now)
	m.rememberDiff(&f)
	return &f, nil
}

// cleanupDiffs löscht Ergebnisse, die länger als diffKeepDays nicht benutzt wurden, und behält
// höchstens die neuesten diffKeepFiles.
func (m *Module) cleanupDiffs() {
	type file struct {
		path string
		mod  time.Time
	}
	var files []file
	filepath.WalkDir(m.diffDir(), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".part-") {
			if info, err := d.Info(); err == nil && m.now().Sub(info.ModTime()) > time.Hour {
				os.Remove(p)
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".json.gz") {
			return nil
		}
		if info, err := d.Info(); err == nil {
			files = append(files, file{p, info.ModTime()})
		}
		return nil
	})
	sort.Slice(files, func(i, k int) bool { return files[i].mod.After(files[k].mod) })
	limit := m.now().Add(-diffKeepDays * 24 * time.Hour)
	for i, f := range files {
		if i >= diffKeepFiles || f.mod.Before(limit) {
			os.Remove(f.path)
		}
	}
	m.forgetDiffs(func(f *diffFile) bool {
		_, err := os.Stat(m.diffPath(f.Diff.RepoID, f.Diff.ID))
		return err != nil
	})
	// Beendete Versuche im Speicher nach einer Stunde vergessen.
	st := m.diffs()
	st.mu.Lock()
	for id, j := range st.jobs {
		j.mu.Lock()
		old := j.d.Status != diffRunning && m.now().Sub(j.endedAt) > diffFailedTTL
		j.mu.Unlock()
		if old {
			delete(st.jobs, id)
		}
	}
	st.mu.Unlock()
}

func (m *Module) forgetDiffs(drop func(*diffFile) bool) {
	st := m.diffs()
	st.mu.Lock()
	defer st.mu.Unlock()
	keep := st.loaded[:0]
	for _, f := range st.loaded {
		if !drop(f) {
			keep = append(keep, f)
		}
	}
	st.loaded = keep
}

// dropRepoDiffs entfernt alle Ergebnisse eines Repositorys (Repository oder Archiv gelöscht).
func (m *Module) dropRepoDiffs(repoID int64) {
	os.RemoveAll(filepath.Join(m.diffDir(), strconv.FormatInt(repoID, 10)))
	m.forgetDiffs(func(f *diffFile) bool { return f.Diff.RepoID == repoID })
}

// diffStatus liefert den Stand eines Vergleichs: laufend aus dem Speicher, sonst die Datei.
func (m *Module) diffStatus(id string) (Diff, error) {
	st := m.diffs()
	st.mu.Lock()
	j, ok := st.jobs[id]
	st.mu.Unlock()
	if ok {
		return j.snapshot(m.now()), nil
	}
	f, err := m.loadDiff(id)
	if err != nil {
		return Diff{}, err
	}
	d := f.Diff
	d.Cached = true
	return d, nil
}

func (m *Module) cancelDiff(id string) error {
	st := m.diffs()
	st.mu.Lock()
	j, ok := st.jobs[id]
	st.mu.Unlock()
	if !ok {
		return errNotFound
	}
	if j.snapshot(m.now()).Status != diffRunning {
		return errNotRunning
	}
	j.cancel()
	return nil
}

// --- Abfragen ---

// diffFilter grenzt Einträge nach Art, Suchwort und Ordner ein.
type diffFilter struct {
	changes map[string]bool
	q       string
	dir     string
}

func (f diffFilter) match(e DiffEntry) bool {
	if len(f.changes) > 0 && !f.changes[e.Change] {
		return false
	}
	if f.dir != "" && !strings.HasPrefix(e.Path, f.dir+"/") {
		return false
	}
	if f.q != "" && !strings.Contains(strings.ToLower(e.Path), f.q) {
		return false
	}
	return true
}

func parseDiffFilter(change, q, dir string) (diffFilter, error) {
	f := diffFilter{q: strings.ToLower(strings.TrimSpace(q))}
	if change != "" {
		f.changes = map[string]bool{}
		for _, c := range strings.Split(change, ",") {
			c = strings.TrimSpace(c)
			ok := false
			for _, k := range diffChanges {
				if c == k {
					ok = true
				}
			}
			if !ok {
				return f, badRequest("invalid_change")
			}
			f.changes[c] = true
		}
	}
	d, err := cleanArchivePath(dir)
	if err != nil {
		return f, badRequest("invalid_path")
	}
	f.dir = d
	return f, nil
}

// diffPage liefert eine Seite der gefilterten und sortierten Einträge.
func diffPage(items []DiffEntry, f diffFilter, sortBy string, desc bool, offset, limit int) (int, []DiffEntry) {
	list := make([]DiffEntry, 0, 256)
	for _, e := range items {
		if f.match(e) {
			list = append(list, e)
		}
	}
	if sortBy == "size" {
		sort.SliceStable(list, func(i, k int) bool {
			a, b := list[i].changedBytes(), list[k].changedBytes()
			if desc {
				return a > b
			}
			return a < b
		})
	} else if desc {
		sort.SliceStable(list, func(i, k int) bool { return list[i].Path > list[k].Path })
	}
	total := len(list)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return total, list[offset:end]
}

// DiffCounts zählt Dateien eines Ordners im Baum.
type DiffCounts struct {
	Added        int   `json:"added"`
	Removed      int   `json:"removed"`
	Modified     int   `json:"modified"`
	Other        int   `json:"other"`
	Total        int   `json:"total"`
	BytesAdded   int64 `json:"bytesAdded"`
	BytesRemoved int64 `json:"bytesRemoved"`
}

func (c *DiffCounts) add(e DiffEntry) {
	c.BytesAdded += e.bytesAdded()
	c.BytesRemoved += e.bytesRemoved()
	if e.IsDir {
		return
	}
	c.Total++
	switch e.Change {
	case chAdded:
		c.Added++
	case chRemoved:
		c.Removed++
	case chModified:
		c.Modified++
	default:
		c.Other++
	}
}

// DiffFolder ist ein Unterordner im Baum mit den Zahlen aller Einträge darunter.
type DiffFolder struct {
	Name   string     `json:"name"`
	Path   string     `json:"path"`
	Change string     `json:"change,omitempty"` // Änderung am Ordner selbst
	Counts DiffCounts `json:"counts"`
}

// DiffTree ist die Übersicht eines Ordners.
type DiffTree struct {
	Dir       string       `json:"dir"`
	Folders   []DiffFolder `json:"folders"`
	Files     DiffCounts   `json:"files"` // Dateien direkt im Ordner
	Total     DiffCounts   `json:"total"`
	Truncated bool         `json:"truncated"`
}

// diffTree fasst die Einträge unter f.dir nach Unterordnern zusammen. auto steigt durch
// Ordner ab, die nur einen Unterordner und keine eigenen Dateien haben (die Pfade oberhalb der
// gesicherten Quellen).
func diffTree(items []DiffEntry, f diffFilter, auto bool) DiffTree {
	for {
		t := diffTreeAt(items, f)
		if !auto || len(t.Folders) != 1 || t.Files.Total > 0 || t.Folders[0].Change != "" {
			return t
		}
		f.dir = t.Folders[0].Path
	}
}

func diffTreeAt(items []DiffEntry, f diffFilter) DiffTree {
	t := DiffTree{Dir: f.dir, Folders: []DiffFolder{}}
	prefix := ""
	if f.dir != "" {
		prefix = f.dir + "/"
	}
	idx := map[string]int{}
	folder := func(name string) *DiffFolder {
		i, ok := idx[name]
		if !ok {
			i = len(t.Folders)
			idx[name] = i
			t.Folders = append(t.Folders, DiffFolder{Name: name, Path: prefix + name})
		}
		return &t.Folders[i]
	}
	for _, e := range items {
		if !f.match(e) {
			continue
		}
		rest := e.Path[len(prefix):]
		t.Total.add(e)
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			folder(rest[:i]).Counts.add(e)
			continue
		}
		if e.IsDir {
			fd := folder(rest)
			fd.Change = e.Change
			fd.Counts.add(e)
			continue
		}
		t.Files.add(e)
	}
	sort.SliceStable(t.Folders, func(i, k int) bool {
		a, b := t.Folders[i].Counts, t.Folders[k].Counts
		if a.Total != b.Total {
			return a.Total > b.Total
		}
		return t.Folders[i].Name < t.Folders[k].Name
	})
	if len(t.Folders) > diffTreeMax {
		t.Folders, t.Truncated = t.Folders[:diffTreeMax], true
	}
	return t
}
