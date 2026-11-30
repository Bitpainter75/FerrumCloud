package bookmarks

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

var errInvalidURL = badRequest("invalid_url")

// normalizeURL prüft eine Adresse und bringt sie in die gespeicherte Form: nur http und https,
// mit Host, ohne Zugangsdaten, höchstens maxURLLen Zeichen; Schema und Host klein, ein leeres
// Fragment ("#" am Ende) fällt weg.
func normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > maxURLLen || strings.ContainsAny(raw, "\x00\r\n\t") {
		return "", errInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", errInvalidURL
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Opaque != "" {
		return "", errInvalidURL
	}
	if u.Hostname() == "" {
		return "", errInvalidURL
	}
	u.Host = strings.ToLower(u.Host)
	out := u.String()
	if len(out) > maxURLLen {
		return "", errInvalidURL
	}
	return out, nil
}

// hostOf liefert den Host einer gespeicherten Adresse (Rückfall für den Titel). Adressen ohne
// Host (javascript: aus dem Abgleich mit Floccus) liefern ihr Schema.
func hostOf(raw string) string {
	if u, err := url.Parse(raw); err == nil {
		if u.Hostname() != "" {
			return u.Hostname()
		}
		if u.Scheme != "" {
			return u.Scheme
		}
	}
	return raw
}

// cleanLine macht aus einem Text eine Zeile: Leerraum zusammengefasst, Steuerzeichen entfernt,
// auf max Zeichen gekürzt.
func cleanLine(s string, max int) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.Join(strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }), " ")
	return truncate(s, max)
}

// cleanText erlaubt Zeilenumbrüche (Notiz), entfernt andere Steuerzeichen.
func cleanText(s string, max int) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	return truncate(strings.TrimSpace(s), max)
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:max]))
}

// folderName prüft den Namen eines Ordners.
func folderName(s string) (string, error) {
	s = cleanLine(s, 1<<20)
	if s == "" || utf8.RuneCountInString(s) > maxNameLen {
		return "", badRequest("invalid_name")
	}
	return s, nil
}

// tagName bringt ein Schlagwort in Form: eine Zeile, ohne Komma (das Trennzeichen im
// HTML-Format der Browser), höchstens maxTagLen Zeichen. Leer heißt: kein Schlagwort.
func tagName(s string) string {
	s = strings.ReplaceAll(s, ",", " ")
	return cleanLine(s, maxTagLen)
}

func tagKey(name string) string { return strings.ToLower(name) }

// cleanTags bereinigt eine Liste: leere fallen weg, doppelte (ohne Groß/Klein) auch.
func cleanTags(in []string) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range in {
		t = tagName(t)
		if t == "" || seen[tagKey(t)] {
			continue
		}
		seen[tagKey(t)] = true
		out = append(out, t)
	}
	if len(out) > maxTagsPerItem {
		return nil, badRequest("too_many_tags")
	}
	return out, nil
}
