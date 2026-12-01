package mail

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
)

// putAt legt eine Mail mit fester Ankunftszeit (INTERNALDATE) ab.
func (e *env) putAt(folder string, at time.Time, raw string, seen bool) {
	e.t.Helper()
	c := e.client()
	defer c.Close()
	c.Create(folder, nil).Wait()
	raw = strings.ReplaceAll(raw, "\n", "\r\n")
	opts := &imap.AppendOptions{Time: at}
	if seen {
		opts.Flags = []imap.Flag{imap.FlagSeen}
	}
	cmd := c.Append(folder, int64(len(raw)), opts)
	cmd.Write([]byte(raw))
	cmd.Close()
	if _, err := cmd.Wait(); err != nil {
		e.t.Fatal(err)
	}
}

// Mit since zählt /unread zusätzlich die ungelesenen, die danach ankamen; gelesene und ältere
// zählen dort nicht.
func TestUnreadFreshSince(t *testing.T) {
	e := newEnv(t)
	visit := time.Date(2026, 11, 30, 18, 30, 0, 0, time.UTC)
	e.putAt("INBOX", visit.Add(-48*time.Hour), mailText(1, "Alt"), false)
	e.putAt("INBOX", visit.Add(-time.Hour), mailText(2, "Vorher am selben Tag"), false)
	e.putAt("INBOX", visit.Add(time.Hour), mailText(3, "Neu"), false)
	e.putAt("INBOX", visit.Add(2*time.Hour), mailText(4, "Neu, gelesen"), true)
	e.putAt("INBOX", visit.Add(26*time.Hour), mailText(5, "Neu am Folgetag"), false)

	var un unreadResult
	r := e.do(1, "GET", fmt.Sprintf("/unread?since=%d", visit.Unix()), nil)
	if r.code != 200 {
		t.Fatalf("unread: %d %s", r.code, r.body)
	}
	r.decode(t, &un)
	if un.Total != 4 || un.Fresh != 2 || len(un.Accounts) != 1 || un.Accounts[0].Fresh != 2 {
		t.Fatalf("unread = %+v", un)
	}
	// Anderes since: neu gefragt, nicht aus dem Zwischenspeicher.
	e.do(1, "GET", fmt.Sprintf("/unread?since=%d", visit.Add(25*time.Hour).Unix()), nil).decode(t, &un)
	if un.Fresh != 1 {
		t.Fatalf("later since = %+v", un)
	}
	// Ohne since wie bisher.
	un = unreadResult{}
	e.do(1, "GET", "/unread", nil).decode(t, &un)
	if un.Total != 4 || un.Fresh != 0 {
		t.Fatalf("without since = %+v", un)
	}
	if r := e.do(1, "GET", "/unread?since=-5", nil); r.code != 400 {
		t.Fatalf("bad since: %d", r.code)
	}
}
