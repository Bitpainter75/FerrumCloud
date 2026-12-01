package music

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strconv"
	"strings"
)

// Umwandeln wie in FerrumKix: neben "ein Ergebnis je Titel" auch "Gesamtauswahl
// zusammenführen" und "je Ordner zusammenführen" (eine Datei aus mehreren Titeln, mit dem
// concat-Filter von ffmpeg; die Quellen gehen wie immer als Dateideskriptoren hinein). Dazu die
// Rückfrage vor dem Überschreiben und die Sperre gegen dasselbe Format im selben Ordner.

// maxMergeInputs begrenzt die Titel einer zusammengeführten Datei (je Titel ein offener
// Dateideskriptor).
const maxMergeInputs = 200

// convGroups teilt die Titel eines Auftrags nach dem Modus in Gruppen (Stellen in j.Items).
func convGroups(j *convJob) [][]int {
	switch j.Mode {
	case "all":
		g := make([]int, len(j.Items))
		for i := range j.Items {
			g[i] = i
		}
		return [][]int{g}
	case "folder":
		var out [][]int
		at := map[string]int{}
		for i, it := range j.Items {
			k := strconv.FormatInt(it.Area, 10) + ":" + parentDir(it.Path)
			if n, ok := at[k]; ok {
				out[n] = append(out[n], i)
				continue
			}
			at[k] = len(out)
			out = append(out, []int{i})
		}
		return out
	}
	out := make([][]int, len(j.Items))
	for i := range j.Items {
		out[i] = []int{i}
	}
	return out
}

// folderCount ist die Zahl der Titel des Auftrags im Ordner von p (Stellenzahl der Nummer und
// {totaltracks}, wie in FerrumKix je Album gezählt).
func (j *convJob) folderCount(p string) int {
	dir := parentDir(p)
	n := 0
	for _, it := range j.Items {
		if parentDir(it.Path) == dir {
			n++
		}
	}
	return n
}

// convSameFolderCheck: dasselbe Format in denselben Ordner wie die Quelle lehnt FerrumKix ab
// (die Quelle würde überschrieben). Beim Zusammenführen entsteht eine neue Datei, das geht.
func convSameFolderCheck(req convReq) error {
	if req.Mode != "single" && req.Mode != "" {
		return nil
	}
	ext := convFormats[req.Format].ext
	for _, it := range req.Items {
		if it.Area == req.Area && parentDir(it.Path) == req.Dir && strings.EqualFold(path.Ext(it.Path), ext) {
			return apiError{http.StatusBadRequest, "same_format_same_folder"}
		}
	}
	return nil
}

// mergedName ist der Name einer zusammengeführten Datei: Album, sonst Ordnername.
func mergedName(ts tagSet, firstPath, ext string) string {
	stem := strings.TrimSpace(ts.Album)
	if stem == "" {
		stem = path.Base(parentDir(firstPath))
	}
	if stem == "" || stem == "." || stem == "/" {
		stem = "Merged"
	}
	return outputNameOpts("{album}", tagSet{Album: stem}, stem+ext, ext, false, 0)
}

// runMerged führt die Titel einer Gruppe zu einer Datei zusammen.
func (m *Module) runMerged(ctx context.Context, j *convJob, group []int) {
	select {
	case m.conv.sem <- struct{}{}:
	case <-ctx.Done():
	}
	if ctx.Err() != nil {
		return
	}
	m.conv.mu.Lock()
	j.Status = "running"
	for _, i := range group {
		j.Items[i].Status = "running"
	}
	m.conv.mu.Unlock()
	out, err := m.convertMerged(ctx, j, group)
	<-m.conv.sem
	for _, i := range group {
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
	}
	if err != nil && ctx.Err() == nil {
		m.log.Warn("music convert merge", "job", j.ID, "error", err)
	}
}

func (m *Module) convertMerged(ctx context.Context, j *convJob, group []int) (string, error) {
	if runtime.GOOS != "linux" {
		return "", errors.New("ffmpeg only on linux")
	}
	if len(group) > maxMergeInputs {
		return "", apiError{http.StatusRequestEntityTooLarge, "too_many_tracks"}
	}
	f := convFormats[j.Format]
	var inputs []*os.File
	defer func() {
		for _, in := range inputs {
			in.Close()
		}
	}()
	duration := 0.0
	var firstTags tagSet
	for k, i := range group {
		it := j.Items[i]
		in, _, _, err := m.lib.OpenMedia(ctx, j.user, it.Area, it.Path)
		if err != nil {
			return "", err
		}
		inputs = append(inputs, in)
		if pr, err := m.probe(ctx, in); err == nil {
			duration += pr.Duration
		}
		if k == 0 {
			if raw, _, err := m.rawTags(ctx, in); err == nil {
				firstTags = tagSetFromRaw(raw)
			}
		}
	}
	// Angaben des Albums; Titel ist der Name des Albums, Nummern entfallen.
	ts := tagSet{Artist: firstTags.Artist, AlbumArtist: firstTags.AlbumArtist, Album: firstTags.Album,
		Date: firstTags.Date, Genre: firstTags.Genre, AlbumSort: firstTags.AlbumSort, Extra: map[string]extraTag{}}
	if ts.AlbumArtist != "" {
		ts.Artist = ts.AlbumArtist
	}
	ts.Title = ts.Album
	name := mergedName(firstTags, j.Items[group[0]].Path, f.ext)
	first := group[0]
	return m.writeOutput(ctx, j, name, func(out *os.File) error {
		return m.runConcat(ctx, inputs, out, f, j.Quality, ts, duration, func(p float64) {
			m.setItem(j, first, func(it *convItem) { it.Progress = p })
		})
	})
}

// runConcat ruft ffmpeg mit dem concat-Filter auf: Quellen als fd 3 bis 3+n-1, das Ergebnis als
// fd 3+n, die Tags als ffmetadata über stdin.
func (m *Module) runConcat(ctx context.Context, inputs []*os.File, out *os.File, f convFormat, quality string, ts tagSet, duration float64, progress func(float64)) error {
	ctx, cancel := context.WithTimeout(ctx, convTimeout)
	defer cancel()
	args := []string{"-nostats", "-v", "error"}
	var filter strings.Builder
	for i := range inputs {
		args = append(args, "-i", "/proc/self/fd/"+strconv.Itoa(3+i))
		fmt.Fprintf(&filter, "[%d:a:0]", i)
	}
	n := len(inputs)
	fmt.Fprintf(&filter, "concat=n=%d:v=0:a=1[a]", n)
	args = append(args, "-f", "ffmetadata", "-i", "pipe:0", "-filter_complex", filter.String(), "-map", "[a]")
	args = append(args, f.quality[quality]...)
	args = append(args, "-map_metadata", strconv.Itoa(n))
	if f.muxer == "mp3" {
		args = append(args, "-id3v2_version", "4")
	}
	args = append(args, "-fflags", "+bitexact", "-progress", "pipe:1", "-f", f.muxer, "-y", "/proc/self/fd/"+strconv.Itoa(3+n))
	cmd := exec.CommandContext(ctx, m.ffmpeg, args...)
	cmd.ExtraFiles = append(append([]*os.File{}, inputs...), out)
	cmd.Stdin = strings.NewReader(buildMeta(ts, f.tags, 0, ""))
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
		return fmt.Errorf("ffmpeg concat: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	st, err := out.Stat()
	if err != nil {
		return err
	}
	if st.Size() == 0 {
		return errors.New("ffmpeg concat: empty result")
	}
	return nil
}

// handleConvertCheck nennt vor dem Start die Zieldateien, die es schon gibt (FerrumKix fragt
// dann einmal für den ganzen Lauf: alle überschreiben oder abbrechen).
func (m *Module) handleConvertCheck(w http.ResponseWriter, r *http.Request) {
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
	if req.Mode == "" {
		req.Mode = "single"
	}
	req.Pattern = kixToBraces(req.Pattern)
	if req.Pattern == "" || !validPattern(req.Pattern) {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_pattern"})
		return
	}
	if len(req.Items) == 0 || len(req.Items) > maxConvItems {
		m.fail(w, errBadRequest)
		return
	}
	if err := convSameFolderCheck(req); err != nil {
		m.fail(w, err)
		return
	}
	pad := true
	if req.PadTrack != nil {
		pad = *req.PadTrack
	}
	u := userOf(r)
	ctx := r.Context()
	j := &convJob{Mode: req.Mode, Dir: req.Dir}
	for _, it := range req.Items {
		j.Items = append(j.Items, convItem{Area: it.Area, Path: it.Path})
	}
	seen := map[string]bool{}
	existing := []string{}
	for _, group := range convGroups(j) {
		it := j.Items[group[0]]
		in, _, mf, err := m.lib.OpenMedia(ctx, u, it.Area, it.Path)
		if err != nil {
			m.fail(w, err)
			return
		}
		raw, _, err := m.rawTags(ctx, in)
		in.Close()
		ts := tagSet{Extra: map[string]extraTag{}}
		if err == nil {
			ts = tagSetFromRaw(raw)
		}
		var name string
		if req.Mode == "single" {
			name = outputNameOpts(req.Pattern, ts, mf.Name, f.ext, pad, j.folderCount(it.Path))
		} else {
			name = mergedName(ts, it.Path, f.ext)
		}
		p := path.Join(req.Dir, name)
		if !seen[p] && m.lib.MediaExists(ctx, u, req.Area, p) {
			existing = append(existing, p)
		}
		seen[p] = true
	}
	writeJSON(w, http.StatusOK, map[string]any{"existing": existing})
}
