package system

import (
	"context"
	"database/sql"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Volume ist ein Ort, dessen Platz die Systemkachel zeigt. AreaID 0 ist die Datenablage
// (Name leer), sonst ein eingebundener Bereich.
type Volume struct {
	AreaID int64
	Name   string
	Dir    string
}

// Disk ist ein Dateisystem in der Antwort; Orte auf demselben Gerät sind zusammengefasst.
type Disk struct {
	Label  string `json:"label"`
	Path   string `json:"path"`
	AreaID int64  `json:"areaId"`
	Total  uint64 `json:"total"`
	Free   uint64 `json:"free"`
}

// FailedJob ist ein Job, dessen letzter Lauf scheiterte oder der in den letzten 24 Stunden
// einen Fehler hatte.
type FailedJob struct {
	Name  string `json:"name"`
	At    int64  `json:"at"`
	Error string `json:"error"`
}

// Health ist die Antwort für die Systemkachel der Übersicht.
type Health struct {
	Version    string      `json:"version"`
	Disks      []Disk      `json:"disks"`
	FailedJobs []FailedJob `json:"failedJobs"`
	JobsTotal  int         `json:"jobsTotal"`
}

// SetHealth gibt dem Modul, was die Systemkachel braucht: die Orte für den Platz und die
// Datenbank für die Läufe in job_runs. Ohne Aufruf liefert /health nur Version und Jobs.
func (m *Module) SetHealth(db *sql.DB, volumes func(context.Context) ([]Volume, error)) {
	m.db, m.volumes = db, volumes
}

func (m *Module) handleHealth(w http.ResponseWriter, r *http.Request) {
	if u, ok := auth.UserFrom(r.Context()); !ok || !u.IsAdmin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		return
	}
	h, err := m.health(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal"})
		return
	}
	writeJSON(w, http.StatusOK, h)
}

func (m *Module) health(ctx context.Context) (Health, error) {
	h := Health{Version: m.version, Disks: []Disk{}, FailedJobs: []FailedJob{}}
	if m.volumes != nil {
		vols, err := m.volumes(ctx)
		if err != nil {
			return h, err
		}
		h.Disks = groupDisks(vols, statDisk)
	}
	status := m.jobs.Status()
	h.JobsTotal = len(status)
	failed := map[string]FailedJob{}
	for _, s := range status {
		if !s.LastStart.IsZero() && !s.LastOK && !s.Running {
			failed[s.Name] = FailedJob{Name: s.Name, At: s.LastStart.Unix(), Error: s.LastMessage}
		}
	}
	if m.db != nil {
		since := m.now().Add(-24 * time.Hour).Unix()
		// Je Job der jüngste Fehler der letzten 24 Stunden.
		rows, err := m.db.QueryContext(ctx, `SELECT job, started_at, message FROM job_runs r
			WHERE ok = 0 AND started_at >= ? AND started_at = (SELECT max(started_at) FROM job_runs
			WHERE job = r.job AND ok = 0)`, since)
		if err != nil {
			return h, err
		}
		for rows.Next() {
			var f FailedJob
			if err := rows.Scan(&f.Name, &f.At, &f.Error); err != nil {
				rows.Close()
				return h, err
			}
			if _, ok := failed[f.Name]; !ok {
				failed[f.Name] = f
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return h, err
		}
	}
	for _, f := range failed {
		h.FailedJobs = append(h.FailedJobs, f)
	}
	sort.Slice(h.FailedJobs, func(i, j int) bool { return h.FailedJobs[i].At > h.FailedJobs[j].At })
	return h, nil
}

// groupDisks fasst Orte auf demselben Gerät zusammen. Die Gruppe mit der Datenablage hat
// areaId 0 und keinen Pfad; label nennt die Namen der eingebundenen Bereiche durch Komma
// getrennt (bei der Datenablage allein leer). Orte, deren Platz sich nicht ermitteln lässt,
// erscheinen einzeln mit 0.
func groupDisks(vols []Volume, stat func(string) (uint64, uint64, uint64, bool)) []Disk {
	type group struct {
		disk  Disk
		names []string
	}
	var order []uint64
	groups := map[uint64]*group{}
	out := []Disk{}
	for _, v := range vols {
		dev, total, free, ok := stat(v.Dir)
		if !ok {
			d := Disk{Label: v.Name, AreaID: v.AreaID}
			if v.AreaID != 0 {
				d.Path = v.Dir
			}
			out = append(out, d)
			continue
		}
		g, seen := groups[dev]
		if !seen {
			g = &group{disk: Disk{AreaID: v.AreaID, Total: total, Free: free}}
			if v.AreaID != 0 {
				g.disk.Path = v.Dir
			}
			groups[dev] = g
			order = append(order, dev)
		} else if v.AreaID == 0 {
			// Die Datenablage gibt der Gruppe ihre Kennung; ein Pfad entfällt dann.
			g.disk.AreaID, g.disk.Path = 0, ""
		}
		if v.Name != "" {
			g.names = append(g.names, v.Name)
		}
	}
	grouped := make([]Disk, 0, len(order))
	for _, dev := range order {
		g := groups[dev]
		g.disk.Label = strings.Join(g.names, ", ")
		grouped = append(grouped, g.disk)
	}
	return append(grouped, out...)
}
