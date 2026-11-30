package files

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/Bitpainter75/FerrumCloud/internal/settings"
)

// startWatcher startet den Wächter mit kurzen Zeiten und wartet, bis der Bereich angemeldet ist.
func startWatcher(t *testing.T, e *env, a Area) *fileWatcher {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("Dateiwächter wird nur unter Linux geprüft")
	}
	fw := e.m.watcher
	fw.delay = 30 * time.Millisecond
	fw.resync = 50 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		fw.run(ctx)
		close(stopped)
	}()
	t.Cleanup(func() {
		cancel()
		<-stopped
	})
	waitFor(t, "area watched", func() bool {
		n, _, ok := fw.watchedDirs(a.ID)
		return ok && n > 0
	})
	return fw
}

// waitFor fragt cond, bis sie stimmt oder die Frist abläuft.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

func (e *env) indexed(a Area, p string) bool {
	var n int
	if err := e.db.QueryRow("SELECT count(*) FROM files WHERE area_id = ? AND path = ?", a.ID, p).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n > 0
}

func (e *env) indexedSize(a Area, p string) int64 {
	var n int64
	_ = e.db.QueryRow("SELECT size FROM files WHERE area_id = ? AND path = ?", a.ID, p).Scan(&n)
	return n
}

func TestWatcherPicksUpOutsideChanges(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	startWatcher(t, e, a)

	// neue Datei
	if err := os.WriteFile(filepath.Join(root, "neu.txt"), []byte("hallo"), 0o640); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "new file", func() bool { return e.indexed(a, "neu.txt") })

	// geänderte Datei
	if err := os.WriteFile(filepath.Join(root, "neu.txt"), []byte("hallo welt, länger"), 0o640); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "changed file", func() bool { return e.indexedSize(a, "neu.txt") == int64(len("hallo welt, länger")) })

	// umbenannt
	if err := os.Rename(filepath.Join(root, "neu.txt"), filepath.Join(root, "anders.txt")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "renamed file", func() bool { return e.indexed(a, "anders.txt") && !e.indexed(a, "neu.txt") })

	// gelöscht
	if err := os.Remove(filepath.Join(root, "anders.txt")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "deleted file", func() bool { return !e.indexed(a, "anders.txt") })
}

func TestWatcherNewFolderWithContent(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	fw := startWatcher(t, e, a)

	// Datei entsteht sofort, also womöglich bevor der Ordner angemeldet ist; der Abgleich des
	// neuen Ordners muss sie trotzdem finden.
	if err := os.MkdirAll(filepath.Join(root, "Neu", "Tief"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "Neu", "Tief", "a.txt"), []byte("x"), 0o640); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "file in new folder", func() bool { return e.indexed(a, "Neu/Tief/a.txt") })
	waitFor(t, "new folder watched", func() bool { return fw.isWatched(a.ID, "Neu/Tief") })

	// Später in den neuen Ordner gelegt: kommt über die nachgemeldete Anmeldung.
	if err := os.WriteFile(filepath.Join(root, "Neu", "Tief", "b.txt"), []byte("y"), 0o640); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "later file", func() bool { return e.indexed(a, "Neu/Tief/b.txt") })

	// Ordner umbenennen: die alte Anmeldung geht, neue Dateien erscheinen unter dem neuen Namen.
	if err := os.Rename(filepath.Join(root, "Neu"), filepath.Join(root, "Alt")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "renamed folder", func() bool { return e.indexed(a, "Alt/Tief/a.txt") && !e.indexed(a, "Neu/Tief/a.txt") })
	waitFor(t, "renamed folder watched", func() bool { return fw.isWatched(a.ID, "Alt/Tief") && !fw.isWatched(a.ID, "Neu/Tief") })
	if err := os.WriteFile(filepath.Join(root, "Alt", "Tief", "c.txt"), []byte("z"), 0o640); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "file in renamed folder", func() bool { return e.indexed(a, "Alt/Tief/c.txt") })
	if e.indexed(a, "Neu/Tief/c.txt") {
		t.Fatal("event reported under old folder name")
	}
}

func TestWatcherSkipsInternalAndSymlinks(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".ferrumnix", "tmp"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	fw := startWatcher(t, e, a)

	if fw.isWatched(a.ID, ".ferrumnix") || fw.isWatched(a.ID, ".ferrumnix/tmp") {
		t.Fatal("internal folder must not be watched")
	}
	if fw.isWatched(a.ID, "link") {
		t.Fatal("symlinked folder must not be watched")
	}
	// Ein neu angelegter Symlink auf einen Ordner wird ebenfalls nicht angemeldet.
	if err := os.Symlink(outside, filepath.Join(root, "link2")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "marker.txt"), []byte("m"), 0o640); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "marker", func() bool { return e.indexed(a, "marker.txt") })
	if fw.isWatched(a.ID, "link2") {
		t.Fatal("new symlinked folder must not be watched")
	}
	if e.indexed(a, "link2") || e.indexed(a, ".ferrumnix") {
		t.Fatal("symlink or internal folder in index")
	}
}

func TestWatcherCanBeSwitchedOff(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	fw := startWatcher(t, e, a)

	if err := settings.New(e.db).Set(context.Background(), settings.FilesWatch, "false"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "watcher off", func() bool {
		_, _, ok := fw.watchedDirs(a.ID)
		return !ok
	})
	if err := os.WriteFile(filepath.Join(root, "still.txt"), []byte("s"), 0o640); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if e.indexed(a, "still.txt") {
		t.Fatal("watcher indexed although switched off")
	}

	// Wieder an: der Bereich wird neu angemeldet.
	if err := settings.New(e.db).Set(context.Background(), settings.FilesWatch, "true"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "watcher on again", func() bool {
		n, _, ok := fw.watchedDirs(a.ID)
		return ok && n > 0
	})
}

func TestWatcherFallsBackAtLimit(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	root := e.m.areas.AbsRoot(a)
	if runtime.GOOS != "linux" {
		t.Skip("Dateiwächter wird nur unter Linux geprüft")
	}
	fw := e.m.watcher
	fw.add = func(*fsnotify.Watcher, string) error { return syscall.ENOSPC }
	fw.delay = 30 * time.Millisecond
	fw.resync = 50 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		fw.run(ctx)
		close(stopped)
	}()
	defer func() {
		cancel()
		<-stopped
	}()
	waitFor(t, "fallback", func() bool {
		_, failed, ok := fw.watchedDirs(a.ID)
		return ok && failed
	})
	// Der regelmäßige Abgleich findet die Datei weiterhin.
	if err := os.WriteFile(filepath.Join(root, "spaeter.txt"), []byte("s"), 0o640); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.index.ScanAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !e.indexed(a, "spaeter.txt") {
		t.Fatal("periodic scan must still work")
	}
}

func TestReducePaths(t *testing.T) {
	got := reducePaths([]string{"a/b", "a", "c/d", "c/d", "ab", "c/d/e"})
	want := []string{"a", "ab", "c/d"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v", got)
		}
	}
	if got := reducePaths([]string{"x", "", "y/z"}); len(got) != 1 || got[0] != "" {
		t.Fatalf("whole area must swallow everything, got %v", got)
	}
}
