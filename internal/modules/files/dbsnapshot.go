package files

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/settings"
)

// Nächtlicher Schnappschuss der Datenbank. Die laufende Datei einfach zu kopieren (etwa durch
// eine Sicherung von außen) kann einen halben Schreibvorgang erwischen; VACUUM INTO schreibt
// dagegen eine in sich stimmige Kopie. Sie landet in einem Ordner der Ablage, den der
// Administrator wählt, damit die Sicherung des Servers sie zusammen mit den Dateien erfasst.
//
// Achtung: der Schnappschuss enthält ALLES aus der Datenbank (Kennwort-Hashes, Geheimnisse des
// zweiten Faktors, private Schlagworte aller Konten). Als Ziel sind deshalb nur gemeinsame
// Bereiche und Serverordner erlaubt, nie ein persönlicher Bereich.
const (
	cfgBackupArea     = settings.Prefix + "backup.area"
	cfgBackupPath     = settings.Prefix + "backup.path"
	cfgBackupKeepDays = settings.Prefix + "backup.keepDays"

	defaultBackupKeepDays = 7
	maxBackupKeepDays     = 365
)

var snapshotPattern = regexp.MustCompile(`^ferrumnix-(\d{8}-\d{6})\.db$`)

var errBadBackupTarget = errors.New("backup target must be a shared area or a server folder")

// backupTarget ist der eingestellte Zielordner; area.ID 0 heißt: data/backup.
type backupTarget struct {
	area Area
	path string
}

func (m *Module) dataDir() string { return filepath.Dir(m.areas.filesDir) }

func (m *Module) loadBackupTarget(ctx context.Context) (backupTarget, int, error) {
	st := settings.New(m.db)
	keep := min(max(st.Int(ctx, cfgBackupKeepDays, defaultBackupKeepDays), 1), maxBackupKeepDays)
	areaID := int64(st.Int(ctx, cfgBackupArea, 0))
	if areaID == 0 {
		return backupTarget{}, keep, nil
	}
	a, err := m.areas.Get(ctx, areaID)
	if err != nil {
		return backupTarget{}, keep, fmt.Errorf("backup area %d: %w", areaID, err)
	}
	if a.Kind == KindPersonal {
		return backupTarget{}, keep, errBadBackupTarget
	}
	p, err := cleanRel(st.String(ctx, cfgBackupPath, ""))
	if err != nil {
		return backupTarget{}, keep, err
	}
	return backupTarget{area: a, path: p}, keep, nil
}

// snapshotDB schreibt den Schnappschuss und räumt alte weg. Rückgabe ist die Meldung für den
// Verlauf der Jobs.
func (m *Module) snapshotDB(ctx context.Context) (string, error) {
	target, keep, err := m.loadBackupTarget(ctx)
	if err != nil {
		return "", err
	}
	now := m.now()
	name := "ferrumnix-" + now.Format("20060102-150405") + ".db"

	// VACUUM INTO braucht einen gewöhnlichen Pfad; geschrieben wird erst im Datenverzeichnis,
	// das außer FerrumCloud niemand beschreibt, und erst danach an das Ziel gebracht.
	tmpDir := filepath.Join(m.dataDir(), "backup", ".tmp")
	if err := os.MkdirAll(tmpDir, 0o700); err != nil {
		return "", err
	}
	tmp := filepath.Join(tmpDir, name)
	os.Remove(tmp)
	defer os.Remove(tmp)
	if _, err := m.db.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return "", fmt.Errorf("vacuum into: %w", err)
	}

	var root *os.Root
	dir := target.path
	if target.area.ID == 0 {
		backupDir := filepath.Join(m.dataDir(), "backup")
		if err := os.Rename(tmp, filepath.Join(backupDir, name)); err != nil {
			return "", err
		}
		if root, err = os.OpenRoot(backupDir); err != nil {
			return "", err
		}
		dir = ""
	} else {
		if root, err = m.areas.Open(target.area); err != nil {
			return "", err
		}
		if err := checkNoSymlink(root, dir); err != nil {
			root.Close()
			return "", err
		}
		f, err := os.Open(tmp)
		if err != nil {
			root.Close()
			return "", err
		}
		_, err = writeUpload(root, dir, name, f, false)
		f.Close()
		if err != nil {
			root.Close()
			return "", err
		}
	}
	defer root.Close()

	removed, err := pruneSnapshots(root, dir, now, keep)
	if target.area.ID != 0 {
		m.reindex(target.area, dir)
	}
	if err != nil {
		return fmt.Sprintf("%s written, cleanup failed", name), err
	}
	return fmt.Sprintf("%s written, %d older removed", name, removed), nil
}

// pruneSnapshots löscht Schnappschüsse, die älter als keepDays sind. Angefasst werden nur Dateien
// mit genau dem Namensmuster; der neueste bleibt immer, auch wenn er alt ist.
func pruneSnapshots(root *os.Root, dir string, now time.Time, keepDays int) (int, error) {
	start := dir
	if start == "" {
		start = "."
	}
	f, err := root.Open(start)
	if err != nil {
		return 0, err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return 0, err
	}
	type snap struct {
		name string
		at   time.Time
	}
	var snaps []snap
	for _, e := range entries {
		m := snapshotPattern.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		at, err := time.ParseInLocation("20060102-150405", m[1], now.Location())
		if err != nil {
			continue
		}
		snaps = append(snaps, snap{e.Name(), at})
	}
	sort.Slice(snaps, func(i, j int) bool { return snaps[i].at.After(snaps[j].at) })
	cutoff := now.Add(-time.Duration(keepDays) * 24 * time.Hour)
	removed := 0
	var errs []error
	for i, s := range snaps {
		if i == 0 || !s.at.Before(cutoff) {
			continue
		}
		if err := root.Remove(join(dir, s.name)); err != nil {
			errs = append(errs, err)
			continue
		}
		removed++
	}
	return removed, errors.Join(errs...)
}
