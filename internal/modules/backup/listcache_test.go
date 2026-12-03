package backup

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const fakeInfoArchives = `{"archives":[{"id":"id1","name":"a1","start":"2026-11-28T03:00:00.000000","stats":{"nfiles":3}},` +
	`{"id":"id2","name":"a2","start":"2026-11-29T03:00:00.000000","stats":{"nfiles":4}}]}`

var fakeTreeLines = strings.Join([]string{
	`{"type":"d","path":"srv/data/docs","size":0,"mtime":"2026-11-29T03:00:00.000000"}`,
	`{"type":"-","path":"srv/data/docs/a.txt","size":12,"mtime":"2026-11-29T03:00:00.000000"}`,
	`{"type":"-","path":"srv/data/docs/sub/b.txt","size":5,"mtime":"2026-11-29T03:00:00.000000"}`,
	`{"type":"d","path":"srv/data/docs/empty","size":0,"mtime":"2026-11-29T03:00:00.000000"}`,
}, "\n")

type archivesResp struct {
	Archives []Archive `json:"archives"`
	CachedAt int64     `json:"cachedAt"`
	Cached   bool      `json:"cached"`
	Busy     bool      `json:"busy"`
}

type entriesResp struct {
	Entries  []Entry `json:"entries"`
	CachedAt int64   `json:"cachedAt"`
	Cached   bool    `json:"cached"`
	Busy     bool    `json:"busy"`
}

func (e *env) getArchives(repoID int64, query string) archivesResp {
	e.t.Helper()
	var out archivesResp
	e.mustDo("GET", "/repositories/"+itoa(int(repoID))+"/archives"+query, nil, 200).json(e.t, &out)
	return out
}

func (e *env) getDir(repoID int64, archive, path, extra string) entriesResp {
	e.t.Helper()
	var out entriesResp
	e.mustDo("GET", "/repositories/"+itoa(int(repoID))+"/archives/"+archive+"/list?path="+path+extra, nil, 200).json(e.t, &out)
	return out
}

// countCalls zählt Aufrufe mit diesem Unterbefehl, deren Argumente part enthalten.
func (e *env) countCalls(cmd, part string) int {
	n := 0
	for _, c := range e.fake.calls() {
		if c.Args[0] == cmd && strings.Contains(strings.Join(c.Args, " "), part) {
			n++
		}
	}
	return n
}

func TestArchiveListCache(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("docs", "/srv/borg/docs", "pw")
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives})
	e.fake.reset()

	first := e.getArchives(repo.ID, "")
	if first.Cached || first.CachedAt == 0 || len(first.Archives) != 2 || first.Archives[0].Name != "a2" || first.Archives[0].ID != "id2" {
		t.Fatalf("first %+v", first)
	}
	again := e.getArchives(repo.ID, "")
	if !again.Cached || again.CachedAt != first.CachedAt || len(again.Archives) != 2 {
		t.Fatalf("again %+v", again)
	}
	if n := e.countCalls("info", "--last"); n != 1 {
		t.Fatalf("borg info called %d times", n)
	}
	// Übersteht einen Neustart: ein neues Modul auf demselben Ordner liest die Datei.
	if _, ok := e.m.cachedArchives(repo); !ok {
		t.Fatal("not on disk")
	}

	// fresh=1 holt neu.
	if fr := e.getArchives(repo.ID, "?fresh=1"); fr.Cached {
		t.Fatalf("fresh %+v", fr)
	}
	if n := e.countCalls("info", "--last"); n != 2 {
		t.Fatalf("fresh did not call borg (%d)", n)
	}

	// Höchstalter.
	now := time.Now()
	e.m.now = func() time.Time { return now.Add(listCacheMaxAge + time.Minute) }
	if _, ok := e.m.cachedArchives(repo); ok {
		t.Fatal("expired list still valid")
	}
	e.m.now = time.Now

	// Andere Repository-Nummer mit derselben Adresse gilt nicht.
	other := repo
	other.ID = repo.ID + 100
	if _, ok := e.m.cachedArchives(other); ok {
		t.Fatal("other repository id accepted")
	}
}

func TestArchiveListInvalidatedByChanges(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("docs", "/srv/borg/docs", "pw")
	p := e.singlePlan(repo.ID, e.srcDir())
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives})
	e.getArchives(repo.ID, "")

	// Sicherung (create, prune, ...) macht ungültig.
	e.waitRun(e.startRun(p.ID))
	if _, ok := e.m.cachedArchives(repo); ok {
		t.Fatal("list valid after backup run")
	}
	if r := e.getArchives(repo.ID, ""); r.Cached {
		t.Fatal("served stale list after run")
	}

	// Jeder ändernde Aufruf für sich, auch wenn Borg scheitert.
	acc, err := e.m.repoAccess(context.Background(), repo.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"prune", "delete", "create", "init"} {
		e.getArchives(repo.ID, "")
		e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives}, fakeRule{Cmd: cmd, RC: 2})
		e.m.borg(context.Background(), acc, borgOpts{}, cmd, "--log-json", acc.url)
		if _, ok := e.m.cachedArchives(repo); ok {
			t.Fatalf("list valid after %s", cmd)
		}
	}
	// compact, check und list ändern die Liste nicht.
	e.getArchives(repo.ID, "")
	for _, cmd := range []string{"compact", "check", "list"} {
		e.m.borg(context.Background(), acc, borgOpts{}, cmd, "--log-json", acc.url)
		if _, ok := e.m.cachedArchives(repo); !ok {
			t.Fatalf("list invalid after %s", cmd)
		}
	}

	// Archiv löschen über die Oberfläche.
	e.mustDo("DELETE", "/repositories/"+itoa(int(repo.ID))+"/archives/a1", nil, 200)
	if _, ok := e.m.cachedArchives(repo); ok {
		t.Fatal("list valid after archive delete")
	}

	// Repository löschen räumt den Ordner.
	e.getArchives(repo.ID, "")
	e.mustDo("DELETE", "/plans/"+itoa(int(p.ID)), nil, 200)
	e.mustDo("DELETE", "/repositories/"+itoa(int(repo.ID)), nil, 200)
	if _, err := os.Stat(e.m.repoCacheDir(repo.URL)); !os.IsNotExist(err) {
		t.Fatalf("cache left after repo delete: %v", err)
	}
}

func TestArchiveListBusyServesCache(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("docs", "/srv/borg/docs", "pw")
	p := e.singlePlan(repo.ID, e.srcDir())
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives})
	e.getArchives(repo.ID, "")
	e.getDir(repo.ID, "a1", "", "") // ohne Regel für list: leer, aber gespeichert
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives},
		fakeRule{Cmd: "create", SleepMS: 800, Stdout: fakeCreate})
	id := e.startRun(p.ID)
	time.Sleep(200 * time.Millisecond)
	r := e.getArchives(repo.ID, "?fresh=1")
	if !r.Cached || !r.Busy || len(r.Archives) != 2 {
		t.Fatalf("busy %+v", r)
	}
	d := e.getDir(repo.ID, "a1", "", "&fresh=1")
	if !d.Cached || !d.Busy {
		t.Fatalf("busy content %+v", d)
	}
	e.waitRun(id)
	// Ohne Eintrag bleibt es bei 409.
	e.fake.setRules(fakeRule{Cmd: "create", SleepMS: 800, Stdout: fakeCreate})
	id = e.startRun(p.ID)
	time.Sleep(200 * time.Millisecond)
	if r := e.do(e.admin, "GET", "/repositories/"+itoa(int(repo.ID))+"/archives", nil); r.code != 409 {
		t.Fatalf("busy without cache %d %s", r.code, r.body)
	}
	e.waitRun(id)
}

func TestArchiveContentCache(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("docs", "/srv/borg/docs", "pw")
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives},
		fakeRule{Cmd: "list", Contains: "::a1", Stdout: fakeTreeLines})
	e.getArchives(repo.ID, "")
	e.fake.reset()

	root := e.getDir(repo.ID, "a1", "", "")
	if root.Cached || len(root.Entries) != 1 || root.Entries[0].Path != "srv" {
		t.Fatalf("root %+v", root)
	}
	// Ein Aufruf für die Wurzel bedient alle Ebenen darunter.
	docs := e.getDir(repo.ID, "a1", "srv/data/docs", "")
	if !docs.Cached || len(docs.Entries) != 3 || docs.Entries[0].Type != "d" || docs.Entries[1].Path != "srv/data/docs/sub" ||
		docs.Entries[2].Path != "srv/data/docs/a.txt" || docs.Entries[2].Size != 12 {
		t.Fatalf("docs %+v", docs)
	}
	if empty := e.getDir(repo.ID, "a1", "srv/data/docs/empty", ""); !empty.Cached || len(empty.Entries) != 0 {
		t.Fatalf("empty %+v", empty)
	}
	if missing := e.getDir(repo.ID, "a1", "srv/nothing", ""); !missing.Cached || len(missing.Entries) != 0 {
		t.Fatalf("missing %+v", missing)
	}
	if n := e.countCalls("list", "::a1"); n != 1 {
		t.Fatalf("borg list called %d times", n)
	}
	if fr := e.getDir(repo.ID, "a1", "srv/data/docs", "&fresh=1"); fr.Cached || len(fr.Entries) != 3 {
		t.Fatalf("fresh %+v", fr)
	}
	if n := e.countCalls("list", "::a1"); n != 2 {
		t.Fatalf("fresh did not call borg (%d)", n)
	}

	// Großer Teilbaum: nur die verlangte Ebene wird abgelegt.
	e.m.treeBudget = 2
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives},
		fakeRule{Cmd: "list", Contains: "::a2", Stdout: fakeTreeLines})
	big := e.getDir(repo.ID, "a2", "srv/data/docs", "&fresh=1")
	if big.Cached || len(big.Entries) != 3 {
		t.Fatalf("big %+v", big)
	}
	if again := e.getDir(repo.ID, "a2", "srv/data/docs", ""); !again.Cached || len(again.Entries) != 3 {
		t.Fatalf("level cache %+v", again)
	}
	if sub := e.getDir(repo.ID, "a2", "srv/data/docs/sub", ""); sub.Cached {
		t.Fatalf("deeper level must not be cached %+v", sub)
	}

	// Ohne gültige Liste gilt kein Inhalt; eine frische Liste ohne a1 räumt ihn weg.
	e.m.invalidateArchives(repo.URL)
	if _, _, ok := e.m.cachedArchiveDir(repo, "a1", ""); ok {
		t.Fatal("content valid without list")
	}
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: `{"archives":[{"id":"id2","name":"a2","start":"2026-11-29T03:00:00.000000"}]}`})
	e.getArchives(repo.ID, "")
	if _, err := os.Stat(e.m.archiveContentDir(repo.URL, "a1")); !os.IsNotExist(err) {
		t.Fatalf("content of vanished archive kept: %v", err)
	}
	if _, err := os.Stat(e.m.archiveContentDir(repo.URL, "a2")); err != nil {
		t.Fatalf("content of a2 gone: %v", err)
	}
	// Gleicher Name, andere ID (neu angelegt): alter Inhalt weg.
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: `{"archives":[{"id":"id9","name":"a2","start":"2026-11-29T03:00:00.000000"}]}`})
	e.getArchives(repo.ID, "?fresh=1")
	if _, err := os.Stat(e.m.archiveContentDir(repo.URL, "a2")); !os.IsNotExist(err) {
		t.Fatalf("content with other id kept: %v", err)
	}
}

func TestListCacheTrim(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("docs", "/srv/borg/docs", "pw")
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives},
		fakeRule{Cmd: "list", Stdout: fakeTreeLines})
	e.getArchives(repo.ID, "")
	e.getDir(repo.ID, "a1", "", "")
	old := e.m.archiveContentDir(repo.URL, "a1")
	files, _ := filepath.Glob(filepath.Join(old, "t-*"))
	if len(files) != 1 {
		t.Fatalf("tree files %v", files)
	}
	past := time.Now().Add(-time.Hour)
	os.Chtimes(files[0], past, past)
	// Eine liegengebliebene Zwischendatei.
	part := filepath.Join(e.m.listCacheDir(), ".part-x")
	os.WriteFile(part, []byte("x"), 0o600)
	os.Chtimes(part, past.Add(-time.Hour), past.Add(-time.Hour))

	st, _ := os.Stat(files[0])
	list, _ := os.Stat(filepath.Join(e.m.repoCacheDir(repo.URL), "archives.json.gz"))
	e.m.listCache().max = st.Size() + list.Size() + 10
	e.getDir(repo.ID, "a2", "", "")
	if _, err := os.Stat(files[0]); !os.IsNotExist(err) {
		t.Fatal("oldest file not trimmed")
	}
	if _, err := os.Stat(filepath.Join(e.m.repoCacheDir(repo.URL), "archives.json.gz")); err != nil {
		t.Fatal("recently read list trimmed")
	}
	if _, err := os.Stat(part); !os.IsNotExist(err) {
		t.Fatal("stale part file kept")
	}
}

func prefetchSetup(m *Module) {
	m.prefetchOn = true
	m.prefetchDelay = 50 * time.Millisecond
	m.prefetchPause = 10 * time.Millisecond
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timeout: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// syncBuf sammelt Log-Ausgaben aus mehreren Goroutinen.
type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// Scheitert das Vorausladen, nennt das Log die Kennung der Meldung von Borg, nie deren Text
// (der Pfade tragen kann).
func TestPrefetchFailureLogsMsgID(t *testing.T) {
	var buf syncBuf
	e := newEnvWith(t, func(m *Module) {
		prefetchSetup(m)
		m.log = slog.New(slog.NewTextHandler(&buf, nil))
	})
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", RC: 2, Stderr: []string{
		`{"type":"log_message","levelname":"ERROR","msgid":"LockTimeout","message":"Failed to create/acquire the lock /srv/borg/geheim/lock.exclusive (timeout)."}`}})
	e.localRepo("docs", "/srv/borg/docs", "pw")
	e.m.kickPrefetch()
	waitUntil(t, "failure logged", func() bool { return strings.Contains(buf.String(), "prefetch archive list failed") })
	out := buf.String()
	if !strings.Contains(out, "msgid=LockTimeout") || strings.Contains(out, "geheim") {
		t.Fatalf("log %s", out)
	}
}

func TestPrefetchAfterStartAndRun(t *testing.T) {
	e := newEnvWith(t, prefetchSetup)
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives})
	repo := e.localRepo("docs", "/srv/borg/docs", "pw")
	e.m.kickPrefetch() // ein neues Repository nimmt der nächste Durchgang mit
	waitUntil(t, "list after start", func() bool { _, ok := e.m.cachedArchives(repo); return ok })
	if r := e.getArchives(repo.ID, ""); !r.Cached {
		t.Fatalf("not prefetched %+v", r)
	}

	p := e.singlePlan(repo.ID, e.srcDir())
	before := e.countCalls("info", "--last")
	e.waitRun(e.startRun(p.ID))
	waitUntil(t, "list after run", func() bool { _, ok := e.m.cachedArchives(repo); return ok })
	if n := e.countCalls("info", "--last"); n != before+1 {
		t.Fatalf("prefetch calls %d, want %d", n, before+1)
	}
	// Archivinhalte werden nie vorausgeladen.
	if n := e.countCalls("list", "--json-lines"); n != 0 {
		t.Fatalf("content prefetched (%d)", n)
	}
}

func TestPrefetchYieldsToRun(t *testing.T) {
	e := newEnvWith(t, prefetchSetup)
	e.fake.setRules(fakeRule{Cmd: "info", Contains: "--last", Count: 1, SleepMS: 8000, Stdout: fakeInfoArchives},
		fakeRule{Cmd: "info", Contains: "--last", Stdout: fakeInfoArchives})
	repo := e.localRepo("docs", "/srv/borg/docs", "pw")
	p := e.singlePlan(repo.ID, e.srcDir())
	e.m.kickPrefetch()
	waitUntil(t, "prefetch running", func() bool { return e.m.prefetchRunning(repo.URL) != nil })
	start := time.Now()
	run := e.waitRun(e.startRun(p.ID))
	if run.Status != statusOK {
		t.Fatalf("run %+v", run.Run)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("run waited for prefetch: %v", d)
	}
	// Danach holt das Vorausladen die Liste nach.
	waitUntil(t, "list after run", func() bool { _, ok := e.m.cachedArchives(repo); return ok })
}
