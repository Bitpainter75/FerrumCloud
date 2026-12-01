package backup

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNextRunHourly(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("no time zone data")
	}
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, berlin)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	h := func(n int, from, to string) Schedule {
		return Schedule{Kind: "hourly", EveryHours: n, From: from, To: to}
	}
	cases := []struct {
		name  string
		s     Schedule
		after string
		want  string
	}{
		{"every 1 whole day", h(1, "", ""), "2026-11-29 10:15", "2026-11-29 11:00"},
		{"every 1 exactly now", h(1, "", ""), "2026-11-29 11:00", "2026-11-29 12:00"},
		{"every 1 midnight", h(1, "", ""), "2026-11-29 23:30", "2026-11-30 00:00"},
		{"every 3 whole day", h(3, "", ""), "2026-11-29 01:00", "2026-11-29 03:00"},
		{"every 3 whole day late", h(3, "", ""), "2026-11-29 21:00", "2026-11-30 00:00"},
		// 24 ist kein Vielfaches von 5: nach 20:00 kommt 00:00 des nächsten Tages.
		{"every 5 restarts each day", h(5, "", ""), "2026-11-29 20:00", "2026-11-30 00:00"},
		{"every 12", h(12, "", ""), "2026-11-29 00:00", "2026-11-29 12:00"},
		{"every 12 evening", h(12, "", ""), "2026-11-29 12:00", "2026-11-30 00:00"},
		{"window before start", h(3, "07:00", "22:00"), "2026-11-29 05:00", "2026-11-29 07:00"},
		{"window middle", h(3, "07:00", "22:00"), "2026-11-29 10:00", "2026-11-29 13:00"},
		{"window end inclusive", h(3, "07:00", "22:00"), "2026-11-29 19:00", "2026-11-29 22:00"},
		{"window after end", h(3, "07:00", "22:00"), "2026-11-29 22:00", "2026-11-30 07:00"},
		{"window end not on step", h(4, "07:00", "22:00"), "2026-11-29 19:00", "2026-11-30 07:00"},
		{"window minutes", h(2, "07:30", "12:00"), "2026-11-29 08:00", "2026-11-29 09:30"},
		{"window minutes last", h(2, "07:30", "12:00"), "2026-11-29 11:30", "2026-11-30 07:30"},
		// Über Mitternacht: 22:00, 00:00, 02:00, 04:00, 06:00.
		{"wrap evening", h(2, "22:00", "06:00"), "2026-11-29 12:00", "2026-11-29 22:00"},
		{"wrap midnight", h(2, "22:00", "06:00"), "2026-11-29 22:00", "2026-11-30 00:00"},
		{"wrap morning", h(2, "22:00", "06:00"), "2026-11-30 04:00", "2026-11-30 06:00"},
		{"wrap after end", h(2, "22:00", "06:00"), "2026-11-30 06:00", "2026-11-30 22:00"},
		{"wrap odd step", h(3, "23:00", "05:00"), "2026-11-30 02:00", "2026-11-30 05:00"},
		// Gleiche Zeiten: 24 Stunden ab From, ohne doppelten Lauf am Ende.
		{"from equals to", h(6, "01:00", "01:00"), "2026-11-29 19:00", "2026-11-30 01:00"},
		// Sommerzeit am 2027-03-28: 02:00 gibt es nicht und wird 03:00; danach geht es nach Uhr weiter.
		{"dst gap", h(1, "", ""), "2027-03-28 01:00", "2027-03-28 03:00"},
		{"dst gap after", h(1, "", ""), "2027-03-28 03:00", "2027-03-28 04:00"},
		{"dst gap every 3", h(3, "", ""), "2027-03-28 03:00", "2027-03-28 06:00"},
		// Rückstellung am 2026-10-25: 02:00 gibt es zweimal, gelaufen wird einmal.
		{"dst back", h(1, "", ""), "2026-10-25 01:00", "2026-10-25 02:00"},
		{"dst back every 3", h(3, "", ""), "2026-10-25 03:00", "2026-10-25 06:00"},
	}
	for _, c := range cases {
		got := nextRun(c.s, at(c.after))
		if want := at(c.want); !got.Equal(want) {
			t.Errorf("%s: got %v, want %v", c.name, got, want)
		}
	}

	// Rückstellung Schritt für Schritt: jede Uhrzeit des Tages genau einmal, keine doppelt.
	cur, seen := at("2026-10-24 23:00"), map[string]bool{}
	for range 24 {
		cur = nextRun(h(1, "", ""), cur)
		k := cur.Format("15:04")
		if seen[k] {
			t.Fatalf("slot %s twice", k)
		}
		seen[k] = true
	}
	if len(seen) != 24 || cur.Format("2006-01-02 15:04") != "2026-10-25 23:00" {
		t.Fatalf("dst back sequence ends at %v with %d slots", cur, len(seen))
	}
	// Vorstellung Schritt für Schritt: 23 Läufe, 02:00 fehlt.
	cur, seen = at("2027-03-27 23:00"), map[string]bool{}
	for range 23 {
		cur = nextRun(h(1, "", ""), cur)
		seen[cur.Format("15:04")] = true
	}
	if len(seen) != 23 || seen["02:00"] || cur.Format("2006-01-02 15:04") != "2027-03-28 23:00" {
		t.Fatalf("dst gap sequence ends at %v with %d slots", cur, len(seen))
	}
	if !nextRun(Schedule{Kind: "hourly"}, time.Now()).IsZero() {
		t.Error("hourly without everyHours has a next run")
	}
}

func TestValidateHourly(t *testing.T) {
	ok := []Schedule{
		{Kind: "hourly", EveryHours: 1},
		{Kind: "hourly", EveryHours: 12, From: "07:00", To: "22:00"},
		{Kind: "hourly", EveryHours: 3, From: "22:00", To: "06:00"},
	}
	for _, s := range ok {
		if err := validateSchedule(&s); err != nil {
			t.Errorf("%+v: %v", s, err)
		}
	}
	bad := []Schedule{
		{Kind: "hourly"},
		{Kind: "hourly", EveryHours: 13},
		{Kind: "hourly", EveryHours: -1},
		{Kind: "hourly", EveryHours: 2, From: "07:00"},
		{Kind: "hourly", EveryHours: 2, To: "07:00"},
		{Kind: "hourly", EveryHours: 2, From: "24:00", To: "07:00"},
		{Kind: "hourly", EveryHours: 2, From: "7:00", To: "22:00"},
	}
	for _, s := range bad {
		if err := validateSchedule(&s); err == nil {
			t.Errorf("%+v accepted", s)
		}
	}
	// Andere Arten verlieren die Angaben von "hourly".
	s := Schedule{Kind: "daily", Time: "03:00", EveryHours: 3, From: "07:00", To: "22:00"}
	if err := validateSchedule(&s); err != nil || s.EveryHours != 0 || s.From != "" || s.To != "" {
		t.Fatalf("daily kept hourly fields: %+v %v", s, err)
	}

	if err := validatePrune(Prune{Hourly: 24}); err != nil {
		t.Errorf("hourly alone: %v", err)
	}
	if err := validatePrune(Prune{Hourly: 10001, Daily: 1}); err == nil {
		t.Error("hourly too large accepted")
	}
	if err := validatePrune(Prune{Hourly: -1, Daily: 1}); err == nil {
		t.Error("negative hourly accepted")
	}
	d := PlanDefaults{Prune: Prune{Hourly: 10001}}
	if err := normalizePlanDefaults(&d); err == nil {
		t.Error("defaults with hourly too large accepted")
	}
}

func TestPruneKeepHourly(t *testing.T) {
	e := newEnv(t)
	src := e.srcDir("docs")
	repo := e.localRepo("docs", "/srv/borg/docs", "pw-1234")
	var p Plan
	e.mustDo("POST", "/plans", map[string]any{
		"name": "docs", "enabled": true, "mode": "single", "repositoryId": repo.ID,
		"selection": map[string]any{"mode": "list", "paths": []string{filepath.Join(src, "docs")}},
		"schedule":  map[string]any{"kind": "hourly", "everyHours": 3, "from": "07:00", "to": "22:00"},
		"prune":     map[string]any{"hourly": 24, "daily": 7},
	}, 201).json(e.t, &p)
	if p.Schedule.Kind != "hourly" || p.Schedule.EveryHours != 3 || p.Schedule.From != "07:00" || p.Schedule.To != "22:00" ||
		p.Prune.Hourly != 24 || p.NextRun == 0 {
		t.Fatalf("plan: %+v", p)
	}
	e.fake.reset()
	r := e.waitRun(e.startRun(p.ID))
	if r.Status != statusOK {
		t.Fatalf("run: %+v", r.Run)
	}
	prune := strings.Join(e.callsOf("prune")[0].Args, " ")
	if !strings.Contains(prune, "--keep-hourly=24") || !strings.Contains(prune, "--keep-daily=7") {
		t.Fatalf("prune args: %s", prune)
	}
	// Nur stündlich genügt als Wert über 0.
	e.mustDo("POST", "/plans", map[string]any{
		"name": "docs2", "enabled": true, "mode": "single", "repositoryId": repo.ID,
		"selection": map[string]any{"mode": "list", "paths": []string{filepath.Join(src, "docs")}},
		"schedule":  map[string]any{"kind": "hourly", "everyHours": 1},
		"prune":     map[string]any{"hourly": 48},
	}, 201)
}
