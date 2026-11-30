package files

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Bitpainter75/FerrumCloud/internal/settings"
)

func snapshotNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if snapshotPattern.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

func TestSnapshotToDefaultFolder(t *testing.T) {
	e := newEnv(t)
	e.m.now = func() time.Time { return time.Date(2026, 11, 29, 3, 0, 0, 0, time.Local) }
	msg, err := e.m.snapshotDB(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg, "ferrumnix-20261129-030000.db") {
		t.Fatalf("message: %s", msg)
	}
	dir := filepath.Join(e.dataDir, "backup")
	names := snapshotNames(t, dir)
	if len(names) != 1 {
		t.Fatalf("snapshots: %v", names)
	}
	// Der Schnappschuss ist eine vollständige, lesbare Datenbank mit den Konten.
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, names[0])+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&n); err != nil || n != 3 {
		t.Fatalf("users in snapshot: %d %v", n, err)
	}
	// Die Zwischendatei ist weg.
	if left, _ := os.ReadDir(filepath.Join(dir, ".tmp")); len(left) != 0 {
		t.Fatalf("temporary files left: %d", len(left))
	}
}

func TestSnapshotRetention(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	settings.New(e.db).Set(ctx, cfgBackupKeepDays, "3")
	dir := filepath.Join(e.dataDir, "backup")
	os.MkdirAll(dir, 0o700)
	// Fremde Dateien im Ordner bleiben immer unberührt.
	os.WriteFile(filepath.Join(dir, "notizen.txt"), []byte("x"), 0o600)
	os.WriteFile(filepath.Join(dir, "ferrumnix-kaputt.db"), []byte("x"), 0o600)

	base := time.Date(2026, 11, 1, 3, 0, 0, 0, time.Local)
	for day := 0; day < 6; day++ {
		e.m.now = func() time.Time { return base.Add(time.Duration(day) * 24 * time.Hour) }
		if _, err := e.m.snapshotDB(ctx); err != nil {
			t.Fatal(err)
		}
	}
	names := snapshotNames(t, dir)
	// Am 6. Tag (6. November): behalten wird, was höchstens drei Tage alt ist.
	want := []string{"ferrumnix-20261103-030000.db", "ferrumnix-20261104-030000.db", "ferrumnix-20261105-030000.db", "ferrumnix-20261106-030000.db"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("kept %v, want %v", names, want)
	}
	for _, other := range []string{"notizen.txt", "ferrumnix-kaputt.db"} {
		if _, err := os.Stat(filepath.Join(dir, other)); err != nil {
			t.Fatalf("%s was removed", other)
		}
	}
}

func TestSnapshotKeepsNewestEvenIfOld(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ferrumnix-20200101-000000.db"), []byte("x"), 0o600)
	root, _ := os.OpenRoot(dir)
	defer root.Close()
	n, err := pruneSnapshots(root, "", time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local), 7)
	if err != nil || n != 0 {
		t.Fatalf("removed %d, %v", n, err)
	}
}

func TestSnapshotIntoSharedArea(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	shared, err := e.m.areas.CreateShared(ctx, "Sicherung")
	if err != nil {
		t.Fatal(err)
	}
	st := settings.New(e.db)
	st.Set(ctx, cfgBackupArea, itoa(int(shared.ID)))
	st.Set(ctx, cfgBackupPath, "Datenbank/FerrumNix")
	if _, err := e.m.snapshotDB(ctx); err != nil {
		t.Fatal(err)
	}
	if names := snapshotNames(t, filepath.Join(e.m.areas.AbsRoot(shared), "Datenbank", "FerrumNix")); len(names) != 1 {
		t.Fatalf("snapshots in shared area: %v", names)
	}
}

func TestSnapshotRefusesPersonalAreaAndSymlinks(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	st := settings.New(e.db)

	personal := e.personal(e.anna)
	st.Set(ctx, cfgBackupArea, itoa(int(personal.ID)))
	if _, err := e.m.snapshotDB(ctx); err == nil {
		t.Fatal("snapshot into a personal area accepted")
	}

	shared, _ := e.m.areas.CreateShared(ctx, "Sicherung")
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(e.m.areas.AbsRoot(shared), "weg")); err != nil {
		t.Skip("symlinks not supported:", err)
	}
	st.Set(ctx, cfgBackupArea, itoa(int(shared.ID)))
	st.Set(ctx, cfgBackupPath, "weg")
	if _, err := e.m.snapshotDB(ctx); err == nil {
		t.Fatal("snapshot through a symlink accepted")
	}
	if left, _ := os.ReadDir(outside); len(left) != 0 {
		t.Fatal("snapshot written outside the area")
	}
}
