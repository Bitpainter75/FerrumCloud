package deploy

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func (re *remoteEnv) startOp(ref, kind string, body map[string]any) int64 {
	re.t.Helper()
	body["background"] = true
	r := re.do(re.admin, "POST", "/remote/"+ref+"/"+kind, body)
	if r.code != 202 {
		re.t.Fatalf("%s: %d %s", kind, r.code, r.body)
	}
	var out struct{ ID int64 }
	r.json(re.t, &out)
	return out.ID
}

func TestRemoteDeleteAndMoveInBackground(t *testing.T) {
	re := newRemoteEnv(t)
	c := re.createConn(nil)
	ref := "c" + strconv.FormatInt(c.ID, 10)
	for i := range 5 {
		re.write(re.remote, fmt.Sprintf("alt/sub/%d.txt", i), "x")
	}
	re.write(re.remote, "alt/a.txt", "a")
	re.write(re.remote, "b.txt", "b")
	re.write(re.remote, "c.txt", "c")
	os.MkdirAll(filepath.Join(re.remote, "ziel"), 0o755)

	tr := re.waitTransfer(re.startOp(ref, "delete", map[string]any{"paths": []string{re.remote + "/alt", re.remote + "/fehlt"}}))
	if tr.Direction != dirDelete || tr.TotalFiles != 6 || tr.Files != 6 || len(tr.Errors) != 1 || tr.Status != statusWarning {
		t.Fatalf("delete: %+v", tr)
	}
	if _, err := os.Stat(filepath.Join(re.remote, "alt")); err == nil {
		t.Fatal("folder not deleted")
	}

	tr = re.waitTransfer(re.startOp(ref, "move", map[string]any{"paths": []string{re.remote + "/b.txt", re.remote + "/c.txt", re.remote + "/ziel"}, "to": re.remote + "/ziel"}))
	if tr.Direction != dirRemoteMove || tr.TotalFiles != 3 || tr.Files != 3 || len(tr.Errors) != 1 || tr.Errors[0].Error != "invalid_target" {
		t.Fatalf("move: %+v", tr)
	}
	if readFile(t, filepath.Join(re.remote, "ziel", "c.txt")) != "c" {
		t.Fatal("moved content")
	}
	// Ungültige Pfade werden schon beim Start abgewiesen.
	if r := re.do(re.admin, "POST", "/remote/"+ref+"/delete", map[string]any{"paths": []string{"/"}, "background": true}); r.code != 400 {
		t.Fatalf("delete root: %d", r.code)
	}
}

// Übertragungen sieht und bricht nur ab, wer sie gestartet hat.
func TestTransferOnlyForOwner(t *testing.T) {
	re := newRemoteEnv(t)
	c := re.createConn(nil)
	ref := "c" + strconv.FormatInt(c.ID, 10)
	re.write(re.remote, "x.txt", "x")
	id := re.startOp(ref, "delete", map[string]any{"paths": []string{re.remote + "/x.txt"}})
	re.waitTransfer(id)
	other := re.admin
	other.ID++
	if r := re.do(other, "GET", "/transfers/"+strconv.FormatInt(id, 10), nil); r.code != 404 {
		t.Fatalf("other account reads transfer: %d", r.code)
	}
	if r := re.do(other, "POST", "/transfers/"+strconv.FormatInt(id, 10)+"/cancel", nil); r.code != 404 {
		t.Fatalf("other account cancels transfer: %d", r.code)
	}
}
