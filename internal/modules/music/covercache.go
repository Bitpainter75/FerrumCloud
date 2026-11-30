package music

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dhowden/tag"

	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// Cover vorab erzeugen: Der Job music-meta legt für jedes Album, dessen Cover aus einer
// Musikdatei stammt, die Vorschau in den Größen der Oberfläche in den Zwischenspeicher, wie sie
// /cover sonst beim ersten Aufruf erzeugt. Je Ordner nur einmal (vom ersten Titel mit Bild, wie
// groupAlbums ihn wählt), nicht je Datei. Alben mit cover.jpg und ähnlichen Bildern nutzen die
// Vorschaubilder der Ablage und bleiben hier außen vor.

// warmSizes sind die Größen, die Raster und Listen anfordern.
var warmSizes = []string{"256", "128"}

// warmBudget begrenzt die Zeit je Lauf; der Rest folgt im nächsten.
const warmBudget = 2 * time.Minute

// nativeCover liest das eingebettete Bild mit dhowden/tag (ohne ffmpeg).
func nativeCover(f *os.File) ([]byte, string, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, "", err
	}
	md, err := tag.ReadFrom(f)
	if err != nil {
		return nil, "", err
	}
	p := md.Picture()
	if p == nil || len(p.Data) == 0 || len(p.Data) > maxCoverBytes {
		return nil, "", errors.New("no cover image")
	}
	switch {
	case bytes.HasPrefix(p.Data, []byte{0xFF, 0xD8, 0xFF}):
		return p.Data, ".jpg", nil
	case bytes.HasPrefix(p.Data, []byte("\x89PNG\r\n\x1a\n")):
		return p.Data, ".png", nil
	}
	return nil, "", errors.New("unsupported cover image")
}

// readCover ist der Standard für m.cover: erst selbst, sonst ffmpeg.
func (m *Module) readCover(ctx context.Context, f *os.File) ([]byte, string, error) {
	if data, ext, err := nativeCover(f); err == nil {
		return data, ext, nil
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, "", err
	}
	return m.runCover(ctx, f)
}

func (m *Module) coverCachePath(area int64, p string, mtime, size int64, sizeStr string) string {
	return filepath.Join(m.cacheDir, "covers", cacheKey(area, p, mtime, size, "cover"+sizeStr)+".jpg")
}

// warmCovers erzeugt fehlende Cover der Alben in den Musikordnern. all sind die Musikdateien,
// known ihre gelesenen Angaben.
func (m *Module) warmCovers(ctx context.Context, all []files.MediaFile, known map[string]track) int {
	type ref struct {
		area        int64
		path        string
		mtime, size int64
	}
	byDir := map[string][]track{}
	for _, f := range all {
		k, ok := known[metaKey(f.AreaID, f.Path)]
		if !ok || k.Mtime != f.Mtime || k.Size != f.Size {
			continue
		}
		k.Name = f.Name
		ad, disc := albumDirOf(f.Path)
		if disc > 0 {
			k.Disc = disc
		}
		key := strconv.FormatInt(f.AreaID, 10) + "\x00" + ad
		byDir[key] = append(byDir[key], k)
	}
	named, err := m.namedCoverDirs(ctx, all)
	if err != nil {
		return 0
	}
	var todo []ref
	for key, ts := range byDir {
		if named[key] {
			continue
		}
		sortTracks(ts)
		for _, t := range ts {
			if !t.hasCover {
				continue
			}
			missing := false
			for _, s := range warmSizes {
				if _, err := os.Stat(m.coverCachePath(t.AreaID, t.Path, t.Mtime, t.Size, s)); err != nil {
					missing = true
				}
			}
			if missing {
				todo = append(todo, ref{t.AreaID, t.Path, t.Mtime, t.Size})
			}
			break
		}
	}
	if len(todo) == 0 {
		return 0
	}
	ctx, cancel := context.WithTimeout(ctx, warmBudget)
	defer cancel()
	jobs := make(chan ref)
	var wg sync.WaitGroup
	var mu sync.Mutex
	made := 0
	for i := 0; i < probeWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for r := range jobs {
				if m.warmOne(ctx, r.area, r.path, r.mtime, r.size) {
					mu.Lock()
					made++
					mu.Unlock()
				}
			}
		}()
	}
	for _, r := range todo {
		select {
		case jobs <- r:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
	}
	close(jobs)
	wg.Wait()
	return made
}

// warmOne zieht das Bild einmal heraus und schreibt alle fehlenden Größen.
func (m *Module) warmOne(ctx context.Context, area int64, p string, mtime, size int64) bool {
	f, st, _, err := m.lib.OpenMediaSystem(ctx, area, p)
	if err != nil {
		return false
	}
	defer f.Close()
	if st.ModTime().Unix() != mtime || st.Size() != size {
		return false // inzwischen geändert; der nächste Lauf liest neu
	}
	raw, ext, err := m.cover(ctx, f)
	if err != nil {
		return false
	}
	ok := false
	for _, s := range warmSizes {
		dst := m.coverCachePath(area, p, mtime, size, s)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		data, err := files.ThumbFromImage(raw, ext, coverSizes[s])
		if err != nil {
			return false
		}
		if err := writeAtomic(dst, data); err != nil {
			m.log.Warn("music cover cache", "error", err)
			return false
		}
		ok = true
	}
	return ok
}

// namedCoverDirs nennt die Ordner mit einem Bild wie cover.jpg (Schlüssel wie in byDir).
func (m *Module) namedCoverDirs(ctx context.Context, all []files.MediaFile) (map[string]bool, error) {
	var suffixes []string
	for _, n := range coverNames {
		for _, e := range coverExts {
			suffixes = append(suffixes, n+e)
		}
	}
	dirs := map[string]files.MediaPlace{}
	for _, f := range all {
		d, _ := albumDirOf(f.Path)
		dirs[strconv.FormatInt(f.AreaID, 10)+"\x00"+d] = files.MediaPlace{AreaID: f.AreaID, Path: d}
	}
	// Die Musikordner als Grenze genügen; die Bilder werden danach dem Ordner zugeordnet.
	roots, err := m.allRoots(ctx)
	if err != nil {
		return nil, err
	}
	list, err := m.lib.AllMediaFiles(ctx, suffixes, maxLibraryTracks, rootPlaces(roots))
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, f := range list {
		lower := strings.ToLower(f.Name)
		match := false
		for _, n := range coverNames {
			for _, e := range coverExts {
				if lower == n+e {
					match = true
				}
			}
		}
		key := strconv.FormatInt(f.AreaID, 10) + "\x00" + albumDirFor(parentDir(f.Path))
		if _, ok := dirs[key]; match && ok {
			out[key] = true
		}
	}
	return out, nil
}
