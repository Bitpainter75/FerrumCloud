package watch

import (
	"context"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

func TestRunDueSkipsDisabledSection(t *testing.T) {
	e := newEnv(t)
	e.rem.set(func(r *remote) { r.page = pageHTML("1") })
	a := e.create(e.anna, map[string]any{"kind": "page", "page": map[string]any{"url": e.rem.URL + "/page"}})
	e.idle(a.ID)
	// Bereich Beobachten für anna aus (Bereiche je Konto): die Beobachtung ruht.
	if _, err := auth.NewUsers(e.m.db).SetDisabledSections(context.Background(), e.anna.ID, []string{"watch"}); err != nil {
		t.Fatal(err)
	}
	now := e.clock.now().Unix()
	e.m.db.Exec("UPDATE watches SET next_check = ?", now-1)
	if _, err := e.m.runDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.idle(a.ID)
	if w, _ := e.m.loadWatch(context.Background(), a.ID); w.NextCheck != now-1 {
		t.Fatalf("checked although section off: %d", w.NextCheck)
	}
	// Wieder an: gleich fällig und geprüft.
	if _, err := auth.NewUsers(e.m.db).SetDisabledSections(context.Background(), e.anna.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := e.m.runDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.idle(a.ID)
	if w, _ := e.m.loadWatch(context.Background(), a.ID); w.NextCheck <= now {
		t.Fatalf("not checked after enable: %d", w.NextCheck)
	}
}
