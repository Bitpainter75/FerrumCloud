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
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/server"
)

func TestParseFolderAndFileName(t *testing.T) {
	folders := []struct{ in, artist, album, year string }{
		{"Pink Floyd - The Wall (1979)", "Pink Floyd", "The Wall", "1979"},
		{"1979 - The Wall", "", "The Wall", "1979"},
		{"Künstler - 2001 - Album", "Künstler", "Album", "2001"},
		{"Nur_Album", "", "Nur Album", ""},
		{"Album [2020]", "", "Album", "2020"},
		{"AC-DC - Back in Black", "AC-DC", "Back in Black", ""},
	}
	for _, c := range folders {
		a, al, y := parseFolder(c.in)
		if a != c.artist || al != c.album || y != c.year {
			t.Errorf("parseFolder(%q) = %q %q %q", c.in, a, al, y)
		}
	}
	names := []struct{ in, track, title string }{
		{"03 - Künstler - Titel.mp3", "3", "Titel"},
		{"1-07 Lied.flac", "7", "Lied"},
		{"12. Ende.ogg", "12", "Ende"},
		{"Ohne Nummer.opus", "", "Ohne Nummer"},
		{"05_mit_unterstrich.m4a", "5", "mit unterstrich"},
		{"2001 A Space Odyssey.mp3", "", "2001 A Space Odyssey"},
	}
	for _, c := range names {
		tr, ti := parseFileName(c.in)
		if tr != c.track || ti != c.title {
			t.Errorf("parseFileName(%q) = %q %q", c.in, tr, ti)
		}
	}
}

func TestSuggestTags(t *testing.T) {
	cases := []struct {
		name   string
		dir    string
		names  []string
		sets   []tagSet
		album  map[string]string
		tracks map[string]map[string]string
	}{
		{
			name:  "leere Tags",
			dir:   "Musik/Künstler/Album (1999)",
			names: []string{"01 Erstes.mp3", "02 Zweites.mp3"},
			sets:  []tagSet{{}, {}},
			album: map[string]string{"album": "Album", "albumArtist": "Künstler", "date": "1999"},
			tracks: map[string]map[string]string{
				"01 Erstes.mp3":  {"title": "Erstes", "track": "1"},
				"02 Zweites.mp3": {"title": "Zweites", "track": "2"},
			},
		},
		{
			name:   "vorhandene Werte bleiben",
			dir:    "Band - Platte",
			names:  []string{"a.flac", "b.flac"},
			sets:   []tagSet{{Album: "X", Title: "A", Track: "1"}, {Title: "B"}},
			album:  map[string]string{"albumArtist": "Band"},
			tracks: map[string]map[string]string{"b.flac": {"track": "2"}},
		},
		{
			name:   "Reihenfolge ohne Nummern",
			dir:    "",
			names:  []string{"Lied.mp3", "Noch eins.mp3"},
			sets:   []tagSet{{Title: "L"}, {Title: "N"}},
			album:  map[string]string{},
			tracks: map[string]map[string]string{"Lied.mp3": {"track": "1"}, "Noch eins.mp3": {"track": "2"}},
		},
		{
			name:   "vergebene Nummer nicht doppelt",
			dir:    "A",
			names:  []string{"x.mp3", "y.mp3"},
			sets:   []tagSet{{Title: "x"}, {Title: "y", Track: "1"}},
			album:  map[string]string{"album": "A"},
			tracks: map[string]map[string]string{},
		},
	}
	for _, c := range cases {
		got := suggestTags(c.dir, c.names, nil, c.sets)
		if fmt.Sprint(got.Album) != fmt.Sprint(c.album) {
			t.Errorf("%s: album %v, want %v", c.name, got.Album, c.album)
		}
		if fmt.Sprint(got.Tracks) != fmt.Sprint(c.tracks) {
			t.Errorf("%s: tracks %v, want %v", c.name, got.Tracks, c.tracks)
		}
	}
}

func TestOutputNameAndPattern(t *testing.T) {
	ts := tagSet{Artist: "AC/DC", Album: "Back in Black", Title: "Hells Bells", Track: "1", Date: "1980-07-25", Disc: "1"}
	cases := []struct{ pattern, want string }{
		{"{track} {title}", "01 Hells Bells.mp3"},
		{"{artist} - {album} ({year})/{track} - {title}", "AC-DC - Back in Black (1980)/01 - Hells Bells.mp3"},
		{"{genre} - {title}", "Hells Bells.mp3"},
		{"{disc}-{track} {title}", "1-01 Hells Bells.mp3"},
	}
	for _, c := range cases {
		if !validPattern(c.pattern) {
			t.Fatalf("pattern %q invalid", c.pattern)
		}
		if got := outputName(c.pattern, ts, "src.flac", ".mp3"); got != c.want {
			t.Errorf("outputName(%q) = %q, want %q", c.pattern, got, c.want)
		}
	}
	if got := outputName("{title}", tagSet{}, "07 Lied.flac", ".ogg"); got != "Lied.ogg" {
		t.Errorf("fallback title %q", got)
	}
	if got := outputName("{album}/{title}", tagSet{Title: "x"}, "a.flac", ".ogg"); got != "_/x.ogg" {
		t.Errorf("empty folder %q", got)
	}
	for _, bad := range []string{"", "{unknown}", "../{title}", "a//b", "{title", "a/b/c/d/e", "x\\y"} {
		if validPattern(bad) {
			t.Errorf("pattern %q should be invalid", bad)
		}
	}
}

func TestBuildMeta(t *testing.T) {
	ts := tagSet{Title: "A=B;C#D\\E", Track: "3", TrackTotal: "12", Disc: "1",
		Extra: map[string]extraTag{"musicbrainz album id": {Key: "MusicBrainz Album Id", Value: "x\ny"}}}
	mp3 := buildMeta(ts, tagFormats[".mp3"], 4, "")
	for _, want := range []string{"title=A\\=B\\;C\\#D\\\\E\n", "track=3/12\n", "disc=1\n", "MusicBrainz Album Id=x\\\ny\n", "FMPS_RATING=0.8\n"} {
		if !strings.Contains(mp3, want) {
			t.Errorf("mp3 meta lacks %q:\n%s", want, mp3)
		}
	}
	vorbis := buildMeta(ts, tagFormats[".flac"], 5, "PIC")
	for _, want := range []string{"track=3\n", "TRACKTOTAL=12\n", "RATING=100\n", "FMPS_RATING=1.0\n"} {
		if !strings.Contains(vorbis, want) {
			t.Errorf("flac meta lacks %q:\n%s", want, vorbis)
		}
	}
	if strings.Contains(vorbis, "METADATA_BLOCK_PICTURE") {
		t.Error("flac embeds cover as picture stream, not tag")
	}
	if !strings.Contains(buildMeta(ts, tagFormats[".opus"], 0, "PIC"), "METADATA_BLOCK_PICTURE=PIC\n") {
		t.Error("opus picture missing")
	}
	if strings.Contains(buildMeta(ts, tagFormats[".m4a"], 3, ""), "RATING") {
		t.Error("m4a must not get ratings")
	}
}

func TestM4AFreeTagsShownAsLost(t *testing.T) {
	old := tagSetFromRaw(map[string]string{"title": "T", "composer": "K", "MusicBrainz Album Id": "x"})
	nt, ch := planTags(old, tagFormats[".m4a"], tagFields{}, tagFields{}, nil)
	if _, ok := nt.Extra["composer"]; !ok || len(nt.Extra) != 1 {
		t.Fatalf("extra %+v", nt.Extra)
	}
	if len(ch) != 1 || ch[0].Key != "MusicBrainz Album Id" || ch[0].New != "" || !ch[0].Lost || realChanges(ch) != 0 {
		t.Fatalf("changes %+v", ch)
	}
}

func TestPlanTagsCleanup(t *testing.T) {
	old := tagSetFromRaw(map[string]string{"TITLE": "Alt", "TRACKNUMBER": "2", "TRACKTOTAL": "9", "COMMENT": "weg", "ISRC": "bleibt"})
	if old.Track != "2" || old.TrackTotal != "9" {
		t.Fatalf("track %q/%q", old.Track, old.TrackTotal)
	}
	title := "Neu"
	nt, ch := planTags(old, tagFormats[".flac"], tagFields{}, tagFields{Title: &title}, map[string]bool{"comment": true})
	if nt.Title != "Neu" || len(nt.Extra) != 1 || nt.Extra["isrc"].Value != "bleibt" {
		t.Fatalf("plan %+v", nt)
	}
	if len(ch) != 2 || ch[0].Key != "title" || ch[1].Key != "COMMENT" {
		t.Fatalf("changes %+v", ch)
	}
	bad := "12a"
	f := tagFields{Track: &bad}
	if f.validate() == nil {
		t.Fatal("invalid number accepted")
	}
}

// genCover erzeugt ein JPEG mit ffmpeg.
func genCover(t *testing.T, size string) []byte {
	t.Helper()
	p := filepath.Join(t.TempDir(), "c.jpg")
	if b, err := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s="+size, "-frames:v", "1", p).CombinedOutput(); err != nil {
		t.Fatalf("cover %v %s", err, b)
	}
	data, _ := os.ReadFile(p)
	return data
}

// tagsOnDisk liest die Tags einer Datei der Ablage frisch mit ffprobe.
func (e *env) tagsOnDisk(area int64, p string) (tagSet, bool) {
	e.t.Helper()
	f, _, _, err := e.files.OpenMedia(context.Background(), e.anna, area, p)
	if err != nil {
		e.t.Fatalf("open %s: %v", p, err)
	}
	defer f.Close()
	raw, cover, err := e.m.rawTags(context.Background(), f)
	if err != nil {
		e.t.Fatalf("probe %s: %v", p, err)
	}
	return tagSetFromRaw(raw), cover
}

func TestRealTagEditAllFormats(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	gens := map[string][]string{
		"a.mp3":  {"-c:a", "libmp3lame"},
		"b.flac": {},
		"c.ogg":  {"-c:a", "libvorbis"},
		"d.opus": {"-c:a", "libopus"},
		"e.m4a":  {"-c:a", "aac"},
	}
	for name, args := range gens {
		args = append(args, "-metadata", "title=Alt", "-metadata", "comment=Werbung", "-metadata", "isrc=DE1234567890")
		e.upload(e.anna, a, "Album", name, genAudio(t, name, 1, args...))
	}
	e.waitIndexed(e.anna, len(gens))

	// Cover hochladen
	var cov struct {
		Token  string `json:"token"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	}
	r := e.req(e.h, e.anna, "POST", "/tagcover/upload", genCover(t, "120x80"), nil)
	e.json(r, &cov)
	if cov.Token == "" || cov.Width != 120 || cov.Height != 80 {
		t.Fatalf("cover token %d %s", r.code, r.body)
	}
	if r := e.req(e.h, e.ben, "GET", "/tagcover/"+cov.Token, nil, nil); r.code != 404 {
		t.Fatalf("foreign token %d", r.code)
	}

	// Lesen
	var view tagsView
	e.json(e.req(e.h, e.anna, "GET", fmt.Sprintf("/tags?area=%d&dir=Album", a), nil, nil), &view)
	if len(view.Tracks) != 5 || !view.Writable {
		t.Fatalf("tags view %+v", view)
	}
	foundComment := false
	for _, k := range view.CleanupKeys {
		if k.Key == "comment" && k.Default {
			foundComment = true
		}
	}
	if !foundComment {
		t.Fatalf("cleanup keys %+v", view.CleanupKeys)
	}

	body := map[string]any{
		"area": a, "dir": "Album",
		"album":   map[string]any{"album": "Neues Album", "albumArtist": "Die Band", "date": "2024", "genre": "Rock", "disc": "1", "discTotal": "2", "trackTotal": "5"},
		"cleanup": []string{"comment"},
		"cover":   map[string]any{"token": cov.Token},
	}
	var tracks []map[string]any
	for i, tr := range view.Tracks {
		tracks = append(tracks, map[string]any{"path": tr.Path, "title": "Titel äöü = " + tr.Name, "artist": "Künstler", "track": fmt.Sprint(i + 1)})
	}
	body["tracks"] = tracks
	raw, _ := json.Marshal(body)

	// Vorschau schreibt nichts
	var prev struct {
		Files []previewFile `json:"files"`
	}
	e.json(e.req(e.h, e.anna, "POST", "/tags/preview", raw, nil), &prev)
	if len(prev.Files) != 5 || len(prev.Files[0].Changes) == 0 {
		t.Fatalf("preview %+v", prev)
	}
	if ts, _ := e.tagsOnDisk(a, "Album/a.mp3"); ts.Title != "Alt" {
		t.Fatal("preview wrote")
	}

	// Fremdes Konto
	if r := e.req(e.h, e.ben, "POST", "/tags/apply", raw, nil); r.code != 404 {
		t.Fatalf("ben apply %d %s", r.code, r.body)
	}

	var res struct {
		Written int          `json:"written"`
		Errors  []applyError `json:"errors"`
	}
	r = e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil)
	e.json(r, &res)
	if res.Written != 5 || len(res.Errors) != 0 {
		t.Fatalf("apply %d %s", r.code, r.body)
	}
	for i, tr := range view.Tracks {
		ts, cover := e.tagsOnDisk(a, tr.Path)
		if ts.Title != "Titel äöü = "+tr.Name || ts.Artist != "Künstler" || ts.Album != "Neues Album" ||
			ts.AlbumArtist != "Die Band" || ts.Date != "2024" || ts.Genre != "Rock" || ts.Track != fmt.Sprint(i+1) ||
			ts.TrackTotal != "5" || ts.Disc != "1" || ts.DiscTotal != "2" {
			t.Errorf("%s: tags %+v", tr.Path, ts)
		}
		if _, ok := ts.Extra["comment"]; ok {
			t.Errorf("%s: comment not removed", tr.Path)
		}
		if !strings.HasSuffix(tr.Path, ".m4a") && ts.Extra["isrc"].Value == "" && ts.Extra["tsrc"].Value == "" {
			t.Errorf("%s: isrc lost %+v", tr.Path, ts.Extra)
		}
		if !cover {
			t.Errorf("%s: cover missing", tr.Path)
		}
	}
	// Alte Fassungen liegen im Papierkorb.
	var trash []struct {
		Name string `json:"name"`
	}
	tr := e.req(e.fh, e.anna, "GET", fmt.Sprintf("/trash?area=%d", a), nil, nil)
	if err := json.Unmarshal(tr.body, &trash); err != nil {
		var wrapped struct {
			Items []struct {
				Name string `json:"name"`
			} `json:"items"`
		}
		e.json(tr, &wrapped)
		for _, it := range wrapped.Items {
			trash = append(trash, struct {
				Name string `json:"name"`
			}{it.Name})
		}
	}
	if len(trash) < 5 {
		t.Fatalf("trash %s", tr.body)
	}
	// Angaben der Bibliothek sind frisch.
	var al struct {
		Items []albumView `json:"items"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &al)
	if len(al.Items) != 1 || al.Items[0].Title != "Neues Album" || al.Items[0].Artist != "Die Band" {
		t.Fatalf("albums %+v", al.Items)
	}

	// Ogg und Opus behalten ihr Cover, wenn nur ein Tag geändert wird; Cover entfernen geht.
	title := "Nur Titel"
	raw, _ = json.Marshal(map[string]any{"area": a, "dir": "Album", "tracks": []map[string]any{{"path": "Album/d.opus", "title": title}, {"path": "Album/b.flac", "title": title}}})
	e.json(e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil), &res)
	for _, p := range []string{"Album/d.opus", "Album/b.flac"} {
		if ts, cover := e.tagsOnDisk(a, p); ts.Title != title || !cover || ts.Album != "Neues Album" {
			t.Errorf("%s keep cover: %+v %v", p, ts, cover)
		}
	}
	raw, _ = json.Marshal(map[string]any{"area": a, "dir": "Album", "cover": map[string]any{"remove": true}, "coverFile": false,
		"tracks": []map[string]any{{"path": "Album/a.mp3"}}})
	e.json(e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil), &res)
	if _, cover := e.tagsOnDisk(a, "Album/a.mp3"); cover {
		t.Error("mp3 cover not removed")
	}
	// Unverändert schreibt nichts.
	raw, _ = json.Marshal(map[string]any{"area": a, "dir": "Album", "tracks": []map[string]any{{"path": "Album/a.mp3", "title": "Titel äöü = a.mp3"}}})
	var res2 struct {
		Written   int `json:"written"`
		Unchanged int `json:"unchanged"`
	}
	e.json(e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil), &res2)
	if res2.Written != 0 || res2.Unchanged != 1 {
		t.Fatalf("unchanged %+v", res2)
	}

	// cover.jpg in den Ordner
	r = e.req(e.h, e.anna, "POST", "/tagcover/upload", genCover(t, "64x64"), nil)
	e.json(r, &cov)
	raw, _ = json.Marshal(map[string]any{"area": a, "dir": "Album", "cover": map[string]any{"token": cov.Token}, "coverFile": true,
		"tracks": []map[string]any{{"path": "Album/a.mp3"}}})
	var res3 struct {
		CoverFile string `json:"coverFile"`
	}
	e.json(e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil), &res3)
	if res3.CoverFile != "cover.jpg" {
		t.Fatalf("cover file %+v", res3)
	}
	if _, data, err := e.files.ReadFileAs(context.Background(), e.anna, a, "Album/cover.jpg", 1<<20); err != nil || sniffImage(data) != "image/jpeg" {
		t.Fatalf("cover.jpg %v", err)
	}
}

func TestTagsRights(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	e.upload(e.anna, a, "X", "a.mp3", genAudio(t, "a.mp3", 1, "-c:a", "libmp3lame"))
	e.waitIndexed(e.anna, 1)
	if r := e.req(e.h, e.ben, "GET", fmt.Sprintf("/tags?area=%d&dir=X", a), nil, nil); r.code != 404 {
		t.Fatalf("ben read %d", r.code)
	}
	// Pfad außerhalb des Ordners
	raw, _ := json.Marshal(map[string]any{"area": a, "dir": "X", "tracks": []map[string]any{{"path": "Y/a.mp3", "title": "x"}}})
	if r := e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil); r.code != 400 {
		t.Fatalf("outside dir %d", r.code)
	}
	raw, _ = json.Marshal(map[string]any{"area": a, "dir": "X", "tracks": []map[string]any{{"path": "X/a.mp3", "track": "x1"}}})
	if r := e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil); r.code != 400 {
		t.Fatalf("bad number %d", r.code)
	}
	raw, _ = json.Marshal(map[string]any{"area": a, "dir": "X", "cover": map[string]any{"token": "abc"}, "tracks": []map[string]any{{"path": "X/a.mp3"}}})
	if r := e.req(e.h, e.anna, "POST", "/tags/apply", raw, nil); r.code != 400 {
		t.Fatalf("unknown token %d", r.code)
	}
}

// waitJobs wartet, bis kein eigener Auftrag mehr läuft.
func (e *env) waitJobs() []convJob {
	e.t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		var res struct {
			Jobs   []convJob `json:"jobs"`
			Active int       `json:"active"`
		}
		e.json(e.req(e.h, e.anna, "GET", "/convert", nil, nil), &res)
		if res.Active == 0 {
			return res.Jobs
		}
		time.Sleep(50 * time.Millisecond)
	}
	e.t.Fatal("conversion did not finish")
	return nil
}

func TestRealConvert(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	// FLAC mit Cover als Quelle
	src := filepath.Join(t.TempDir(), "s.flac")
	coverFile := filepath.Join(t.TempDir(), "c.jpg")
	os.WriteFile(coverFile, genCover(t, "32x32"), 0o600)
	if b, err := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=duration=2", "-i", coverFile,
		"-map", "0:a", "-map", "1:v", "-c:v", "copy", "-disposition:v:0", "attached_pic",
		"-metadata", "title=Lied", "-metadata", "artist=Band", "-metadata", "album=Platte", "-metadata", "track=3", src).CombinedOutput(); err != nil {
		t.Fatalf("src %v %s", err, b)
	}
	data, _ := os.ReadFile(src)
	e.upload(e.anna, a, "Quelle", "s.flac", data)
	e.upload(e.anna, a, "Ziel", "platzhalter.txt", []byte("x"))
	e.waitIndexed(e.anna, 1)

	for _, f := range []struct{ format, quality, ext string }{{"mp3", "v2", ".mp3"}, {"ogg", "4", ".ogg"}, {"opus", "96", ".opus"}, {"flac", "8", ".flac"}} {
		raw, _ := json.Marshal(map[string]any{"items": []map[string]any{{"area": a, "path": "Quelle/s.flac"}},
			"format": f.format, "quality": f.quality, "area": a, "dir": "Ziel", "pattern": "{artist}/{track} {title}"})
		if r := e.req(e.h, e.anna, "POST", "/convert", raw, nil); r.code != 201 {
			t.Fatalf("%s create %d %s", f.format, r.code, r.body)
		}
		jobs := e.waitJobs()
		j := jobs[0]
		if j.Status != "done" || j.Items[0].Output != "Ziel/Band/03 Lied"+f.ext {
			t.Fatalf("%s job %+v", f.format, j)
		}
		ts, cover := e.tagsOnDisk(a, j.Items[0].Output)
		if ts.Title != "Lied" || ts.Album != "Platte" || ts.Track != "3" || !cover {
			t.Errorf("%s tags %+v cover %v", f.format, ts, cover)
		}
	}
	// Gleicher Name: nie überschreiben, sondern "Name (2)".
	raw, _ := json.Marshal(map[string]any{"items": []map[string]any{{"area": a, "path": "Quelle/s.flac"}},
		"format": "mp3", "quality": "cbr128", "area": a, "dir": "Ziel", "pattern": "{artist}/{track} {title}"})
	e.req(e.h, e.anna, "POST", "/convert", raw, nil)
	jobs := e.waitJobs()
	if jobs[0].Items[0].Output != "Ziel/Band/03 Lied (2).mp3" {
		t.Fatalf("conflict %+v", jobs[0].Items[0])
	}
	// Ohne Schreibrecht im Ziel
	if r := e.req(e.h, e.ben, "POST", "/convert", raw, nil); r.code != 404 {
		t.Fatalf("ben convert %d", r.code)
	}
	// Ungültige Angaben
	for _, bad := range []map[string]any{
		{"format": "wav"}, {"format": "mp3", "quality": "v9"}, {"format": "mp3", "pattern": "../x"},
	} {
		body := map[string]any{"items": []map[string]any{{"area": a, "path": "Quelle/s.flac"}}, "area": a, "dir": "Ziel"}
		for k, v := range bad {
			body[k] = v
		}
		raw, _ := json.Marshal(body)
		if r := e.req(e.h, e.anna, "POST", "/convert", raw, nil); r.code != 400 {
			t.Errorf("bad %v: %d", bad, r.code)
		}
	}
	// Hinweis nach dem Ende
	e.m.Wait()
	n := &fakeNotifier{}
	e.m.SetNotifier(n)
	e.req(e.h, e.anna, "POST", "/convert", raw, nil)
	e.waitJobs()
	deadline := time.Now().Add(5 * time.Second)
	for n.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if kinds := n.kinds(); len(kinds) != 1 || kinds[0] != "music_convert_done" {
		t.Fatalf("notify %v", kinds)
	}
}

type fakeNotifier struct {
	mu   sync.Mutex
	list []string
}

func (f *fakeNotifier) Create(ctx context.Context, userID int64, kind, title, body, link string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.list = append(f.list, kind)
	return nil
}

func (f *fakeNotifier) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.list)
}

func (f *fakeNotifier) kinds() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.list...)
}

func TestConvertQueueCancelAndLimit(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	for i := 0; i < 3; i++ {
		e.upload(e.anna, a, "Q", fmt.Sprintf("%d.mp3", i), genAudio(t, "x.mp3", 1, "-c:a", "libmp3lame"))
	}
	e.waitIndexed(e.anna, 3)
	// ffmpeg, der nur wartet: so bleiben die Umwandlungen sichtbar am Laufen.
	slow := filepath.Join(t.TempDir(), "ffmpeg")
	os.WriteFile(slow, []byte("#!/bin/sh\nsleep 30\n"), 0o755)
	e.m.ffmpeg = slow
	for i := 0; i < 3; i++ {
		raw, _ := json.Marshal(map[string]any{"items": []map[string]any{{"area": a, "path": fmt.Sprintf("Q/%d.mp3", i)}},
			"format": "ogg", "area": a, "dir": "Q"})
		if r := e.req(e.h, e.anna, "POST", "/convert", raw, nil); r.code != 201 {
			t.Fatalf("create %d %s", r.code, r.body)
		}
	}
	var res struct {
		Jobs []convJob `json:"jobs"`
	}
	deadline := time.Now().Add(10 * time.Second)
	running := 0
	for time.Now().Before(deadline) {
		e.json(e.req(e.h, e.anna, "GET", "/convert", nil, nil), &res)
		running = 0
		for _, j := range res.Jobs {
			if j.Items[0].Status == "running" {
				running++
			}
		}
		if running == 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if running != 2 {
		t.Fatalf("running %d", running)
	}
	time.Sleep(200 * time.Millisecond)
	e.json(e.req(e.h, e.anna, "GET", "/convert", nil, nil), &res)
	running = 0
	for _, j := range res.Jobs {
		if j.Items[0].Status == "running" {
			running++
		}
	}
	if running > 2 {
		t.Fatalf("limit exceeded: %d", running)
	}
	// Fremde Aufträge sind unsichtbar und nicht abbrechbar.
	var other struct {
		Jobs []convJob `json:"jobs"`
	}
	e.json(e.req(e.h, e.ben, "GET", "/convert", nil, nil), &other)
	if len(other.Jobs) != 0 {
		t.Fatal("foreign jobs visible")
	}
	if r := e.req(e.h, e.ben, "DELETE", fmt.Sprintf("/convert/%d", res.Jobs[0].ID), nil, nil); r.code != 404 {
		t.Fatalf("foreign cancel %d", r.code)
	}
	for _, j := range res.Jobs {
		if r := e.req(e.h, e.anna, "DELETE", fmt.Sprintf("/convert/%d", j.ID), nil, nil); r.code != 200 {
			t.Fatalf("cancel %d", r.code)
		}
	}
	jobs := e.waitJobs()
	for _, j := range jobs {
		if j.Status != "canceled" {
			t.Errorf("job %d status %s", j.ID, j.Status)
		}
	}
	e.m.Wait()
	// Nichts liegengeblieben außer den Quellen.
	list, _ := e.files.DirFiles(context.Background(), e.anna, a, "Q")
	if len(list) != 3 {
		t.Fatalf("files after cancel %d", len(list))
	}
}

func TestMusicBrainz(t *testing.T) {
	e := newEnv(t)
	jpg := []byte("\xFF\xD8\xFF\xE0fake")
	var mu sync.Mutex
	var times []time.Time
	var agents []string
	const id = "0f9b1c2e-1111-2222-3333-444455556666"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		agents = append(agents, r.Header.Get("User-Agent"))
		mu.Unlock()
		switch {
		case strings.HasPrefix(r.URL.Path, "/ws/2/release"):
			mu.Lock()
			times = append(times, time.Now())
			mu.Unlock()
			q := r.URL.Query().Get("query")
			if !strings.Contains(q, `release:"Abbey \"Road\""`) || !strings.Contains(q, `artist:"The Beatles"`) {
				http.Error(w, "bad query "+q, 400)
				return
			}
			fmt.Fprintf(w, `{"releases":[{"id":%q,"title":"Abbey Road","date":"1969","country":"GB","track-count":17,
				"artist-credit":[{"name":"The Beatles","joinphrase":""}],"release-group":{"primary-type":"Album"},
				"media":[{"format":"CD"}]},{"id":"kaputt"}]}`, id)
		case r.URL.Path == "/caa/release/"+id+"/front-250":
			http.Redirect(w, r, "/img/small", http.StatusTemporaryRedirect)
		case r.URL.Path == "/img/small":
			w.Write(jpg)
		case r.URL.Path == "/caa/release/"+id+"/front-1200":
			http.NotFound(w, r)
		case r.URL.Path == "/caa/release/"+id+"/front":
			w.Write(genTestPNG())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	e.m.mbBase = srv.URL + "/ws/2"
	e.m.caaBase = srv.URL + "/caa"
	e.m.testLoopback = true
	e.m.SetVersion("1.2.3")

	q := "/mb/search?" + url.Values{"album": {`Abbey "Road"`}, "artist": {"The Beatles"}}.Encode()
	var res struct {
		Releases []mbRelease `json:"releases"`
	}
	r := e.req(e.h, e.anna, "GET", q, nil, nil)
	e.json(r, &res)
	if len(res.Releases) != 1 || res.Releases[0].Artist != "The Beatles" || res.Releases[0].Tracks != 17 || res.Releases[0].Format != "CD" {
		t.Fatalf("search %d %s", r.code, r.body)
	}
	e.req(e.h, e.anna, "GET", q, nil, nil)
	mu.Lock()
	if len(times) != 2 || times[1].Sub(times[0]) < 950*time.Millisecond {
		t.Errorf("rate limit: %v", times)
	}
	for _, ua := range agents {
		if !strings.Contains(ua, server.SourceURL) || !strings.HasPrefix(ua, "FerrumCloud/1.2.3") {
			t.Errorf("user agent %q", ua)
		}
	}
	mu.Unlock()

	r = e.req(e.h, e.anna, "GET", "/mb/thumb?id="+id, nil, nil)
	if r.code != 200 || string(r.body) != string(jpg) || r.hdr.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("thumb %d %q", r.code, r.body)
	}
	if r := e.req(e.h, e.anna, "GET", "/mb/thumb?id=../x", nil, nil); r.code != 400 {
		t.Fatalf("bad id %d", r.code)
	}
	var cov struct {
		Token string `json:"token"`
		Width int    `json:"width"`
		Type  string `json:"type"`
	}
	r = e.req(e.h, e.anna, "POST", "/tagcover/mb", []byte(`{"id":"`+id+`"}`), nil)
	e.json(r, &cov)
	if cov.Token == "" || cov.Width != 2 || cov.Type != "image/png" {
		t.Fatalf("mb cover %d %s", r.code, r.body)
	}
	// Ohne Loopback-Erlaubnis kommt die Adresse nicht durch (netguard).
	e.m.testLoopback = false
	r = e.req(e.h, e.anna, "GET", "/mb/thumb?id=0f9b1c2e-1111-2222-3333-444455556667", nil, nil)
	if r.code != http.StatusBadGateway {
		t.Fatalf("loopback allowed: %d", r.code)
	}
}

// genTestPNG ist ein PNG mit 2 x 2 Punkten.
func genTestPNG() []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	return b.Bytes()
}
