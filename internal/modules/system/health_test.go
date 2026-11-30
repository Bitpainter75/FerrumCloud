package system

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/jobs"
	"github.com/Bitpainter75/FerrumCloud/internal/store"
)

type statusJobs struct{ st []jobs.Status }

func (s statusJobs) Status() []jobs.Status { return s.st }
func (s statusJobs) RunNow(string) error   { return nil }

func TestGroupDisks(t *testing.T) {
	// Datenablage und "NAS" auf Gerät 1, "Fotos" auf Gerät 2, "Weg" nicht lesbar.
	stat := func(dir string) (uint64, uint64, uint64, bool) {
		switch dir {
		case "/data/files", "/nas/a":
			return 1, 1000, 400, true
		case "/nas/b":
			return 2, 500, 100, true
		}
		return 0, 0, 0, false
	}
	got := groupDisks([]Volume{
		{AreaID: 7, Name: "NAS", Dir: "/nas/a"},
		{Dir: "/data/files"},
		{AreaID: 8, Name: "Fotos", Dir: "/nas/b"},
		{AreaID: 9, Name: "Weg", Dir: "/weg"},
	}, stat)
	want := []Disk{
		{Label: "NAS", AreaID: 0, Total: 1000, Free: 400},
		{Label: "Fotos", Path: "/nas/b", AreaID: 8, Total: 500, Free: 100},
		{Label: "Weg", Path: "/weg", AreaID: 9},
	}
	if len(got) != len(want) {
		t.Fatalf("disks: %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("disk %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	// Zwei eingebundene Bereiche auf demselben Gerät, ohne Datenablage: Pfad des ersten, beide Namen.
	got = groupDisks([]Volume{{AreaID: 1, Name: "A", Dir: "/nas/a"}, {AreaID: 2, Name: "B", Dir: "/data/files"}}, stat)
	if len(got) != 1 || got[0].Label != "A, B" || got[0].AreaID != 1 || got[0].Path != "/nas/a" {
		t.Fatalf("mounts: %+v", got)
	}
}

func TestHealth(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Unix(1_800_000_000, 0)
	st := []jobs.Status{
		{Name: "ok"},
		{Name: "broken", LastStart: now.Add(-time.Hour), LastOK: false, LastMessage: "kaputt"},
		{Name: "recovered", LastStart: now.Add(-time.Minute), LastOK: true},
		{Name: "old", LastStart: now.Add(-time.Minute), LastOK: true},
		{Name: "never"},
	}
	ins := func(job string, at time.Time, ok bool, msg string) {
		if _, err := db.Exec("INSERT INTO job_runs(job, started_at, finished_at, ok, message) VALUES(?, ?, ?, ?, ?)",
			job, at.Unix(), at.Unix(), ok, msg); err != nil {
			t.Fatal(err)
		}
	}
	ins("recovered", now.Add(-3*time.Hour), false, "erster Fehler")
	ins("recovered", now.Add(-2*time.Hour), false, "zweiter Fehler")
	ins("recovered", now.Add(-time.Minute), true, "")
	ins("old", now.Add(-30*time.Hour), false, "zu alt")

	m := New(statusJobs{st}, "9.9.9")
	m.now = func() time.Time { return now }
	m.SetHealth(db, func(context.Context) ([]Volume, error) { return []Volume{{Dir: t.TempDir()}}, nil })
	h := m.Routes()

	if rec := do(h, "GET", "/health", &auth.User{ID: 2}); rec.Code != http.StatusForbidden {
		t.Fatalf("non-admin: %d", rec.Code)
	}
	rec := do(h, "GET", "/health", &auth.User{ID: 1, IsAdmin: true})
	var got Health
	json.NewDecoder(rec.Body).Decode(&got)
	if rec.Code != 200 || got.Version != "9.9.9" || got.JobsTotal != 5 || len(got.Disks) != 1 || got.Disks[0].AreaID != 0 {
		t.Fatalf("health: %d %+v", rec.Code, got)
	}
	// Neueste zuerst: broken (vor einer Stunde), dann der jüngste Fehler von recovered.
	if len(got.FailedJobs) != 2 || got.FailedJobs[0].Name != "broken" || got.FailedJobs[0].Error != "kaputt" ||
		got.FailedJobs[1].Name != "recovered" || got.FailedJobs[1].Error != "zweiter Fehler" {
		t.Fatalf("failed jobs: %+v", got.FailedJobs)
	}

	// Ohne SetHealth: nur Version und Jobs, leere Listen statt null.
	rec = do(New(statusJobs{}, "1").Routes(), "GET", "/health", &auth.User{ID: 1, IsAdmin: true})
	if rec.Code != 200 || rec.Body.String() != `{"version":"1","disks":[],"failedJobs":[],"jobsTotal":0}`+"\n" {
		t.Fatalf("bare: %d %s", rec.Code, rec.Body)
	}
}
