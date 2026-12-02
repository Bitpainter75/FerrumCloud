package auth

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

func TestSectionsStoredAndDependencies(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	users := NewUsers(db)
	u, err := users.CreateFirstAdmin(ctx, "admin", "kennwort-1234")
	if err != nil {
		t.Fatal(err)
	}
	// Vorgabe: alles an.
	if len(u.DisabledSections) != 0 || !slices.Equal(u.EnabledSections(), Sections) {
		t.Fatalf("default: %v %v", u.DisabledSections, u.EnabledSections())
	}
	if _, err := users.SetDisabledSections(ctx, u.ID, []string{"music", "nope"}); !errors.Is(err, ErrInvalidSections) {
		t.Fatalf("unknown section: %v", err)
	}
	if _, err := users.SetDisabledSections(ctx, u.ID, []string{"music", "music"}); !errors.Is(err, ErrInvalidSections) {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := users.SetDisabledSections(ctx, 999, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
	list, err := users.SetDisabledSections(ctx, u.ID, []string{"vault", "files"})
	if err != nil || !slices.Equal(list, []string{"files", "vault"}) {
		t.Fatalf("set: %v %v", list, err)
	}
	u, _ = users.ByID(ctx, u.ID)
	// Ohne Ablage sind Dokumente, Wiki und Bücher aus, Musik bleibt (nur Lyrion).
	for sec, want := range map[string]bool{"files": false, "docs": false, "wiki": false, "books": false, "music": true, "vault": false, "mail": true, "overview": true} {
		if u.SectionOn(sec) != want {
			t.Errorf("%s: %v", sec, !want)
		}
	}
	if u.SectionOn("unknown") {
		t.Error("unknown section on")
	}
	if on, _ := SectionOnFor(ctx, db, u.ID, "docs"); on {
		t.Error("SectionOnFor docs")
	}
	if on, _ := SectionOnFor(ctx, db, 999, "mail"); on {
		t.Error("unknown user has sections")
	}
	off, err := UsersWithSectionOff(ctx, db, "wiki")
	if err != nil || !off[u.ID] {
		t.Fatalf("off: %v %v", off, err)
	}
	if off, _ := UsersWithSectionOff(ctx, db, "mail"); off[u.ID] {
		t.Error("mail should be on")
	}
	// Regeln für Wege: alle aus All, einer aus Any.
	if m := u.Missing(SectionRule{Any: []string{"mail", "docs"}}); m != "" {
		t.Errorf("any: %q", m)
	}
	if m := u.Missing(SectionRule{All: []string{"music", "files"}}); m != "files" {
		t.Errorf("all: %q", m)
	}
	// Kaputte oder fremde Werte in der Datenbank zählen nicht.
	if got := ParseDisabledSections(`["mail","later-section"]`); !slices.Equal(got, []string{"mail"}) {
		t.Errorf("parse: %v", got)
	}
	if got := ParseDisabledSections(`kaputt`); len(got) != 0 {
		t.Errorf("parse broken: %v", got)
	}
	if got := DisabledFromEnabled([]string{"files", "mail"}); slices.Contains(got, "files") || !slices.Contains(got, "vault") {
		t.Errorf("from enabled: %v", got)
	}
	// Leeren schaltet alles wieder ein.
	if _, err := users.SetDisabledSections(ctx, u.ID, nil); err != nil {
		t.Fatal(err)
	}
	u, _ = users.ByID(ctx, u.ID)
	if !u.SectionOn("docs") {
		t.Error("docs after enable")
	}
}
