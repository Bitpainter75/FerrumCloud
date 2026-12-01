package music

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestFormatTrackNumberAndNames(t *testing.T) {
	cases := []struct {
		n, total int
		pad      bool
		want     string
	}{
		{7, 10, true, "07"}, {7, 9, true, "07"}, {7, 100, true, "007"}, {7, 0, true, "07"}, {7, 10, false, "7"}, {0, 10, true, ""}, {120, 5, true, "120"},
	}
	for _, c := range cases {
		if got := formatTrackNumber(c.n, c.total, c.pad); got != c.want {
			t.Errorf("formatTrackNumber(%d, %d, %v) = %q, want %q", c.n, c.total, c.pad, got, c.want)
		}
	}
	ts := tagSet{Artist: "AC/DC", Album: "Back: in Black", Title: "Hells Bells", Track: "1", Date: "1980-07-25", Genre: "Rock/Hard Rock"}
	if got := kixFileName(defaultTagNamePattern, ts, 10, true); got != "AC DC - 01 - Hells Bells" {
		t.Errorf("kixFileName = %q", got)
	}
	if got := kixFileName("%ARTIST% - %album% (%year%) %genre% %totaltracks% %unknown%", ts, 10, true); got != "AC DC - Back in Black (1980) Rock Hard Rock 10 %unknown%" {
		t.Errorf("kixFileName upper = %q", got)
	}
	// Leere Platzhalter: wie FerrumKix wird nur einmal am Rand gekürzt (Sanitize), ein ganz
	// leeres Muster heißt "nicht umbenennen".
	if got := kixFileName(defaultTagNamePattern, tagSet{Title: "Nur Titel"}, 0, true); got != "- Nur Titel" {
		t.Errorf("empty artist = %q", got)
	}
	if got := kixFileName("%album%", tagSet{}, 0, true); got != "" {
		t.Errorf("empty = %q", got)
	}
	if got := kixFileName("$num(%track%,2) %title%", tagSet{Title: "x", Track: "3"}, 120, true); got != "003 x" {
		t.Errorf("num = %q", got)
	}
	if got := normalizeNamePattern("  ", defaultTagNamePattern); got != defaultTagNamePattern {
		t.Errorf("normalize empty = %q", got)
	}
	// Konverter: "- -" leerer Platzhalter fällt weg, der Titel fällt auf den Dateinamen zurück,
	// ein Schrägstrich wird kein Unterordner.
	it := convItem{Name: "07 Lied.flac", tags: tagSet{Track: "3"}}
	if got := convOutputName(defaultConvNamePattern, it, 12, true, ".mp3"); got != "03 - 07 Lied.mp3" {
		t.Errorf("convOutputName = %q", got)
	}
	it = convItem{Name: "a.flac", tags: tagSet{Title: "x", Artist: "AC/DC", Track: "3"}}
	if got := convOutputName("%artist%/%track% %title%", it, 12, false, ".ogg"); got != "AC DC 3 x.ogg" {
		t.Errorf("convOutputName slash = %q", got)
	}
	if got := convOutputName("%album%", convItem{Name: "a.flac", tags: tagSet{Title: "T", Artist: "B", Track: "2"}}, 9, true, ".mp3"); got != "02 - B - T.mp3" {
		t.Errorf("convOutputName fallback = %q", got)
	}
	if got := mergedName(convItem{Path: "Musik/Ordner/a.flac"}, ".mp3"); got != "Ordner.mp3" {
		t.Errorf("mergedName = %q", got)
	}
	if got := strings.Join(codecArgs("mp3", 256, true), " "); got != "-c:a libmp3lame -q:a 0" {
		t.Errorf("codec vbr %q", got)
	}
	if got := strings.Join(codecArgs("ogg", 192, false), " "); got != "-c:a libvorbis -q:a 5" {
		t.Errorf("codec ogg %q", got)
	}
	if w, h := fitSize(1200, 1000, 800); w != 800 || h != 667 {
		t.Errorf("fitSize %d x %d", w, h)
	}
	if w, h := fitSize(300, 200, 800); w != 300 || h != 200 {
		t.Errorf("fitSize no upscale %d x %d", w, h)
	}
}

func TestBuildMetaAlbumSortAndPadding(t *testing.T) {
	ts := tagSet{Title: "T", Track: "3", TrackTotal: "12", AlbumSort: "1999", trackDigits: 2, Extra: map[string]extraTag{}}
	mp3 := buildMeta(ts, tagFormats[".mp3"], "")
	if !strings.Contains(mp3, "track=03/12\n") || !strings.Contains(mp3, "album-sort=1999\n") {
		t.Errorf("mp3 meta %q", mp3)
	}
	flac := buildMeta(ts, tagFormats[".flac"], "")
	if !strings.Contains(flac, "track=03\n") || !strings.Contains(flac, "ALBUMSORT=1999\n") {
		t.Errorf("flac meta %q", flac)
	}
	m4a := buildMeta(ts, tagFormats[".m4a"], "")
	if !strings.Contains(m4a, "track=3/12\n") || !strings.Contains(m4a, "sort_album=1999\n") {
		t.Errorf("m4a meta %q", m4a)
	}
	if got := tagSetFromRaw(map[string]string{"album-sort": "x"}).AlbumSort; got != "x" {
		t.Errorf("read album-sort %q", got)
	}
	if got := tagSetFromRaw(map[string]string{"ALBUMSORT": "y"}); got.AlbumSort != "y" || len(got.Extra) != 0 {
		t.Errorf("read ALBUMSORT %+v", got)
	}
}

func TestTagPrefsStore(t *testing.T) {
	e := newEnv(t)
	var res struct {
		Prefs tagPrefs `json:"prefs"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/tagprefs", nil, nil), &res)
	d := defaultTagPrefs()
	if res.Prefs.CoverSize != 800 || res.Prefs.CoverQuality != 95 || res.Prefs.NamePattern != d.NamePattern ||
		!res.Prefs.AlbumArtistFollows || !res.Prefs.AlbumSortFollows || !res.Prefs.RemoveOther || !res.Prefs.PadTrack ||
		res.Prefs.ConvFormat != "mp3" || res.Prefs.ConvBitrate != 192 || res.Prefs.ConvVBR || res.Prefs.ConvMode != "single" ||
		res.Prefs.ConvPattern != "%track% - %artist% - %title%" || !res.Prefs.ConvPadTrack {
		t.Fatalf("defaults %+v", res.Prefs)
	}
	raw := []byte(`{"coverSize":99999,"coverQuality":0,"genres":[" Rock ","rock","Jazz",""],"convBitrate":300,"convMode":"x","namePattern":"$num(%track%,2) %title%"}`)
	r := e.req(e.h, e.anna, "PUT", "/tagprefs", raw, nil)
	e.json(r, &res)
	if r.code != 200 || res.Prefs.CoverSize != 3000 || res.Prefs.CoverQuality != 1 || len(res.Prefs.Genres) != 2 || res.Prefs.Genres[0] != "Rock" ||
		res.Prefs.ConvBitrate != 320 || res.Prefs.ConvMode != "single" || res.Prefs.NamePattern != "%track% %title%" || !res.Prefs.PadTrack {
		t.Fatalf("put %d %+v", r.code, res.Prefs)
	}
	// Teilweise: übrige Felder bleiben.
	e.json(e.req(e.h, e.anna, "PUT", "/tagprefs", []byte(`{"padTrack":false}`), nil), &res)
	if res.Prefs.PadTrack || res.Prefs.CoverSize != 3000 {
		t.Fatalf("partial %+v", res.Prefs)
	}
	if r := e.req(e.h, e.anna, "PUT", "/tagprefs", []byte(`{"convPattern":"`+strings.Repeat("x", 301)+`"}`), nil); r.code != 400 {
		t.Fatalf("bad pattern %d", r.code)
	}
	// Anderes Konto sieht die Vorgaben.
	e.json(e.req(e.h, e.ben, "GET", "/tagprefs", nil, nil), &res)
	if res.Prefs.CoverSize != 800 {
		t.Fatalf("ben %+v", res.Prefs)
	}
	// Gleiche Nummer, anderes Konto (anderer Anlagezeitpunkt): nichts geerbt.
	ghost := e.anna
	ghost.CreatedAt = ghost.CreatedAt.Add(1e9)
	if p, _ := e.m.loadTagPrefs(context.Background(), ghost); p.CoverSize != 800 {
		t.Fatalf("ghost %+v", p)
	}
}

func TestRealTagRenamePadCoverScale(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	e.upload(e.anna, a, "Album", "x1.mp3", genAudio(t, "x1.mp3", 1, "-c:a", "libmp3lame", "-metadata", "title=Alt"))
	e.upload(e.anna, a, "Album", "x2.flac", genAudio(t, "x2.flac", 1))
	e.waitIndexed(e.anna, 2)
	var cov struct {
		Token string `json:"token"`
	}
	e.json(e.req(e.h, e.anna, "POST", "/tagcover/upload", genCover(t, "1200x1000"), nil), &cov)
	body := map[string]any{
		"album": map[string]any{"artist": "Band", "album": "Platte", "albumArtist": "Band", "year": 2001, "albumSort": "2001"},
		"cover": map[string]any{"token": cov.Token},
		"tracks": []map[string]any{
			{"area": a, "path": "Album/x1.mp3", "title": "Erster", "track": 1},
			{"area": a, "path": "Album/x2.flac", "title": "Zweiter", "track": 2},
		},
	}
	raw, _ := json.Marshal(body)
	var res struct {
		Written int               `json:"written"`
		Moved   map[string]string `json:"moved"`
		Errors  []applyError      `json:"errors"`
	}
	r := e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil)
	e.json(r, &res)
	if res.Written != 2 || len(res.Errors) != 0 || res.Moved[metaKey(a, "Album/x2.flac")] != "Album/Band - 02 - Zweiter.flac" {
		t.Fatalf("apply %d %s", r.code, r.body)
	}
	ts, cover := e.tagsOnDisk(a, "Album/Band - 01 - Erster.mp3")
	if ts.Title != "Erster" || ts.AlbumSort != "2001" || !cover {
		t.Errorf("mp3 tags %+v %v", ts, cover)
	}
	// Tracknummer als Text mit Null (TRCK "01"), Cover auf 800 Punkte gebracht.
	f, _, _, _ := e.files.OpenMedia(context.Background(), e.anna, a, "Album/Band - 01 - Erster.mp3")
	rawTags, _, _ := e.m.rawTags(context.Background(), f)
	data, _, _ := e.m.cover(context.Background(), f)
	f.Close()
	if rawTags["track"] != "01" {
		t.Errorf("track text %q", rawTags["track"])
	}
	if w, h := imageSize(data); w != 800 || h != 667 {
		t.Errorf("cover size %d x %d", w, h)
	}
	ts, _ = e.tagsOnDisk(a, "Album/Band - 02 - Zweiter.flac")
	if ts.AlbumSort != "2001" || ts.Track != "2" {
		t.Errorf("flac %+v", ts)
	}
	// Belegter Zielname: Fehler "exists" mit dem Namen, Tags trotzdem geschrieben.
	e.upload(e.anna, a, "Album", "x3.mp3", genAudio(t, "x3.mp3", 1, "-c:a", "libmp3lame"))
	e.waitIndexed(e.anna, 3)
	raw, _ = json.Marshal(map[string]any{"album": map[string]any{"artist": "Band"},
		"tracks": []map[string]any{{"area": a, "path": "Album/x3.mp3", "title": "Erster", "track": 1}}})
	res.Errors = nil
	e.json(e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil), &res)
	if len(res.Errors) != 1 || res.Errors[0].Error != "exists" || res.Errors[0].Target != "Band - 01 - Erster.mp3" || res.Written != 1 {
		t.Fatalf("exists %+v", res)
	}
	if ts, _ := e.tagsOnDisk(a, "Album/x3.mp3"); ts.Title != "Erster" {
		t.Errorf("x3 %+v", ts)
	}
}

func TestRealConvertMergeOverwrite(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	for i, n := range []string{"a.flac", "b.flac"} {
		e.upload(e.anna, a, "Src", n, genAudio(t, n, 1, "-metadata", "album=Platte", "-metadata", "artist=Band", "-metadata", fmt.Sprintf("track=%d", i+1), "-metadata", "title=T"+n))
	}
	e.upload(e.anna, a, "Out", "p.txt", []byte("x"))
	e.waitIndexed(e.anna, 2)
	items := []map[string]any{{"area": a, "path": "Src/b.flac"}, {"area": a, "path": "Src/a.flac"}}
	raw, _ := json.Marshal(map[string]any{"items": items, "format": "mp3", "bitrate": 128, "area": a, "dir": "Out", "mode": "all"})
	if r := e.req(e.h, e.anna, "POST", "/convert", raw, nil); r.code != 201 {
		t.Fatalf("create %d %s", r.code, r.body)
	}
	jobs := e.waitJobs()
	// Sortiert nach Nummer wie FerrumKix: a (1) vor b (2).
	if jobs[0].Status != "done" || jobs[0].Items[0].Path != "Src/a.flac" || jobs[0].Items[0].Output != "Out/Platte.mp3" || jobs[0].Items[1].Output != "Out/Platte.mp3" {
		t.Fatalf("merged %+v", jobs[0])
	}
	f, _, _, _ := e.files.OpenMedia(context.Background(), e.anna, a, "Out/Platte.mp3")
	pr, _ := e.m.probe(context.Background(), f)
	f.Close()
	if pr.Duration < 1.8 {
		t.Errorf("merged duration %v", pr.Duration)
	}
	// Prüfung vor dem Start nennt die vorhandene Datei; mit overwrite wird sie ersetzt, ohne
	// Kopie im Papierkorb.
	var chk struct {
		Existing []string `json:"existing"`
	}
	e.json(e.req(e.h, e.anna, "POST", "/convert/check", raw, nil), &chk)
	if len(chk.Existing) != 1 || chk.Existing[0] != "Out/Platte.mp3" {
		t.Fatalf("check %+v", chk)
	}
	raw, _ = json.Marshal(map[string]any{"items": items, "format": "mp3", "bitrate": 128, "vbr": true, "area": a, "dir": "Out", "mode": "all", "overwrite": true})
	e.req(e.h, e.anna, "POST", "/convert", raw, nil)
	jobs = e.waitJobs()
	if jobs[0].Items[0].Output != "Out/Platte.mp3" {
		t.Fatalf("overwrite %+v", jobs[0])
	}
	if tr := e.req(e.fh, e.anna, "GET", fmt.Sprintf("/trash?area=%d", a), nil, nil); strings.Contains(string(tr.body), "Platte") {
		t.Fatalf("trash %s", tr.body)
	}
	// Je Titel mit dem Muster der Einstellungen und aufgefüllter Nummer.
	raw, _ = json.Marshal(map[string]any{"items": items, "format": "ogg", "bitrate": 192, "area": a, "dir": "Out"})
	e.req(e.h, e.anna, "POST", "/convert", raw, nil)
	jobs = e.waitJobs()
	if jobs[0].Items[1].Output != "Out/02 - Band - Tb.flac.ogg" {
		t.Fatalf("single %+v", jobs[0].Items)
	}
	// Dasselbe Format im Ordner der Quelle lehnt der Server ab, in jedem Modus.
	for _, mode := range []string{"single", "all", "folder"} {
		raw, _ = json.Marshal(map[string]any{"items": items, "format": "flac", "area": a, "dir": "Src", "mode": mode})
		if r := e.req(e.h, e.anna, "POST", "/convert", raw, nil); r.code != 400 || !strings.Contains(string(r.body), "same_format_same_folder") {
			t.Fatalf("same folder %s %d %s", mode, r.code, r.body)
		}
	}
}

func TestTagCoverURL(t *testing.T) {
	e := newEnv(t)
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 3, 2)))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/c.png":
			w.Header().Set("Content-Type", "text/plain")
			w.Write(b.Bytes())
		case "/c.svg":
			w.Header().Set("Content-Type", "image/svg+xml")
			w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	e.m.testLoopback = true
	var cov struct {
		Token string `json:"token"`
		Width int    `json:"width"`
	}
	r := e.req(e.h, e.anna, "POST", "/tagcover/url", []byte(`{"url":"`+srv.URL+`/c.png"}`), nil)
	e.json(r, &cov)
	if r.code != 200 || cov.Width != 3 {
		t.Fatalf("png %d %s", r.code, r.body)
	}
	if r := e.req(e.h, e.anna, "POST", "/tagcover/url", []byte(`{"url":"`+srv.URL+`/c.svg"}`), nil); r.code != 400 {
		t.Fatalf("svg %d %s", r.code, r.body)
	}
	for _, bad := range []string{"file:///etc/passwd", "javascript:alert(1)", "ftp://x/y.png", "http://user:pw@host/x.png"} {
		if r := e.req(e.h, e.anna, "POST", "/tagcover/url", []byte(`{"url":"`+bad+`"}`), nil); r.code != 400 {
			t.Errorf("bad %s: %d", bad, r.code)
		}
	}
	e.m.testLoopback = false
	if r := e.req(e.h, e.anna, "POST", "/tagcover/url", []byte(`{"url":"`+srv.URL+`/c.png"}`), nil); r.code != http.StatusBadGateway {
		t.Fatalf("loopback %d", r.code)
	}
}

func TestScaleCoverData(t *testing.T) {
	needFFmpeg(t)
	p := t.TempDir() + "/c.png"
	if out, err := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=c=red:s=1000x500", "-frames:v", "1", p).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	data, _ := os.ReadFile(p)
	out, w, h, err := scaleCoverData(data, 400, 80)
	if err != nil || w != 400 || h != 200 || sniffImage(out) != "image/jpeg" {
		t.Fatalf("scale %v %d %d", err, w, h)
	}
	if _, _, _, err := scaleCoverData([]byte("<svg/>"), 400, 80); err == nil {
		t.Fatal("svg accepted")
	}
}
