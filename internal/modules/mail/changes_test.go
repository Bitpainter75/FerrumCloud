package mail

import (
	"strconv"
	"sync"
	"testing"
)

type fakeIdle struct {
	mu       sync.Mutex
	active   []int64
	on       map[int64]bool
	inactive bool // MailClientActive meldet false
}

func (f *fakeIdle) MailClientActive(userID int64) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.inactive
}

func (f *fakeIdle) NoteMailActivity(userID int64) {
	f.mu.Lock()
	f.active = append(f.active, userID)
	f.mu.Unlock()
}

func (f *fakeIdle) MailIdleAccounts(userID int64) map[int64]bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if userID != 1 {
		return map[int64]bool{}
	}
	return f.on
}

type changesResp struct {
	Version int64           `json:"version"`
	Changed []int64         `json:"changed"`
	Reset   bool            `json:"reset"`
	Idle    map[string]bool `json:"idle"`
}

// /changes antwortet ohne IMAP mit dem Stand, den geänderten Postfächern des Kontos und dem
// Zustand von IDLE; eine Meldung verwirft den Zwischenspeicher der ungelesenen.
func TestChangesAfterIdleReport(t *testing.T) {
	e := newEnv(t)
	idle := &fakeIdle{on: map[int64]bool{10: true}}
	e.m.SetIdle(idle)

	var first changesResp
	r := e.do(1, "GET", "/changes", nil)
	if r.code != 200 {
		t.Fatalf("changes: %d %s", r.code, r.body)
	}
	r.decode(t, &first)
	if first.Version == 0 || len(first.Changed) != 0 || !first.Idle["10"] || first.Reset {
		t.Fatalf("first: %+v", first)
	}
	if len(idle.active) != 1 || idle.active[0] != 1 {
		t.Fatalf("activity not noted: %v", idle.active)
	}

	// /unread zwischenspeichern, dann kommt eine Meldung.
	e.do(1, "GET", "/unread", nil)
	e.m.unreadMu.Lock()
	_, cached := e.m.unread[1]
	e.m.unreadMu.Unlock()
	if !cached {
		t.Fatal("unread not cached")
	}
	e.m.MailChanged(1, 10)
	e.m.unreadMu.Lock()
	_, cached = e.m.unread[1]
	e.m.unreadMu.Unlock()
	if cached {
		t.Fatal("unread cache kept after change")
	}
	e.m.MailChanged(2, 99) // anderes Konto

	var next changesResp
	e.do(1, "GET", "/changes?since="+strconv.FormatInt(first.Version, 10), nil).decode(t, &next)
	if next.Version <= first.Version || len(next.Changed) != 1 || next.Changed[0] != 10 {
		t.Fatalf("after change: %+v", next)
	}
	var again changesResp
	e.do(1, "GET", "/changes?since="+strconv.FormatInt(next.Version, 10), nil).decode(t, &again)
	if len(again.Changed) != 0 {
		t.Fatalf("no new change expected: %+v", again)
	}
	// Ein Stand aus der Zukunft (Uhr zurückgestellt): alles neu laden.
	var reset changesResp
	e.do(1, "GET", "/changes?since="+strconv.FormatInt(next.Version+1000, 10), nil).decode(t, &reset)
	if !reset.Reset {
		t.Fatalf("reset expected: %+v", reset)
	}
	if r := e.do(1, "GET", "/changes?since=x", nil); r.code != 400 {
		t.Fatalf("invalid since: %d", r.code)
	}
	// Ohne IDLE: false je Postfach.
	idle.mu.Lock()
	idle.on = map[int64]bool{}
	idle.mu.Unlock()
	var off changesResp
	e.do(1, "GET", "/changes", nil).decode(t, &off)
	if v, ok := off.Idle["10"]; !ok || v {
		t.Fatalf("idle off: %+v", off)
	}
}
