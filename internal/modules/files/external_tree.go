package files

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"strings"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Hilfen für das Spiegeln von Lyrion-Favoriten in einen Ordner der Ablage (Modul lyrion): den
// Bestand unter einem Ordner lesen und einzelne Dateien in den Papierkorb legen. Rechte,
// Symlinks und Pfade prüft die Ablage selbst.

// TreeFile ist eine Datei unterhalb eines Ordners; Path ist relativ zu diesem Ordner.
type TreeFile struct {
	Path  string
	Size  int64
	Mtime int64
	// Dir: ein Ordner (nur bei ListTreeAllAs).
	Dir bool
}

// ErrTreeTooLarge meldet, dass unter dem Ordner mehr Dateien liegen als erlaubt.
var ErrTreeTooLarge = apiError{http.StatusRequestEntityTooLarge, "too_many_files"}

// ListTreeAs liefert alle Dateien unterhalb des Ordners dir (auch in Unterordnern) direkt von
// der Platte, mit Leserecht des Kontos u auf den Ordner. Symlinks und der interne Ordner
// erscheinen nie. Gibt es den Ordner nicht, ist die Liste leer. Mehr als limit Dateien ergeben
// ErrTreeTooLarge.
func (m *Module) ListTreeAs(ctx context.Context, u auth.User, areaID int64, dir string, limit int) ([]TreeFile, error) {
	v, err := m.access.ViewerFor(ctx, u)
	if err != nil {
		return nil, err
	}
	t, err := m.resolve(ctx, v, areaID, dir, Read)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []TreeFile{}, nil
		}
		return nil, err
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	start := t.path
	if start == "" {
		start = "."
	}
	if st, err := root.Lstat(start); err != nil || !st.IsDir() {
		return []TreeFile{}, nil
	}
	out := []TreeFile{}
	err = fs.WalkDir(root.FS(), start, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == start {
				return err
			}
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if p != start && (d.Type()&fs.ModeSymlink != 0 || isHiddenName(d.Name())) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		rel := p
		if start != "." {
			rel = strings.TrimPrefix(p, start+"/")
		}
		if len(out) >= limit {
			return ErrTreeTooLarge
		}
		out = append(out, TreeFile{Path: rel, Size: info.Size(), Mtime: info.ModTime().Unix()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// TrashAs legt die Datei oder den Ordner p in den Papierkorb, mit den Rechten des Kontos u
// (Schreibrecht im Elternordner wie beim Löschen in der Ablage).
func (m *Module) TrashAs(ctx context.Context, u auth.User, areaID int64, p string) error {
	v, err := m.access.ViewerFor(ctx, u)
	if err != nil {
		return err
	}
	a, err := m.areas.Get(ctx, areaID)
	if err != nil {
		return errNoSuchArea
	}
	clean, err := cleanRel(p)
	if err != nil || clean == "" {
		return errBadPath
	}
	if lvl := v.Level(a, parentOf(clean)); lvl < Write {
		if lvl == None {
			return errNoSuchArea
		}
		return errForbidden
	}
	root, err := m.areas.Open(a)
	if err != nil {
		return err
	}
	defer root.Close()
	return m.moveToTrash(ctx, root, a, clean, u.ID)
}
