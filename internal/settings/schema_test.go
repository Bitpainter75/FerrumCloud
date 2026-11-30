package settings

import (
	"context"
	"errors"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(db)
}

func TestSchemaKeysAreUniqueAndValid(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range Schema {
		if seen[d.Key] {
			t.Errorf("duplicate key %s", d.Key)
		}
		seen[d.Key] = true
		if _, err := d.Check(d.Default); err != nil && !(d.Type == TypeString && d.Default == "") {
			t.Errorf("%s: default %q does not pass its own check: %v", d.Key, d.Default, err)
		}
		found := false
		for _, s := range Sections {
			found = found || s == d.Section
		}
		if !found {
			t.Errorf("%s: unknown section %s", d.Key, d.Section)
		}
	}
}

func TestCheck(t *testing.T) {
	cases := []struct {
		key, in, want string
		ok            bool
	}{
		{TrashDays, " 14 ", "14", true},
		{TrashDays, "0", "", false},
		{TrashDays, "366", "", false},
		{TrashDays, "zehn", "", false},
		{OCREnabled, "1", "true", true},
		{OCREnabled, "vielleicht", "", false},
		{DefaultTheme, "gray-light", "gray-light", true},
		{DefaultTheme, "pink", "", false},
		{OCRLanguages, "eng+deu", "deu+eng", true},
		{OCRLanguages, "deu+klingon", "", false},
		{OCRLanguages, "", "", false},
		{PublicURL, "https://nix.example.de", "https://nix.example.de", true},
		{PublicURL, "https://nix.example.de/", "", false},
		{PublicURL, "ftp://x", "", false},
		{PublicURL, "", "", true},
		{InstanceName, "Familie Becher", "Familie Becher", true},
		{InstanceName, "  ", "", false},
		{BackupPath, "Sicherung/Datenbank", "Sicherung/Datenbank", true},
		{BackupPath, "../etc", "", false},
		{DefaultFileTarget, "Dokumente/{correspondent}/{year}", "Dokumente/{correspondent}/{year}", true},
		{DefaultFileTarget, "../x", "", false},
		{MinPasswordLength, "7", "", false},
		{BackupArea, "-1", "", false},
		{BackupArea, "3", "3", true},
	}
	for _, c := range cases {
		d, _ := Lookup(c.key)
		got, err := d.Check(c.in)
		if (err == nil) != c.ok || (c.ok && got != c.want) {
			t.Errorf("%s %q: got %q, %v", c.key, c.in, got, err)
		}
	}
}

func TestValuePrecedence(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if s.Value(ctx, InstanceName) != "FerrumCloud" || s.IntValue(ctx, TrashDays) != 30 || !s.BoolValue(ctx, SharesEnabled) {
		t.Fatal("defaults")
	}
	if err := s.Update(ctx, map[string]string{InstanceName: "Zuhause", TrashDays: "10", SharesEnabled: "false"}, nil); err != nil {
		t.Fatal(err)
	}
	if s.Value(ctx, InstanceName) != "Zuhause" || s.IntValue(ctx, TrashDays) != 10 || s.BoolValue(ctx, SharesEnabled) {
		t.Fatal("stored values")
	}
	// Ein kaputter gespeicherter Wert gilt nicht.
	s.Set(ctx, TrashDays, "9999")
	if s.IntValue(ctx, TrashDays) != 30 {
		t.Fatal("invalid stored value used")
	}
	// Umgebung vor Datenbank, und der Dialog zeigt die Einstellung gesperrt.
	restore := SetEnvForTest(func(k string) string {
		if k == "FERRUMCLOUD_NAME" {
			return "Aus der Umgebung"
		}
		return ""
	})
	defer restore()
	if s.Value(ctx, InstanceName) != "Aus der Umgebung" {
		t.Fatal("environment did not win")
	}
	var locked bool
	for _, it := range s.Items(ctx) {
		if it.Key == InstanceName {
			locked = it.Locked
		}
	}
	if !locked {
		t.Fatal("item not locked")
	}
	var fe FieldError
	if err := s.Update(ctx, map[string]string{InstanceName: "x"}, nil); !errors.As(err, &fe) || fe.Code != "locked" {
		t.Fatalf("locked update: %v", err)
	}
}

func TestUpdateIsAllOrNothing(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	err := s.Update(ctx, map[string]string{TrashDays: "5", ScanMinutes: "0"}, nil)
	var fe FieldError
	if !errors.As(err, &fe) || fe.Key != ScanMinutes || fe.Code != "invalid" {
		t.Fatalf("got %v", err)
	}
	if s.IntValue(ctx, TrashDays) != 30 {
		t.Fatal("partial update stored")
	}
	if err := s.Update(ctx, map[string]string{"cfg.nope": "1"}, nil); !errors.As(err, &fe) || fe.Code != "unknown" {
		t.Fatalf("unknown key: %v", err)
	}
	// Eigene Prüfung des Aufrufers.
	err = s.Update(ctx, map[string]string{TrashDays: "4"}, func(k, v string) error { return errors.New("not_today") })
	if !errors.As(err, &fe) || fe.Code != "not_today" {
		t.Fatalf("extra check: %v", err)
	}
	// Ein Bereich als Ziel muss es geben, und er darf nicht persönlich sein.
	if err := s.Update(ctx, map[string]string{BackupArea: "4"}, nil); !errors.As(err, &fe) || fe.Code != "invalid_area" {
		t.Fatalf("missing area: %v", err)
	}
	s.db.Exec("INSERT INTO areas(id, name, kind, root, created_at) VALUES(5, 'Anna', 'personal', 'users/5', 1), (6, 'Haus', 'shared', 'shared/6', 1)")
	if err := s.Update(ctx, map[string]string{BackupArea: "5"}, nil); !errors.As(err, &fe) || fe.Code != "invalid_area" {
		t.Fatalf("personal area: %v", err)
	}
	if err := s.Update(ctx, map[string]string{BackupArea: "6"}, nil); err != nil {
		t.Fatalf("shared area: %v", err)
	}
	// Leer heißt: Vorgabe.
	s.Update(ctx, map[string]string{TrashDays: "12"}, nil)
	s.Update(ctx, map[string]string{TrashDays: ""}, nil)
	if s.IntValue(ctx, TrashDays) != 30 {
		t.Fatal("empty did not reset")
	}
}

func TestParseTesseractLanguages(t *testing.T) {
	out := "List of available languages in \"/usr/share/tessdata/\" (3):\ndeu\neng\nosd\n"
	got := ParseTesseractLanguages(out)
	if len(got) != 3 || got[0] != "deu" || got[2] != "osd" {
		t.Fatalf("got %v", got)
	}
}
