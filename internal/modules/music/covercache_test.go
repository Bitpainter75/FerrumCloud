package music

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
	"github.com/Bitpainter75/FerrumNix/internal/modules/files"
)

// TestCoverTimingBench misst die Zeit bis zum ersten und letzten sichtbaren Cover der Seiten
// Alben und Interpreten mit Demodaten (halb cover.jpg im Ordner, halb eingebettet). Nur von Hand:
// FNX_COVER_BENCH=1 go test ./internal/modules/music -run TestCoverTimingBench -v
func TestCoverTimingBench(t *testing.T) {
	if os.Getenv("FNX_COVER_BENCH") == "" {
		t.Skip("FNX_COVER_BENCH not set")
	}
	albums := 1000
	if n, err := strconv.Atoi(os.Getenv("FNX_COVER_ALBUMS")); err == nil && n > 0 {
		albums = n
	}
	const artistsN, visible = 300, 30
	e := newEnv(t)
	// Gemeinsame Bilddaten: ein Foto-ähnliches Cover, Kante 1400 oder FNX_COVER_EDGE.
	edge := 1400
	if n, err := strconv.Atoi(os.Getenv("FNX_COVER_EDGE")); err == nil && n > 0 {
		edge = n
	}
	big := benchJPEG(edge)
	e.m.probe = func(ctx context.Context, f *os.File) (probeResult, error) {
		buf := make([]byte, 16)
		n, _ := f.ReadAt(buf, 0)
		i, _ := strconv.Atoi(strings.TrimSpace(string(buf[:n])))
		return probeResult{Title: "T", Album: fmt.Sprintf("Album %04d", i), Artist: fmt.Sprintf("Artist %03d", i%artistsN),
			Year: 1990 + i%30, Codec: "mp3", HasCover: i%2 == 0}, nil
	}
	e.m.cover = func(ctx context.Context, f *os.File) ([]byte, string, error) {
		return big, ".jpg", nil
	}
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	for i := 0; i < albums; i++ {
		dir := fmt.Sprintf("Musik/A%04d", i)
		e.upload(e.anna, a, dir, "01.mp3", []byte(strconv.Itoa(i)))
		if i%2 == 1 {
			e.upload(e.anna, a, dir, "cover.jpg", big)
		}
	}
	e.waitIndexed(e.anna, albums)
	e.waitPath(e.anna, a, fmt.Sprintf("Musik/A%04d/cover.jpg", albums-1))
	start := time.Now()
	if _, err := e.m.fillMeta(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Der Job läuft mehrmals, bis alles vorbereitet ist (Zeitbudget je Lauf).
	for i := 0; i < 5; i++ {
		e.m.fillMeta(context.Background())
	}
	t.Logf("job (read + covers): %v", time.Since(start))

	var list struct {
		Items []albumOut `json:"items"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?sort=added&order=desc&limit=60", nil, nil), &list)
	var albumTiles [][2]string
	for _, al := range list.Items[:visible] {
		albumTiles = append(albumTiles, [2]string{strconv.FormatInt(al.Area, 10), al.Dir})
	}
	t0 := time.Now()
	var artists []struct {
		Name  string `json:"name"`
		Cover *struct {
			Area int64  `json:"area"`
			Dir  string `json:"dir"`
		} `json:"cover"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/artists", nil, nil), &artists)
	t.Logf("GET /artists: %v (%d artists)", time.Since(t0), len(artists))
	var artistTiles [][2]string
	for _, ar := range artists {
		if ar.Cover != nil && len(artistTiles) < visible {
			artistTiles = append(artistTiles, [2]string{strconv.FormatInt(ar.Cover.Area, 10), ar.Cover.Dir})
		}
	}
	for _, size := range []string{"256", "512"} {
		first, last := e.loadCovers(albumTiles, size)
		t.Logf("albums size %s: first %v, last %v", size, first, last)
		first, last = e.loadCovers(artistTiles, size)
		t.Logf("artists size %s: first %v, last %v", size, first, last)
	}
}

// loadCovers lädt die Cover wie ein Browser über HTTP/2 alle zugleich.
func (e *env) loadCovers(tiles [][2]string, size string) (time.Duration, time.Duration) {
	start := time.Now()
	var mu sync.Mutex
	var done []time.Duration
	var wg sync.WaitGroup
	for _, tl := range tiles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q := url.Values{"area": {tl[0]}, "dir": {tl[1]}, "size": {size}}
			r := e.req(e.h, e.anna, "GET", "/cover?"+q.Encode(), nil, nil)
			if r.code != 200 {
				e.t.Errorf("cover %s: %d", tl[1], r.code)
			}
			mu.Lock()
			done = append(done, time.Since(start))
			mu.Unlock()
		}()
	}
	wg.Wait()
	sort.Slice(done, func(i, j int) bool { return done[i] < done[j] })
	return done[0], done[len(done)-1]
}

func benchJPEG(edge int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, edge, edge))
	rnd := rand.New(rand.NewSource(1))
	for y := 0; y < edge; y++ {
		for x := 0; x < edge; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 255 / edge), uint8(y * 255 / edge), uint8(rnd.Intn(80)), 255})
		}
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	return buf.Bytes()
}

// countingLib zählt die Abfragen der Musikdateien (Neuaufbau der Bibliothek).
type countingLib struct {
	Library
	mu    sync.Mutex
	calls int
}

func (c *countingLib) MediaFiles(ctx context.Context, u auth.User, exts []string, limit int, under []files.MediaPlace) ([]files.MediaFile, error) {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	time.Sleep(50 * time.Millisecond) // großer Index: der Neuaufbau dauert
	return c.Library.MediaFiles(ctx, u, exts, limit, under)
}

// Gleichzeitige Cover-Anfragen nach Ablauf des Zwischenspeichers bauen die Bibliothek nur
// einmal auf, nicht je Anfrage.
func TestLibraryBuiltOnceForConcurrentCovers(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	fakeTags["q1"] = probeResult{Title: "Eins", Artist: "X", Album: "Y", Codec: "mp3"}
	t.Cleanup(func() { delete(fakeTags, "q1") })
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	e.upload(e.anna, a, "Musik/Y", "01.mp3", []byte("q1 x"))
	e.upload(e.anna, a, "Musik/Y", "cover.jpg", benchJPEG(64))
	e.waitIndexed(e.anna, 1)
	e.waitPath(e.anna, a, "Musik/Y/cover.jpg")
	cl := &countingLib{Library: e.m.lib}
	e.m.lib = cl
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q := url.Values{"area": {strconv.FormatInt(a, 10)}, "dir": {"Musik/Y"}, "size": {"256"}}
			if r := e.req(e.h, e.anna, "GET", "/cover?"+q.Encode(), nil, nil); r.code != 200 {
				t.Errorf("cover %d", r.code)
			}
		}()
	}
	wg.Wait()
	// Je Aufbau zwei Abfragen: Titel und Bilder mit üblichem Namen.
	if cl.calls > 2 {
		t.Fatalf("library built %d times for 12 concurrent requests", cl.calls/2)
	}
}

// countingWarm zählt die Aufrufe von WarmThumbs.
type countingWarm struct {
	Library
	mu    sync.Mutex
	calls int
}

func (c *countingWarm) WarmThumbs(ctx context.Context, area int64, p string, edges []int) (int, error) {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	return c.Library.WarmThumbs(ctx, area, p, edges)
}

// Der Job legt auch Cover aus Bildern im Ordner (cover.jpg) vorab an, in den Größen der Kacheln,
// und prüft sie danach nicht bei jedem Lauf erneut.
func TestWarmCoversFolderPictures(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	fakeTags["w1"] = probeResult{Title: "Eins", Artist: "X", Album: "Bild", Codec: "mp3"}
	fakeTags["w2"] = probeResult{Title: "Zwei", Artist: "X", Album: "Kaputt", Codec: "mp3"}
	t.Cleanup(func() { delete(fakeTags, "w1"); delete(fakeTags, "w2") })
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	e.upload(e.anna, a, "Musik/Bild", "01.mp3", []byte("w1 x"))
	e.upload(e.anna, a, "Musik/Bild", "folder.jpg", benchJPEG(700))
	e.upload(e.anna, a, "Musik/Kaputt", "01.mp3", []byte("w2 x"))
	e.upload(e.anna, a, "Musik/Kaputt", "cover.jpg", []byte("kein bild"))
	e.waitIndexed(e.anna, 2)
	e.waitPath(e.anna, a, "Musik/Bild/folder.jpg")
	e.waitPath(e.anna, a, "Musik/Kaputt/cover.jpg")
	cw := &countingWarm{Library: e.m.lib}
	e.m.lib = cw
	if _, err := e.m.fillMeta(context.Background()); err != nil {
		t.Fatal(err)
	}
	thumbs := func() []string {
		var out []string
		entries, _ := os.ReadDir(filepath.Join(e.dataDir, "cache", "thumbs"))
		for _, en := range entries {
			out = append(out, en.Name())
		}
		return out
	}
	var jpgs, none int
	for _, n := range thumbs() {
		switch {
		case strings.HasSuffix(n, ".jpg"):
			jpgs++
		case strings.HasSuffix(n, ".none"):
			none++
		}
	}
	if jpgs != len(warmSizes) || none == 0 {
		t.Fatalf("warm thumbs %v", thumbs())
	}
	if cw.calls != 2 {
		t.Fatalf("warm calls %d", cw.calls)
	}
	// Der nächste Lauf prüft erledigte Bilder nicht erneut.
	e.m.fillMeta(context.Background())
	if cw.calls != 2 {
		t.Fatalf("warm calls after second run %d", cw.calls)
	}
	// /cover liefert das vorab angelegte Bild, ohne ein neues zu erzeugen.
	before := len(thumbs())
	for _, size := range warmSizes {
		q := url.Values{"area": {strconv.FormatInt(a, 10)}, "dir": {"Musik/Bild"}, "size": {size}}
		if r := e.req(e.h, e.anna, "GET", "/cover?"+q.Encode(), nil, nil); r.code != 200 || r.hdr.Get("ETag") == "" {
			t.Fatalf("cover %s: %d", size, r.code)
		}
	}
	if len(thumbs()) != before {
		t.Fatalf("cover created new thumbs: %v", thumbs())
	}
}
