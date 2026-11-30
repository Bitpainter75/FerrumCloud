package files

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Kopfzeilen einer Markdown-Seite für veröffentlichte Seiten: optional am Dateianfang zwischen
// zwei Zeilen "---", je Zeile "key: value". Bewusst kein vollständiges YAML: nur die wenigen
// Schlüssel, die eine Seite braucht. Was nicht in diese Form passt, gilt als gewöhnlicher Text,
// damit eine Seite, die zufällig mit einer Trennlinie beginnt, nicht verschwindet.
type frontMatter struct {
	Title    string
	Date     string // "YYYY-MM-DD" oder ""
	Order    int
	HasOrder bool
	Tags     []string
	Draft    bool

	// Kopfzeilen von LeafWiki: Titel und Kennung einer Seite (für Titel und Reihenfolge).
	LeafWikiID    string
	LeafWikiTitle string
}

var (
	frontKeyLine = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*)\s*:\s*(.*)$`)
	isoDate      = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})`)
)

// parseFrontMatter trennt Kopfzeilen und Text. body kommt mit Zeilenenden "\n" zurück.
func parseFrontMatter(src string) (frontMatter, string) {
	src = strings.TrimPrefix(src, "\xef\xbb\xbf")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		return frontMatter{}, src
	}
	rest := src[len("---\n"):]
	var fm frontMatter
	for {
		line, tail, found := strings.Cut(rest, "\n")
		if strings.TrimRight(line, " \t") == "---" || strings.TrimRight(line, " \t") == "..." {
			return fm, strings.TrimLeft(tail, "\n")
		}
		if !found {
			// Keine schließende Linie: keine Kopfzeilen, sondern Text.
			return frontMatter{}, src
		}
		rest = tail
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		m := frontKeyLine.FindStringSubmatch(line)
		if m == nil {
			return frontMatter{}, src
		}
		value := unquote(strings.TrimSpace(m[2]))
		switch strings.ToLower(m[1]) {
		case "title":
			fm.Title = value
		case "date":
			if d := isoDate.FindStringSubmatch(value); d != nil && validDate(d[1], d[2], d[3]) {
				fm.Date = d[0]
			}
		case "order", "weight":
			if n, err := strconv.Atoi(value); err == nil {
				fm.Order, fm.HasOrder = n, true
			}
		case "tags":
			fm.Tags = parseTagList(strings.TrimSpace(m[2]))
		case "leafwiki_id":
			fm.LeafWikiID = value
		case "leafwiki_title":
			fm.LeafWikiTitle = value
		case "draft":
			switch strings.ToLower(value) {
			case "true", "yes", "1", "ja":
				fm.Draft = true
			}
		}
	}
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}

func validDate(y, mo, d string) bool {
	yy, _ := strconv.Atoi(y)
	mm, _ := strconv.Atoi(mo)
	dd, _ := strconv.Atoi(d)
	return yy >= 1000 && mm >= 1 && mm <= 12 && dd >= 1 && dd <= 31
}

// parseTagList liest "[a, b]" oder "a, b"; leere Einträge und doppelte fallen weg.
func parseTagList(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		t := unquote(strings.TrimSpace(part))
		if t == "" || seen[strings.ToLower(t)] {
			continue
		}
		seen[strings.ToLower(t)] = true
		out = append(out, t)
	}
	return out
}

// firstHeading gibt den Text der ersten Überschrift erster Ordnung zurück ("# Titel"), Code-
// blöcke ausgenommen; sonst "".
func firstHeading(body string) string {
	fence := ""
	for _, line := range strings.Split(body, "\n") {
		t := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
			continue
		}
		if strings.HasPrefix(t, "# ") {
			return strings.TrimSpace(strings.TrimRight(strings.TrimSpace(t[2:]), "#"))
		}
	}
	return ""
}

// naturalLess vergleicht Namen so, wie Menschen sie ordnen: ohne Groß/Klein und mit Zahlen nach
// ihrem Wert ("2 Kapitel" vor "10 Kapitel").
func naturalLess(a, b string) bool {
	ar, br := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	i, j := 0, 0
	for i < len(ar) && j < len(br) {
		if unicode.IsDigit(ar[i]) && unicode.IsDigit(br[j]) {
			si := i
			for i < len(ar) && unicode.IsDigit(ar[i]) {
				i++
			}
			sj := j
			for j < len(br) && unicode.IsDigit(br[j]) {
				j++
			}
			na := strings.TrimLeft(string(ar[si:i]), "0")
			nb := strings.TrimLeft(string(br[sj:j]), "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			continue
		}
		if ar[i] != br[j] {
			return ar[i] < br[j]
		}
		i++
		j++
	}
	if len(ar)-i != len(br)-j {
		return len(ar)-i < len(br)-j
	}
	return a < b
}
