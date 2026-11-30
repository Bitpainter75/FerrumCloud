package music

import (
	"context"
	"path"
	"regexp"
	"strconv"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/modules/files"
)

// Alben mit mehreren CDs: liegen die Titel in Unterordnern wie "CD1", "CD 2", "Disc 3 - Bonus"
// oder "Disk02", gehören sie zum Album des Ordners darüber. Die Nummer des Ordners gilt als
// CD-Nummer (sie geht dem Tag vor, weil manche Rips jede CD als "1/1" führen). "Vol. 2" und
// "Teil 2" bleiben eigene Alben: dahinter stecken meist eigenständige Veröffentlichungen.

var discFolderRe = regexp.MustCompile(`(?i)^(?:cd|disc|disk|disco|dvd)[\s._-]*0*(\d{1,2})(?:$|[^0-9])`)

// discOfFolder liefert die CD-Nummer eines Ordnernamens oder 0.
func discOfFolder(name string) int {
	m := discFolderRe.FindStringSubmatch(name)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// albumDirFor macht aus einem CD-Ordner den Ordner des Albums; andere Ordner bleiben.
func albumDirFor(dir string) string {
	if dir == "" {
		return dir
	}
	if parent := parentDir(dir); parent != "" && discOfFolder(path.Base(dir)) > 0 {
		return parent
	}
	return dir
}

// albumDirOf liefert für eine Datei den Ordner ihres Albums und, falls sie in einem CD-Ordner
// liegt, dessen Nummer.
func albumDirOf(p string) (string, int) {
	dir := parentDir(p)
	if a := albumDirFor(dir); a != dir {
		return a, discOfFolder(path.Base(dir))
	}
	return dir, 0
}

// albumFiles liefert die Dateien eines Albumordners samt seiner CD-Unterordner.
func (m *Module) albumFiles(ctx context.Context, u auth.User, area int64, dir string) ([]files.MediaFile, error) {
	list, err := m.lib.DirFiles(ctx, u, area, dir)
	if err != nil {
		return nil, err
	}
	subs, err := m.lib.ChildDirs(ctx, u, area, dir)
	if err != nil || dir == "" {
		return list, nil
	}
	for _, s := range subs {
		if discOfFolder(path.Base(s)) == 0 {
			continue
		}
		more, err := m.lib.DirFiles(ctx, u, area, s)
		if err == nil {
			list = append(list, more...)
		}
	}
	return list, nil
}
