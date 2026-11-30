package mail

import "testing"

// TestLatest: die neuesten Mails des Posteingangs, neueste zuerst, mit Postfach; fremde Konten
// sehen nichts.
func TestLatest(t *testing.T) {
	e := newEnv(t)
	e.put("INBOX", mailText(1, "Eins"), mailText(3, "Drei"), mailText(2, "Zwei"))
	var out struct {
		Items  []latestItem `json:"items"`
		Failed []int64      `json:"failed"`
	}
	r := e.do(1, "GET", "/latest?limit=2", nil)
	if r.code != 200 {
		t.Fatalf("latest: %d %s", r.code, r.body)
	}
	r.decode(t, &out)
	if len(out.Items) != 2 || out.Items[0].Subject != "Drei" || out.Items[1].Subject != "Zwei" || out.Items[0].Account != 10 || len(out.Failed) != 0 {
		t.Fatalf("latest = %+v", out)
	}
	e.do(2, "GET", "/latest", nil).decode(t, &out)
	if len(out.Items) != 0 {
		t.Fatalf("foreign = %+v", out.Items)
	}
	if r := e.do(1, "GET", "/latest?limit=99", nil); r.code != 400 {
		t.Fatalf("limit: %d", r.code)
	}
}
