// Package jobs führt wiederkehrende Aufgaben aller Module aus: Webseiten prüfen, Sicherungen,
// Mailabruf, Aufräumen. Jeder Lauf wird mit Ergebnis festgehalten, damit die Oberfläche einen
// gemeinsamen Verlauf zeigen kann.
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Func ist die Arbeit eines Jobs. Die Meldung erscheint im Verlauf, auch bei Erfolg.
type Func func(ctx context.Context) (message string, err error)

// Job beschreibt eine Aufgabe, die alle Interval einmal läuft.
type Job struct {
	Name     string
	Interval time.Duration
	Run      Func
	// IntervalFunc darf das Intervall zur Laufzeit liefern, etwa aus den Einstellungen der
	// Installation. Sie wird vor jedem Warten neu gefragt; ein Wert von 0 oder weniger heißt:
	// Interval gilt.
	IntervalFunc func() time.Duration
	// Quiet: ein erfolgreicher Lauf ohne Meldung landet nicht in job_runs. Für Jobs, die jede
	// Minute nur nachsehen, ob etwas zu tun ist; sonst wüchse der Verlauf um 1440 Zeilen am Tag.
	Quiet bool
}

// currentInterval ist das Intervall, das für das nächste Warten gilt.
func (j Job) currentInterval() time.Duration {
	if j.IntervalFunc != nil {
		if d := j.IntervalFunc(); d > 0 {
			return d
		}
	}
	return j.Interval
}

// Recorder hält einen abgeschlossenen Lauf fest.
type Recorder interface {
	Record(ctx context.Context, job string, started, finished time.Time, ok bool, message string) error
}

// Status ist der aktuelle Stand eines Jobs für die Oberfläche.
type Status struct {
	Name        string    `json:"name"`
	IntervalSec int64     `json:"intervalSec"`
	Running     bool      `json:"running"`
	LastStart   time.Time `json:"lastStart,omitzero"`
	LastOK      bool      `json:"lastOk"`
	LastMessage string    `json:"lastMessage"`
}

var (
	ErrUnknownJob = errors.New("unknown job")
	ErrRunning    = errors.New("job is already running")
	ErrNotStarted = errors.New("scheduler not started")
	ErrDuplicate  = errors.New("job already registered")
)

type jobState struct {
	job    Job
	status Status
}

// Scheduler führt registrierte Jobs aus. Ein Job läuft nie zweimal gleichzeitig: fällt ein
// Takt in einen noch laufenden Durchgang, entfällt er.
type Scheduler struct {
	mu    sync.Mutex
	jobs  map[string]*jobState
	order []string
	rec   Recorder
	log   *slog.Logger
	ctx   context.Context
	wg    sync.WaitGroup
}

func New(rec Recorder, log *slog.Logger) *Scheduler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Scheduler{jobs: map[string]*jobState{}, rec: rec, log: log}
}

// Add meldet einen Job an. Nur vor Start.
func (s *Scheduler) Add(j Job) error {
	if j.Name == "" || j.Run == nil || j.Interval <= 0 {
		return fmt.Errorf("invalid job %q", j.Name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx != nil {
		return errors.New("scheduler already started")
	}
	if _, ok := s.jobs[j.Name]; ok {
		return ErrDuplicate
	}
	s.jobs[j.Name] = &jobState{job: j, status: Status{Name: j.Name, IntervalSec: int64(j.Interval / time.Second)}}
	s.order = append(s.order, j.Name)
	return nil
}

// Start startet die Takte aller Jobs. Der erste Lauf kommt nach dem ersten Intervall; wer
// sofort will, ruft RunNow. Endet ctx, laufen keine neuen Durchgänge mehr an, und die
// laufenden bekommen das Ende über ctx mit.
func (s *Scheduler) Start(ctx context.Context) {
	s.mu.Lock()
	s.ctx = ctx
	states := make([]*jobState, 0, len(s.order))
	for _, name := range s.order {
		states = append(states, s.jobs[name])
	}
	s.mu.Unlock()

	for _, st := range states {
		s.wg.Add(1)
		go func(st *jobState) {
			defer s.wg.Done()
			for {
				// Vor jedem Warten neu: so wirkt ein geändertes Intervall ab dem nächsten Takt.
				d := st.job.currentInterval()
				s.mu.Lock()
				st.status.IntervalSec = int64(d / time.Second)
				s.mu.Unlock()
				t := time.NewTimer(d)
				select {
				case <-ctx.Done():
					t.Stop()
					return
				case <-t.C:
					s.run(ctx, st)
				}
			}
		}(st)
	}
}

// RunNow startet einen Job außer der Reihe im Hintergrund.
func (s *Scheduler) RunNow(name string) error {
	s.mu.Lock()
	st, ok := s.jobs[name]
	ctx := s.ctx
	running := ok && st.status.Running
	s.mu.Unlock()
	switch {
	case !ok:
		return ErrUnknownJob
	case ctx == nil:
		return ErrNotStarted
	case running:
		return ErrRunning
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.run(ctx, st)
	}()
	return nil
}

// Wait wartet, bis alle Takte und Läufe beendet sind. Erst nach dem Ende von ctx sinnvoll.
func (s *Scheduler) Wait() { s.wg.Wait() }

// Status gibt den Stand aller Jobs in der Reihenfolge der Anmeldung zurück.
func (s *Scheduler) Status() []Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Status, 0, len(s.order))
	for _, name := range s.order {
		out = append(out, s.jobs[name].status)
	}
	return out
}

func (s *Scheduler) run(ctx context.Context, st *jobState) {
	s.mu.Lock()
	if st.status.Running {
		s.mu.Unlock()
		return
	}
	st.status.Running = true
	started := time.Now()
	st.status.LastStart = started
	s.mu.Unlock()

	msg, err := safeRun(ctx, st.job.Run)
	finished := time.Now()
	ok := err == nil
	if !ok {
		if msg == "" {
			msg = err.Error()
		} else {
			msg = msg + ": " + err.Error()
		}
		s.log.Warn("job failed", "job", st.job.Name, "error", err)
	}

	s.mu.Lock()
	st.status.Running = false
	st.status.LastOK = ok
	st.status.LastMessage = msg
	s.mu.Unlock()

	if s.rec != nil && !(st.job.Quiet && ok && msg == "") {
		// Eigener Kontext: auch ein Lauf, der am Programmende abgebrochen wurde, soll im
		// Verlauf stehen.
		recCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.rec.Record(recCtx, st.job.Name, started, finished, ok, msg); err != nil {
			s.log.Error("recording job run failed", "job", st.job.Name, "error", err)
		}
	}
}

// safeRun fängt eine Panik im Job ab. Ein fehlerhaftes Modul darf den Server nicht mitreißen.
func safeRun(ctx context.Context, f Func) (msg string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f(ctx)
}

// SQLRecorder schreibt die Läufe in die Tabelle job_runs.
type SQLRecorder struct{ DB *sql.DB }

func (r SQLRecorder) Record(ctx context.Context, job string, started, finished time.Time, ok bool, message string) error {
	_, err := r.DB.ExecContext(ctx, "INSERT INTO job_runs(job, started_at, finished_at, ok, message) VALUES(?, ?, ?, ?, ?)",
		job, started.Unix(), finished.Unix(), ok, message)
	return err
}
