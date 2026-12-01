package files

import (
	"fmt"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

func (e *env) fresh(u auth.User, since int64) int {
	e.t.Helper()
	r := e.do(u, "GET", fmt.Sprintf("/docs/fresh?since=%d", since), nil)
	if r.code != 200 {
		e.t.Fatalf("fresh: %d %s", r.code, r.body)
	}
	var out struct {
		Count int `json:"count"`
	}
	r.json(e.t, &out)
	return out.Count
}

// Die Zahl am Symbol nennt nur Dokumente, die nach dem letzten Besuch in einen Eingang kamen;
// abgelegte und fremde zählen nicht.
func TestDocsFreshSince(t *testing.T) {
	e, _ := docsEnv(t)
	a := e.personal(e.anna)
	e.inboxes(e.anna)
	t0 := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	e.m.now = func() time.Time { return t0 }
	e.upload(e.anna, a.ID, personalInboxName, "alt.pdf", "%PDF-1.4 alt")
	e.intake()
	e.m.now = func() time.Time { return t0.Add(time.Hour) }
	e.upload(e.anna, a.ID, personalInboxName, "neu.pdf", "%PDF-1.4 neu")
	e.upload(e.anna, a.ID, personalInboxName, "neu2.pdf", "%PDF-1.4 neu zwei")
	e.intake()

	if n := e.fresh(e.anna, 0); n != 3 {
		t.Fatalf("since 0: %d", n)
	}
	if n := e.fresh(e.anna, t0.Unix()); n != 2 {
		t.Fatalf("since visit: %d", n)
	}
	if n := e.fresh(e.anna, t0.Add(time.Hour).Unix()); n != 0 {
		t.Fatalf("since now: %d", n)
	}
	// Ben sieht Annas persönlichen Eingang nicht.
	if n := e.fresh(e.ben, 0); n != 0 {
		t.Fatalf("ben: %d", n)
	}
	// Ein abgelegtes Dokument ist nicht mehr offen.
	if _, err := e.m.db.Exec("UPDATE documents SET status = 'filed' WHERE path = ?", personalInboxName+"/neu.pdf"); err != nil {
		t.Fatal(err)
	}
	if n := e.fresh(e.anna, t0.Unix()); n != 1 {
		t.Fatalf("after filing: %d", n)
	}
	for _, bad := range []string{"", "x", "-1"} {
		if r := e.do(e.anna, "GET", "/docs/fresh?since="+bad, nil); r.code != 400 {
			t.Fatalf("since %q: %d", bad, r.code)
		}
	}
}
