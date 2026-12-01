package watch

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// fresh in /summary zählt nur ungesehene Beobachtungen mit einer Neuigkeit nach since.
func TestSummaryFreshSince(t *testing.T) {
	e := newEnv(t)
	e.rem.set(func(r *remote) { r.releases = []fakeRelease{rel("v1.0", 1)} })
	w := e.create(e.anna, releaseBody(nil))
	visit := e.clock.now().Unix()
	e.clock.add(time.Hour)
	e.rem.set(func(r *remote) { r.releases = append([]fakeRelease{rel("v1.1", 2)}, r.releases...) })
	if st := e.check(w.ID); !st.Unseen {
		t.Fatalf("after v1.1 %+v", st)
	}
	fresh := func(u auth.User, since int64) (int, int) {
		t.Helper()
		var sum struct {
			Unseen int  `json:"unseen"`
			Fresh  *int `json:"fresh"`
		}
		e.do(u, "GET", fmt.Sprintf("/summary?since=%d", since), nil).decode(t, &sum)
		if sum.Fresh == nil {
			t.Fatal("fresh missing")
		}
		return sum.Unseen, *sum.Fresh
	}
	if un, fr := fresh(e.anna, visit); un != 1 || fr != 1 {
		t.Fatalf("since visit: unseen %d fresh %d", un, fr)
	}
	// Besuch nach dem Release: offen bleibt es, neu ist es nicht mehr.
	if un, fr := fresh(e.anna, e.clock.now().Unix()); un != 1 || fr != 0 {
		t.Fatalf("since now: unseen %d fresh %d", un, fr)
	}
	if _, fr := fresh(e.ben, 0); fr != 0 {
		t.Fatalf("ben: %d", fr)
	}
	// Gesehen: nichts mehr neu.
	e.do(e.anna, "POST", "/watches/"+strconv.FormatInt(w.ID, 10)+"/seen", nil)
	if un, fr := fresh(e.anna, visit); un != 0 || fr != 0 {
		t.Fatalf("after seen: unseen %d fresh %d", un, fr)
	}
	// Ohne since kein fresh, ungültiges since 400.
	var sum map[string]any
	e.do(e.anna, "GET", "/summary", nil).decode(t, &sum)
	if _, ok := sum["fresh"]; ok {
		t.Fatal("fresh without since")
	}
	if r := e.do(e.anna, "GET", "/summary?since=x", nil); r.code != 400 {
		t.Fatalf("bad since: %d", r.code)
	}
}
