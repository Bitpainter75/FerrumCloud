package modules

import (
	"net/http"
	"testing"
)

type fakeModule struct{ info Info }

func (f fakeModule) Info() Info           { return f.info }
func (f fakeModule) Routes() http.Handler { return http.NotFoundHandler() }

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if err := r.Add(fakeModule{Info{ID: "files", Name: "Files"}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Add(fakeModule{Info{ID: "containers", Name: "Containers", AdminOnly: true}}); err != nil {
		t.Fatal(err)
	}
	if err := r.Add(fakeModule{Info{ID: "files"}}); err == nil {
		t.Fatal("duplicate id accepted")
	}
	for _, bad := range []string{"", "Files", "1files", "files/x", "a-very-long-module-identifier-over-32"} {
		if err := r.Add(fakeModule{Info{ID: bad}}); err == nil {
			t.Fatalf("invalid id %q accepted", bad)
		}
	}

	if got := r.VisibleTo(true); len(got) != 2 || got[0].ID != "files" || got[1].ID != "containers" {
		t.Fatalf("admin sees %+v", got)
	}
	if got := r.VisibleTo(false); len(got) != 1 || got[0].ID != "files" {
		t.Fatalf("user sees %+v", got)
	}
	if len(r.All()) != 2 {
		t.Fatal("All() incomplete")
	}
}
