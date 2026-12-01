package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Prüfen der Sicherungen: borg check je Repository (geplant nach einer Sicherung oder von Hand)
// und eine Probe-Wiederherstellung je Plan. Beide laufen als eigene Läufe mit Protokoll wie
// Sicherungen; ein Fehler meldet sich über den Hinweis backup_failed.

// Grenzen der Probe-Wiederherstellung: bevorzugt eine Datei bis 10 MB, sonst die kleinste bis
// 50 MB (die Ausgabe von borg extract --stdout wird im Speicher gezählt).
const (
	testRestorePreferred = 10 << 20
	testRestoreMax       = 50 << 20
)

// planLastCheck ist der Beginn der letzten Prüfung eines Plans, 0 wenn es keine gab.
func (m *Module) planLastCheck(ctx context.Context, planID int64) int64 {
	var last int64
	m.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(started_at), 0) FROM backup_runs WHERE plan_id = ? AND kind = ?",
		planID, kindCheck).Scan(&last)
	return last
}

// checkDue sagt, ob nach einer geplanten Sicherung die Prüfung fällig ist. Zwölf Stunden
// Spielraum, damit eine tägliche Sicherung, die etwas früher fertig wird als beim letzten Mal,
// die Prüfung nicht um einen Tag verschiebt.
func (m *Module) checkDue(ctx context.Context, p Plan) bool {
	check := p.Schedule.Check
	if check == "" {
		check = "monthly"
	}
	days := checkIntervals[check]
	if days < 0 {
		return true
	}
	if days == 0 {
		return false
	}
	last := m.planLastCheck(ctx, p.ID)
	return m.now().Unix()-last >= int64(days)*86400-12*3600
}

// planRepos sind die Repositorys eines Plans samt dem Ordnernamen für den Archivnamen: im
// Modus single das eine, im Modus perFolder alle, die zum Plan gehören.
func (m *Module) planRepos(ctx context.Context, p Plan) ([]Repository, error) {
	if p.Mode == "single" {
		repo, err := m.getRepo(ctx, p.RepositoryID)
		if err != nil {
			return nil, err
		}
		return []Repository{repo}, nil
	}
	all, err := m.listRepos(ctx)
	if err != nil {
		return nil, err
	}
	var out []Repository
	for _, r := range all {
		if r.PlanID == p.ID {
			out = append(out, r)
		}
	}
	return out, nil
}

// folderOf ist der Ordnername eines Repositorys für den Archivnamen ({folder}).
func folderOf(p Plan, r Repository) string {
	if p.Mode == "single" {
		return p.Name
	}
	return r.Name
}

// startSideRun startet einen Lauf, der kein Sichern ist (Prüfung, Probe-Wiederherstellung).
// Mit planID > 0 gilt dieselbe Sperre wie für Sicherungen des Plans: nie beides zugleich.
func (m *Module) startSideRun(kind string, planID int64, repos []Repository, title string,
	exec func(ctx context.Context, lr *liveRun, r Repository) (string, string)) (int64, error) {
	if len(repos) == 0 {
		return 0, apiError{status: 409, code: "no_repositories"}
	}
	if planID > 0 {
		m.mu.Lock()
		if _, busy := m.planRuns[planID]; busy {
			m.mu.Unlock()
			return 0, errRunning
		}
		m.planRuns[planID] = 0
		m.mu.Unlock()
	}
	first := repos[0]
	lr, rctx, err := m.newRun(context.Background(), kind, planID, first.ID, first.Name)
	if err != nil {
		if planID > 0 {
			m.mu.Lock()
			delete(m.planRuns, planID)
			m.mu.Unlock()
		}
		return 0, err
	}
	id := lr.snapshot().ID
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		status, message := m.execSide(rctx, lr, repos, exec)
		if rctx.Err() != nil && status != statusOK {
			status, message = statusFailed, "cancelled"
			m.logLine(lr, "error", "run cancelled")
		}
		m.finishRun(lr, status, message, title)
	}()
	return id, nil
}

func (m *Module) execSide(ctx context.Context, lr *liveRun, repos []Repository,
	exec func(ctx context.Context, lr *liveRun, r Repository) (string, string)) (string, string) {
	release, err := m.acquireSlot(ctx)
	if err != nil {
		return statusFailed, "cancelled"
	}
	defer release()
	var failed, warned []string
	last := ""
	for _, r := range repos {
		if ctx.Err() != nil {
			return statusFailed, "cancelled"
		}
		lr.set(func(x *Run) { x.Repository, x.RepositoryID, x.Step, x.Progress = r.Name, r.ID, stepLock, Progress{} })
		m.saveProgress(lr, true)
		st, msg := exec(ctx, lr, r)
		last = r.Name + ": " + msg
		m.logLine(lr, levelFor(st), last)
		switch st {
		case statusFailed:
			failed = append(failed, r.Name+": "+msg)
		case statusWarning:
			warned = append(warned, r.Name+": "+msg)
		}
	}
	switch {
	case len(failed) > 0:
		return statusFailed, summarize(failed, len(repos))
	case len(warned) > 0:
		return statusWarning, summarize(warned, len(repos))
	}
	if len(repos) == 1 {
		return statusOK, last
	}
	return statusOK, fmt.Sprintf("%d repositories ok", len(repos))
}

// startPlanCheck prüft alle Repositorys eines Plans mit borg check.
func (m *Module) startPlanCheck(planID int64, full bool) (int64, error) {
	ctx := context.Background()
	p, err := m.getPlan(ctx, planID)
	if err != nil {
		return 0, err
	}
	repos, err := m.planRepos(ctx, p)
	if err != nil {
		return 0, err
	}
	return m.startSideRun(kindCheck, p.ID, repos, p.Name, func(ctx context.Context, lr *liveRun, r Repository) (string, string) {
		return m.execCheck(ctx, lr, r, full)
	})
}

// startRepoCheck prüft ein einzelnes Repository von Hand.
func (m *Module) startRepoCheck(repoID int64, full bool) (int64, error) {
	repo, err := m.getRepo(context.Background(), repoID)
	if err != nil {
		return 0, err
	}
	return m.startSideRun(kindCheck, 0, []Repository{repo}, repo.Name, func(ctx context.Context, lr *liveRun, r Repository) (string, string) {
		return m.execCheck(ctx, lr, r, full)
	})
}

// execCheck führt borg check aus. Ohne full prüft Borg Repository und Archive (Metadaten), mit
// full zusätzlich alle Daten (--verify-data); das liest jedes Stück und dauert bei einer Storage
// Box lange.
func (m *Module) execCheck(ctx context.Context, lr *liveRun, r Repository, full bool) (string, string) {
	unlock, err := m.lockRepo(ctx, r.URL)
	if err != nil {
		return statusFailed, "cancelled"
	}
	defer unlock()
	acc, err := m.repoAccess(ctx, r.ID)
	if err != nil {
		return statusFailed, err.Error()
	}
	m.breakLock(ctx, lr, acc)
	lr.set(func(x *Run) { x.Step = stepCheck })
	m.saveProgress(lr, true)
	args := []string{"check", "--log-json"}
	if full {
		args = append(args, "--verify-data")
	}
	args = append(args, acc.url)
	m.logLine(lr, "info", "borg "+strings.Join(args[:len(args)-1], " "))
	res, err := m.borg(ctx, acc, m.logOpts(lr), args...)
	if err != nil {
		return statusFailed, errText(err)
	}
	switch {
	case res.rc >= 2:
		return statusFailed, "check: " + res.message()
	case res.rc == 1:
		msg := "check finished with warnings"
		if res.lastError != "" {
			msg = res.lastError
		}
		return statusWarning, msg
	}
	return statusOK, "check ok"
}

// startTestRestore holt je Repository eines Plans eine zufällige kleine Datei aus dem neuesten
// Archiv und vergleicht ihre Größe mit dem Eintrag im Archiv. Geschrieben wird nichts: Borg gibt
// die Datei auf stdout aus und prüft dabei die Prüfsummen jedes Stücks.
func (m *Module) startTestRestore(planID int64) (int64, error) {
	ctx := context.Background()
	p, err := m.getPlan(ctx, planID)
	if err != nil {
		return 0, err
	}
	repos, err := m.planRepos(ctx, p)
	if err != nil {
		return 0, err
	}
	return m.startSideRun(kindTestRestore, p.ID, repos, p.Name, func(ctx context.Context, lr *liveRun, r Repository) (string, string) {
		return m.execTestRestore(ctx, lr, p, r)
	})
}

type archiveFile struct {
	path string
	size int64
}

func (m *Module) execTestRestore(ctx context.Context, lr *liveRun, p Plan, r Repository) (string, string) {
	unlock, err := m.lockRepo(ctx, r.URL)
	if err != nil {
		return statusFailed, "cancelled"
	}
	defer unlock()
	acc, err := m.repoAccess(ctx, r.ID)
	if err != nil {
		return statusFailed, err.Error()
	}
	lr.set(func(x *Run) { x.Step = stepVerify })
	m.saveProgress(lr, true)
	lopt := m.logOpts(lr)

	glob := archiveGlob(p.ArchiveTemplate, folderOf(p, r), p.Name)
	list, err := m.borg(ctx, acc, lopt, "list", "--log-json", "--json", "--glob-archives", glob, "--last", "1", acc.url)
	if err != nil {
		return statusFailed, errText(err)
	}
	if list.rc >= 2 {
		return statusFailed, "list: " + list.message()
	}
	archives := parseArchiveList(list.stdout)
	if len(archives) == 0 {
		return statusFailed, "no archive"
	}
	archive := archives[len(archives)-1].Name

	// Kandidaten zufällig wählen, ohne die Liste zu sammeln (Reservoir mit einem Platz):
	// bevorzugt Dateien bis 10 MB, sonst die kleinste bis 50 MB.
	var pick, smallest *archiveFile
	seen := 0
	opt := lopt
	opt.timeout = 2 * time.Hour
	opt.onStdout = func(line []byte) {
		var it struct {
			Type string `json:"type"`
			Path string `json:"path"`
			Size int64  `json:"size"`
		}
		if json.Unmarshal(line, &it) != nil || it.Type != "-" || it.Size <= 0 {
			return
		}
		if it.Size <= testRestorePreferred {
			seen++
			if m.randIntN(seen) == 0 {
				pick = &archiveFile{it.Path, it.Size}
			}
		} else if it.Size <= testRestoreMax && (smallest == nil || it.Size < smallest.size) {
			smallest = &archiveFile{it.Path, it.Size}
		}
	}
	res, err := m.borg(ctx, acc, opt, "list", "--log-json", "--json-lines", acc.url+"::"+archive)
	if err != nil {
		return statusFailed, errText(err)
	}
	if res.rc >= 2 {
		return statusFailed, "list: " + res.message()
	}
	if pick == nil {
		pick = smallest
	}
	if pick == nil {
		return statusWarning, "no suitable file in " + archive
	}
	m.logLine(lr, "info", fmt.Sprintf("test restore %s from %s (%d bytes)", pick.path, archive, pick.size))
	ext, err := m.borg(ctx, acc, borgOpts{onLog: lopt.onLog, timeout: time.Hour}, "extract", "--log-json", "--stdout",
		acc.url+"::"+archive, "pp:"+pick.path)
	if err != nil {
		return statusFailed, errText(err)
	}
	if ext.rc >= 2 {
		return statusFailed, "extract: " + ext.message()
	}
	if got := int64(len(ext.stdout)); got != pick.size {
		return statusFailed, fmt.Sprintf("size mismatch for %s: %d bytes restored, %d expected", pick.path, got, pick.size)
	}
	return statusOK, fmt.Sprintf("restored %s (%d bytes) from %s", pick.path, pick.size, archive)
}
