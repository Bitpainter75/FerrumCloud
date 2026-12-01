package music

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// Umwandeln (Etappe 2): Titel und Alben nach MP3, FLAC, Ogg Vorbis oder Opus in einen Ordner der
// Ablage. Die Aufträge liegen nur im Speicher (eine Warteschlange je Installation), höchstens
// zwei Titel werden gleichzeitig umgewandelt. Tags und Cover gehen mit; geschrieben wird über
// files.CreateMedia, also nie über eine vorhandene Datei ("Name (2)").

const (
	maxConvItems      = 500
	maxConvJobsUser   = 20
	maxConvActiveUser = 5
	convKeep          = 24 * time.Hour
	convTimeout       = 30 * time.Minute
	defaultPattern    = "{track} {title}"
)

// convFormat ist ein Zielformat mit den erlaubten Qualitätsstufen.
type convFormat struct {
	ext     string
	muxer   string
	tags    tagFormat
	quality map[string][]string // Stufe: Argumente für ffmpeg
	def     string
	cover   bool // angehängtes Bild möglich (sonst METADATA_BLOCK_PICTURE)
}

var convFormats = map[string]convFormat{
	"mp3": {ext: ".mp3", muxer: "mp3", tags: tagFormats[".mp3"], def: "v0", cover: true, quality: map[string][]string{
		"cbr128": {"-c:a", "libmp3lame", "-b:a", "128k"},
		"cbr192": {"-c:a", "libmp3lame", "-b:a", "192k"},
		"cbr256": {"-c:a", "libmp3lame", "-b:a", "256k"},
		"cbr320": {"-c:a", "libmp3lame", "-b:a", "320k"},
		"v0":     {"-c:a", "libmp3lame", "-q:a", "0"},
		"v2":     {"-c:a", "libmp3lame", "-q:a", "2"},
		"v4":     {"-c:a", "libmp3lame", "-q:a", "4"},
	}},
	"flac": {ext: ".flac", muxer: "flac", tags: tagFormats[".flac"], def: "8", cover: true, quality: levels("flac", "-compression_level", 0, 8)},
	"ogg":  {ext: ".ogg", muxer: "ogg", tags: tagFormats[".ogg"], def: "6", quality: levels("libvorbis", "-q:a", 0, 10)},
	"opus": {ext: ".opus", muxer: "ogg", tags: tagFormats[".opus"], def: "160", quality: map[string][]string{
		"96":  {"-c:a", "libopus", "-b:a", "96k"},
		"128": {"-c:a", "libopus", "-b:a", "128k"},
		"160": {"-c:a", "libopus", "-b:a", "160k"},
		"192": {"-c:a", "libopus", "-b:a", "192k"},
		"256": {"-c:a", "libopus", "-b:a", "256k"},
	}},
}

func levels(codec, opt string, lo, hi int) map[string][]string {
	out := map[string][]string{}
	for i := lo; i <= hi; i++ {
		out[strconv.Itoa(i)] = []string{"-c:a", codec, opt, strconv.Itoa(i)}
	}
	return out
}

// convItem ist ein Titel eines Auftrags.
type convItem struct {
	Area     int64   `json:"area"`
	Path     string  `json:"path"`
	Name     string  `json:"name"`
	Status   string  `json:"status"` // queued, running, done, failed, canceled
	Progress float64 `json:"progress"`
	Output   string  `json:"output,omitempty"`
	Error    string  `json:"error,omitempty"`
}

// convJob ist ein Auftrag.
type convJob struct {
	ID      int64  `json:"id"`
	Status  string `json:"status"` // queued, running, done, failed, canceled
	Format  string `json:"format"`
	Quality string `json:"quality"`
	Area    int64  `json:"area"`
	Dir     string `json:"dir"`
	Pattern string `json:"pattern"`
	// Mode: single (ein Ergebnis je Titel), all (alles zu einer Datei), folder (je Ordner eine
	// Datei), wie die Modi in FerrumKix.
	Mode      string     `json:"mode"`
	Overwrite bool       `json:"overwrite"`
	PadTrack  bool       `json:"padTrack"`
	Items     []convItem `json:"items"`
	Created   int64      `json:"created"`
	Finished  int64      `json:"finished,omitempty"`
	user      auth.User
	cancel    context.CancelFunc
}

// convQueue hält alle Aufträge der Installation.
type convQueue struct {
	mu     sync.Mutex
	nextID int64
	jobs   []*convJob
	sem    chan struct{}
	wg     sync.WaitGroup
	ctx    context.Context
}

// Start legt den Kontext fest, mit dessen Ende laufende Umwandlungen abbrechen.
func (m *Module) Start(ctx context.Context) {
	m.conv.mu.Lock()
	m.conv.ctx = ctx
	m.conv.mu.Unlock()
}

// Wait wartet auf laufende Umwandlungen (nach dem Ende des Kontexts von Start).
func (m *Module) Wait() { m.conv.wg.Wait() }

type convReq struct {
	Items []struct {
		Area int64  `json:"area"`
		Path string `json:"path"`
	} `json:"items"`
	Format  string `json:"format"`
	Quality string `json:"quality"`
	Area    int64  `json:"area"`
	Dir     string `json:"dir"`
	Pattern string `json:"pattern"`
	Mode    string `json:"mode"`
	// Overwrite: vorhandene Zieldateien ersetzen (alte Fassung in den Papierkorb); sonst
	// bekommen sie wie bisher "Name (2)".
	Overwrite bool  `json:"overwrite"`
	PadTrack  *bool `json:"padTrack"`
}

// validPattern prüft ein Namensmuster: nur bekannte Platzhalter, höchstens drei Ordnerebenen,
// keine leeren Teile, kein "." oder "..".
func validPattern(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" || len(p) > 300 || strings.ContainsAny(p, "\\\x00") {
		return false
	}
	rest := p
	for {
		i := strings.IndexByte(rest, '{')
		if i < 0 {
			break
		}
		j := strings.IndexByte(rest[i:], '}')
		if j < 0 {
			return false
		}
		switch rest[i+1 : i+j] {
		case "artist", "albumartist", "album", "track", "totaltracks", "title", "year", "disc", "genre", "name":
		default:
			return false
		}
		rest = rest[i+j+1:]
	}
	if strings.Contains(rest, "}") {
		return false
	}
	parts := strings.Split(p, "/")
	if len(parts) > 4 {
		return false
	}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// outputName setzt den Dateinamen aus Muster und Tags zusammen. Jeder Teil wird zu einem
// gültigen Namen; fehlende Angaben werden leer, doppelte Trenner fallen weg.
func outputName(pattern string, ts tagSet, srcName, ext string) string {
	return outputNameOpts(pattern, ts, srcName, ext, true, 0)
}

// outputNameOpts wie outputName; pad füllt die Tracknummer auf (mindestens zwei Stellen, sonst so
// viele wie total, die Titelzahl des Ordners), total ergibt auch {totaltracks}.
func outputNameOpts(pattern string, ts tagSet, srcName, ext string, pad bool, total int) string {
	artist := ts.Artist
	if artist == "" {
		artist = ts.AlbumArtist
	}
	albumArtist := ts.AlbumArtist
	if albumArtist == "" {
		albumArtist = ts.Artist
	}
	n, _ := strconv.Atoi(ts.Track)
	track := formatTrackNumber(n, total, pad)
	totalText := ""
	if total > 0 {
		totalText = strconv.Itoa(total)
	}
	title := ts.Title
	if title == "" {
		_, title = parseFileName(srcName)
	}
	year := ""
	if y := yearOf(ts.Date); y > 0 {
		year = strconv.Itoa(y)
	}
	r := strings.NewReplacer("{artist}", artist, "{albumartist}", albumArtist, "{album}", ts.Album,
		"{track}", track, "{totaltracks}", totalText, "{title}", title, "{year}", year, "{disc}", ts.Disc, "{genre}", ts.Genre,
		"{name}", strings.TrimSuffix(srcName, path.Ext(srcName)))
	var parts []string
	segs := strings.Split(strings.TrimSpace(pattern), "/")
	for i, seg := range segs {
		// Platzhalter dürfen keinen Schrägstrich ins Muster bringen.
		v := r.Replace(seg)
		v = strings.ReplaceAll(v, "/", "-")
		v = tidyName(v)
		fallback := "_"
		if i == len(segs)-1 {
			fallback = strings.TrimSuffix(srcName, path.Ext(srcName))
		}
		v = files.SafeFileName(v, fallback)
		if v == "" || v == "." || v == ".." || strings.HasPrefix(v, ".") {
			v = "_" + v
		}
		parts = append(parts, v)
	}
	last := len(parts) - 1
	parts[last] = truncateUTF8(parts[last], 200-len(ext)) + ext
	return strings.Join(parts, "/")
}

// tidyName entfernt Trenner, die durch leere Platzhalter übrig bleiben ("01 - " oder " -  - ").
func tidyName(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	for {
		t := strings.ReplaceAll(s, "- -", "-")
		t = strings.ReplaceAll(t, "()", "")
		t = strings.ReplaceAll(t, "[]", "")
		t = strings.Join(strings.Fields(t), " ")
		if t == s {
			break
		}
		s = t
	}
	return strings.Trim(s, " -_.")
}

// handleConvertCreate legt einen Auftrag an.
func (m *Module) handleConvertCreate(w http.ResponseWriter, r *http.Request) {
	var req convReq
	if err := readJSON(w, r, &req, 1<<20); err != nil {
		m.fail(w, err)
		return
	}
	f, ok := convFormats[req.Format]
	if !ok {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_format"})
		return
	}
	if req.Quality == "" {
		req.Quality = f.def
	}
	if _, ok := f.quality[req.Quality]; !ok {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_quality"})
		return
	}
	if req.Pattern == "" {
		req.Pattern = defaultPattern
	}
	// Muster im Stil von FerrumKix (%artist%) gehen ebenso.
	req.Pattern = kixToBraces(req.Pattern)
	if !validPattern(req.Pattern) {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_pattern"})
		return
	}
	if len(req.Items) == 0 || len(req.Items) > maxConvItems {
		m.fail(w, errBadRequest)
		return
	}
	switch req.Mode {
	case "":
		req.Mode = "single"
	case "single", "all", "folder":
	default:
		m.fail(w, apiError{http.StatusBadRequest, "invalid_mode"})
		return
	}
	u := userOf(r)
	if err := m.lib.CheckWritable(r.Context(), u, req.Area, req.Dir); err != nil {
		m.fail(w, err)
		return
	}
	pad := true
	if req.PadTrack != nil {
		pad = *req.PadTrack
	}
	if err := convSameFolderCheck(req); err != nil {
		m.fail(w, err)
		return
	}
	job := &convJob{Status: "queued", Format: req.Format, Quality: req.Quality, Area: req.Area, Dir: req.Dir,
		Pattern: strings.TrimSpace(req.Pattern), Mode: req.Mode, Overwrite: req.Overwrite, PadTrack: pad,
		Created: m.now().Unix(), user: u}
	seen := map[string]bool{}
	for _, it := range req.Items {
		key := metaKey(it.Area, it.Path)
		if seen[key] || !isAudio(it.Path) {
			continue
		}
		seen[key] = true
		// Leserecht schon beim Anlegen prüfen, damit ein Auftrag nicht erst später scheitert.
		file, _, mf, err := m.lib.OpenMedia(r.Context(), u, it.Area, it.Path)
		if err != nil {
			m.fail(w, err)
			return
		}
		file.Close()
		job.Items = append(job.Items, convItem{Area: it.Area, Path: mf.Path, Name: mf.Name, Status: "queued"})
	}
	if len(job.Items) == 0 {
		m.fail(w, errBadRequest)
		return
	}
	m.conv.mu.Lock()
	active := 0
	for _, j := range m.conv.jobs {
		if j.user.ID == u.ID && (j.Status == "queued" || j.Status == "running") {
			active++
		}
	}
	if active >= maxConvActiveUser {
		m.conv.mu.Unlock()
		m.fail(w, apiError{http.StatusTooManyRequests, "too_many_jobs"})
		return
	}
	m.pruneJobsLocked(u.ID)
	m.conv.nextID++
	job.ID = m.conv.nextID
	base := m.conv.ctx
	if base == nil {
		base = context.Background()
	}
	ctx, cancel := context.WithCancel(base)
	job.cancel = cancel
	m.conv.jobs = append(m.conv.jobs, job)
	view := job.snapshot()
	m.conv.wg.Add(1)
	m.conv.mu.Unlock()
	go m.runJob(ctx, job)
	writeJSON(w, http.StatusCreated, view)
}

// pruneJobsLocked entfernt beendete Aufträge nach 24 Stunden und hält höchstens 20 je Konto.
func (m *Module) pruneJobsLocked(uid int64) {
	cutoff := m.now().Add(-convKeep).Unix()
	var keep []*convJob
	mine := 0
	for i := len(m.conv.jobs) - 1; i >= 0; i-- {
		j := m.conv.jobs[i]
		done := j.Finished > 0
		if done && j.Finished < cutoff {
			continue
		}
		if j.user.ID == uid {
			mine++
			if done && mine >= maxConvJobsUser {
				continue
			}
		}
		keep = append(keep, j)
	}
	// Reihenfolge wiederherstellen (oben rückwärts gesammelt).
	for i, k := 0, len(keep)-1; i < k; i, k = i+1, k-1 {
		keep[i], keep[k] = keep[k], keep[i]
	}
	m.conv.jobs = keep
}

// snapshot kopiert einen Auftrag für die Antwort (unter m.conv.mu).
func (j *convJob) snapshot() convJob {
	c := *j
	c.Items = append([]convItem(nil), j.Items...)
	return c
}

func (m *Module) setItem(j *convJob, i int, fn func(*convItem)) {
	m.conv.mu.Lock()
	fn(&j.Items[i])
	m.conv.mu.Unlock()
}

// runJob wandelt die Titel eines Auftrags nacheinander um; je Titel ein Platz der gemeinsamen
// Grenze von zwei.
func (m *Module) runJob(ctx context.Context, j *convJob) {
	defer m.conv.wg.Done()
	defer j.cancel()
	for _, group := range convGroups(j) {
		if ctx.Err() != nil {
			break
		}
		if len(group) == 1 && j.Mode == "single" {
			m.runItem(ctx, j, group[0])
			continue
		}
		m.runMerged(ctx, j, group)
	}
	m.finishJob(ctx, j)
}

// runItem wandelt einen Titel um (ein Platz der gemeinsamen Grenze von zwei).
func (m *Module) runItem(ctx context.Context, j *convJob, i int) {
	select {
	case m.conv.sem <- struct{}{}:
	case <-ctx.Done():
	}
	if ctx.Err() != nil {
		return
	}
	m.conv.mu.Lock()
	j.Status = "running"
	j.Items[i].Status = "running"
	m.conv.mu.Unlock()
	out, err := m.convertOne(ctx, j, i)
	<-m.conv.sem
	m.setItem(j, i, func(it *convItem) {
		switch {
		case err == nil:
			it.Status, it.Progress, it.Output = "done", 1, out
		case ctx.Err() != nil:
			it.Status = "canceled"
		default:
			it.Status = "failed"
			it.Error = convErrorCode(err)
		}
	})
	if err != nil && ctx.Err() == nil {
		m.log.Warn("music convert", "job", j.ID, "error", err)
	}
}

// finishJob setzt den Endstand und meldet ihn (Glocke und Push).
func (m *Module) finishJob(ctx context.Context, j *convJob) {
	m.conv.mu.Lock()
	done, failed := 0, 0
	for i := range j.Items {
		switch j.Items[i].Status {
		case "queued", "running":
			j.Items[i].Status = "canceled"
		case "done":
			done++
		case "failed":
			failed++
		}
	}
	switch {
	case ctx.Err() != nil && done+failed < len(j.Items):
		j.Status = "canceled"
	case failed > 0:
		j.Status = "failed"
	default:
		j.Status = "done"
	}
	j.Finished = m.now().Unix()
	status, uid, dir := j.Status, j.user.ID, j.Dir
	m.conv.mu.Unlock()
	if status == "canceled" || m.notifier == nil {
		return
	}
	kind := "music_convert_done"
	body := strconv.Itoa(done)
	if failed > 0 {
		kind = "music_convert_failed"
		body = strconv.Itoa(done) + "|" + strconv.Itoa(failed)
	}
	title := path.Base(dir)
	if dir == "" {
		title = "/"
	}
	// Eigener Kontext: der Auftrag ist fertig, der Hinweis soll auch beim Beenden noch hinaus.
	nctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := m.notifier.Create(nctx, uid, kind, title, body, "/music?tab=conversions"); err != nil {
		m.log.Warn("music convert notify", "error", err)
	}
}

func convErrorCode(err error) string {
	if status, code := files.MediaErrorStatus(err); status != http.StatusInternalServerError && code != "" {
		return code
	}
	return "convert_failed"
}

// convertOne wandelt einen Titel um und gibt den Pfad der neuen Datei zurück.
func (m *Module) convertOne(ctx context.Context, j *convJob, i int) (string, error) {
	if runtime.GOOS != "linux" {
		return "", errors.New("ffmpeg only on linux")
	}
	it := j.Items[i]
	f := convFormats[j.Format]
	in, _, mf, err := m.lib.OpenMedia(ctx, j.user, it.Area, it.Path)
	if err != nil {
		return "", err
	}
	defer in.Close()
	raw, hasCover, err := m.rawTags(ctx, in)
	if err != nil {
		return "", err
	}
	ts := tagSetFromRaw(raw)
	// Programmangaben der Quelle passen nicht zur neuen Datei.
	for k := range ts.Extra {
		if k == "encoder" || k == "encoded_by" || k == "itunsmpb" || k == "itunnorm" || strings.HasPrefix(k, "r128_") {
			delete(ts.Extra, k)
		}
	}
	duration := 0.0
	if pr, err := m.probe(ctx, in); err == nil {
		duration = pr.Duration
	}
	var cover []byte
	if hasCover {
		if data, _, err := m.cover(ctx, in); err == nil {
			cover = data
		}
	}
	total := j.folderCount(it.Path)
	name := outputNameOpts(j.Pattern, ts, mf.Name, f.ext, j.PadTrack, total)
	if j.PadTrack {
		ts.trackDigits = len(formatTrackNumber(max(1, total), total, true))
	}
	write := func(out *os.File) error {
		return m.runConvert(ctx, in, out, f, j.Quality, ts, cover, duration, func(p float64) {
			m.setItem(j, i, func(it *convItem) { it.Progress = p })
		})
	}
	return m.writeOutput(ctx, j, name, write)
}

// writeOutput legt die Zieldatei an; mit Overwrite ersetzt sie eine vorhandene (die alte
// Fassung kommt in den Papierkorb), sonst bekommt sie einen freien Namen.
func (m *Module) writeOutput(ctx context.Context, j *convJob, name string, write func(out *os.File) error) (string, error) {
	if j.Overwrite {
		p := path.Join(j.Dir, name)
		if m.lib.MediaExists(ctx, j.user, j.Area, p) {
			if _, err := m.lib.ReplaceMedia(ctx, j.user, j.Area, p, func(_, out *os.File) error { return write(out) }); err != nil {
				return "", err
			}
			return p, nil
		}
	}
	return m.lib.CreateMedia(ctx, j.user, j.Area, j.Dir, name, write)
}

// runConvert ruft ffmpeg auf und meldet den Fortschritt aus -progress (out_time_us gegen die
// Dauer).
func (m *Module) runConvert(ctx context.Context, in, out *os.File, f convFormat, quality string, ts tagSet, cover []byte, duration float64, progress func(float64)) error {
	ctx, cancel := context.WithTimeout(ctx, convTimeout)
	defer cancel()
	picture := ""
	if cover != nil && !f.cover {
		mime := sniffImage(cover)
		if mime != "" {
			w, h := imageSize(cover)
			picture = pictureBlock(cover, mime, w, h)
		}
	}
	args := []string{"-nostats", "-v", "error", "-i", toolInput, "-f", "ffmetadata", "-i", "pipe:0",
		"-map", "0:a:0"}
	if cover != nil && f.cover {
		args = append(args, "-map", "0:v:0?", "-c:v", "copy", "-disposition:v:0", "attached_pic")
	}
	args = append(args, f.quality[quality]...)
	args = append(args, "-map_metadata", "1", "-map_metadata:s:a", "1")
	if f.muxer == "mp3" {
		args = append(args, "-id3v2_version", "4")
	}
	args = append(args, "-fflags", "+bitexact", "-progress", "pipe:1", "-f", f.muxer, "-y", toolOutput)
	cmd := exec.CommandContext(ctx, m.ffmpeg, args...)
	cmd.ExtraFiles = []*os.File{in, out}
	cmd.Stdin = strings.NewReader(buildMeta(ts, f.tags, 0, picture))
	var stderr bytes.Buffer
	cmd.Stderr = &capWriter{b: &stderr, n: 4096}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	readProgress(stdout, duration, progress)
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("ffmpeg convert: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	st, err := out.Stat()
	if err != nil {
		return err
	}
	if st.Size() == 0 {
		return errors.New("ffmpeg convert: empty result")
	}
	return nil
}

// readProgress wertet die Zeilen von "-progress pipe:1" aus.
func readProgress(r io.Reader, duration float64, progress func(float64)) {
	sc := bufio.NewScanner(r)
	last := -1.0
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		switch k {
		case "out_time_us", "out_time_ms": // beide in Mikrosekunden
			us, err := strconv.ParseFloat(v, 64)
			if err != nil || duration <= 0 {
				continue
			}
			p := us / 1e6 / duration
			if p > 0.99 {
				p = 0.99
			}
			if p >= 0 && p-last >= 0.01 {
				last = p
				progress(p)
			}
		case "progress":
			if v == "end" {
				progress(1)
			}
		}
	}
	io.Copy(io.Discard, r)
}

// handleConvertList liefert die eigenen Aufträge, neueste zuerst.
func (m *Module) handleConvertList(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	m.conv.mu.Lock()
	m.pruneJobsLocked(u.ID)
	out := []convJob{}
	for _, j := range m.conv.jobs {
		if j.user.ID == u.ID {
			out = append(out, j.snapshot())
		}
	}
	m.conv.mu.Unlock()
	sort.Slice(out, func(i, k int) bool { return out[i].ID > out[k].ID })
	active := 0
	for _, j := range out {
		if j.Status == "queued" || j.Status == "running" {
			active++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"jobs": out, "active": active})
}

// handleConvertCancel bricht einen eigenen Auftrag ab; ein beendeter wird aus der Liste entfernt.
func (m *Module) handleConvertCancel(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	u := userOf(r)
	m.conv.mu.Lock()
	defer m.conv.mu.Unlock()
	for i, j := range m.conv.jobs {
		if j.ID != id || j.user.ID != u.ID {
			continue
		}
		if j.Finished > 0 {
			m.conv.jobs = append(m.conv.jobs[:i], m.conv.jobs[i+1:]...)
		} else {
			j.cancel()
		}
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
}

// handleConvertClear entfernt alle beendeten eigenen Aufträge.
func (m *Module) handleConvertClear(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	m.conv.mu.Lock()
	var keep []*convJob
	for _, j := range m.conv.jobs {
		if j.user.ID == u.ID && j.Finished > 0 {
			continue
		}
		keep = append(keep, j)
	}
	m.conv.jobs = keep
	m.conv.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleConvertFormats nennt Formate und Stufen samt Vorgabe für die Oberfläche.
func (m *Module) handleConvertFormats(w http.ResponseWriter, r *http.Request) {
	type fmtView struct {
		ID      string   `json:"id"`
		Quality []string `json:"quality"`
		Default string   `json:"default"`
	}
	order := map[string][]string{
		"mp3":  {"v0", "v2", "v4", "cbr320", "cbr256", "cbr192", "cbr128"},
		"flac": {"0", "1", "2", "3", "4", "5", "6", "7", "8"},
		"ogg":  {"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10"},
		"opus": {"96", "128", "160", "192", "256"},
	}
	var out []fmtView
	for _, id := range []string{"mp3", "flac", "ogg", "opus"} {
		out = append(out, fmtView{ID: id, Quality: order[id], Default: convFormats[id].def})
	}
	writeJSON(w, http.StatusOK, map[string]any{"formats": out, "pattern": defaultConvNamePattern})
}
