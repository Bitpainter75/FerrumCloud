package files

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// startedOp liest die Antwort 202 eines Starts im Hintergrund.
func startedOp(t *testing.T, r resp) Op {
	t.Helper()
	if r.code != 202 {
		t.Fatalf("want 202, got %d: %s", r.code, r.body)
	}
	var out struct {
		Op Op `json:"op"`
	}
	r.json(t, &out)
	if out.Op.ID == 0 {
		t.Fatalf("no op in %s", r.body)
	}
	return out.Op
}

// waitOp fragt den Stand ab, bis die Aktion beendet ist.
func waitOp(t *testing.T, e *env, u auth.User, id int64) Op {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		var op Op
		r := e.do(u, "GET", fmt.Sprintf("/ops/%d", id), nil)
		if r.code != 200 {
			t.Fatalf("get op: %d %s", r.code, r.body)
		}
		r.json(t, &op)
		if op.FinishedAt > 0 {
			return op
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("op did not finish")
	return Op{}
}

func TestOpCopyAcrossAreasCountsFilesAndBytes(t *testing.T) {
	e := newEnv(t)
	e.m.opWait = -1 // immer 202, damit der Ablauf über /ops geprüft wird
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Fotos", "1.jpg", "12345")
	e.upload(e.anna, a.ID, "Fotos/Sub", "2.jpg", "123")
	e.upload(e.anna, a.ID, "", "c.txt", "xy")
	shared, _ := e.m.areas.CreateShared(context.Background(), "Familie")
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Write})

	op := startedOp(t, e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Fotos", "c.txt"}, ToArea: shared.ID, Copy: true, Background: true}))
	if op.Kind != "copy" || op.Unit != opUnitFiles {
		t.Fatalf("op: %+v", op)
	}
	op = waitOp(t, e, e.anna, op.ID)
	if op.Status != opStatusDone || op.Total != 3 || op.Done != 3 || op.TotalBytes != 10 || op.Bytes != 10 {
		t.Fatalf("finished op: %+v", op)
	}
	if op.Result == nil || op.Result.Done != 2 || len(op.Result.Errors) != 0 {
		t.Fatalf("result: %+v", op.Result)
	}
	if _, entries := e.list(e.anna, shared.ID, "Fotos/Sub"); names(entries) != "2.jpg" {
		t.Fatalf("copied: %s", names(entries))
	}
	// Die Liste nennt die Aktion; andere Konten sehen sie nicht und können sie nicht abbrechen.
	var mine []Op
	e.do(e.anna, "GET", "/ops", nil).json(t, &mine)
	if len(mine) != 1 || mine[0].ID != op.ID {
		t.Fatalf("anna's ops: %+v", mine)
	}
	var others []Op
	e.do(e.ben, "GET", "/ops", nil).json(t, &others)
	if len(others) != 0 {
		t.Fatalf("ben sees ops: %+v", others)
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/ops/%d", op.ID), nil); r.code != 404 {
		t.Fatalf("ben reads op: %d", r.code)
	}
	if r := e.do(e.ben, "POST", fmt.Sprintf("/ops/%d/cancel", op.ID), nil); r.code != 404 {
		t.Fatalf("ben cancels op: %d", r.code)
	}
}

func TestOpFastAnswersWithResult(t *testing.T) {
	e := newEnv(t)
	e.m.opWait = 5 * time.Second
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "a.txt", "A")
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Neu"})
	r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"a.txt"}, ToArea: a.ID, ToPath: "Neu", Background: true})
	var res opResult
	r.json(t, &res)
	if r.code != 200 || res.Done != 1 {
		t.Fatalf("fast op: %d %s", r.code, r.body)
	}
}

// Abbrechen mitten im Verschieben zwischen Bereichen: fertige Einträge bleiben samt Rechten am
// Ziel, der angefangene wird zurückgenommen und bleibt an der Quelle.
func TestOpCancelMoveAcrossAreasKeepsSource(t *testing.T) {
	e := newEnv(t)
	e.m.opWait = -1
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "A", "1.txt", "eins")
	e.upload(e.anna, a.ID, "A", "2.txt", "zwei")
	e.upload(e.anna, a.ID, "B", "1.txt", "eins")
	e.upload(e.anna, a.ID, "B", "2.txt", "zwei")
	e.upload(e.anna, a.ID, "B", "3.txt", "drei")
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "A", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	shared, _ := e.m.areas.CreateShared(context.Background(), "Familie")
	e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Manage})

	reached := make(chan struct{})
	release := make(chan struct{})
	var mu sync.Mutex
	steps := 0
	e.m.opStep = func() {
		mu.Lock()
		steps++
		n := steps
		mu.Unlock()
		if n == 3 { // A ganz, von B die erste Datei
			close(reached)
			<-release
		}
	}
	op := startedOp(t, e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"A", "B"}, ToArea: shared.ID, Background: true}))
	<-reached
	if r := e.do(e.anna, "POST", fmt.Sprintf("/ops/%d/cancel", op.ID), nil); r.code != 200 {
		t.Fatalf("cancel: %d", r.code)
	}
	close(release)
	op = waitOp(t, e, e.anna, op.ID)
	if op.Status != opStatusCancel || op.Result == nil || op.Result.Done != 1 || len(op.Result.Errors) != 0 {
		t.Fatalf("cancelled op: %+v %+v", op, op.Result)
	}
	if _, entries := e.list(e.anna, shared.ID, ""); names(entries) != "A" {
		t.Fatalf("target: %s", names(entries))
	}
	if _, entries := e.list(e.anna, a.ID, "B"); names(entries) != "1.txt,2.txt,3.txt" {
		t.Fatalf("source B: %s", names(entries))
	}
	if _, entries := e.list(e.anna, a.ID, ""); names(entries) != "B" {
		t.Fatalf("source root: %s", names(entries))
	}
	// Das Recht an A ist mitgewandert.
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM acl WHERE area_id = ? AND path = 'A' AND principal_type = 'user' AND principal_id = ?", shared.ID, e.ben.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("acl not moved: %d", n)
	}
}

// Abbrechen beim Kopieren nimmt den angefangenen Eintrag ganz zurück.
func TestOpCancelCopyRemovesPartialTarget(t *testing.T) {
	e := newEnv(t)
	e.m.opWait = -1
	a := e.personal(e.anna)
	for i := range 5 {
		e.upload(e.anna, a.ID, "Gross", fmt.Sprintf("%d.txt", i), strings.Repeat("x", 100))
	}
	reached := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	e.m.opStep = func() {
		once.Do(func() {
			close(reached)
			<-release
		})
	}
	op := startedOp(t, e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"Gross"}, ToArea: a.ID, ToPath: "", Copy: true, Background: true}))
	<-reached
	e.do(e.anna, "POST", fmt.Sprintf("/ops/%d/cancel", op.ID), nil)
	close(release)
	op = waitOp(t, e, e.anna, op.ID)
	if op.Status != opStatusCancel || op.Result.Done != 0 || op.Total != 5 {
		t.Fatalf("op: %+v %+v", op, op.Result)
	}
	if _, entries := e.list(e.anna, a.ID, ""); names(entries) != "Gross" {
		t.Fatalf("partial copy left: %s", names(entries))
	}
}

func TestOpDeleteAndEmptyTrash(t *testing.T) {
	e := newEnv(t)
	e.m.opWait = -1
	a := e.personal(e.anna)
	var paths []string
	for i := range 4 {
		name := fmt.Sprintf("%d.txt", i)
		e.upload(e.anna, a.ID, "", name, "x")
		paths = append(paths, name)
	}
	paths = append(paths, "fehlt.txt")
	op := startedOp(t, e.do(e.anna, "POST", "/delete", deleteReq{Area: a.ID, Paths: paths, Background: true}))
	op = waitOp(t, e, e.anna, op.ID)
	if op.Kind != "delete" || op.Total != 5 || op.Done != 5 || op.Result.Done != 4 || len(op.Result.Errors) != 1 {
		t.Fatalf("delete op: %+v %+v", op, op.Result)
	}
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 4 {
		t.Fatalf("trash: %d", len(items))
	}
	ids := []int64{}
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	// Fremde Einträge gibt es für ben nicht.
	op = startedOp(t, e.do(e.ben, "POST", "/trash/delete", trashDeleteReq{IDs: ids[:1], Background: true}))
	op = waitOp(t, e, e.ben, op.ID)
	if op.Result.Done != 0 || len(op.Result.Errors) != 1 || op.Result.Errors[0].Error != "not_found" {
		t.Fatalf("ben empties anna's trash: %+v", op.Result)
	}
	op = startedOp(t, e.do(e.anna, "POST", "/trash/delete", trashDeleteReq{IDs: ids, Background: true}))
	op = waitOp(t, e, e.anna, op.ID)
	if op.Kind != "trashDelete" || op.Result.Done != 4 || op.Done != 4 {
		t.Fatalf("empty trash: %+v %+v", op, op.Result)
	}
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 0 {
		t.Fatalf("trash not empty: %d", len(items))
	}
	if r := e.do(e.anna, "POST", "/trash/delete", trashDeleteReq{}); r.code != 400 {
		t.Fatalf("empty ids: %d", r.code)
	}
}

// Umbenennen innerhalb eines Bereichs zählt Einträge; Rechte ziehen mit.
func TestOpMoveSameAreaCountsItems(t *testing.T) {
	e := newEnv(t)
	e.m.opWait = -1
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "X", "a.txt", "A")
	e.upload(e.anna, a.ID, "Y", "b.txt", "B")
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Ziel"})
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "X", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	op := startedOp(t, e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"X", "Y"}, ToArea: a.ID, ToPath: "Ziel", Background: true}))
	if op.Unit != opUnitItems || op.Total != 2 {
		t.Fatalf("op: %+v", op)
	}
	op = waitOp(t, e, e.anna, op.ID)
	if op.Done != 2 || op.Result.Done != 2 {
		t.Fatalf("op: %+v %+v", op, op.Result)
	}
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM acl WHERE area_id = ? AND path = 'Ziel/X'", a.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("acl not moved")
	}
}

func TestOpLimitPerAccount(t *testing.T) {
	e := newEnv(t)
	e.m.opWait = -1
	a := e.personal(e.anna)
	for i := range maxOpsPerUser + 1 {
		e.upload(e.anna, a.ID, fmt.Sprintf("D%d", i), "a.txt", "A")
	}
	release := make(chan struct{})
	e.m.opStep = func() { <-release }
	var ids []int64
	for i := range maxOpsPerUser {
		op := startedOp(t, e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{fmt.Sprintf("D%d", i)}, ToArea: a.ID, Copy: true, Background: true}))
		ids = append(ids, op.ID)
	}
	r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"D3"}, ToArea: a.ID, Copy: true, Background: true})
	if r.code != 429 || r.errCode() != "too_many_operations" {
		t.Fatalf("fourth op: %d %s", r.code, r.body)
	}
	// Ohne background läuft es wie bisher.
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Z"})
	if r := e.do(e.anna, "POST", "/move", moveReq{Area: a.ID, Paths: []string{"D3"}, ToArea: a.ID, ToPath: "Z"}); r.code != 200 {
		t.Fatalf("sync move: %d", r.code)
	}
	close(release)
	for _, id := range ids {
		waitOp(t, e, e.anna, id)
	}
	e.m.WaitOps()
}
