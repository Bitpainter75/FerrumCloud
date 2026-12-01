package files

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"path/filepath"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Hilfen für andere Module, die etwas in die Ablage schreiben, ohne selbst Pfade
// zusammenzusetzen: heute die Wiederherstellung aus einer Sicherung (Modul backup). Rechte,
// Symlinks und Namen prüft dabei die Ablage selbst.

// PrepareRestoreTarget legt im Bereich areaID unter dem Ordner parent einen NEUEN Ordner an
// und gibt seinen absoluten Pfad auf der Platte und seinen Pfad im Bereich zurück. Das Konto
// braucht Schreibrecht auf parent. Ist name belegt, heißt der Ordner "name (2)" usw.; ein
// vorhandener Ordner wird nie wiederverwendet, damit nichts überschrieben wird.
func (m *Module) PrepareRestoreTarget(ctx context.Context, u auth.User, areaID int64, parent, name string) (abs, rel string, err error) {
	if err := validName(name); err != nil {
		return "", "", err
	}
	v, err := m.access.ViewerFor(ctx, u)
	if err != nil {
		return "", "", err
	}
	t, err := m.resolve(ctx, v, areaID, parent, Write)
	if err != nil {
		return "", "", err
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		return "", "", err
	}
	defer root.Close()
	if t.path != "" {
		if st, err := root.Lstat(t.path); err != nil {
			return "", "", err
		} else if !st.IsDir() {
			return "", "", errNotFound
		}
	}
	// Mkdir scheitert, wenn der Name inzwischen belegt ist; dann der nächste freie Name.
	for range 100 {
		candidate := uniqueName(name, func(n string) bool { return exists(root, join(t.path, n)) })
		p := join(t.path, candidate)
		if err := root.Mkdir(p, 0o750); err != nil {
			if errors.Is(err, fs.ErrExist) {
				continue
			}
			return "", "", err
		}
		// Nach dem Anlegen noch einmal: kein Teil des Pfads darf ein Symlink sein.
		if err := checkNoSymlink(root, p); err != nil {
			return "", "", err
		}
		return filepath.Join(m.areas.AbsRoot(t.area), filepath.FromSlash(p)), p, nil
	}
	return "", "", errExists
}

// Reindex bringt einen Ordner nach einer Änderung von außerhalb der Ablage (etwa einer
// Wiederherstellung) in den Index, im Hintergrund.
func (m *Module) Reindex(ctx context.Context, areaID int64, rel string) {
	a, err := m.areas.Get(ctx, areaID)
	if err != nil {
		return
	}
	m.reindex(a, rel)
}

// ErrorStatus übersetzt einen Fehler der Hilfen oben in Status und Code der API, wie die
// Ablage sie selbst meldet. ok ist false bei unbekannten Fehlern.
func ErrorStatus(err error) (status int, code string, ok bool) {
	var ae apiError
	switch {
	case errors.As(err, &ae):
		return ae.status, ae.code, true
	case errors.Is(err, errBadPath), errors.Is(err, errBadName):
		return http.StatusBadRequest, "invalid_name", true
	case errors.Is(err, errExists), errors.Is(err, fs.ErrExist):
		return http.StatusConflict, "exists", true
	case errors.Is(err, errNotFound), errors.Is(err, fs.ErrNotExist):
		return http.StatusNotFound, "not_found", true
	}
	return http.StatusInternalServerError, "internal", false
}

// AbsDirFor liefert den Pfad eines Ordners der Ablage auf dem Server, so wie Borg ihn sieht
// (etwa /nas/Fotos/2024). Für Quellen eines Backup-Plans: Leserecht des Kontos, der Ordner muss
// es geben, kein Teil darf ein Symlink sein.
func (m *Module) AbsDirFor(ctx context.Context, u auth.User, areaID int64, path string) (string, error) {
	v, err := m.access.ViewerFor(ctx, u)
	if err != nil {
		return "", err
	}
	t, err := m.resolve(ctx, v, areaID, path, Read)
	if err != nil {
		return "", err
	}
	if t.path != "" {
		root, err := m.areas.Open(t.area)
		if err != nil {
			return "", err
		}
		defer root.Close()
		st, err := root.Lstat(t.path)
		if err != nil {
			return "", err
		}
		if !st.IsDir() {
			return "", errNotFound
		}
	}
	return filepath.Join(m.areas.AbsRoot(t.area), filepath.FromSlash(t.path)), nil
}
