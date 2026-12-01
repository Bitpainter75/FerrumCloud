package music

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// Tags bearbeiten (Etappe 2). Geschrieben wird mit ffmpeg ohne Neukodieren (-c copy): die Datei
// geht als Dateideskriptor 3 hinein, das Ergebnis als Dateideskriptor 4 in eine Zwischendatei
// der Ablage, die Tags als ffmetadata über stdin. Die Ablage ersetzt danach die Datei und legt
// eine Kopie der alten Fassung in den Papierkorb (files.ReplaceMedia).

const (
	maxTagTracks   = 500
	maxTagValueLen = 1000
	tagTimeout     = 5 * time.Minute
)

// tagFormat beschreibt, wie ffmpeg ein Format schreibt.
type tagFormat struct {
	Name   string // mp3, flac, ogg, opus, m4a
	muxer  string
	vorbis bool // Vorbis-Kommentare: Nummer und Gesamtzahl getrennt (TRACKTOTAL)
	// pictureTag: Cover als METADATA_BLOCK_PICTURE in den Kommentaren (Ogg, Opus), sonst als
	// angehängtes Bild (attached_pic).
	pictureTag bool
	ratings    bool // FMPS_RATING schreibbar
}

var tagFormats = map[string]tagFormat{
	".mp3":  {Name: "mp3", muxer: "mp3", ratings: true},
	".flac": {Name: "flac", muxer: "flac", vorbis: true, ratings: true},
	".ogg":  {Name: "ogg", muxer: "ogg", vorbis: true, pictureTag: true, ratings: true},
	".oga":  {Name: "ogg", muxer: "ogg", vorbis: true, pictureTag: true, ratings: true},
	".opus": {Name: "opus", muxer: "ogg", vorbis: true, pictureTag: true, ratings: true},
	".m4a":  {Name: "m4a", muxer: "ipod"},
}

// mp4Keys sind die Tags, die ffmpeg in M4A schreibt (iTunes-Atome). Freie Tags wie ISRC oder
// MusicBrainz-Kennungen ("----"-Atome) kann es dort nicht schreiben; sie gingen beim Speichern
// verloren und werden deshalb in Vorschau und Editor als entfallend gezeigt.
var mp4Keys = map[string]bool{
	"composer": true, "comment": true, "copyright": true, "grouping": true, "lyrics": true,
	"description": true, "synopsis": true, "show": true, "episode_id": true, "network": true,
	"keywords": true, "compilation": true, "gapless_playback": true, "media_type": true,
	"sort_name": true, "sort_artist": true, "sort_album": true, "sort_album_artist": true,
	"sort_composer": true,
}

// keepsExtra sagt, ob das Format einen übrigen Tag schreiben kann.
func (f tagFormat) keepsExtra(key string) bool {
	return f.Name != "m4a" || mp4Keys[key]
}

func tagFormatOf(name string) (tagFormat, bool) {
	f, ok := tagFormats[strings.ToLower(path.Ext(name))]
	return f, ok
}

// tagSet sind die Tags einer Datei: die bearbeitbaren Felder und alle übrigen (Extra, Schlüssel
// klein, Wert samt ursprünglicher Schreibweise des Schlüssels).
type tagSet struct {
	Title       string              `json:"title"`
	Artist      string              `json:"artist"`
	AlbumArtist string              `json:"albumArtist"`
	Album       string              `json:"album"`
	Date        string              `json:"date"`
	Genre       string              `json:"genre"`
	Track       string              `json:"track"`
	TrackTotal  string              `json:"trackTotal"`
	Disc        string              `json:"disc"`
	DiscTotal   string              `json:"discTotal"`
	AlbumSort   string              `json:"albumSort"`
	Extra       map[string]extraTag `json:"-"`
	// trackDigits: so viele Stellen bekommt die Tracknummer beim Schreiben (0: ohne Auffüllen,
	// Einstellung "Tracknummer mit Nullen auffüllen" wie in FerrumKix).
	trackDigits int
}

type extraTag struct {
	Key   string
	Value string
}

// structuralKeys stammen vom Container oder vom Programm und werden nie als Tag geschrieben.
var structuralKeys = map[string]bool{
	"major_brand": true, "minor_version": true, "compatible_brands": true, "handler_name": true,
	"vendor_id": true, "vendor": true, "language": true, "creation_time": true, "duration": true,
	"metadata_block_picture": true, "coverart": true, "coverartmime": true, "cover": true,
}

// cleanupDefault sind Schlüssel, die "Aufräumen" vorschlägt (Kommentare, Programmangaben).
var cleanupDefault = map[string]bool{
	"comment": true, "description": true, "encoder": true, "encoded_by": true, "encodedby": true, "encoding": true,
	"encodersettings": true, "encoder_settings": true, "encoding_tool": true, "software": true,
	"tool": true, "url": true, "www": true, "purl": true, "itunnorm": true, "itunes_cddb_1": true,
	"cddb": true, "ripper": true, "ripping tool": true, "source": true, "tsse": true, "tenc": true,
}

// aliasKeys werden auf die bearbeitbaren Felder abgebildet und nicht als Extra geführt.
var aliasKeys = map[string]bool{
	"title": true, "artist": true, "album_artist": true, "albumartist": true, "album artist": true,
	"album": true, "date": true, "year": true, "genre": true, "track": true, "tracknumber": true,
	"tracktotal": true, "totaltracks": true, "disc": true, "discnumber": true, "disctotal": true,
	"totaldiscs": true, "fmps_rating": true, "rating": true,
	"album-sort": true, "albumsort": true, "sort_album": true, "albumsortorder": true, "tsoa": true,
}

// splitNumber trennt "3/12" in Nummer und Gesamtzahl.
func splitNumber(s string) (string, string) {
	n, t, _ := strings.Cut(strings.TrimSpace(s), "/")
	return digitsOnly(n), digitsOnly(t)
}

// digitsOnly behält eine Zahl ohne führende Nullen; alles andere ergibt "".
func digitsOnly(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 4 {
		return ""
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// tagSetFromRaw baut aus den Tags von ffprobe (Schlüssel wie geliefert) den tagSet.
func tagSetFromRaw(raw map[string]string) tagSet {
	low := map[string]string{}
	ts := tagSet{Extra: map[string]extraTag{}}
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		lk := strings.ToLower(k)
		v := strings.TrimSpace(raw[k])
		if _, ok := low[lk]; !ok {
			low[lk] = v
		}
		if aliasKeys[lk] || structuralKeys[lk] {
			continue
		}
		if _, ok := ts.Extra[lk]; !ok {
			ts.Extra[lk] = extraTag{Key: k, Value: v}
		}
	}
	ts.Title = low["title"]
	ts.Artist = low["artist"]
	ts.AlbumArtist = first(low, "album_artist", "albumartist", "album artist")
	ts.Album = low["album"]
	ts.Date = first(low, "date", "year")
	ts.Genre = low["genre"]
	ts.Track, ts.TrackTotal = splitNumber(first(low, "track", "tracknumber"))
	if t := digitsOnly(first(low, "tracktotal", "totaltracks")); t != "" {
		ts.TrackTotal = t
	}
	ts.AlbumSort = first(low, "album-sort", "albumsort", "sort_album", "albumsortorder", "tsoa")
	ts.Disc, ts.DiscTotal = splitNumber(first(low, "disc", "discnumber"))
	if t := digitsOnly(first(low, "disctotal", "totaldiscs")); t != "" {
		ts.DiscTotal = t
	}
	return ts
}

// numberTag setzt Nummer und Gesamtzahl für Formate ohne eigene Gesamtzahl zusammen ("3/12").
func numberTag(n, total string) string {
	if n == "" {
		return ""
	}
	if total == "" {
		return n
	}
	return n + "/" + total
}

// escapeMeta maskiert einen Schlüssel oder Wert für das ffmetadata-Format.
func escapeMeta(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\', '=', ';', '#', '\n':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// buildMeta schreibt die Tags als ffmetadata. rating ist 1 bis 5 oder 0 (nicht schreiben);
// picture ist ein fertiger METADATA_BLOCK_PICTURE-Wert (Base64) oder leer.
func buildMeta(ts tagSet, f tagFormat, rating int, picture string) string {
	var b strings.Builder
	b.WriteString(";FFMETADATA1\n")
	put := func(k, v string) {
		if v == "" {
			return
		}
		b.WriteString(escapeMeta(k))
		b.WriteByte('=')
		b.WriteString(escapeMeta(v))
		b.WriteByte('\n')
	}
	put("title", ts.Title)
	put("artist", ts.Artist)
	put("album_artist", ts.AlbumArtist)
	put("album", ts.Album)
	put("date", ts.Date)
	put("genre", ts.Genre)
	// Album-Sortierung: ID3v2 kennt sie als TSOA (ffmpeg: album-sort), Vorbis als ALBUMSORT,
	// M4A als soaa (ffmpeg: sort_album).
	switch {
	case f.vorbis:
		put("ALBUMSORT", ts.AlbumSort)
	case f.Name == "m4a":
		put("sort_album", ts.AlbumSort)
	default:
		put("album-sort", ts.AlbumSort)
	}
	track := ts.Track
	if n, err := strconv.Atoi(track); err == nil && ts.trackDigits > 0 && f.Name != "m4a" {
		// Nummer mit führenden Nullen als Text (TRCK, TRACKNUMBER); M4A kennt nur die Zahl.
		track = fmt.Sprintf("%0*d", ts.trackDigits, n)
	}
	if f.vorbis {
		put("track", track)
		if ts.Track != "" {
			put("TRACKTOTAL", ts.TrackTotal)
		}
		put("disc", ts.Disc)
		if ts.Disc != "" {
			put("DISCTOTAL", ts.DiscTotal)
		}
	} else {
		put("track", numberTag(track, ts.TrackTotal))
		put("disc", numberTag(ts.Disc, ts.DiscTotal))
	}
	keys := make([]string, 0, len(ts.Extra))
	for k := range ts.Extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		put(ts.Extra[k].Key, ts.Extra[k].Value)
	}
	if rating > 0 && f.ratings {
		// FMPS_RATING (0 bis 1) verstehen viele Player unter Linux; bei Vorbis zusätzlich RATING
		// in Prozent. POPM (ID3) kann ffmpeg nicht schreiben.
		put("FMPS_RATING", strconv.FormatFloat(float64(rating)/5, 'f', 1, 64))
		if f.vorbis {
			put("RATING", strconv.Itoa(rating*20))
		}
	}
	if picture != "" && f.pictureTag {
		put("METADATA_BLOCK_PICTURE", picture)
	}
	return b.String()
}

// pictureBlock baut den Wert für METADATA_BLOCK_PICTURE (FLAC-Bildblock, Base64), Art 3
// (Vorderseite).
func pictureBlock(data []byte, mime string, w, h int) string {
	var b bytes.Buffer
	put := func(v uint32) { binary.Write(&b, binary.BigEndian, v) }
	put(3)
	put(uint32(len(mime)))
	b.WriteString(mime)
	put(0) // Beschreibung leer
	put(uint32(w))
	put(uint32(h))
	put(24)
	put(0)
	put(uint32(len(data)))
	b.Write(data)
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

// --- Tags lesen ---

// rawTags liest alle Tags einer Datei mit ffprobe (Container und erster Tonstrom zusammen).
func (m *Module) rawTags(ctx context.Context, f *os.File) (map[string]string, bool, error) {
	if runtime.GOOS != "linux" {
		return nil, false, errors.New("ffprobe only on linux")
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.ffprobe, "-v", "error", "-print_format", "json",
		"-show_format", "-show_streams", toolInput)
	cmd.ExtraFiles = []*os.File{f}
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, false, fmt.Errorf("ffprobe: %w", err)
	}
	var o ffOutput
	if err := json.Unmarshal(out.Bytes(), &o); err != nil {
		return nil, false, err
	}
	tags := map[string]string{}
	seen := map[string]bool{}
	for k, v := range o.Format.Tags {
		tags[k] = v
		seen[strings.ToLower(k)] = true
	}
	cover, audio := false, false
	for _, s := range o.Streams {
		switch s.CodecType {
		case "audio":
			if audio {
				continue
			}
			audio = true
			for k, v := range s.Tags {
				if !seen[strings.ToLower(k)] {
					tags[k] = v
					seen[strings.ToLower(k)] = true
				}
			}
		case "video":
			if s.Disposition.AttachedPic == 1 || s.CodecName == "mjpeg" || s.CodecName == "png" {
				cover = true
			}
		}
	}
	if !audio {
		return nil, false, errors.New("no audio stream")
	}
	return tags, cover, nil
}

// toolInput ist die Datei für Hilfsprogramme (Dateideskriptor 3), toolOutput das Ergebnis (4),
// toolCover ein zusätzliches Bild (5).
const (
	toolInput  = "/proc/self/fd/3"
	toolOutput = "/proc/self/fd/4"
	toolCover  = "/proc/self/fd/5"
)

// trackTags sind die Angaben einer Datei für den Editor.
type trackTags struct {
	Path     string            `json:"path"`
	Name     string            `json:"name"`
	Format   string            `json:"format"`
	Editable bool              `json:"editable"`
	Cover    bool              `json:"cover"`
	Rating   int               `json:"rating"`
	Error    string            `json:"error,omitempty"`
	Extra    map[string]string `json:"extra"`
	Lost     []string          `json:"lost"` // Tags, die das Format beim Speichern nicht behält
	tagSet
}

type cleanupKey struct {
	Key     string `json:"key"`
	Count   int    `json:"count"`
	Default bool   `json:"default"`
}

type tagsView struct {
	Area        int64          `json:"area"`
	Dir         string         `json:"dir"`
	Writable    bool           `json:"writable"`
	Album       tagSet         `json:"album"`
	Tracks      []trackTags    `json:"tracks"`
	CleanupKeys []cleanupKey   `json:"cleanupKeys"`
	Suggest     tagSuggestions `json:"suggest"`
	CoverWidth  int            `json:"coverWidth"`
	CoverHeight int            `json:"coverHeight"`
	CoverSize   int            `json:"coverSize"`
	Ratings     bool           `json:"ratingsSupported"`
}

// tagTargets liefert die Musikdateien eines Ordners (oder genau die Datei p darin) mit Leserecht.
// Ohne Datei gehören CD-Unterordner ("CD1", "Disc 2") wie in der Bibliothek zum Album.
func (m *Module) tagTargets(ctx context.Context, u auth.User, area int64, dir, p string) ([]files.MediaFile, error) {
	var list []files.MediaFile
	var err error
	if p != "" {
		list, err = m.lib.DirFiles(ctx, u, area, dir)
	} else {
		list, err = m.albumFiles(ctx, u, area, dir)
	}
	if err != nil {
		return nil, err
	}
	var out []files.MediaFile
	for _, f := range list {
		if !isAudio(f.Name) {
			continue
		}
		if p != "" && f.Path != p {
			continue
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, errNotFound
	}
	if len(out) > maxTagTracks {
		return nil, apiError{http.StatusRequestEntityTooLarge, "too_many_tracks"}
	}
	sort.SliceStable(out, func(i, j int) bool { return naturalLess(relName(dir, out[i].Path), relName(dir, out[j].Path)) })
	return out, nil
}

// relName ist der Name einer Datei relativ zum Albumordner ("CD1/01 Titel.mp3" bei CD-Ordnern).
func relName(dir, p string) string {
	if dir == "" {
		return p
	}
	return strings.TrimPrefix(p, dir+"/")
}

// handleTags liefert die Tags aller Musikdateien eines Ordners (area, dir) oder einer Datei
// (area, path) samt Vorschlägen für leere Felder.
func (m *Module) handleTags(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	area, _ := strconv.ParseInt(q.Get("area"), 10, 64)
	dir, p := q.Get("dir"), q.Get("path")
	if p != "" {
		dir = parentDir(p)
	}
	// paths: eine Auswahl von Titeln eines Albums (Kontextmenü der Musik, wie in FerrumKix).
	only := map[string]bool{}
	for _, x := range q["paths"] {
		if x != "" {
			only[x] = true
			dir = albumDirFor(parentDir(x))
		}
	}
	u := userOf(r)
	list, err := m.tagTargets(r.Context(), u, area, dir, p)
	if err != nil {
		m.fail(w, err)
		return
	}
	if len(only) > 0 {
		var sub []files.MediaFile
		for _, f := range list {
			if only[f.Path] {
				sub = append(sub, f)
			}
		}
		if len(sub) == 0 {
			m.fail(w, errNotFound)
			return
		}
		list = sub
	}
	ratings, err := m.trackRatings(r.Context(), u.ID, area)
	if err != nil {
		m.fail(w, err)
		return
	}
	view := tagsView{Area: area, Dir: dir, Writable: m.lib.CheckWritable(r.Context(), u, area, dir) == nil}
	counts := map[string]int{}
	var sets []tagSet
	var names []string
	var discs []int
	coverFrom := -1
	for _, f := range list {
		tt := trackTags{Path: f.Path, Name: relName(dir, f.Path), Extra: map[string]string{}, Rating: ratings[f.Path]}
		tf, ok := tagFormatOf(f.Name)
		tt.Format, tt.Editable = tf.Name, ok
		if ok && tf.ratings {
			view.Ratings = true
		}
		file, _, _, err := m.lib.OpenMedia(r.Context(), u, area, f.Path)
		if err == nil {
			var raw map[string]string
			raw, tt.Cover, err = m.rawTags(r.Context(), file)
			file.Close()
			if err == nil {
				tt.tagSet = tagSetFromRaw(raw)
			}
		}
		if err != nil {
			tt.Editable = false
			tt.Error = "unreadable"
			tt.tagSet = tagSet{Extra: map[string]extraTag{}}
		}
		tt.Lost = []string{}
		for k, e := range tt.tagSet.Extra {
			if ok && !tf.keepsExtra(k) {
				tt.Lost = append(tt.Lost, e.Key)
			}
			counts[k]++
			v := e.Value
			if len(v) > 200 {
				v = truncateUTF8(v, 200) + "..."
			}
			tt.Extra[e.Key] = v
		}
		sort.Strings(tt.Lost)
		if tt.Cover && coverFrom < 0 {
			coverFrom = len(view.Tracks)
		}
		sets = append(sets, tt.tagSet)
		names = append(names, tt.Name)
		disc := 0
		if pd := parentDir(f.Path); pd != dir {
			disc = discOfFolder(path.Base(pd))
		}
		discs = append(discs, disc)
		view.Tracks = append(view.Tracks, tt)
	}
	view.Album = commonAlbum(sets)
	for k, n := range counts {
		view.CleanupKeys = append(view.CleanupKeys, cleanupKey{Key: k, Count: n, Default: cleanupDefault[k]})
	}
	sort.Slice(view.CleanupKeys, func(i, j int) bool { return view.CleanupKeys[i].Key < view.CleanupKeys[j].Key })
	if view.CleanupKeys == nil {
		view.CleanupKeys = []cleanupKey{}
	}
	view.Suggest = suggestTags(dir, names, discs, sets)
	if coverFrom >= 0 {
		if file, _, _, err := m.lib.OpenMedia(r.Context(), u, area, view.Tracks[coverFrom].Path); err == nil {
			if data, _, err := m.cover(r.Context(), file); err == nil {
				view.CoverSize = len(data)
				view.CoverWidth, view.CoverHeight = imageSize(data)
			}
			file.Close()
		}
	}
	writeJSON(w, http.StatusOK, view)
}

// commonAlbum sind die Albumfelder, die alle Titel gemeinsam haben (sonst leer).
func commonAlbum(sets []tagSet) tagSet {
	if len(sets) == 0 {
		return tagSet{}
	}
	same := func(get func(tagSet) string) string {
		v := get(sets[0])
		for _, s := range sets[1:] {
			if get(s) != v {
				return ""
			}
		}
		return v
	}
	return tagSet{
		AlbumArtist: same(func(s tagSet) string { return s.AlbumArtist }),
		Album:       same(func(s tagSet) string { return s.Album }),
		Date:        same(func(s tagSet) string { return s.Date }),
		Genre:       same(func(s tagSet) string { return s.Genre }),
		Disc:        same(func(s tagSet) string { return s.Disc }),
		DiscTotal:   same(func(s tagSet) string { return s.DiscTotal }),
		TrackTotal:  same(func(s tagSet) string { return s.TrackTotal }),
		AlbumSort:   same(func(s tagSet) string { return s.AlbumSort }),
	}
}

// trackRatings lädt die Sterne des Kontos je Titel eines Bereichs.
func (m *Module) trackRatings(ctx context.Context, uid, area int64) (map[string]int, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT path, rating FROM music_ratings WHERE user_id = ? AND kind = 'track' AND area_id = ?", uid, area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var p string
		var n int
		if err := rows.Scan(&p, &n); err != nil {
			return nil, err
		}
		out[p] = n
	}
	return out, rows.Err()
}

func truncateUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// --- Vorschläge ---

// tagSuggestions sind Vorschläge nur für leere Felder: Album und Albumkünstler aus dem
// Ordnernamen bzw. dem Elternordner, Titel aus dem Dateinamen, fehlende Nummern aus dem
// Dateinamen oder der Reihenfolge.
type tagSuggestions struct {
	Album  map[string]string            `json:"album"`
	Tracks map[string]map[string]string `json:"tracks"`
}

var (
	reYearFirst  = regexp.MustCompile(`^\(?(\d{4})\)?\s*[-.]\s*(.+)$`)
	reYearLast   = regexp.MustCompile(`^(.+?)\s*[\(\[](\d{4})[\)\]]$`)
	reDiscTrack  = regexp.MustCompile(`^(\d{1,2})[-.](\d{1,3})(?:\s*[-._)]\s*|\s+)`)
	reTrackFirst = regexp.MustCompile(`^(\d{1,3})(?:\s*[-._)]\s*|\s+)`)
)

// parseFolder liest Künstler, Album und Jahr aus einem Ordnernamen wie "Künstler - Album (2001)"
// oder "2001 - Album".
func parseFolder(name string) (artist, album, year string) {
	name = strings.TrimSpace(strings.ReplaceAll(name, "_", " "))
	if m := reYearFirst.FindStringSubmatch(name); m != nil && plausibleYear(m[1]) {
		year, name = m[1], strings.TrimSpace(m[2])
	} else if m := reYearLast.FindStringSubmatch(name); m != nil && plausibleYear(m[2]) {
		name, year = strings.TrimSpace(m[1]), m[2]
	}
	if a, b, ok := strings.Cut(name, " - "); ok {
		artist, name = strings.TrimSpace(a), strings.TrimSpace(b)
		// "Künstler - 2001 - Album"
		if m := reYearFirst.FindStringSubmatch(name); m != nil && year == "" && plausibleYear(m[1]) {
			year, name = m[1], strings.TrimSpace(m[2])
		}
	}
	return artist, name, year
}

func plausibleYear(s string) bool {
	n, _ := strconv.Atoi(s)
	return n >= 1900 && n <= 2100
}

// parseFileName liest Nummer und Titel aus einem Dateinamen wie "03 - Künstler - Titel.mp3"
// oder "1-03 Titel.flac".
func parseFileName(name string) (track, title string) {
	base := strings.TrimSuffix(name, path.Ext(name))
	base = strings.TrimSpace(strings.ReplaceAll(base, "_", " "))
	if m := reDiscTrack.FindStringSubmatch(base); m != nil {
		track, base = digitsOnly(m[2]), base[len(m[0]):]
	} else if m := reTrackFirst.FindStringSubmatch(base); m != nil {
		track, base = digitsOnly(m[1]), base[len(m[0]):]
	}
	if i := strings.LastIndex(base, " - "); i >= 0 {
		base = base[i+3:]
	}
	return track, strings.TrimSpace(base)
}

// suggestTags berechnet die Vorschläge für einen Ordner. names und sets gehören zusammen und
// sind nach dem Dateinamen sortiert.
// names sind die Namen relativ zum Ordner, discs die CD-Nummer aus einem CD-Ordner (sonst 0).
func suggestTags(dir string, names []string, discs []int, sets []tagSet) tagSuggestions {
	s := tagSuggestions{Album: map[string]string{}, Tracks: map[string]map[string]string{}}
	allEmpty := func(get func(tagSet) string) bool {
		for _, t := range sets {
			if get(t) != "" {
				return false
			}
		}
		return len(sets) > 0
	}
	folder := path.Base(dir)
	if dir == "" {
		folder = ""
	}
	artist, album, year := parseFolder(folder)
	if artist == "" && dir != "" {
		if parent := parentDir(dir); parent != "" {
			artist = path.Base(parent)
		}
	}
	if allEmpty(func(t tagSet) string { return t.Album }) && album != "" {
		s.Album["album"] = album
	}
	if allEmpty(func(t tagSet) string { return t.AlbumArtist }) && artist != "" {
		s.Album["albumArtist"] = artist
	}
	if allEmpty(func(t tagSet) string { return t.Date }) && year != "" {
		s.Album["date"] = year
	}
	// Nummern: aus dem Dateinamen; hat auch der keine, die Position in der Reihenfolge, aber
	// nur, wenn die Zahl nicht schon vergeben ist.
	// Bei CD-Ordnern zählt jede CD für sich; die CD-Nummer kommt aus dem Ordner.
	discOf := func(i int) int {
		if i < len(discs) {
			return discs[i]
		}
		return 0
	}
	used := map[string]bool{}
	for i, t := range sets {
		if t.Track != "" {
			used[strconv.Itoa(discOf(i))+":"+t.Track] = true
		}
	}
	pos := map[int]int{}
	for i, name := range names {
		d := discOf(i)
		pos[d]++
		num, title := parseFileName(path.Base(name))
		sug := map[string]string{}
		if sets[i].Title == "" && title != "" {
			sug["title"] = title
		}
		if sets[i].Track == "" {
			if num == "" {
				num = strconv.Itoa(pos[d])
			}
			if key := strconv.Itoa(d) + ":" + num; !used[key] {
				sug["track"] = num
				used[key] = true
			}
		}
		if d > 0 && sets[i].Disc == "" {
			sug["disc"] = strconv.Itoa(d)
		}
		if len(sug) > 0 {
			s.Tracks[name] = sug
		}
	}
	return s
}

// naturalLess vergleicht Namen mit Zahlen nach ihrem Wert ("2" vor "10").
func naturalLess(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		ca, cb := a[0], b[0]
		if isDigit(ca) && isDigit(cb) {
			na, ra := leadingDigits(a)
			nb, rb := leadingDigits(b)
			ia := strings.TrimLeft(na, "0")
			ib := strings.TrimLeft(nb, "0")
			if len(ia) != len(ib) {
				return len(ia) < len(ib)
			}
			if ia != ib {
				return ia < ib
			}
			a, b = ra, rb
			continue
		}
		if ca != cb {
			return ca < cb
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func leadingDigits(s string) (string, string) {
	i := 0
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return s[:i], s[i:]
}

// --- Änderungen planen und schreiben ---

// tagFields sind die Felder einer Änderung; nil heißt unverändert, "" entfernt den Tag.
type tagFields struct {
	Title       *string `json:"title"`
	Artist      *string `json:"artist"`
	AlbumArtist *string `json:"albumArtist"`
	Album       *string `json:"album"`
	Date        *string `json:"date"`
	Genre       *string `json:"genre"`
	Track       *string `json:"track"`
	TrackTotal  *string `json:"trackTotal"`
	Disc        *string `json:"disc"`
	DiscTotal   *string `json:"discTotal"`
	AlbumSort   *string `json:"albumSort"`
}

type tagTrackReq struct {
	Path string `json:"path"`
	tagFields
}

type coverReq struct {
	Token  string `json:"token"`
	Remove bool   `json:"remove"`
}

type tagsReq struct {
	Area      int64         `json:"area"`
	Dir       string        `json:"dir"`
	Album     tagFields     `json:"album"`
	Tracks    []tagTrackReq `json:"tracks"`
	Cleanup   []string      `json:"cleanup"`
	Cover     *coverReq     `json:"cover"`
	CoverFile bool          `json:"coverFile"`
	Ratings   bool          `json:"ratings"`
	// Rename: Dateien nach dem Muster der Einstellungen umbenennen (FerrumKix tut es immer).
	Rename bool `json:"rename"`
}

type tagChange struct {
	Key string `json:"key"`
	Old string `json:"old"`
	New string `json:"new"`
	// Lost: der Tag fällt nur weg, weil das Format ihn nicht schreiben kann (M4A). Allein
	// deswegen wird eine Datei nicht neu geschrieben.
	Lost bool `json:"lost,omitempty"`
}

// realChanges zählt Änderungen, die nicht nur aus entfallenden Tags bestehen.
func realChanges(ch []tagChange) int {
	n := 0
	for _, c := range ch {
		if !c.Lost {
			n++
		}
	}
	return n
}

// cleanValue entfernt Steuerzeichen und begrenzt die Länge.
func cleanValue(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", apiError{http.StatusBadRequest, "invalid_value"}
	}
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if len(s) > maxTagValueLen {
		return "", apiError{http.StatusBadRequest, "value_too_long"}
	}
	return s, nil
}

// validate prüft die Felder und bringt sie in Form (Zahlen ohne führende Nullen).
func (f *tagFields) validate() error {
	text := []**string{&f.Title, &f.Artist, &f.AlbumArtist, &f.Album, &f.Date, &f.Genre, &f.AlbumSort}
	for _, p := range text {
		if *p == nil {
			continue
		}
		v, err := cleanValue(**p)
		if err != nil {
			return err
		}
		*p = &v
	}
	if f.Date != nil && len(*f.Date) > 32 {
		return apiError{http.StatusBadRequest, "invalid_date"}
	}
	nums := []**string{&f.Track, &f.TrackTotal, &f.Disc, &f.DiscTotal}
	for _, p := range nums {
		if *p == nil {
			continue
		}
		raw := strings.TrimSpace(**p)
		v := digitsOnly(raw)
		if raw != "" && v == "" {
			return apiError{http.StatusBadRequest, "invalid_number"}
		}
		*p = &v
	}
	return nil
}

// apply überträgt die Felder auf einen tagSet.
func (f tagFields) apply(ts *tagSet) {
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	set(&ts.Title, f.Title)
	set(&ts.Artist, f.Artist)
	set(&ts.AlbumArtist, f.AlbumArtist)
	set(&ts.Album, f.Album)
	set(&ts.Date, f.Date)
	set(&ts.Genre, f.Genre)
	set(&ts.Track, f.Track)
	set(&ts.TrackTotal, f.TrackTotal)
	set(&ts.Disc, f.Disc)
	set(&ts.DiscTotal, f.DiscTotal)
	set(&ts.AlbumSort, f.AlbumSort)
}

// planTags berechnet die neuen Tags einer Datei und die Liste der Änderungen.
func planTags(old tagSet, f tagFormat, album, track tagFields, cleanup map[string]bool) (tagSet, []tagChange) {
	nt := old
	nt.Extra = map[string]extraTag{}
	for k, v := range old.Extra {
		if !cleanup[k] && f.keepsExtra(k) {
			nt.Extra[k] = v
		}
	}
	album.apply(&nt)
	track.apply(&nt)
	if nt.Track == "" {
		nt.TrackTotal = ""
	}
	if nt.Disc == "" {
		nt.DiscTotal = ""
	}
	var ch []tagChange
	cmp := func(key, a, b string) {
		if a != b {
			ch = append(ch, tagChange{Key: key, Old: a, New: b})
		}
	}
	cmp("title", old.Title, nt.Title)
	cmp("artist", old.Artist, nt.Artist)
	cmp("albumArtist", old.AlbumArtist, nt.AlbumArtist)
	cmp("album", old.Album, nt.Album)
	cmp("date", old.Date, nt.Date)
	cmp("genre", old.Genre, nt.Genre)
	cmp("albumSort", old.AlbumSort, nt.AlbumSort)
	cmp("track", numberTag(old.Track, old.TrackTotal), numberTag(nt.Track, nt.TrackTotal))
	cmp("disc", numberTag(old.Disc, old.DiscTotal), numberTag(nt.Disc, nt.DiscTotal))
	keys := make([]string, 0, len(old.Extra))
	for k := range old.Extra {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, ok := nt.Extra[k]; !ok {
			ch = append(ch, tagChange{Key: old.Extra[k].Key, Old: truncateUTF8(old.Extra[k].Value, 200), Lost: !cleanup[k] && !f.keepsExtra(k)})
		}
	}
	return nt, ch
}

// parseTagsReq liest und prüft eine Änderung.
func (m *Module) parseTagsReq(w http.ResponseWriter, r *http.Request) (tagsReq, map[string]tagFields, map[string]bool, error) {
	var req tagsReq
	if err := readJSON(w, r, &req, 4<<20); err != nil {
		return req, nil, nil, err
	}
	if len(req.Tracks) == 0 || len(req.Tracks) > maxTagTracks {
		return req, nil, nil, errBadRequest
	}
	if err := req.Album.validate(); err != nil {
		return req, nil, nil, err
	}
	perTrack := map[string]tagFields{}
	for _, t := range req.Tracks {
		if t.Path == "" || (parentDir(t.Path) != req.Dir && albumDirFor(parentDir(t.Path)) != req.Dir) {
			return req, nil, nil, errBadRequest
		}
		if err := t.tagFields.validate(); err != nil {
			return req, nil, nil, err
		}
		perTrack[t.Path] = t.tagFields
	}
	cleanup := map[string]bool{}
	for _, k := range req.Cleanup {
		k = strings.ToLower(strings.TrimSpace(k))
		if k != "" && !aliasKeys[k] {
			cleanup[k] = true
		}
	}
	return req, perTrack, cleanup, nil
}

type previewFile struct {
	Path    string      `json:"path"`
	Name    string      `json:"name"`
	Changes []tagChange `json:"changes"`
	Error   string      `json:"error,omitempty"`
}

// tagRun sind die Angaben, die Vorschau und Anwenden gemeinsam brauchen.
type tagRun struct {
	req      tagsReq
	perTrack map[string]tagFields
	cleanup  map[string]bool
	prefs    tagPrefs
	ratings  map[string]int
	cover    *coverToken
	list     []files.MediaFile
	digits   int // Stellen der Tracknummer (0: nicht auffüllen)
	count    int // Titelzahl für Muster und Auffüllen (wie FerrumKix: die bearbeiteten Titel)
}

// prepareTagRun liest Anfrage, Einstellungen, Bewertungen und Cover.
func (m *Module) prepareTagRun(w http.ResponseWriter, r *http.Request, scaleCover bool) (*tagRun, error) {
	req, perTrack, cleanup, err := m.parseTagsReq(w, r)
	if err != nil {
		return nil, err
	}
	u := userOf(r)
	run := &tagRun{req: req, perTrack: perTrack, cleanup: cleanup, ratings: map[string]int{}, count: len(req.Tracks)}
	if run.prefs, err = m.loadTagPrefs(r.Context(), u); err != nil {
		return nil, err
	}
	if run.list, err = m.tagTargets(r.Context(), u, req.Area, req.Dir, ""); err != nil {
		return nil, err
	}
	if req.Ratings {
		if run.ratings, err = m.trackRatings(r.Context(), u.ID, req.Area); err != nil {
			return nil, err
		}
	}
	if run.cover, err = m.coverForReq(u, req.Cover); err != nil {
		return nil, err
	}
	if run.cover != nil && scaleCover {
		// Wie FerrumKix: auf die eingestellte Kantenlänge (nie vergrößert) und als JPEG mit der
		// eingestellten Güte.
		sc, err := m.scaledCover(*run.cover, run.prefs.CoverSize, run.prefs.CoverQuality)
		if err != nil {
			return nil, err
		}
		run.cover = &sc
	}
	if run.prefs.PadTrack {
		run.digits = len(formatTrackNumber(max(1, run.count), run.count, true))
	}
	return run, nil
}

// renameTarget ist der neue Dateiname nach dem Muster ("" heißt: bleibt).
func (run *tagRun) renameTarget(f files.MediaFile, nt tagSet) string {
	if !run.req.Rename {
		return ""
	}
	base := kixFileName(run.prefs.NamePattern, nt, run.count, run.prefs.PadTrack)
	if base == "" {
		return ""
	}
	name := base + strings.ToLower(path.Ext(f.Name))
	if name == path.Base(f.Path) {
		return ""
	}
	return name
}

// handleTagsPreview zeigt je Datei, was "Anwenden" ändern würde; geschrieben wird nichts.
func (m *Module) handleTagsPreview(w http.ResponseWriter, r *http.Request) {
	run, err := m.prepareTagRun(w, r, false)
	if err != nil {
		m.fail(w, err)
		return
	}
	u := userOf(r)
	req, cover := run.req, run.cover
	out := []previewFile{}
	for _, f := range run.list {
		tf, ok := run.perTrack[f.Path]
		if !ok {
			continue
		}
		pf := previewFile{Path: f.Path, Name: f.Name, Changes: []tagChange{}}
		format, editable := tagFormatOf(f.Name)
		if !editable {
			pf.Error = "unsupported_format"
			out = append(out, pf)
			continue
		}
		file, _, _, err := m.lib.OpenMedia(r.Context(), u, req.Area, f.Path)
		if err != nil {
			pf.Error = "unreadable"
			out = append(out, pf)
			continue
		}
		raw, hasCover, err := m.rawTags(r.Context(), file)
		file.Close()
		if err != nil {
			pf.Error = "unreadable"
			out = append(out, pf)
			continue
		}
		nt, ch := planTags(tagSetFromRaw(raw), format, req.Album, tf, run.cleanup)
		if req.Ratings && format.ratings && run.ratings[f.Path] > 0 {
			old := first(lowerKeys(raw), "fmps_rating")
			nv := strconv.FormatFloat(float64(run.ratings[f.Path])/5, 'f', 1, 64)
			if old != nv {
				ch = append(ch, tagChange{Key: "rating", Old: old, New: nv})
			}
		}
		if cover != nil {
			cw, chh := fitSize(cover.w, cover.h, run.prefs.CoverSize)
			ch = append(ch, tagChange{Key: "cover", Old: boolText(hasCover), New: fmt.Sprintf("%dx%d", cw, chh)})
		} else if req.Cover != nil && req.Cover.Remove && hasCover {
			ch = append(ch, tagChange{Key: "cover", Old: boolText(true), New: ""})
		}
		if name := run.renameTarget(f, nt); name != "" {
			ch = append(ch, tagChange{Key: "file", Old: path.Base(f.Path), New: name})
		}
		pf.Changes = append(pf.Changes, ch...)
		out = append(out, pf)
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": out})
}

func boolText(b bool) string {
	if b {
		return "yes"
	}
	return ""
}

func lowerKeys(raw map[string]string) map[string]string {
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		out[strings.ToLower(k)] = strings.TrimSpace(v)
	}
	return out
}

type applyError struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

// handleTagsApply schreibt die Änderungen. Je Datei: alte Tags lesen, planen, mit ffmpeg
// schreiben, Datei ersetzen (alte Fassung in den Papierkorb), Angaben neu lesen, auf Wunsch
// nach dem Muster umbenennen.
func (m *Module) handleTagsApply(w http.ResponseWriter, r *http.Request) {
	run, err := m.prepareTagRun(w, r, true)
	if err != nil {
		m.fail(w, err)
		return
	}
	u := userOf(r)
	ctx := r.Context()
	req, cover := run.req, run.cover
	if err := m.lib.CheckWritable(ctx, u, req.Area, req.Dir); err != nil {
		m.fail(w, err)
		return
	}
	written, unchanged, renamed := 0, 0, 0
	errs := []applyError{}
	moved := map[string]string{}
	for _, f := range run.list {
		tf, ok := run.perTrack[f.Path]
		if !ok {
			continue
		}
		format, editable := tagFormatOf(f.Name)
		if !editable {
			errs = append(errs, applyError{f.Path, "unsupported_format"})
			continue
		}
		rating := 0
		if req.Ratings {
			rating = run.ratings[f.Path]
		}
		changed := true
		var final tagSet
		st, err := m.lib.ReplaceMedia(ctx, u, req.Area, f.Path, func(in, out *os.File) error {
			raw, hasCover, err := m.rawTags(ctx, in)
			if err != nil {
				return err
			}
			nt, ch := planTags(tagSetFromRaw(raw), format, req.Album, tf, run.cleanup)
			final = nt
			oldRating := first(lowerKeys(raw), "fmps_rating")
			ratingChange := rating > 0 && format.ratings && oldRating != strconv.FormatFloat(float64(rating)/5, 'f', 1, 64)
			removeCover := req.Cover != nil && req.Cover.Remove && hasCover
			if realChanges(ch) == 0 && !ratingChange && cover == nil && !removeCover {
				changed = false
				return errUnchanged
			}
			if rating == 0 && oldRating != "" {
				// vorhandene Bewertung im Tag bleibt, wenn das Konto keine gesetzt hat
				nt.Extra["fmps_rating"] = extraTag{Key: "FMPS_RATING", Value: oldRating}
			}
			nt.trackDigits = run.digits
			return m.writeTags(ctx, in, out, format, nt, rating, cover, hasCover && !removeCover, run.prefs.RemoveOther)
		})
		p := f.Path
		switch {
		case errors.Is(err, errUnchanged) || !changed:
			unchanged++
		case err != nil:
			errs = append(errs, applyError{f.Path, mediaCode(err, "write_failed")})
			if status, _ := files.MediaErrorStatus(err); status == http.StatusInternalServerError {
				m.log.Warn("music tags", "area", req.Area, "error", err)
			}
			continue
		default:
			written++
		}
		// Umbenennen nach dem Muster, auch wenn sich an den Tags nichts geändert hat (wie
		// FerrumKix beim Speichern).
		if name := run.renameTarget(f, final); name != "" {
			np, err := m.lib.RenameMedia(ctx, u, req.Area, f.Path, name)
			if err != nil {
				errs = append(errs, applyError{f.Path, mediaCode(err, "rename_failed")})
			} else {
				p = np
				moved[f.Path] = np
				renamed++
			}
		}
		if changed || p != f.Path {
			size, mtime := f.Size, f.Mtime
			if st != nil {
				size, mtime = st.Size(), st.ModTime().Unix()
			}
			m.probeAndStore(ctx, files.MediaFile{AreaID: req.Area, Path: p, Name: path.Base(p), Size: size, Mtime: mtime})
		}
	}
	res := map[string]any{"written": written, "unchanged": unchanged, "renamed": renamed, "moved": moved, "errors": errs}
	if req.CoverFile && cover != nil {
		name := "cover.jpg"
		if cover.mime == "image/png" {
			name = "cover.png"
		}
		data, err := os.ReadFile(cover.file)
		if err == nil {
			_, err = m.lib.PutMediaFile(ctx, u, req.Area, req.Dir, name, data)
		}
		if err != nil {
			errs = append(errs, applyError{path.Join(req.Dir, name), "write_failed"})
			res["errors"] = errs
		} else {
			res["coverFile"] = name
		}
	}
	m.dropLibCache()
	writeJSON(w, http.StatusOK, res)
}

// mediaCode übersetzt einen Fehler der Ablage in einen Code für die Antwort.
func mediaCode(err error, fallback string) string {
	if files.IsExists(err) {
		return "exists"
	}
	if status, c := files.MediaErrorStatus(err); status != http.StatusInternalServerError && c != "" {
		return c
	}
	return fallback
}

var errUnchanged = errors.New("unchanged")

// writeTags ruft ffmpeg auf: in ist die alte Datei, out die leere Zwischendatei. keepCover
// behält vorhandene Bilder; cover ersetzt sie.
// onlyFirstCover (übrige Tags entfernen) behält von mehreren Bildern nur das erste.
func (m *Module) writeTags(ctx context.Context, in, out *os.File, f tagFormat, ts tagSet, rating int, cover *coverToken, keepCover, onlyFirstCover bool) error {
	if runtime.GOOS != "linux" {
		return errors.New("ffmpeg only on linux")
	}
	ctx, cancel := context.WithTimeout(ctx, tagTimeout)
	defer cancel()
	picture := ""
	if f.pictureTag {
		var data []byte
		var mime string
		var w, h int
		switch {
		case cover != nil:
			b, err := os.ReadFile(cover.file)
			if err != nil {
				return err
			}
			data, mime, w, h = b, cover.mime, cover.w, cover.h
		case keepCover:
			// Ogg und Opus: das vorhandene Bild steckt in den Kommentaren, die ersetzt werden;
			// also herausziehen und wieder einsetzen.
			if b, ext, err := m.cover(ctx, in); err == nil {
				data, mime = b, "image/jpeg"
				if ext == ".png" {
					mime = "image/png"
				}
				w, h = imageSize(b)
			}
		}
		if data != nil {
			picture = pictureBlock(data, mime, w, h)
		}
	}
	args := []string{"-nostats", "-v", "error", "-i", toolInput, "-f", "ffmetadata", "-i", "pipe:0"}
	extra := []*os.File{in, out}
	if cover != nil && !f.pictureTag {
		cf, err := os.Open(cover.file)
		if err != nil {
			return err
		}
		defer cf.Close()
		demux := "jpeg_pipe"
		if cover.mime == "image/png" {
			demux = "png_pipe"
		}
		args = append(args, "-f", demux, "-i", toolCover)
		extra = append(extra, cf)
		args = append(args, "-map", "0:a", "-map", "2:0", "-disposition:v:0", "attached_pic",
			"-metadata:s:v:0", "comment=Cover (front)")
	} else if keepCover && !f.pictureTag {
		pics := "0:v?"
		if onlyFirstCover {
			pics = "0:v:0?"
		}
		args = append(args, "-map", "0:a", "-map", pics)
	} else {
		args = append(args, "-map", "0:a")
	}
	args = append(args, "-c", "copy", "-map_metadata", "1", "-map_metadata:s:a", "1")
	if f.muxer == "mp3" {
		args = append(args, "-id3v2_version", "4")
	}
	args = append(args, "-fflags", "+bitexact", "-f", f.muxer, "-y", toolOutput)
	cmd := exec.CommandContext(ctx, m.ffmpeg, args...)
	cmd.ExtraFiles = extra
	cmd.Stdin = strings.NewReader(buildMeta(ts, f, rating, picture))
	var stderr bytes.Buffer
	cmd.Stderr = &capWriter{b: &stderr, n: 4096}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg tags: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	st, err := out.Stat()
	if err != nil {
		return err
	}
	if st.Size() == 0 {
		return errors.New("ffmpeg tags: empty result")
	}
	return nil
}

// capWriter behält höchstens n Byte und verwirft den Rest ohne Fehler (Meldungen von ffmpeg).
type capWriter struct {
	b *bytes.Buffer
	n int
}

func (c *capWriter) Write(p []byte) (int, error) {
	if room := c.n - c.b.Len(); room > 0 {
		if len(p) > room {
			c.b.Write(p[:room])
		} else {
			c.b.Write(p)
		}
	}
	return len(p), nil
}
