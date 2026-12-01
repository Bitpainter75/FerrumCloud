package music

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

type env struct {
	t         *testing.T
	m         *Module
	files     *files.Module
	h, fh     http.Handler
	anna, ben auth.User
	dataDir   string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dataDir := t.TempDir()
	db, err := store.Open(filepath.Join(dataDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	users := auth.NewUsers(db)
	anna, err := users.Create(context.Background(), "anna", "geheim-geheim", false)
	if err != nil {
		t.Fatal(err)
	}
	ben, err := users.Create(context.Background(), "ben", "geheim-geheim", false)
	if err != nil {
		t.Fatal(err)
	}
	fm := files.New(db, dataDir, nil)
	m := New(db, dataDir, nil)
	m.SetLibrary(fm)
	return &env{t: t, m: m, files: fm, h: m.Routes(), fh: fm.Routes(), anna: anna, ben: ben, dataDir: dataDir}
}

type resp struct {
	code int
	body []byte
	hdr  http.Header
}

func (e *env) req(h http.Handler, u auth.User, method, target string, body []byte, hdr map[string]string) resp {
	e.t.Helper()
	r := httptest.NewRequest(method, target, bytes.NewReader(body))
	r.Header.Set("X-FerrumNix", "1")
	if body != nil && method != http.MethodPut {
		r.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	r = r.WithContext(auth.WithUser(r.Context(), u))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return resp{w.Code, w.Body.Bytes(), w.Header()}
}

func (e *env) json(r resp, v any) {
	e.t.Helper()
	if err := json.Unmarshal(r.body, v); err != nil {
		e.t.Fatalf("decode %d %s: %v", r.code, r.body, err)
	}
}

// ownArea liefert den persönlichen Bereich des Kontos (legt ihn an).
func (e *env) ownArea(u auth.User) int64 {
	e.t.Helper()
	var list []struct {
		ID  int64 `json:"id"`
		Own bool  `json:"own"`
	}
	e.json(e.req(e.fh, u, "GET", "/areas", nil, nil), &list)
	for _, a := range list {
		if a.Own {
			return a.ID
		}
	}
	e.t.Fatal("no own area")
	return 0
}

// upload legt eine Datei über die Ablage an.
func (e *env) upload(u auth.User, area int64, dir, name string, data []byte) {
	e.t.Helper()
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {dir}, "name": {name}}
	r := e.req(e.fh, u, "PUT", "/upload?"+q.Encode(), data, nil)
	if r.code != http.StatusOK && r.code != http.StatusCreated {
		e.t.Fatalf("upload %s: %d %s", name, r.code, r.body)
	}
}

// waitIndexed wartet, bis der Index der Ablage n Musikdateien des Kontos kennt.
func (e *env) waitIndexed(u auth.User, n int) {
	e.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		list, err := e.files.MediaFiles(context.Background(), u, audioExts, 1000, nil)
		if err == nil && len(list) >= n {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	e.t.Fatalf("index has not %d audio files", n)
}

func (e *env) waitPath(u auth.User, area int64, p string) {
	e.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		list, _ := e.files.MediaFiles(context.Background(), u, []string{path.Ext(p)}, 1000, nil)
		for _, f := range list {
			if f.AreaID == area && f.Path == p {
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	e.t.Fatalf("index lacks %s", p)
}

// fakeTags ersetzt ffprobe: Angaben nach dem Inhalt der Datei (erste Zeile ist ein Schlüssel).
var fakeTags = map[string]probeResult{
	"a1": {Title: "Eins", Artist: "Band", Album: "Erstes", Track: 1, Year: 2001, Duration: 61.5, Codec: "flac", SampleRate: 44100, BitDepth: 16, Channels: 2, RGTrackGain: f64(-6.5), RGAlbumGain: f64(-7)},
	"a2": {Title: "Zwei", Artist: "Band", Album: "Erstes", Track: 2, Year: 2001, Duration: 30, Codec: "mp3", Bitrate: 320000},
	"b1": {Title: "Alt", Artist: "Andere", Album: "Zweites", Track: 1, Codec: "wmav2"},
	"c1": {Title: "Lossless", Artist: "Apfel", Album: "Drittes", Codec: "alac"},
	"x1": {Title: "Fremd", Artist: "Ben", Album: "Bens", Codec: "mp3"},
}

func f64(v float64) *float64 { return &v }

func (e *env) useFakeProbe() {
	e.m.probe = func(ctx context.Context, f *os.File) (probeResult, error) {
		buf := make([]byte, 2)
		f.ReadAt(buf, 0)
		r, ok := fakeTags[string(buf)]
		if !ok {
			return probeResult{}, errors.New("unknown")
		}
		return r, nil
	}
}

type albumOut struct {
	ID       string  `json:"id"`
	Area     int64   `json:"area"`
	Dir      string  `json:"dir"`
	Title    string  `json:"title"`
	Artist   string  `json:"artist"`
	Year     int     `json:"year"`
	Tracks   int     `json:"tracks"`
	Duration float64 `json:"duration"`
	Cover    bool    `json:"cover"`
}

func TestLibraryAlbumsRightsAndTags(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	b := e.ownArea(e.ben)
	e.setRoots(e.ben, b, "")
	e.upload(e.anna, a, "Musik/Erstes", "02 zwei.mp3", []byte("a2 audio"))
	e.upload(e.anna, a, "Musik/Erstes", "01 eins.flac", []byte("a1 audio"))
	e.upload(e.anna, a, "Musik/Erstes", "cover.jpg", []byte("kein echtes bild"))
	e.upload(e.anna, a, "Musik/Zweites", "alt.wma", []byte("b1 audio"))
	e.upload(e.anna, a, "Musik/Drittes", "lossless.m4a", []byte("c1 audio"))
	e.upload(e.ben, b, "", "fremd.mp3", []byte("x1 audio"))
	e.waitIndexed(e.anna, 4)
	e.waitIndexed(e.ben, 1)

	var list struct {
		Items    []albumOut `json:"items"`
		Total    int        `json:"total"`
		Complete bool       `json:"complete"`
	}
	r := e.req(e.h, e.anna, "GET", "/albums?sort=album", nil, nil)
	e.json(r, &list)
	if r.code != 200 || list.Total != 3 || !list.Complete {
		t.Fatalf("albums %d %s", r.code, r.body)
	}
	if list.Items[0].Title != "Drittes" || list.Items[1].Title != "Erstes" || list.Items[2].Title != "Zweites" {
		t.Fatalf("order %+v", list.Items)
	}
	first := list.Items[1]
	if first.Artist != "Band" || first.Year != 2001 || first.Tracks != 2 || first.Duration != 91.5 || !first.Cover {
		t.Fatalf("album %+v", first)
	}
	for _, it := range list.Items {
		if it.Title == "Bens" {
			t.Fatal("foreign album visible")
		}
	}

	var detail struct {
		Tracks []track `json:"tracks"`
	}
	r = e.req(e.h, e.anna, "GET", "/albums/"+first.ID, nil, nil)
	e.json(r, &detail)
	if len(detail.Tracks) != 2 || detail.Tracks[0].Title != "Eins" || detail.Tracks[1].Title != "Zwei" {
		t.Fatalf("tracks %s", r.body)
	}
	t1 := detail.Tracks[0]
	if t1.RGTrackGain == nil || *t1.RGTrackGain != -6.5 || t1.RGAlbumGain == nil || *t1.RGAlbumGain != -7 ||
		t1.SampleRate != 44100 || t1.BitDepth != 16 || t1.Playable != "direct" {
		t.Fatalf("track %+v", t1)
	}
	// Unbekanntes oder fremdes Album.
	if r := e.req(e.h, e.ben, "GET", "/albums/"+first.ID, nil, nil); r.code != 404 {
		t.Fatalf("ben album %d", r.code)
	}
	// Umwandlung: WMA und ALAC in m4a.
	for _, it := range list.Items {
		if it.Title == "Erstes" {
			continue
		}
		e.json(e.req(e.h, e.anna, "GET", "/albums/"+it.ID, nil, nil), &detail)
		if detail.Tracks[0].Playable != "transcode" {
			t.Fatalf("%s playable %s", it.Title, detail.Tracks[0].Playable)
		}
	}
	// Suche und Künstler.
	var found struct {
		Albums []albumOut `json:"albums"`
		Tracks []track    `json:"tracks"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/search?q=eins", nil, nil), &found)
	if len(found.Tracks) != 1 || found.Tracks[0].Title != "Eins" {
		t.Fatalf("search %+v", found)
	}
	e.json(e.req(e.h, e.anna, "GET", "/search?q=ben", nil, nil), &found)
	if len(found.Tracks) != 0 || len(found.Albums) != 0 {
		t.Fatal("search finds foreign tracks")
	}
	var artists []struct {
		Name   string `json:"name"`
		Albums int    `json:"albums"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/artists", nil, nil), &artists)
	if len(artists) != 3 {
		t.Fatalf("artists %+v", artists)
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?artist=band", nil, nil), &list)
	if list.Total != 1 {
		t.Fatalf("artist filter %d", list.Total)
	}
}

// Die Musikordner begrenzen schon die Abfrage: liegen außerhalb mehr Musikdateien als die
// Obergrenze, fehlen trotzdem keine Titel aus den Ordnern.
func TestMediaFilesUnderRoots(t *testing.T) {
	e := newEnv(t)
	a := e.ownArea(e.anna)
	e.upload(e.anna, a, "Musik", "a.mp3", []byte("1"))
	e.upload(e.anna, a, "Musik_x", "b.mp3", []byte("2"))
	e.upload(e.anna, a, "Anderes", "c.mp3", []byte("3"))
	e.waitIndexed(e.anna, 3)
	list, err := e.files.MediaFiles(context.Background(), e.anna, audioExts, 10, []files.MediaPlace{{AreaID: a, Path: "Musik"}})
	if err != nil || len(list) != 1 || list[0].Path != "Musik/a.mp3" {
		t.Fatalf("under Musik: %v %+v", err, list)
	}
	all, _ := e.files.AllMediaFiles(context.Background(), audioExts, 1, []files.MediaPlace{{AreaID: a, Path: "Anderes"}})
	if len(all) != 1 || all[0].Path != "Anderes/c.mp3" {
		t.Fatalf("limit 1 under Anderes: %+v", all)
	}
}

func TestLibraryIncompleteThenJob(t *testing.T) {
	e := newEnv(t)
	release := make(chan struct{})
	e.m.probe = func(ctx context.Context, f *os.File) (probeResult, error) {
		select {
		case <-release:
		case <-ctx.Done():
			return probeResult{}, ctx.Err()
		}
		return probeResult{Title: "Spät", Album: "Langsam", Codec: "mp3"}, nil
	}
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	e.upload(e.anna, a, "Langsam", "x.mp3", []byte("zz"))
	e.waitIndexed(e.anna, 1)
	var list struct {
		Items    []albumOut `json:"items"`
		Complete bool       `json:"complete"`
	}
	e.m.now = func() time.Time { return time.Now() }
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	if list.Complete || len(list.Items) != 1 || list.Items[0].Title != "Langsam" {
		t.Fatalf("incomplete %+v", list)
	}
	close(release)
	if _, err := e.m.fillMeta(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	if !list.Complete || list.Items[0].Title != "Langsam" {
		t.Fatalf("after job %+v", list)
	}
	var st struct {
		Total, Read, Pending int
		Running, Known       bool
	}
	e.json(e.req(e.h, e.anna, "GET", "/meta-status", nil, nil), &st)
	if st.Total != 1 || st.Read != 1 || st.Pending != 0 || st.Running || !st.Known {
		t.Fatalf("meta status %+v", st)
	}
	if e.m.metaInterval() != metaIdleInterval {
		t.Fatal("idle interval expected when nothing is left")
	}
}

func TestParseProbe(t *testing.T) {
	out := `{"streams":[
		{"codec_type":"audio","codec_name":"opus","sample_rate":"48000","channels":2,"tags":{"TITLE":"Lied","ARTIST":"Wer","ALBUM":"Platte","DATE":"2019-04-01","track":"3/12","DISC":"1/2","R128_TRACK_GAIN":"-512","REPLAYGAIN_ALBUM_GAIN":"-8.25 dB","REPLAYGAIN_ALBUM_PEAK":"0.98"}},
		{"codec_type":"video","codec_name":"mjpeg","disposition":{"attached_pic":1}}],
		"format":{"duration":"183.42","bit_rate":"128000","tags":{"album_artist":"Alle"}}}`
	r, err := parseProbe([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if r.Title != "Lied" || r.Artist != "Wer" || r.AlbumArtist != "Alle" || r.Album != "Platte" || r.Year != 2019 ||
		r.Track != 3 || r.Disc != 1 || r.Duration != 183.42 || r.SampleRate != 48000 || r.Bitrate != 128000 || !r.HasCover {
		t.Fatalf("%+v", r)
	}
	if r.RGTrackGain == nil || *r.RGTrackGain != 3 || r.RGAlbumGain == nil || *r.RGAlbumGain != -8.25 || *r.RGAlbumPeak != 0.98 {
		t.Fatalf("gain %+v %+v", r.RGTrackGain, r.RGAlbumGain)
	}
	if _, err := parseProbe([]byte(`{"streams":[{"codec_type":"video"}]}`)); err == nil {
		t.Fatal("no audio accepted")
	}
}

func TestStreamDirectRange(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.upload(e.anna, a, "M", "lied.mp3", []byte("a2 0123456789"))
	e.waitIndexed(e.anna, 1)
	q := "/stream?area=" + fmt.Sprint(a) + "&path=" + url.QueryEscape("M/lied.mp3")
	r := e.req(e.h, e.anna, "GET", q, nil, map[string]string{"Range": "bytes=3-6"})
	if r.code != 206 || string(r.body) != "0123" || r.hdr.Get("Content-Type") != "audio/mpeg" || r.hdr.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("range %d %q %v", r.code, r.body, r.hdr)
	}
	if r := e.req(e.h, e.ben, "GET", q, nil, nil); r.code != 404 {
		t.Fatalf("ben %d", r.code)
	}
	if r := e.req(e.h, e.anna, "GET", "/stream?area="+fmt.Sprint(a)+"&path=M/../x.mp3", nil, nil); r.code == 200 {
		t.Fatal("dotdot accepted")
	}
	if r := e.req(e.h, e.anna, "GET", q+"&format=wav", nil, nil); r.code != 400 {
		t.Fatalf("bad format %d", r.code)
	}
}

// needFFmpeg überspringt Tests ohne ffmpeg und ffprobe.
func needFFmpeg(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("tools only on linux")
	}
	for _, p := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Skip(p + " missing")
		}
	}
}

// genAudio erzeugt eine kleine Datei mit ffmpeg.
func genAudio(t *testing.T, name string, seconds int, extra ...string) []byte {
	t.Helper()
	out := filepath.Join(t.TempDir(), name)
	args := append([]string{"-nostdin", "-v", "error", "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=440:duration=%d", seconds)}, extra...)
	args = append(args, out)
	if b, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg %s: %v %s", name, err, b)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRealProbeAndCovers(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	tmp := t.TempDir()
	coverFile := filepath.Join(tmp, "c.jpg")
	if b, err := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "color=c=red:s=64x64", "-frames:v", "1", coverFile).CombinedOutput(); err != nil {
		t.Fatalf("cover %v %s", err, b)
	}
	// MP3 mit Tags und eingebettetem Cover.
	src := filepath.Join(tmp, "src.wav")
	exec.Command("ffmpeg", "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=duration=1", src).Run()
	mp3 := filepath.Join(tmp, "out.mp3")
	if b, err := exec.Command("ffmpeg", "-nostdin", "-v", "error", "-i", src, "-i", coverFile, "-map", "0:a", "-map", "1:v",
		"-c:a", "libmp3lame", "-c:v", "copy", "-id3v2_version", "3",
		"-metadata", "title=Echt", "-metadata", "artist=Sinus", "-metadata", "album=Töne", "-metadata", "track=4/9",
		"-metadata", "date=2020", "-metadata", "REPLAYGAIN_TRACK_GAIN=-3.20 dB", mp3).CombinedOutput(); err != nil {
		t.Fatalf("mp3 %v %s", err, b)
	}
	data, _ := os.ReadFile(mp3)
	e.upload(e.anna, a, "Töne", "lied.mp3", data)
	// FLAC ohne Cover, dafür folder.jpg im Ordner.
	e.upload(e.anna, a, "Ordner", "x.flac", genAudio(t, "x.flac", 1, "-metadata", "album=Mit Bild"))
	jpg, _ := os.ReadFile(coverFile)
	e.upload(e.anna, a, "Ordner", "folder.jpg", jpg)
	e.waitIndexed(e.anna, 2)
	e.waitPath(e.anna, a, "Ordner/folder.jpg")

	var list struct {
		Items []albumOut `json:"items"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?sort=album", nil, nil), &list)
	if len(list.Items) != 2 {
		t.Fatalf("albums %+v", list)
	}
	var detail struct {
		Tracks []track `json:"tracks"`
	}
	for _, al := range list.Items {
		if !al.Cover {
			t.Fatalf("no cover %+v", al)
		}
		r := e.req(e.h, e.anna, "GET", "/cover?area="+fmt.Sprint(al.Area)+"&dir="+url.QueryEscape(al.Dir)+"&size=128", nil, nil)
		if r.code != 200 || !bytes.HasPrefix(r.body, []byte{0xFF, 0xD8}) {
			t.Fatalf("cover %s: %d %q", al.Title, r.code, r.hdr)
		}
		if al.Title == "Töne" {
			e.json(e.req(e.h, e.anna, "GET", "/albums/"+al.ID, nil, nil), &detail)
		}
	}
	tr := detail.Tracks[0]
	if tr.Title != "Echt" || tr.Artist != "Sinus" || tr.Track != 4 || tr.Year != 2020 || tr.Codec != "mp3" ||
		tr.RGTrackGain == nil || *tr.RGTrackGain != -3.2 || tr.Duration < 0.9 {
		t.Fatalf("real tags %+v", tr)
	}
	// Fremdes Konto bekommt kein Cover.
	if r := e.req(e.h, e.ben, "GET", "/cover?area="+fmt.Sprint(a)+"&dir=Ordner", nil, nil); r.code != 404 {
		t.Fatalf("ben cover %d", r.code)
	}
}

type failWriter struct {
	h http.Header
	n int
}

func (f *failWriter) Header() http.Header { return f.h }
func (f *failWriter) WriteHeader(int)     {}
func (f *failWriter) Write(p []byte) (int, error) {
	f.n += len(p)
	if f.n > 2000 {
		return 0, errors.New("client gone")
	}
	return len(p), nil
}

func cacheFiles(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	entries, _ := os.ReadDir(dir)
	for _, en := range entries {
		if !en.IsDir() {
			out = append(out, en.Name())
		}
	}
	return out
}

func TestTranscodeCacheAndAbort(t *testing.T) {
	needFFmpeg(t)
	e := newEnv(t)
	a := e.ownArea(e.anna)
	e.upload(e.anna, a, "W", "kurz.wma", genAudio(t, "kurz.wma", 2, "-c:a", "wmav2"))
	e.upload(e.anna, a, "W", "lang.wav", genAudio(t, "lang.wav", 30))
	e.waitIndexed(e.anna, 2)
	q := "/stream?area=" + fmt.Sprint(a) + "&path=" + url.QueryEscape("W/kurz.wma")
	r := e.req(e.h, e.anna, "GET", q, nil, nil)
	if r.code != 200 || !bytes.HasPrefix(r.body, []byte("OggS")) || r.hdr.Get("Content-Type") != "audio/ogg" {
		t.Fatalf("transcode %d %q", r.code, r.body[:min(len(r.body), 40)])
	}
	got := cacheFiles(t, e.m.cacheDir)
	if len(got) != 1 || !strings.HasSuffix(got[0], ".ogg") {
		t.Fatalf("cache %v", got)
	}
	// Danach aus dem Zwischenspeicher, mit Range.
	r = e.req(e.h, e.anna, "GET", q, nil, map[string]string{"Range": "bytes=0-3"})
	if r.code != 206 || string(r.body) != "OggS" {
		t.Fatalf("cached range %d %q", r.code, r.body)
	}
	// MP3 auf Wunsch, auch für direkt spielbare Dateien.
	r = e.req(e.h, e.anna, "GET", q+"&format=mp3", nil, nil)
	if r.code != 200 || r.hdr.Get("Content-Type") != "audio/mpeg" || len(r.body) < 1000 {
		t.Fatalf("mp3 %d %d", r.code, len(r.body))
	}
	// Abbruch durch den Browser: keine halbe Datei im Zwischenspeicher.
	before := len(cacheFiles(t, e.m.cacheDir))
	logs := captureLog(e.m)
	req := httptest.NewRequest("GET", "/stream?area="+fmt.Sprint(a)+"&path="+url.QueryEscape("W/lang.wav")+"&format=opus", nil)
	req = req.WithContext(auth.WithUser(req.Context(), e.anna))
	e.h.ServeHTTP(&failWriter{h: http.Header{}}, req)
	// Der Abbruch steht im Log, ohne Pfad und Namen.
	if out := logs.String(); !strings.Contains(out, `"msg":"music stream aborted"`) || !strings.Contains(out, `"ext":"wav"`) ||
		strings.Contains(out, "lang") || strings.Contains(out, "W/") {
		t.Fatalf("abort log %s", out)
	}
	after := cacheFiles(t, e.m.cacheDir)
	if len(after) != before {
		t.Fatalf("abort left files %v", after)
	}
	for _, name := range after {
		if strings.Contains(name, ".part-") {
			t.Fatalf("part file %s", name)
		}
	}
	// Aufräumen nach 30 Tagen ohne Abruf.
	e.m.now = func() time.Time { return time.Now().Add(31 * 24 * time.Hour) }
	if _, err := e.m.cleanCache(context.Background()); err != nil {
		t.Fatal(err)
	}
	if left := cacheFiles(t, e.m.cacheDir); len(left) != 0 {
		t.Fatalf("not cleaned %v", left)
	}
}

func TestPlaylists(t *testing.T) {
	e := newEnv(t)
	a := e.ownArea(e.anna)
	body := fmt.Sprintf(`{"name":"Lieblinge","items":[{"area":%d,"path":"M/a.mp3"},{"area":%d,"path":"M/b.flac","enabled":false}]}`, a, a)
	r := e.req(e.h, e.anna, "POST", "/playlists", []byte(body), nil)
	var pl playlist
	e.json(r, &pl)
	if r.code != 201 || len(pl.Items) != 2 || !pl.Items[0].Enabled || pl.Items[1].Enabled {
		t.Fatalf("create %d %s", r.code, r.body)
	}
	id := fmt.Sprint(pl.ID)
	if r := e.req(e.h, e.ben, "GET", "/playlists/"+id, nil, nil); r.code != 404 {
		t.Fatalf("ben get %d", r.code)
	}
	if r := e.req(e.h, e.ben, "DELETE", "/playlists/"+id, nil, nil); r.code != 404 {
		t.Fatalf("ben delete %d", r.code)
	}
	for _, bad := range []string{"../x.mp3", "/abs.mp3", "M/../../x.mp3", ".ferrumnix/x.mp3", "M/bild.jpg", ""} {
		b := fmt.Sprintf(`{"items":[{"area":%d,"path":%q}]}`, a, bad)
		if r := e.req(e.h, e.anna, "PUT", "/playlists/"+id, []byte(b), nil); r.code != 400 {
			t.Fatalf("bad path %q: %d", bad, r.code)
		}
	}
	r = e.req(e.h, e.anna, "PUT", "/playlists/"+id, []byte(`{"name":"Neu"}`), nil)
	e.json(r, &pl)
	if r.code != 200 || pl.Name != "Neu" || len(pl.Items) != 2 {
		t.Fatalf("rename %d %s", r.code, r.body)
	}
	var sums []playlistSummary
	e.json(e.req(e.h, e.anna, "GET", "/playlists", nil, nil), &sums)
	if len(sums) != 1 || sums[0].Count != 2 || len(sums[0].Items) != 2 {
		t.Fatalf("list %+v", sums)
	}
	e.json(e.req(e.h, e.ben, "GET", "/playlists", nil, nil), &sums)
	if len(sums) != 0 {
		t.Fatal("ben sees lists")
	}
	// Export.
	r = e.req(e.h, e.anna, "GET", "/playlists/"+id+"/export", nil, nil)
	if r.code != 200 || !strings.HasPrefix(string(r.body), "#EXTM3U\n") || !strings.Contains(string(r.body), "M/b.flac\n") {
		t.Fatalf("export %q", r.body)
	}
	// Import mit relativen Pfaden, Pfad ab Bereich, Ausbruch und Adresse.
	e.upload(e.anna, a, "Musik/Listen", "liste.txt", []byte("x"))
	m3u := "\ufeff#EXTM3U\n#EXTINF:10,Wer - Was\n../Album/01.mp3\nlokal.flac\n/Anderes/x.ogg\n../../../ausbruch.mp3\nhttp://radio/stream.mp3\nbild.jpg\n"
	q := "/playlists/import?area=" + fmt.Sprint(a) + "&dir=" + url.QueryEscape("Musik/Listen") + "&name=Import"
	r = e.req(e.h, e.anna, "POST", q, []byte(m3u), nil)
	var imp struct {
		playlist
		Skipped int `json:"skipped"`
	}
	e.json(r, &imp)
	if imp.ID == 0 || imp.Name != "Import" {
		t.Fatalf("import list %s", r.body)
	}
	paths := []string{}
	for _, it := range imp.Items {
		paths = append(paths, it.Path)
	}
	want := "Musik/Album/01.mp3,Musik/Listen/lokal.flac,Anderes/x.ogg"
	if r.code != 201 || strings.Join(paths, ",") != want || imp.Skipped != 3 {
		t.Fatalf("import %d %s", r.code, r.body)
	}
	// Ordner, den ben nicht lesen darf.
	if r := e.req(e.h, e.ben, "POST", q, []byte(m3u), nil); r.code != 404 {
		t.Fatalf("ben import %d", r.code)
	}
	if r := e.req(e.h, e.anna, "DELETE", "/playlists/"+id, nil, nil); r.code != 200 {
		t.Fatalf("delete %d", r.code)
	}
}

func TestState(t *testing.T) {
	e := newEnv(t)
	var st playerState
	e.json(e.req(e.h, e.anna, "GET", "/state", nil, nil), &st)
	if st.Repeat != "off" || st.ReplayGain != "auto" || st.Volume != 1 || st.Queue == nil {
		t.Fatalf("default %+v", st)
	}
	ok := `{"queue":[{"area":1,"path":"a/b.mp3"},{"area":1,"path":"a/c.ogg","enabled":false}],"index":1,"position":12.5,"shuffle":true,"repeat":"all","replayGain":"album","volume":0.4}`
	if r := e.req(e.h, e.anna, "PUT", "/state", []byte(ok), nil); r.code != 200 {
		t.Fatalf("put %d %s", r.code, r.body)
	}
	e.json(e.req(e.h, e.anna, "GET", "/state", nil, nil), &st)
	if len(st.Queue) != 2 || st.Index != 1 || st.Position != 12.5 || !st.Shuffle || st.Repeat != "all" || st.Queue[1].Enabled {
		t.Fatalf("state %+v", st)
	}
	var other playerState
	e.json(e.req(e.h, e.ben, "GET", "/state", nil, nil), &other)
	if len(other.Queue) != 0 {
		t.Fatal("ben sees state")
	}
	for _, bad := range []string{
		`{"queue":[{"area":1,"path":"a.mp3"}],"index":3,"repeat":"off","replayGain":"off","volume":1}`,
		`{"queue":[],"repeat":"sometimes","replayGain":"off","volume":1}`,
		`{"queue":[],"repeat":"off","replayGain":"off","volume":2}`,
		`{"queue":[{"area":1,"path":"../x.mp3"}],"repeat":"off","replayGain":"off","volume":1}`,
	} {
		if r := e.req(e.h, e.anna, "PUT", "/state", []byte(bad), nil); r.code != 400 {
			t.Fatalf("bad state accepted %d %s", r.code, bad)
		}
	}
	var sb strings.Builder
	sb.WriteString(`{"queue":[`)
	for i := 0; i <= maxQueueItems; i++ {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"area":1,"path":"a/%d.mp3"}`, i)
	}
	sb.WriteString(`],"repeat":"off","replayGain":"off","volume":1}`)
	if r := e.req(e.h, e.anna, "PUT", "/state", []byte(sb.String()), nil); r.code != 400 {
		t.Fatalf("too long queue %d", r.code)
	}
}

func TestMoveCarriesMetaAndPlaylists(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	e.upload(e.anna, a, "Alt", "lied.mp3", []byte("a2 x"))
	e.waitIndexed(e.anna, 1)
	var list struct {
		Items []albumOut `json:"items"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums", nil, nil), &list)
	body := fmt.Sprintf(`{"name":"L","items":[{"area":%d,"path":"Alt/lied.mp3"}]}`, a)
	var pl playlist
	e.json(e.req(e.h, e.anna, "POST", "/playlists", []byte(body), nil), &pl)
	r := e.req(e.fh, e.anna, "POST", "/rename", []byte(fmt.Sprintf(`{"area":%d,"path":"Alt","name":"Neu"}`, a)), nil)
	if r.code != 200 {
		t.Fatalf("rename %d %s", r.code, r.body)
	}
	var n int
	e.m.db.QueryRow("SELECT COUNT(*) FROM music_meta WHERE area_id = ? AND path = 'Neu/lied.mp3'", a).Scan(&n)
	if n != 1 {
		t.Fatal("meta not moved")
	}
	e.json(e.req(e.h, e.anna, "GET", fmt.Sprintf("/playlists/%d", pl.ID), nil, nil), &pl)
	if pl.Items[0].Path != "Neu/lied.mp3" {
		t.Fatalf("playlist item %+v", pl.Items)
	}
	// Löschen räumt die Angaben ab.
	r = e.req(e.fh, e.anna, "POST", "/delete", []byte(fmt.Sprintf(`{"area":%d,"paths":["Neu"]}`, a)), nil)
	if r.code != 200 {
		t.Fatalf("delete %d %s", r.code, r.body)
	}
	e.m.db.QueryRow("SELECT COUNT(*) FROM music_meta").Scan(&n)
	if n != 0 {
		t.Fatal("meta not dropped")
	}
}

func TestValidItemPathAndEscape(t *testing.T) {
	for p, ok := range map[string]bool{"a/b.mp3": true, "b.FLAC": true, "a/../b.mp3": false, "a//b.mp3": false,
		"a/.FerrumNix/b.mp3": false, "a\\b.mp3": false, "a/b.txt": false} {
		if _, got := validItemPath(p); got != ok {
			t.Errorf("%q: %v", p, got)
		}
	}
	if !escapesArea("a", "../../x.mp3") || escapesArea("a/b", "../x.mp3") || !escapesArea("", "/../x.mp3") {
		t.Fatal("escape")
	}
	if playable("x.m4a", "alac") != "transcode" || playable("x.m4a", "aac") != "direct" || playable("x.ape", "") != "transcode" {
		t.Fatal("playable")
	}
}

func TestTrackAndAlbumByDir(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.upload(e.anna, a, "Musik/Erstes", "01 eins.flac", []byte("a1 audio"))
	e.waitIndexed(e.anna, 1)
	// Einzelner Titel ohne vorherige Bibliothek: Angaben werden gleich gelesen.
	var tr track
	r := e.req(e.h, e.anna, "GET", "/track?area="+fmt.Sprint(a)+"&path="+url.QueryEscape("Musik/Erstes/01 eins.flac"), nil, nil)
	e.json(r, &tr)
	if r.code != 200 || tr.Title != "Eins" || tr.RGTrackGain == nil || tr.Playable != "direct" || tr.SampleRate != 44100 {
		t.Fatalf("track %d %s", r.code, r.body)
	}
	if r := e.req(e.h, e.ben, "GET", "/track?area="+fmt.Sprint(a)+"&path="+url.QueryEscape("Musik/Erstes/01 eins.flac"), nil, nil); r.code != 404 {
		t.Fatalf("ben track %d", r.code)
	}
	var one struct {
		Album  albumOut `json:"album"`
		Tracks []track  `json:"tracks"`
	}
	r = e.req(e.h, e.anna, "GET", "/albums?area="+fmt.Sprint(a)+"&dir="+url.QueryEscape("Musik/Erstes"), nil, nil)
	e.json(r, &one)
	if r.code != 200 || one.Album.Title != "Erstes" || len(one.Tracks) != 1 {
		t.Fatalf("album by dir %d %s", r.code, r.body)
	}
	if r := e.req(e.h, e.anna, "GET", "/albums?area="+fmt.Sprint(a)+"&dir=Fehlt", nil, nil); r.code != 404 {
		t.Fatalf("missing album %d", r.code)
	}
}

// Jeder Interpret nennt das Album, dessen Cover seine Kachel zeigt: eigene Alben mit Cover vor
// Samplern, davon das neueste; ohne Album mit Cover keine Angabe.
func TestArtistsCover(t *testing.T) {
	e := newEnv(t)
	fakeTags["k1"] = probeResult{Title: "Alt", Artist: "Kachel", Album: "Alt", Year: 1990, Codec: "mp3"}
	fakeTags["k2"] = probeResult{Title: "Neu", Artist: "Kachel", Album: "Neu", Year: 2005, Codec: "mp3"}
	fakeTags["k3"] = probeResult{Title: "Ohne", Artist: "Kachel", Album: "Ohne", Year: 2010, Codec: "mp3"}
	fakeTags["k4"] = probeResult{Title: "Gastspiel", Artist: "Gast", Album: "Mix", Year: 2020, Codec: "mp3"}
	fakeTags["k5"] = probeResult{Title: "Noch einer", Artist: "Kachel", Album: "Mix", Year: 2020, Codec: "mp3"}
	fakeTags["k6"] = probeResult{Title: "Dritter", Artist: "Dritte", Album: "Mix", Year: 2020, Codec: "mp3"}
	fakeTags["k7"] = probeResult{Title: "Kahl", Artist: "Nackt", Album: "Kahl", Year: 2000, Codec: "mp3"}
	t.Cleanup(func() {
		for _, k := range []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7"} {
			delete(fakeTags, k)
		}
	})
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	e.upload(e.anna, a, "Musik/Alt", "01.mp3", []byte("k1 x"))
	e.upload(e.anna, a, "Musik/Alt", "cover.jpg", []byte("bild"))
	e.upload(e.anna, a, "Musik/Neu", "01.mp3", []byte("k2 x"))
	e.upload(e.anna, a, "Musik/Neu", "cover.jpg", []byte("bild"))
	e.upload(e.anna, a, "Musik/Ohne", "01.mp3", []byte("k3 x"))
	e.upload(e.anna, a, "Musik/Mix", "01.mp3", []byte("k4 x"))
	e.upload(e.anna, a, "Musik/Mix", "02.mp3", []byte("k5 x"))
	e.upload(e.anna, a, "Musik/Mix", "03.mp3", []byte("k6 x"))
	e.upload(e.anna, a, "Musik/Mix", "folder.jpg", []byte("bild"))
	e.upload(e.anna, a, "Musik/Kahl", "01.mp3", []byte("k7 x"))
	e.waitIndexed(e.anna, 7)
	e.waitPath(e.anna, a, "Musik/Mix/folder.jpg")

	var artists []struct {
		Name   string `json:"name"`
		Albums int    `json:"albums"`
		Cover  *struct {
			Area int64  `json:"area"`
			Dir  string `json:"dir"`
		} `json:"cover"`
	}
	r := e.req(e.h, e.anna, "GET", "/artists", nil, nil)
	e.json(r, &artists)
	got := map[string]string{}
	for _, ar := range artists {
		if ar.Cover == nil {
			got[ar.Name] = ""
			continue
		}
		if ar.Cover.Area != a {
			t.Fatalf("cover area %+v", ar)
		}
		got[ar.Name] = ar.Cover.Dir
	}
	want := map[string]string{"Kachel": "Musik/Neu", "Gast": "Musik/Mix", "Dritte": "Musik/Mix", "Nackt": "", "Various Artists": "Musik/Mix"}
	for name, dir := range want {
		if d, ok := got[name]; !ok || d != dir {
			t.Fatalf("artist %s cover %q, all %s", name, d, r.body)
		}
	}
}
