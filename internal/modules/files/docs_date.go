package files

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Datumserkennung für Dokumente: das erste plausible Datum im Text, als Vorschlag für das
// Dokumentdatum. Erkannt werden 31.12.2026, 31.12.26, 2026-12-31, "31. Dezember 2026" (deutsche
// und englische Monatsnamen, auch abgekürzt) und "December 31, 2026". Plausibel heißt: ein
// gültiger Kalendertag in den Jahren 1990 bis zum nächsten Jahr.

var monthNames = map[string]int{
	"januar": 1, "jan": 1, "january": 1, "jänner": 1,
	"februar": 2, "feb": 2, "february": 2,
	"märz": 3, "maerz": 3, "mär": 3, "mar": 3, "march": 3,
	"april": 4, "apr": 4,
	"mai": 5, "may": 5,
	"juni": 6, "jun": 6, "june": 6,
	"juli": 7, "jul": 7, "july": 7,
	"august": 8, "aug": 8,
	"september": 9, "sep": 9, "sept": 9,
	"oktober": 10, "okt": 10, "october": 10, "oct": 10,
	"november": 11, "nov": 11,
	"dezember": 12, "dez": 12, "december": 12, "dec": 12,
}

const monthPattern = `([A-Za-zÄÖÜäöü]{3,9})\.?`

var datePatterns = []struct {
	re    *regexp.Regexp
	parse func(m []string) (y, mo, d int, ok bool)
}{
	// 2026-12-31
	{regexp.MustCompile(`\b(\d{4})-(\d{1,2})-(\d{1,2})\b`), func(m []string) (int, int, int, bool) {
		return atoi(m[1]), atoi(m[2]), atoi(m[3]), true
	}},
	// 31.12.2026 und 31.12.26
	{regexp.MustCompile(`\b(\d{1,2})\.(\d{1,2})\.(\d{4}|\d{2})\b`), func(m []string) (int, int, int, bool) {
		return fullYear(m[3]), atoi(m[2]), atoi(m[1]), true
	}},
	// 31. Dezember 2026, 31 Dec 2026
	{regexp.MustCompile(`\b(\d{1,2})\.?\s+` + monthPattern + `\s+(\d{4})\b`), func(m []string) (int, int, int, bool) {
		mo, ok := monthNames[strings.ToLower(m[2])]
		return atoi(m[3]), mo, atoi(m[1]), ok
	}},
	// December 31, 2026 und Dec 31 2026
	{regexp.MustCompile(`\b` + monthPattern + `\s+(\d{1,2}),?\s+(\d{4})\b`), func(m []string) (int, int, int, bool) {
		mo, ok := monthNames[strings.ToLower(m[1])]
		return atoi(m[3]), mo, atoi(m[2]), ok
	}},
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// fullYear macht aus zweistelligen Jahren eine volle Jahreszahl: 00 bis 69 gelten als 2000 bis
// 2069, der Rest als 1970 bis 1999.
func fullYear(s string) int {
	y := atoi(s)
	if len(s) == 2 {
		if y < 70 {
			return 2000 + y
		}
		return 1900 + y
	}
	return y
}

// detectDate gibt das erste plausible Datum im Text als "YYYY-MM-DD" zurück, sonst "". Unter
// mehreren Treffern zählt der, der im Text am weitesten vorn steht.
func detectDate(text string, now time.Time) string {
	if len(text) > 200_000 {
		text = text[:200_000]
	}
	best, bestPos := "", -1
	for _, p := range datePatterns {
		for _, loc := range p.re.FindAllStringSubmatchIndex(text, -1) {
			if bestPos >= 0 && loc[0] >= bestPos {
				break
			}
			m := make([]string, len(loc)/2)
			for i := range m {
				if loc[2*i] >= 0 {
					m[i] = text[loc[2*i]:loc[2*i+1]]
				}
			}
			y, mo, d, ok := p.parse(m)
			if !ok || !plausibleDate(y, mo, d, now) {
				continue
			}
			best, bestPos = time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), loc[0]
			break
		}
	}
	return best
}

func plausibleDate(y, mo, d int, now time.Time) bool {
	if y < 1990 || y > now.Year()+1 || mo < 1 || mo > 12 || d < 1 || d > 31 {
		return false
	}
	t := time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC)
	return t.Day() == d && int(t.Month()) == mo
}

// validDocDate prüft ein von Hand gesetztes Dokumentdatum: "" oder "YYYY-MM-DD".
func validDocDate(s string) bool {
	if s == "" {
		return true
	}
	t, err := time.Parse("2006-01-02", s)
	return err == nil && t.Format("2006-01-02") == s
}
