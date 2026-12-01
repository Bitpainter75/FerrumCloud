package backup

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func (e *env) startDiff(repoID int64, older, newer string, want int) Diff {
	e.t.Helper()
	var d Diff
	e.mustDo("POST", "/repositories/"+itoa(int(repoID))+"/diff", map[string]string{"older": older, "newer": newer}, want).json(e.t, &d)
	return d
}

func (e *env) waitDiff(id string) Diff {
	e.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		var d Diff
		e.mustDo("GET", "/diffs/"+id, nil, 200).json(e.t, &d)
		if d.Status != diffRunning {
			return d
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("diff %s still running", id)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

type diffPageResp struct {
	Total int         `json:"total"`
	Items []DiffEntry `json:"items"`
}

func TestDiffRunParseQueryAndCache(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("lokal", "/srv/repo", "geheim")
	e.fake.reset()
	d := e.startDiff(repo.ID, "a-1", "a-2", 202)
	if !validDiffID(d.ID) || d.Older != "a-1" || d.Newer != "a-2" {
		t.Fatalf("start %+v", d)
	}
	d = e.waitDiff(d.ID)
	if d.Status != diffOK || d.Truncated {
		t.Fatalf("diff %+v", d)
	}
	// src (nur Zeit, Ordner) fällt weg.
	if d.Entries != 8 {
		t.Fatalf("entries %d", d.Entries)
	}
	s := d.Summary
	if s.Added != 1 || s.Removed != 1 || s.Modified != 2 || s.Mode != 1 || s.Owner != 1 || s.DirsAdded != 1 || s.DirsRemoved != 1 ||
		s.BytesAdded != 5009 || s.BytesRemoved != 7 {
		t.Fatalf("summary %+v", s)
	}
	calls := e.fake.calls()
	if len(calls) != 1 {
		t.Fatalf("calls %+v", calls)
	}
	want := []string{"diff", "--warning", "--log-json", "--json-lines", "/srv/repo::a-1", "a-2"}
	if !slices.Equal(calls[0].Args, want) || calls[0].Env["BORG_PASSPHRASE"] != "geheim" {
		t.Fatalf("args %v", calls[0].Args)
	}

	// Einträge: Filter, Suche, Ordner, Sortierung, Seiten.
	var p diffPageResp
	e.mustDo("GET", "/diffs/"+d.ID+"/entries", nil, 200).json(t, &p)
	if p.Total != 8 || p.Items[0].Path != "src/a/b/f2" {
		t.Fatalf("all %+v", p)
	}
	e.mustDo("GET", "/diffs/"+d.ID+"/entries?change=added,removed", nil, 200).json(t, &p)
	if p.Total != 4 {
		t.Fatalf("added,removed %+v", p)
	}
	e.mustDo("GET", "/diffs/"+d.ID+"/entries?sort=size&desc=1&limit=1", nil, 200).json(t, &p)
	if p.Total != 8 || len(p.Items) != 1 || p.Items[0].Path != "src/new/big" || *p.Items[0].SizeNew != 5000 {
		t.Fatalf("size %+v", p)
	}
	e.mustDo("GET", "/diffs/"+d.ID+"/entries?dir=src/a&q=F", nil, 200).json(t, &p)
	if p.Total != 2 || p.Items[0].Path != "src/a/b/f2" || p.Items[1].Path != "src/a/f1" || p.Items[1].NewMode != "-rw-------" {
		t.Fatalf("dir+q %+v", p)
	}
	e.mustDo("GET", "/diffs/"+d.ID+"/entries?offset=7", nil, 200).json(t, &p)
	if len(p.Items) != 1 {
		t.Fatalf("offset %+v", p)
	}
	if r := e.do(e.admin, "GET", "/diffs/"+d.ID+"/entries?change=bogus", nil); r.code != 400 || r.errCode() != "invalid_change" {
		t.Fatalf("bad change %d %s", r.code, r.body)
	}
	if r := e.do(e.admin, "GET", "/diffs/"+d.ID+"/entries?dir=../x", nil); r.code != 400 {
		t.Fatalf("bad dir %d", r.code)
	}

	// Baum: auto steigt durch "src" ab.
	var tree DiffTree
	e.mustDo("GET", "/diffs/"+d.ID+"/tree?auto=1", nil, 200).json(t, &tree)
	if tree.Dir != "src" || len(tree.Folders) != 3 || tree.Folders[0].Name != "a" || tree.Folders[0].Counts.Modified != 2 ||
		tree.Total.Total != 6 {
		t.Fatalf("tree %+v", tree)
	}
	for _, f := range tree.Folders {
		if f.Name == "new" && (f.Change != chAdded || f.Counts.Added != 1 || f.Counts.BytesAdded != 5000) {
			t.Fatalf("new %+v", f)
		}
	}

	// Zweiter Aufruf: aus dem Zwischenspeicher, auch nach dem Vergessen im Speicher.
	e.m.forgetDiffs(func(*diffFile) bool { return true })
	again := e.startDiff(repo.ID, "a-1", "a-2", 200)
	if !again.Cached || again.ID != d.ID || again.Summary != d.Summary {
		t.Fatalf("cached %+v", again)
	}
	if len(e.fake.calls()) != 1 {
		t.Fatal("borg called again")
	}
	if _, err := os.Stat(e.m.diffPath(repo.ID, d.ID)); err != nil {
		t.Fatal(err)
	}

	// Archiv löschen räumt den Zwischenspeicher des Repositorys.
	e.mustDo("DELETE", "/repositories/"+itoa(int(repo.ID))+"/archives/a-1", nil, 200)
	if r := e.do(e.admin, "GET", "/diffs/"+d.ID, nil); r.code != 404 {
		t.Fatalf("after archive delete %d", r.code)
	}
	e.startDiff(repo.ID, "a-1", "a-2", 202)
	e.waitDiff(d.ID)
	e.mustDo("DELETE", "/repositories/"+itoa(int(repo.ID)), nil, 200)
	if _, err := os.Stat(filepath.Join(e.m.diffDir(), itoa(int(repo.ID)))); !os.IsNotExist(err) {
		t.Fatalf("cache left after repo delete: %v", err)
	}
}

func TestDiffValidationBusyAndAdmin(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("lokal", "/srv/repo", "x")
	base := "/repositories/" + itoa(int(repo.ID)) + "/diff"
	for _, body := range []map[string]string{{"older": "a", "newer": "a"}, {"older": "-x", "newer": "a"}, {"older": "a/b", "newer": "c"}} {
		if r := e.do(e.admin, "POST", base, body); r.code != 400 || r.errCode() != "invalid_archive" {
			t.Fatalf("%v: %d %s", body, r.code, r.body)
		}
	}
	if r := e.do(e.admin, "POST", "/repositories/99/diff", map[string]string{"older": "a", "newer": "b"}); r.code != 404 {
		t.Fatalf("unknown repo %d", r.code)
	}
	if r := e.do(e.user, "POST", base, map[string]string{"older": "a", "newer": "b"}); r.code != 403 {
		t.Fatalf("non-admin %d", r.code)
	}
	if r := e.do(e.user, "GET", "/diffs/"+strings.Repeat("a", 32), nil); r.code != 403 {
		t.Fatalf("non-admin get %d", r.code)
	}
	for _, id := range []string{"x", strings.Repeat("a", 32), strings.Repeat("A", 32), strings.Repeat("a", 31) + "."} {
		if r := e.do(e.admin, "GET", "/diffs/"+id, nil); r.code != 404 {
			t.Fatalf("id %q: %d", id, r.code)
		}
	}
	unlock, ok := e.m.tryLockRepo(repo.URL)
	if !ok {
		t.Fatal("lock")
	}
	if r := e.do(e.admin, "POST", base, map[string]string{"older": "a", "newer": "b"}); r.code != 409 || r.errCode() != "repository_busy" {
		t.Fatalf("busy %d %s", r.code, r.body)
	}
	unlock()
	if slices.Contains(e.fake.cmds(), "diff") {
		t.Fatal("borg called")
	}
}

func TestDiffLimitCancelAndFailure(t *testing.T) {
	e := newEnv(t)
	repo := e.localRepo("lokal", "/srv/repo", "x")
	e.m.diffs().max = 3
	d := e.waitDiff(e.startDiff(repo.ID, "a-1", "a-2", 202).ID)
	if d.Status != diffOK || !d.Truncated || d.Entries > 3 {
		t.Fatalf("limit %+v", d)
	}
	e.m.diffs().max = diffMaxEntriesDefault

	// Abbrechen: der Lauf hält die Sperre, bis er endet.
	e.fake.setRules(fakeRule{Cmd: "diff", SleepMS: 10000, Stdout: ""})
	run := e.startDiff(repo.ID, "b-1", "b-2", 202)
	if r := e.do(e.admin, "GET", "/diffs/"+run.ID+"/entries", nil); r.code != 409 || r.errCode() != "diff_not_ready" {
		t.Fatalf("entries while running %d %s", r.code, r.body)
	}
	if r := e.do(e.admin, "GET", "/repositories/"+itoa(int(repo.ID))+"/archives", nil); r.code != 409 {
		t.Fatalf("archives while diff runs %d", r.code)
	}
	if again := e.startDiff(repo.ID, "b-1", "b-2", 202); again.ID != run.ID {
		t.Fatal("second start did not join")
	}
	e.mustDo("POST", "/diffs/"+run.ID+"/cancel", nil, 200)
	if d := e.waitDiff(run.ID); d.Status != diffCancelled {
		t.Fatalf("cancel %+v", d)
	}
	if r := e.do(e.admin, "POST", "/diffs/"+run.ID+"/cancel", nil); r.code != 409 {
		t.Fatalf("cancel twice %d", r.code)
	}

	// Fehler von Borg.
	e.fake.setRules(fakeRule{Cmd: "diff", RC: 2, Stderr: []string{
		`{"type":"log_message","levelname":"ERROR","message":"Archive b-9 does not exist","msgid":"Archive.DoesNotExist"}`}})
	f := e.waitDiff(e.startDiff(repo.ID, "b-1", "b-9", 202).ID)
	if f.Status != diffFailed || f.Message != "archive_missing" {
		t.Fatalf("failed %+v", f)
	}
	// Ein neuer Versuch startet neu statt den Fehler zu liefern.
	e.fake.setRules()
	if n := e.startDiff(repo.ID, "b-1", "b-9", 202); n.Status != diffRunning {
		t.Fatalf("retry %+v", n)
	}
}

func TestDiffParseLine(t *testing.T) {
	e, ok := parseDiffLine([]byte(`{"changes": [{"type": "added link"}], "path": "/x/l"}`))
	if !ok || e.Path != "x/l" || e.Change != chAdded || !e.IsLink {
		t.Fatalf("%+v", e)
	}
	e, _ = parseDiffLine([]byte(`{"changes": [{"type": "modified"}, {"type": "ctime"}], "path": "f"}`))
	if e.Change != chModified || !slices.Equal(e.Kinds, []string{chModified, chTime}) || e.Added != 0 {
		t.Fatalf("%+v", e)
	}
	e, _ = parseDiffLine([]byte(`{"changes": [{"type": "something new"}], "path": "f"}`))
	if e.Change != chOther {
		t.Fatalf("%+v", e)
	}
	for _, bad := range []string{"", "text", `{"path": "", "changes": [{"type": "added"}]}`, `{"path": "a", "changes": []}`} {
		if _, ok := parseDiffLine([]byte(bad)); ok {
			t.Fatalf("accepted %q", bad)
		}
	}
}

func TestDiffCleanupKeepsNewest(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.m.diffDir(), "1")
	os.MkdirAll(dir, 0o700)
	now := time.Now()
	for i := 0; i < diffKeepFiles+5; i++ {
		p := filepath.Join(dir, strings.Repeat("0", 30)+itoa(10+i)+".json.gz")
		os.WriteFile(p, []byte("x"), 0o600)
		os.Chtimes(p, now.Add(-time.Duration(i)*time.Minute), now.Add(-time.Duration(i)*time.Minute))
	}
	old := filepath.Join(e.m.diffDir(), "2", strings.Repeat("b", 32)+".json.gz")
	os.MkdirAll(filepath.Dir(old), 0o700)
	os.WriteFile(old, []byte("x"), 0o600)
	os.Chtimes(old, now.Add(-40*24*time.Hour), now.Add(-40*24*time.Hour))
	e.m.cleanupDiffs()
	left, _ := filepath.Glob(filepath.Join(e.m.diffDir(), "*", "*.json.gz"))
	if len(left) != diffKeepFiles {
		t.Fatalf("left %d", len(left))
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("old file kept")
	}
	if _, err := os.Stat(filepath.Join(dir, strings.Repeat("0", 30)+"10.json.gz")); err != nil {
		t.Fatal("newest removed")
	}
}
