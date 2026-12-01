package files

import (
	"context"
	"io/fs"
	"os"
	"path"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Hilfen für das Modul deploy (Verbindungen in der Zwei-Fenster-Ansicht): Dateien zwischen der
// Ablage und einem SFTP-Server austauschen. Rechte, Symlinks und Pfade prüft die Ablage selbst;
// das Modul deploy bekommt nie einen Pfad auf der Platte, nur geöffnete Dateien und Einträge.

// LocalEntry beschreibt eine Datei oder einen Ordner der Ablage.
type LocalEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isDir"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime"`
}

// StatAs liefert Angaben zu einer Datei oder einem Ordner mit Leserecht des Kontos u. Symlinks
// und andere Arten (Geräte, Sockets) ergeben not_found.
func (m *Module) StatAs(ctx context.Context, u auth.User, areaID int64, p string) (LocalEntry, error) {
	v, err := m.access.ViewerFor(ctx, u)
	if err != nil {
		return LocalEntry{}, err
	}
	t, err := m.resolve(ctx, v, areaID, p, Read)
	if err != nil {
		return LocalEntry{}, err
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		return LocalEntry{}, err
	}
	defer root.Close()
	name := t.path
	if name == "" {
		name = "."
	}
	st, err := root.Lstat(name)
	if err != nil {
		return LocalEntry{}, err
	}
	if !st.IsDir() && !st.Mode().IsRegular() {
		return LocalEntry{}, errNotFound
	}
	return LocalEntry{Name: path.Base(t.path), Path: t.path, IsDir: st.IsDir(), Size: st.Size(), Mtime: st.ModTime().Unix()}, nil
}

// OpenFileAs öffnet eine gewöhnliche Datei zum Lesen mit Leserecht des Kontos u (kein Teil des
// Pfads darf ein Symlink sein). Der Aufrufer schließt die Datei.
func (m *Module) OpenFileAs(ctx context.Context, u auth.User, areaID int64, p string) (*os.File, os.FileInfo, error) {
	f, st, _, err := m.OpenMedia(ctx, u, areaID, p)
	if err != nil {
		return nil, nil, err
	}
	if !st.Mode().IsRegular() {
		f.Close()
		return nil, nil, errNotFound
	}
	return f, st, nil
}

// ListTreeAllAs liefert wie ListTreeAs alle Einträge unterhalb des Ordners dir, aber auch die
// Ordner selbst (Dir gesetzt), damit leere Ordner mit übertragen werden können. Die Reihenfolge
// ist die von fs.WalkDir: ein Ordner steht vor seinem Inhalt.
func (m *Module) ListTreeAllAs(ctx context.Context, u auth.User, areaID int64, dir string, limit int) ([]TreeFile, error) {
	v, err := m.access.ViewerFor(ctx, u)
	if err != nil {
		return nil, err
	}
	t, err := m.resolve(ctx, v, areaID, dir, Read)
	if err != nil {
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
		return nil, errNotFound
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
		if p == start {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 || isHiddenName(d.Name()) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		rel := p
		if start != "." {
			rel = p[len(start)+1:]
		}
		if len(out) >= limit {
			return ErrTreeTooLarge
		}
		e := TreeFile{Path: rel, Mtime: info.ModTime().Unix(), Dir: d.IsDir()}
		if !e.Dir {
			e.Size = info.Size()
		}
		out = append(out, e)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// MkdirAs legt im Ordner dir den Ordner name an, mit Schreibrecht des Kontos u. unique: ist der
// Name belegt, gilt der nächste freie ("Name (2)"); sonst ergibt ein belegter Name exists.
// Rückgabe ist der Pfad des neuen Ordners.
func (m *Module) MkdirAs(ctx context.Context, u auth.User, areaID int64, dir, name string, unique bool) (string, error) {
	if err := validName(name); err != nil {
		return "", err
	}
	v, err := m.access.ViewerFor(ctx, u)
	if err != nil {
		return "", err
	}
	t, err := m.resolve(ctx, v, areaID, dir, Write)
	if err != nil {
		return "", err
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		return "", err
	}
	defer root.Close()
	if t.path != "" {
		st, err := root.Lstat(t.path)
		if err != nil {
			return "", err
		}
		if !st.IsDir() {
			return "", errNotFound
		}
	}
	if unique {
		name = uniqueName(name, func(n string) bool { return exists(root, join(t.path, n)) })
	}
	p := join(t.path, name)
	if err := root.Mkdir(p, 0o750); err != nil {
		return "", err
	}
	m.reindex(t.area, p)
	return p, nil
}
