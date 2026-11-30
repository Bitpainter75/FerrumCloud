package files

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

// Arten von Bereichen.
const (
	KindPersonal = "personal" // eigener Bereich eines Kontos unter dem Datenverzeichnis
	KindShared   = "shared"   // gemeinsamer Bereich unter dem Datenverzeichnis
	KindMount    = "mount"    // eingebundener Ordner des Servers, etwa vom NAS
)

var (
	errNotFound = errors.New("not found")
	errBadArea  = errors.New("invalid area")
)

// Area ist ein Wurzelordner der Ablage.
type Area struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Root      string    `json:"-"`
	OwnerID   int64     `json:"ownerId,omitempty"`
	OwnerName string    `json:"ownerName,omitempty"`
	CreatedAt time.Time `json:"-"`
}

// Areas ist der Zugriff auf die Tabelle areas. filesDir ist der Ordner unter dem
// Datenverzeichnis, in dem persönliche und gemeinsame Bereiche liegen.
type Areas struct {
	db       *sql.DB
	filesDir string
	now      func() time.Time
}

const areaSelect = `SELECT a.id, a.name, a.kind, a.root, ifnull(a.owner_id, 0), ifnull(u.username, ''), a.created_at
	FROM areas a LEFT JOIN users u ON u.id = a.owner_id`

func scanArea(row interface{ Scan(...any) error }) (Area, error) {
	var a Area
	var created int64
	err := row.Scan(&a.ID, &a.Name, &a.Kind, &a.Root, &a.OwnerID, &a.OwnerName, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Area{}, errNotFound
	}
	a.CreatedAt = time.Unix(created, 0)
	return a, err
}

// AbsRoot ist der Ordner des Bereichs auf der Platte.
func (s *Areas) AbsRoot(a Area) string {
	if a.Kind == KindMount {
		return a.Root
	}
	return filepath.Join(s.filesDir, filepath.FromSlash(a.Root))
}

// Open öffnet den Bereich als os.Root. Alle Dateizugriffe laufen darüber; Pfade mit ".."
// oder Symlinks, die aus dem Bereich hinauszeigen, scheitern dort.
func (s *Areas) Open(a Area) (*os.Root, error) {
	return os.OpenRoot(s.AbsRoot(a))
}

// Get lädt einen Bereich.
func (s *Areas) Get(ctx context.Context, id int64) (Area, error) {
	return scanArea(s.db.QueryRowContext(ctx, areaSelect+" WHERE a.id = ?", id))
}

// List gibt alle Bereiche zurück: persönliche zuerst, dann nach Name.
func (s *Areas) List(ctx context.Context) ([]Area, error) {
	rows, err := s.db.QueryContext(ctx, areaSelect+" ORDER BY a.kind <> 'personal', a.name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Area
	for rows.Next() {
		a, err := scanArea(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// EnsurePersonal legt den persönlichen Bereich eines Kontos an, falls es ihn noch nicht gibt,
// und gibt ihn zurück.
//
// Der Ordner heißt nach der Kontonummer UND einem Zufallsteil. SQLite vergibt die Nummer eines
// gelöschten Kontos neu, und dessen Ordner bleibt auf der Platte liegen; hieße er nur nach der
// Nummer, bekäme das nächste Konto die Dateien des gelöschten. Vorhandene Bereiche behalten
// ihren Pfad (der Zufallsteil gilt nur beim Anlegen).
func (s *Areas) EnsurePersonal(ctx context.Context, userID int64, username string) (Area, error) {
	root := fmt.Sprintf("users/%d-%s", userID, randomName()[:16])
	if _, err := s.db.ExecContext(ctx, `INSERT INTO areas(name, kind, root, owner_id, created_at)
		VALUES(?, 'personal', ?, ?, ?) ON CONFLICT DO NOTHING`, username, root, userID, s.now().Unix()); err != nil {
		return Area{}, err
	}
	a, err := scanArea(s.db.QueryRowContext(ctx, areaSelect+" WHERE a.kind = 'personal' AND a.owner_id = ?", userID))
	if err != nil {
		return Area{}, err
	}
	if err := os.MkdirAll(s.AbsRoot(a), 0o750); err != nil {
		return Area{}, err
	}
	return a, nil
}

func validAreaName(name string) error {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 64 || strings.ContainsRune(name, 0) {
		return errBadArea
	}
	return nil
}

// CreateShared legt einen gemeinsamen Bereich unter dem Datenverzeichnis an.
func (s *Areas) CreateShared(ctx context.Context, name string) (Area, error) {
	name = strings.TrimSpace(name)
	if err := validAreaName(name); err != nil {
		return Area{}, err
	}
	res, err := s.db.ExecContext(ctx, "INSERT INTO areas(name, kind, root, created_at) VALUES(?, 'shared', '', ?)", name, s.now().Unix())
	if err != nil {
		return Area{}, err
	}
	id, _ := res.LastInsertId()
	// Der Ordner heißt nach der Nummer, nicht nach dem Namen: so darf der Bereich später
	// umbenannt werden, ohne dass auf der Platte etwas wandern muss.
	root := fmt.Sprintf("shared/%d", id)
	if _, err := s.db.ExecContext(ctx, "UPDATE areas SET root = ? WHERE id = ?", root, id); err != nil {
		return Area{}, err
	}
	a, err := s.Get(ctx, id)
	if err != nil {
		return Area{}, err
	}
	return a, os.MkdirAll(s.AbsRoot(a), 0o750)
}

// CreateMount bindet einen vorhandenen Ordner des Servers ein. Der Pfad muss absolut sein und
// auf einen Ordner zeigen; er darf nicht im Datenverzeichnis von FerrumCloud liegen.
func (s *Areas) CreateMount(ctx context.Context, name, root string) (Area, error) {
	name = strings.TrimSpace(name)
	if err := validAreaName(name); err != nil {
		return Area{}, err
	}
	if !filepath.IsAbs(root) {
		return Area{}, errBadArea
	}
	root = filepath.Clean(root)
	st, err := os.Stat(root)
	if err != nil || !st.IsDir() {
		return Area{}, errBadArea
	}
	if within(root, s.filesDir) || within(s.filesDir, root) {
		return Area{}, errBadArea
	}
	res, err := s.db.ExecContext(ctx, "INSERT INTO areas(name, kind, root, created_at) VALUES(?, 'mount', ?, ?)", name, root, s.now().Unix())
	if err != nil {
		return Area{}, err
	}
	id, _ := res.LastInsertId()
	return s.Get(ctx, id)
}

// Rename gibt einem Bereich einen neuen Anzeigenamen.
func (s *Areas) Rename(ctx context.Context, id int64, name string) error {
	name = strings.TrimSpace(name)
	if err := validAreaName(name); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, "UPDATE areas SET name = ? WHERE id = ? AND kind <> 'personal'", name, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return nil
}

// Delete entfernt einen gemeinsamen oder eingebundenen Bereich aus FerrumCloud. Die Dateien auf
// der Platte bleiben liegen; Rechte, Index und Papierkorbeinträge gehen mit.
func (s *Areas) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM areas WHERE id = ? AND kind <> 'personal'", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return nil
}

// within sagt, ob der Ordner p gleich base ist oder darin liegt.
func within(p, base string) bool {
	rel, err := filepath.Rel(base, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
