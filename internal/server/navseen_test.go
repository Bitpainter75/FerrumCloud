package server

import "testing"

func TestNavSeenRoutes(t *testing.T) {
	e := newEnv(t)
	if st, _ := e.call("GET", "/api/me/nav-seen", nil); st != 401 {
		t.Fatalf("anonymous: %d", st)
	}
	e.setupAdminWithTOTP()

	st, body := e.call("GET", "/api/me/nav-seen", nil)
	if st != 200 {
		t.Fatalf("get: %d", st)
	}
	for _, sec := range []string{"docs", "mail", "watch"} {
		if v, ok := body[sec].(float64); !ok || v <= 0 {
			t.Fatalf("%s missing: %v", sec, body)
		}
	}
	st, after := e.call("POST", "/api/me/nav-seen", map[string]string{"section": "watch"})
	if st != 200 || after["watch"].(float64) < body["watch"].(float64) || after["docs"] != body["docs"] {
		t.Fatalf("post: %d %v", st, after)
	}
	if st, body := e.call("POST", "/api/me/nav-seen", map[string]string{"section": "files"}); st != 400 || body["error"] != "invalid_section" {
		t.Fatalf("unknown section: %d %v", st, body)
	}
	if st, _ := e.raw("POST", "/api/me/nav-seen", map[string]string{"section": "mail"}, false); st != 403 {
		t.Fatalf("without csrf: %d", st)
	}
}
