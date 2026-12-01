package push

import "testing"

func TestOCRFailedReason(t *testing.T) {
	m := MessageFor("de", "ocr_failed", "scan.pdf", "ocr_encrypted\nERROR - encrypted", "")
	if m.Body != "Das PDF ist verschlüsselt. (ERROR - encrypted)" {
		t.Fatalf("de: %q", m.Body)
	}
	if m := MessageFor("en", "ocr_failed", "scan.pdf", "ocr_timeout", ""); m.Body != "Took longer than 10 minutes." {
		t.Fatalf("en: %q", m.Body)
	}
	// Ältere Hinweise tragen den Fehlertext selbst.
	if m := MessageFor("en", "ocr_failed", "scan.pdf", "exit status 2", ""); m.Body != "exit status 2" {
		t.Fatalf("old: %q", m.Body)
	}
}
