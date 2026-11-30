package system

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/jobs"
)

type fakeJobs struct {
	started []string
	err     error
}

func (f *fakeJobs) Status() []jobs.Status { return []jobs.Status{{Name: "a"}} }
func (f *fakeJobs) RunNow(name string) error {
	f.started = append(f.started, name)
	return f.err
}

func do(h http.Handler, method, path string, user *auth.User) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if user != nil {
		req = req.WithContext(auth.WithUser(req.Context(), *user))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSystemRoutes(t *testing.T) {
	fj := &fakeJobs{}
	h := New(fj, "1.2.3").Routes()
	admin := &auth.User{ID: 1, IsAdmin: true}

	rec := do(h, "GET", "/info", admin)
	var info map[string]string
	json.NewDecoder(rec.Body).Decode(&info)
	if rec.Code != 200 || info["version"] != "1.2.3" {
		t.Fatalf("info: %d %v", rec.Code, info)
	}

	rec = do(h, "GET", "/jobs", admin)
	var st []jobs.Status
	json.NewDecoder(rec.Body).Decode(&st)
	if rec.Code != 200 || len(st) != 1 || st[0].Name != "a" {
		t.Fatalf("jobs: %d %v", rec.Code, st)
	}

	if rec = do(h, "POST", "/jobs/a/run", admin); rec.Code != http.StatusAccepted || len(fj.started) != 1 || fj.started[0] != "a" {
		t.Fatalf("run: %d %v", rec.Code, fj.started)
	}
	if rec = do(h, "POST", "/jobs/a/run", &auth.User{ID: 2}); rec.Code != http.StatusForbidden {
		t.Fatalf("non-admin run: %d", rec.Code)
	}

	fj.err = jobs.ErrUnknownJob
	if rec = do(h, "POST", "/jobs/x/run", admin); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown job: %d", rec.Code)
	}
	fj.err = jobs.ErrRunning
	if rec = do(h, "POST", "/jobs/a/run", admin); rec.Code != http.StatusConflict {
		t.Fatalf("running job: %d", rec.Code)
	}
}
