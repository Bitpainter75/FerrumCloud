package files

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/Bitpainter75/FerrumCloud/internal/settings"
)

// Dateiwächter: meldet das Betriebssystem eine Änderung in einem Bereich (Dateimanager, SMB auf
// demselben Rechner, Docker-Volume), gleicht der Indexer genau diesen Pfad ab, statt bis zum
// nächsten Abgleich (cfg.files.scanMinutes) zu warten. Der regelmäßige Abgleich läuft trotzdem
// weiter: Netzlaufwerke melden oft nichts, und eine verpasste Meldung holt er nach.
//
// inotify ist nicht rekursiv, deshalb wird jeder Ordner einzeln angemeldet und ein neuer Ordner
// beim Anlegen nachgemeldet. Symlinks werden nie angemeldet, der interne Ordner .ferrumnix auch
// nicht. Der Wächter löst nur Abgleiche aus; was in den Index kommt, entscheidet wie immer
// Indexer.Scan über os.Root, der selbst keinem Symlink folgt. Der Indexer schreibt nichts in die
// Bereiche, ein Kreislauf aus eigenen Meldungen kann also nicht entstehen; Schreibvorgänge von
// FerrumCloud selbst führen höchstens zu einem zweiten, billigen Abgleich desselben Pfads.

// Vorgaben: Meldungen werden gesammelt und frühestens nach watchDelay abgearbeitet; Liste der
// Bereiche und Einstellung werden alle watchResync neu geprüft.
const (
	watchDelay  = 2 * time.Second
	watchResync = 30 * time.Second
)

type watchKey struct {
	area int64
	path string // relativ zum Bereich, mit "/"
}

type watchedArea struct {
	area   Area
	root   string              // absoluter Pfad des Bereichs
	dirs   map[string]struct{} // angemeldete Ordner, relativ ("" ist die Wurzel)
	failed bool                // Grenze erreicht oder Anmelden gescheitert: nur noch Abgleich
}

type fileWatcher struct {
	m      *Module
	delay  time.Duration
	resync time.Duration
	// add meldet einen Ordner an; austauschbar für Tests (Grenze des Systems nachstellen).
	add func(w *fsnotify.Watcher, path string) error

	mu      sync.Mutex
	w       *fsnotify.Watcher // nil, solange der Wächter aus ist
	areas   map[int64]*watchedArea
	pending map[watchKey]struct{}
	kick    chan struct{}
}

func newFileWatcher(m *Module) *fileWatcher {
	return &fileWatcher{
		m:       m,
		delay:   watchDelay,
		resync:  watchResync,
		add:     func(w *fsnotify.Watcher, p string) error { return w.Add(p) },
		areas:   map[int64]*watchedArea{},
		pending: map[watchKey]struct{}{},
		kick:    make(chan struct{}, 1),
	}
}

// resyncNow lässt den Wächter die Liste der Bereiche sofort neu prüfen, ohne zu warten.
func (fw *fileWatcher) resyncNow() {
	select {
	case fw.kick <- struct{}{}:
	default:
	}
}

// run ist die Schleife des Wächters; sie endet mit ctx und schließt dann alles.
func (fw *fileWatcher) run(ctx context.Context) {
	ticker := time.NewTicker(fw.resync)
	defer ticker.Stop()
	defer fw.shutdown()

	fw.sync(ctx)
	var flush <-chan time.Time
	busy := false
	done := make(chan struct{}, 1) // gepuffert: endet run vorher, bleibt der Abgleich nicht hängen
	arm := func() {
		if flush == nil && !busy {
			flush = time.After(fw.delay)
		}
	}

	for {
		var events chan fsnotify.Event
		var errs chan error
		fw.mu.Lock()
		if fw.w != nil {
			events, errs = fw.w.Events, fw.w.Errors
		}
		fw.mu.Unlock()

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fw.sync(ctx)
		case <-fw.kick:
			fw.sync(ctx)
		case ev, ok := <-events:
			if !ok {
				continue
			}
			if fw.handle(ev) {
				arm()
			}
		case err, ok := <-errs:
			if !ok {
				continue
			}
			// Läuft die Warteschlange des Kernels über, sind Meldungen verloren: dann alle
			// beobachteten Bereiche ganz abgleichen.
			if errors.Is(err, fsnotify.ErrEventOverflow) {
				fw.m.log.Warn("file watcher overflow, rescanning watched areas")
				fw.mu.Lock()
				for id := range fw.areas {
					fw.pending[watchKey{area: id}] = struct{}{}
				}
				fw.mu.Unlock()
				arm()
			} else {
				fw.m.log.Warn("file watcher", "error", err)
			}
		case <-flush:
			flush = nil
			fw.mu.Lock()
			batch := fw.pending
			fw.pending = map[watchKey]struct{}{}
			areas := map[int64]Area{}
			for id, wa := range fw.areas {
				areas[id] = wa.area
			}
			fw.mu.Unlock()
			if len(batch) == 0 {
				continue
			}
			busy = true
			go func() {
				fw.process(ctx, batch, areas)
				done <- struct{}{}
			}()
		case <-done:
			busy = false
			fw.mu.Lock()
			more := len(fw.pending) > 0
			fw.mu.Unlock()
			if more {
				arm()
			}
		}
	}
}

// enabled liest die Einstellung cfg.files.watch.
func (fw *fileWatcher) enabled(ctx context.Context) bool {
	return fw.m.cfg().BoolValue(ctx, settings.FilesWatch)
}

// sync bringt die angemeldeten Bereiche auf den Stand der Datenbank und der Einstellung.
func (fw *fileWatcher) sync(ctx context.Context) {
	if !fw.enabled(ctx) {
		fw.shutdown()
		return
	}
	list, err := fw.m.areas.List(ctx)
	if err != nil {
		if ctx.Err() == nil {
			fw.m.log.Warn("file watcher: list areas", "error", err)
		}
		return
	}

	fw.mu.Lock()
	defer fw.mu.Unlock()
	if fw.w == nil {
		w, err := fsnotify.NewWatcher()
		if err != nil {
			// Ohne Wächter bleibt es beim regelmäßigen Abgleich.
			fw.m.log.Warn("file watcher unavailable, relying on periodic scan", "error", err)
			return
		}
		fw.w = w
	}
	seen := map[int64]bool{}
	for _, a := range list {
		seen[a.ID] = true
		if _, ok := fw.areas[a.ID]; ok {
			continue
		}
		wa := &watchedArea{area: a, root: filepath.Clean(fw.m.areas.AbsRoot(a)), dirs: map[string]struct{}{}}
		fw.areas[a.ID] = wa
		fw.addTree(wa, "")
	}
	for id, wa := range fw.areas {
		if !seen[id] {
			fw.dropTree(wa, "")
			delete(fw.areas, id)
		}
	}
}

// shutdown schließt den Wächter und vergisst alle Anmeldungen.
func (fw *fileWatcher) shutdown() {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	if fw.w != nil {
		fw.w.Close()
		fw.w = nil
	}
	fw.areas = map[int64]*watchedArea{}
	fw.pending = map[watchKey]struct{}{}
}

// addTree meldet den Ordner rel und alle Ordner darunter an. Gegangen wird über os.Root wie
// beim Abgleich; Symlinks und .ferrumnix werden übersprungen. Erreicht das System seine Grenze
// für Anmeldungen, fällt der ganze Bereich auf den Abgleich zurück. Aufruf mit fw.mu.
func (fw *fileWatcher) addTree(wa *watchedArea, rel string) {
	if wa.failed || fw.w == nil {
		return
	}
	root, err := fw.m.areas.Open(wa.area)
	if err != nil {
		return
	}
	defer root.Close()
	start := rel
	if start == "" {
		start = "."
	}
	_ = fs.WalkDir(root.FS(), start, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == start {
				return err
			}
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		r := p
		if r == "." {
			r = ""
		}
		if r != "" && (isInternalName(firstSegment(r)) || isNASSystemName(d.Name())) {
			return fs.SkipDir
		}
		if _, ok := wa.dirs[r]; ok {
			return nil
		}
		if err := fw.add(fw.w, filepath.Join(wa.root, filepath.FromSlash(r))); err != nil {
			if errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EMFILE) {
				fw.m.log.Warn("file watcher limit reached, area falls back to periodic scan",
					"area", wa.area.ID, "name", wa.area.Name, "error", err)
				fw.dropTree(wa, "")
				wa.failed = true
				return fs.SkipAll
			}
			// Einzelner Ordner nicht lesbar oder schon wieder weg: überspringen.
			return fs.SkipDir
		}
		wa.dirs[r] = struct{}{}
		return nil
	})
}

// dropTree meldet rel und alle Ordner darunter ab. Wichtig beim Umbenennen: inotify behält die
// Anmeldung am verschobenen Ordner, meldete sonst also weiter unter dem alten Namen. Aufruf mit
// fw.mu.
func (fw *fileWatcher) dropTree(wa *watchedArea, rel string) {
	for d := range wa.dirs {
		if rel == "" || d == rel || strings.HasPrefix(d, rel+"/") {
			if fw.w != nil {
				_ = fw.w.Remove(filepath.Join(wa.root, filepath.FromSlash(d)))
			}
			delete(wa.dirs, d)
		}
	}
}

// handle nimmt eine Meldung entgegen und merkt den Pfad zum Abgleich vor. Gibt zurück, ob
// etwas vorgemerkt wurde.
func (fw *fileWatcher) handle(ev fsnotify.Event) bool {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	wa, rel := fw.locate(ev.Name)
	if wa == nil || rel == "" || isInternalName(firstSegment(rel)) {
		return false
	}
	if ev.Has(fsnotify.Remove) || ev.Has(fsnotify.Rename) {
		fw.dropTree(wa, rel)
	}
	if ev.Has(fsnotify.Create) {
		// Ein neuer Ordner (kein Symlink) wird mit allem darin angemeldet. Was darin entstand,
		// bevor die Anmeldung griff, holt der Abgleich des Ordners herein.
		if st, err := os.Lstat(ev.Name); err == nil && st.IsDir() && st.Mode()&fs.ModeSymlink == 0 {
			fw.addTree(wa, rel)
		}
	}
	fw.pending[watchKey{area: wa.area.ID, path: rel}] = struct{}{}
	return true
}

// locate ordnet einen absoluten Pfad seinem Bereich zu. Aufruf mit fw.mu.
func (fw *fileWatcher) locate(name string) (*watchedArea, string) {
	name = filepath.Clean(name)
	var best *watchedArea
	for _, wa := range fw.areas {
		if wa.failed || !within(name, wa.root) {
			continue
		}
		if best == nil || len(wa.root) > len(best.root) {
			best = wa
		}
	}
	if best == nil {
		return nil, ""
	}
	rel, err := filepath.Rel(best.root, name)
	if err != nil || rel == "." {
		return best, ""
	}
	return best, filepath.ToSlash(rel)
}

// process gleicht die gesammelten Pfade ab. Liegt ein Pfad unter einem anderen, der ohnehin
// abgeglichen wird, entfällt er. Danach Textleser und, bei Eingängen, den Eingangslauf anstoßen.
func (fw *fileWatcher) process(ctx context.Context, batch map[watchKey]struct{}, areas map[int64]Area) {
	byArea := map[int64][]string{}
	for k := range batch {
		byArea[k.area] = append(byArea[k.area], k.path)
	}
	for id, paths := range byArea {
		a, ok := areas[id]
		if !ok {
			continue
		}
		for _, p := range reducePaths(paths) {
			if ctx.Err() != nil {
				return
			}
			if _, err := fw.m.index.Scan(ctx, a, p); err != nil && ctx.Err() == nil {
				fw.m.log.Warn("file watcher scan", "area", id, "path", p, "error", err)
			}
			fw.m.kickIfInbox(ctx, id, parentOf(p))
		}
	}
	fw.m.wake()
}

// reducePaths entfernt doppelte Pfade und solche, deren Ordner selbst in der Liste steht. ""
// (der ganze Bereich) schluckt alles.
func reducePaths(paths []string) []string {
	sort.Strings(paths)
	var out []string
	for _, p := range paths {
		if len(out) > 0 {
			last := out[len(out)-1]
			if last == "" || p == last || strings.HasPrefix(p, last+"/") {
				continue
			}
		}
		out = append(out, p)
	}
	return out
}

// firstSegment ist der erste Teil eines relativen Pfads.
func firstSegment(p string) string {
	if i := strings.IndexByte(p, '/'); i >= 0 {
		return p[:i]
	}
	return p
}

// watchedDirs sagt, wie viele Ordner eines Bereichs angemeldet sind und ob er auf den Abgleich
// zurückgefallen ist (für Tests und Fehlersuche).
func (fw *fileWatcher) watchedDirs(areaID int64) (n int, failed, ok bool) {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	wa, ok := fw.areas[areaID]
	if !ok {
		return 0, false, false
	}
	return len(wa.dirs), wa.failed, true
}

// isWatched sagt, ob der Ordner rel eines Bereichs angemeldet ist.
func (fw *fileWatcher) isWatched(areaID int64, rel string) bool {
	fw.mu.Lock()
	defer fw.mu.Unlock()
	wa, ok := fw.areas[areaID]
	if !ok {
		return false
	}
	_, ok = wa.dirs[rel]
	return ok
}
