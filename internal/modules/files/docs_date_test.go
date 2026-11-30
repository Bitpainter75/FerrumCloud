package files

import (
	"testing"
	"time"
)

func TestDetectDate(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		text, want string
	}{
		{"Rechnung vom 31.12.2025, fällig in 14 Tagen", "2025-12-31"},
		{"Datum: 3.4.26", "2026-04-03"},
		{"Stand 2026-02-28", "2026-02-28"},
		{"Berlin, den 5. Dezember 2025", "2025-12-05"},
		{"Berlin, 5 Dez. 2025", "2025-12-05"},
		{"Munich, 1 März 2024", "2024-03-01"},
		{"Invoice date: December 31, 2025", "2025-12-31"},
		{"issued Oct 7 2024", "2024-10-07"},
		{"am 7. Okt 2024", "2024-10-07"},
		// Der erste Treffer im Text gewinnt, auch über verschiedene Formate.
		{"Kunde seit 01.01.2001. Rechnung 2026-03-15", "2001-01-01"},
		{"Lieferung 2026-03-15, Bestellung 01.01.2026", "2026-03-15"},
		// Unplausibles wird übersprungen.
		{"Artikel 31.02.2025 Datum 01.03.2025", "2025-03-01"},
		{"Version 1.2.2030 vom 10.10.2020", "2020-10-10"},
		{"Telefon 12.34.5678", ""},
		{"gegründet 1885", ""},
		{"Mai 2025", ""},
		{"Kontonummer 2026-13-01", ""},
		{"Zukunft 01.01.2028", ""},
		{"Zweistellig 01.01.95", "1995-01-01"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := detectDate(tc.text, now); got != tc.want {
			t.Errorf("detectDate(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestValidDocDate(t *testing.T) {
	for _, ok := range []string{"", "2026-01-31", "1999-12-01"} {
		if !validDocDate(ok) {
			t.Errorf("%q rejected", ok)
		}
	}
	for _, bad := range []string{"2026-1-31", "31.01.2026", "2026-02-30", "x"} {
		if validDocDate(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}
