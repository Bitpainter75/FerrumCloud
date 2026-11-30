package contacts

import (
	"context"
	"testing"

	"github.com/emersion/go-vcard"
)

// addCard legt einen Kontakt mit Name, Mails und Gruppen im Adressbuch an.
func addCard(t *testing.T, m *Module, bookID int64, name string, mails []string, groups []string) {
	t.Helper()
	f := Fields{FormattedName: name, Given: name, Groups: groups}
	for _, e := range mails {
		f.Emails = append(f.Emails, Typed{Type: "home", Value: e})
	}
	card := vcard.Card{}
	card.SetValue(vcard.FieldVersion, "3.0")
	uid := newUID()
	card.SetValue(vcard.FieldUID, uid)
	if err := f.Apply(card); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.putCard(context.Background(), bookID, uid+".vcf", card, "", true); err != nil {
		t.Fatal(err)
	}
}

func defaultBook(t *testing.T, m *Module, userID int64) int64 {
	t.Helper()
	books, err := m.books(context.Background(), userID)
	if err != nil || len(books) == 0 {
		t.Fatalf("books: %v", err)
	}
	return books[0].ID
}

func TestSuggestSharedBooksAndGroups(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	annaBook := defaultBook(t, e.m, e.anna.ID)
	benBook := defaultBook(t, e.m, e.ben.ID)
	addCard(t, e.m, annaBook, "Carla Kurz", []string{"carla@example.org", "carla@work.example"}, []string{"Familie"})
	addCard(t, e.m, annaBook, "Dieter", []string{"dieter@example.org"}, []string{"Familie"})
	addCard(t, e.m, benBook, "Geheim Kontakt", []string{"geheim@example.org"}, []string{"Familie"})

	// Ben teilt sein Adressbuch nicht: Anna sieht seine Kontakte nicht.
	list, err := e.m.Suggest(ctx, e.anna.ID, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range list {
		if s.Email == "geheim@example.org" {
			t.Fatal("foreign contact suggested")
		}
	}
	// Name passt: beide Adressen.
	list, _ = e.m.Suggest(ctx, e.anna.ID, "carla", 20)
	if len(list) != 2 || list[0].ContactID == 0 {
		t.Fatalf("carla = %+v", list)
	}
	// Gruppe als Verteiler: je Kontakt die erste Adresse, ohne fremde.
	list, _ = e.m.Suggest(ctx, e.anna.ID, "famil", 20)
	var group *Suggestion
	for i := range list {
		if list[i].Group == "Familie" {
			group = &list[i]
		}
	}
	if group == nil || len(group.Members) != 2 {
		t.Fatalf("group = %+v", list)
	}
	// Nach dem Teilen (lesend) sieht Anna auch Bens Kontakt.
	if err := e.m.setShares(ctx, e.ben.ID, benBook, []Share{{UserID: e.anna.ID}}); err != nil {
		t.Fatal(err)
	}
	list, _ = e.m.Suggest(ctx, e.anna.ID, "geheim", 20)
	if len(list) != 1 || list[0].Email != "geheim@example.org" {
		t.Fatalf("shared = %+v", list)
	}
}

func TestContactByEmailAndAddFromMail(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	annaBook := defaultBook(t, e.m, e.anna.ID)
	addCard(t, e.m, annaBook, "Carla", []string{"carla@example.org"}, nil)
	if ref, ok, err := e.m.ContactByEmail(ctx, e.anna.ID, "CARLA@example.org"); err != nil || !ok || ref.Name != "Carla" {
		t.Fatalf("lookup: %+v %v %v", ref, ok, err)
	}
	// Teiltreffer zählt nicht.
	if _, ok, _ := e.m.ContactByEmail(ctx, e.anna.ID, "arla@example.org"); ok {
		t.Fatal("partial match found")
	}
	ref, err := e.m.AddFromMail(ctx, e.anna.ID, 0, "Hans Meier", "hans@example.org")
	if err != nil || ref.BookID != annaBook {
		t.Fatalf("add: %+v %v", ref, err)
	}
	c, _ := e.m.contactByID(ctx, ref.ID)
	if c.Name != "Hans Meier" || c.Emails != "hans@example.org" {
		t.Fatalf("stored = %+v", c)
	}
	// Schon vorhanden: kein zweiter Kontakt.
	again, err := e.m.AddFromMail(ctx, e.anna.ID, 0, "Hans", "HANS@example.org")
	if err != nil || again.ID != ref.ID {
		t.Fatalf("duplicate: %+v %v", again, err)
	}
	// Fremdes Adressbuch: nicht gefunden; nur lesend geteilt: verboten.
	benBook := defaultBook(t, e.m, e.ben.ID)
	if _, err := e.m.AddFromMail(ctx, e.anna.ID, benBook, "X", "x@example.org"); err != ErrNotFound {
		t.Fatalf("foreign book: %v", err)
	}
	e.m.setShares(ctx, e.ben.ID, benBook, []Share{{UserID: e.anna.ID}})
	if _, err := e.m.AddFromMail(ctx, e.anna.ID, benBook, "X", "x@example.org"); err != ErrForbidden {
		t.Fatalf("read-only book: %v", err)
	}
	if _, err := e.m.AddFromMail(ctx, e.anna.ID, 0, "X", "keine-adresse"); err != ErrInvalid {
		t.Fatalf("invalid address: %v", err)
	}
	books, _ := e.m.WritableBooks(ctx, e.anna.ID)
	if len(books) != 1 || books[0].ID != annaBook {
		t.Fatalf("writable = %+v", books)
	}
}
