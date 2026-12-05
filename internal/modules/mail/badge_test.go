package mail

import (
	"context"
	"testing"
)

// Die Zahl am App-Symbol kommt nur aus zwischengespeicherten Ständen: STATUS der letzten Abfrage
// von /unread, solange keine Änderung gemeldet wurde, sonst die abgeglichenen Kopfdaten.
func TestCachedUnread(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.put("INBOX", mailText(1, "Eins"), mailText(2, "Zwei"), mailText(3, "Drei"))

	// Nichts bekannt: keine Zahl.
	if _, ok := e.m.CachedUnread(ctx, 1); ok {
		t.Fatal("unknown state gives a number")
	}
	// Konto ohne Postfach: 0.
	if n, ok := e.m.CachedUnread(ctx, 2); !ok || n != 0 {
		t.Fatalf("no mailbox = %d %v", n, ok)
	}

	e.do(1, "GET", "/unread", nil)
	if n, ok := e.m.CachedUnread(ctx, 1); !ok || n != 3 {
		t.Fatalf("after unread = %d %v", n, ok)
	}

	// Meldung über IDLE: der Stand aus STATUS gilt nicht mehr, die Kopfdaten sind noch nicht
	// abgeglichen.
	e.m.MailChanged(1, 10)
	if _, ok := e.m.CachedUnread(ctx, 1); ok {
		t.Fatal("stale status used")
	}

	// Nach dem Abgleich der Liste zählen die Kopfdaten.
	if r := e.do(1, "GET", "/accounts/10/messages?folder=INBOX", nil); r.code != 200 {
		t.Fatalf("messages: %d %s", r.code, r.body)
	}
	if n, ok := e.m.CachedUnread(ctx, 1); !ok || n != 3 {
		t.Fatalf("from headers = %d %v", n, ok)
	}

	// Eigenes Markieren als gelesen zählt sofort.
	tr := true
	if r := e.do(1, "POST", "/accounts/10/flags", map[string]any{"folder": "INBOX", "uids": []uint32{1}, "seen": tr}); r.code != 200 {
		t.Fatalf("flags: %d %s", r.code, r.body)
	}
	if n, ok := e.m.CachedUnread(ctx, 1); !ok || n != 2 {
		t.Fatalf("after mark seen = %d %v", n, ok)
	}
}
