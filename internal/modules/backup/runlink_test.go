package backup

import "testing"

// Hinweise führen zur Detailleiste des Plans mit dem Lauf; Läufe ohne Plan nur zum Lauf.
func TestRunLink(t *testing.T) {
	if got := runLink(Run{ID: 17, PlanID: 3}); got != "/m/backup?plan=3&run=17" {
		t.Fatalf("got %q", got)
	}
	if got := runLink(Run{ID: 5}); got != "/m/backup?run=5" {
		t.Fatalf("got %q", got)
	}
}
