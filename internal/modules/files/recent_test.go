package files

import (
	"context"
	"fmt"
	"path"
	"strings"
	"testing"
)

// putIndex legt einen Eintrag direkt im Index an, mit fester Änderungszeit für die Reihenfolge.
func (e *env) putIndex(area int64, p string, isDir bool, mtime int64) {
	e.t.Helper()
	parent := path.Dir(p)
	if parent == "." {
		parent = ""
	}
	_, err := e.db.Exec(`INSERT INTO files(area_id, path, parent, name, is_dir, size, mtime) VALUES(?, ?, ?, ?, ?, 10, ?)`,
		area, p, parent, path.Base(p), isDir, mtime)
	if err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) recentPaths(r resp) string {
	e.t.Helper()
	var hits []RecentHit
	r.json(e.t, &hits)
	var out []string
	for _, h := range hits {
		out = append(out, fmt.Sprintf("%s:%s", h.AreaName, h.Path))
	}
	return strings.Join(out, ",")
}

func TestRecentRightsOrderAndLimit(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	anna, ben := e.personal(e.anna), e.personal(e.ben)
	shared, _ := e.m.areas.CreateShared(ctx, "Familie")

	e.putIndex(anna.ID, "alt.txt", false, 100)
	e.putIndex(anna.ID, "neu.jpg", false, 300)
	e.putIndex(anna.ID, "Ordner", true, 400) // Ordner zählen nicht
	e.putIndex(anna.ID, ".ferrumnix/trash/1/weg.txt", false, 500)
	e.putIndex(anna.ID, "a/.ferrumnix/x.txt", false, 510)
	e.putIndex(ben.ID, "ben.txt", false, 600)
	e.putIndex(ben.ID, "Geteilt/ben2.txt", false, 650)
	e.putIndex(shared.ID, "familie.pdf", false, 200)
	e.putIndex(shared.ID, "geheim/x.pdf", false, 700)

	// Ben gibt Anna Leserecht auf einen Ordner: bleibt trotzdem draußen, die Kachel zeigt nur
	// eigene, gemeinsame und eingebundene Bereiche.
	if r := e.do(e.ben, "POST", "/acl", aclReq{Area: ben.ID, Path: "Geteilt", PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Read}); r.code != 200 {
		t.Fatalf("acl: %d %s", r.code, r.body)
	}
	// Im gemeinsamen Bereich darf Anna nur "familie.pdf" lesen.
	if r := e.do(e.admin, "POST", "/acl", aclReq{Area: shared.ID, Path: "familie.pdf", PrincipalType: PrincipalUser, PrincipalID: e.anna.ID, Level: Read}); r.code != 200 {
		t.Fatalf("acl shared: %d %s", r.code, r.body)
	}

	r := e.do(e.anna, "GET", "/recent", nil)
	if r.code != 200 {
		t.Fatalf("recent: %d %s", r.code, r.body)
	}
	want := "anna:neu.jpg,Familie:familie.pdf,anna:alt.txt"
	if got := e.recentPaths(r); !strings.HasSuffix(got, want) || strings.Count(got, ",") != 2 {
		t.Fatalf("recent = %q, want names ending in %q", got, want)
	}
	var hits []RecentHit
	r.json(t, &hits)
	if hits[0].Kind != "image" || hits[1].Kind != "document" || hits[2].Kind != "document" || hits[0].Modified != 300 || hits[0].AreaID != anna.ID {
		t.Fatalf("fields: %+v", hits)
	}

	if got := e.recentPaths(e.do(e.anna, "GET", "/recent?limit=1", nil)); strings.Count(got, ",") != 0 || !strings.HasSuffix(got, "neu.jpg") {
		t.Fatalf("limit 1: %q", got)
	}

	// Der Administrator sieht gemeinsame Bereiche ganz, aber keine fremden persönlichen.
	got := e.recentPaths(e.do(e.admin, "GET", "/recent", nil))
	if !strings.Contains(got, "geheim/x.pdf") || strings.Contains(got, "ben") || strings.Contains(got, "neu.jpg") {
		t.Fatalf("admin: %q", got)
	}
}

func TestRecentLimitBounds(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)
	for i := 0; i < 60; i++ {
		e.putIndex(a.ID, fmt.Sprintf("f%02d.txt", i), false, int64(i))
	}
	count := func(q string) int {
		var hits []RecentHit
		e.do(e.anna, "GET", "/recent"+q, nil).json(t, &hits)
		return len(hits)
	}
	if n := count(""); n != 10 {
		t.Fatalf("default limit: %d", n)
	}
	if n := count("?limit=500"); n != 50 {
		t.Fatalf("max limit: %d", n)
	}
	if n := count("?limit=-3"); n != 10 {
		t.Fatalf("negative limit: %d", n)
	}
}

func TestVolumes(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	dir := t.TempDir()
	if _, err := e.m.areas.CreateMount(ctx, "NAS", dir); err != nil {
		t.Fatal(err)
	}
	e.m.areas.CreateShared(ctx, "Familie")
	vols, err := e.m.Volumes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(vols) != 2 || vols[0].AreaID != 0 || vols[0].Name != "" || vols[1].Name != "NAS" || vols[1].Dir != dir {
		t.Fatalf("volumes: %+v", vols)
	}
}
