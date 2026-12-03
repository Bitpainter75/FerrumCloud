package music

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

// Wiedergaben zählen nur in den Musikordnern des Kontos und nur für Musikdateien; die Prüfung
// kommt ohne die Bibliothek aus.
func TestPlayedOnlyInRoots(t *testing.T) {
	e, a, _ := statsEnv(t)
	e.setRoots(e.anna, a, "Musik/Laut")
	play := func(p string) int {
		body := fmt.Sprintf(`{"area":%d,"path":%q,"listened":250}`, a, p)
		return e.req(e.h, e.anna, "POST", "/played", []byte(body), nil).code
	}
	if c := play("Musik/Leise/01.mp3"); c != 404 {
		t.Fatalf("outside roots %d", c)
	}
	if c := play("Musik/Laut/notiz.txt"); c != 404 {
		t.Fatalf("not audio %d", c)
	}
	if c := play("Musik/Laut/01.mp3"); c != 200 {
		t.Fatalf("inside roots %d", c)
	}
	// Die Bibliothek wurde dafür nicht aufgebaut.
	e.m.mu.Lock()
	_, cached := e.m.cache[e.anna.ID]
	e.m.mu.Unlock()
	if cached {
		t.Fatal("library built for /played")
	}
}

// Die Bibliothek gilt lange; der Job music-meta verwirft sie, sobald sich der Bestand ändert,
// auch wenn keine Angaben neu zu lesen sind (etwa eine gelöschte Datei).
func TestMetaJobDropsLibraryOnChange(t *testing.T) {
	e, a, _ := statsEnv(t)
	ctx := context.Background()
	e.m.fillMeta(ctx)
	if _, _, err := e.m.libraryFor(ctx, e.anna); err != nil {
		t.Fatal(err)
	}
	cached := func() bool {
		e.m.mu.Lock()
		defer e.m.mu.Unlock()
		_, ok := e.m.cache[e.anna.ID]
		return ok
	}
	e.m.fillMeta(ctx)
	if !cached() {
		t.Fatal("unchanged stock dropped the library")
	}
	if r := e.req(e.fh, e.anna, "POST", "/delete", []byte(fmt.Sprintf(`{"area":%d,"paths":["Musik/Leise/01.mp3"]}`, a)), nil); r.code != 200 {
		t.Fatalf("delete %d %s", r.code, r.body)
	}
	e.m.fillMeta(ctx)
	if cached() {
		t.Fatal("library kept after a file was deleted")
	}
}

// TestPlayedTimingBench misst /played gegen den Aufbau der Bibliothek, den der Weg früher bei
// fast jeder Meldung brauchte. Nur von Hand:
// FNX_PLAYED_BENCH=1 go test ./internal/modules/music -run TestPlayedTimingBench -v
func TestPlayedTimingBench(t *testing.T) {
	if os.Getenv("FNX_PLAYED_BENCH") == "" {
		t.Skip("FNX_PLAYED_BENCH not set")
	}
	n := 1000
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	for i := 0; i < n; i++ {
		e.upload(e.anna, a, fmt.Sprintf("Musik/A%03d", i/10), fmt.Sprintf("%02d.mp3", i%10), []byte(strconv.Itoa(i)))
	}
	e.waitIndexed(e.anna, n)
	for i := 0; i < 10; i++ {
		e.m.fillMeta(context.Background())
	}
	const rounds = 5
	var lib, played time.Duration
	for i := 0; i < rounds; i++ {
		e.m.dropLibCache()
		start := time.Now()
		if _, _, err := e.m.libraryFor(context.Background(), e.anna); err != nil {
			t.Fatal(err)
		}
		lib += time.Since(start)
		e.m.dropLibCache()
		start = time.Now()
		body := fmt.Sprintf(`{"area":%d,"path":"Musik/A%03d/01.mp3","listened":250,"at":%d}`, a, i, time.Now().Unix()-int64(i*100))
		if r := e.req(e.h, e.anna, "POST", "/played", []byte(body), nil); r.code != 200 {
			t.Fatalf("played %d %s", r.code, r.body)
		}
		played += time.Since(start)
	}
	t.Logf("%d tracks: library build %v, /played %v (mean of %d)", n, lib/rounds, played/rounds, rounds)
}
