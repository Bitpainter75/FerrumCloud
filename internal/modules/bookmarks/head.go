package bookmarks

import (
	"bytes"
	"html"
	"mime"
	"strings"
	"unicode/utf8"
)

// headInfo sind die Angaben aus dem Kopf einer Seite, noch in den Bytes der Seite (Zeichensatz
// und Entitäten löst decodeText erst auf, wenn der Zeichensatz feststeht).
type headInfo struct {
	title         string
	ogTitle       string
	twitterTitle  string
	ogDescription string
	description   string
	base          string
	charset       string
	icons         []iconLink
}

type iconLink struct {
	href, rel, typ string
}

func (l iconLink) hasRel(token string) bool {
	for _, t := range strings.Fields(strings.ToLower(l.rel)) {
		if t == token {
			return true
		}
	}
	return false
}

// rawTextTags sind Elemente, deren Inhalt kein Markup ist; ihr Inhalt wird übersprungen.
var rawTextTags = map[string]bool{"script": true, "style": true, "noscript": true, "template": true,
	"textarea": true, "svg": true, "math": true, "iframe": true, "object": true}

// parseHead ist ein kleiner, nachsichtiger Leser für den Kopf einer HTML-Seite: title, meta,
// link und base, bis <body> beginnt. Er kommt mit kaputtem Markup zurecht und folgt keinem
// Baum; für Titel und Symbol reicht das.
func parseHead(b []byte) headInfo {
	var h headInfo
	i := 0
	for i < len(b) {
		j := bytes.IndexByte(b[i:], '<')
		if j < 0 {
			break
		}
		i += j
		rest := b[i:]
		if bytes.HasPrefix(rest, []byte("<!--")) {
			k := bytes.Index(rest[4:], []byte("-->"))
			if k < 0 {
				break
			}
			i += 4 + k + 3
			continue
		}
		if len(rest) > 1 && (rest[1] == '!' || rest[1] == '?') {
			k := bytes.IndexByte(rest, '>')
			if k < 0 {
				break
			}
			i += k + 1
			continue
		}
		name, attrs, closing, end := parseTag(b, i)
		if name == "" {
			i++
			continue
		}
		i = end
		if closing {
			if name == "head" {
				return h
			}
			continue
		}
		switch name {
		case "body":
			return h
		case "title":
			k := indexFold(b[i:], "</title")
			if k < 0 {
				k = len(b) - i
			}
			if h.title == "" {
				h.title = string(b[i : i+k])
			}
			i += k
		case "meta":
			key := strings.ToLower(firstNonEmpty(attrs["property"], attrs["name"]))
			content := attrs["content"]
			switch key {
			case "og:title":
				setOnce(&h.ogTitle, content)
			case "twitter:title":
				setOnce(&h.twitterTitle, content)
			case "og:description":
				setOnce(&h.ogDescription, content)
			case "description":
				setOnce(&h.description, content)
			}
			if cs := attrs["charset"]; cs != "" {
				setOnce(&h.charset, strings.TrimSpace(cs))
			}
			if strings.EqualFold(attrs["http-equiv"], "content-type") {
				if _, params, err := mime.ParseMediaType(content); err == nil && params["charset"] != "" {
					setOnce(&h.charset, params["charset"])
				}
			}
		case "link":
			if attrs["href"] != "" && attrs["rel"] != "" && len(h.icons) < 50 {
				h.icons = append(h.icons, iconLink{href: attrs["href"], rel: attrs["rel"], typ: attrs["type"]})
			}
		case "base":
			setOnce(&h.base, attrs["href"])
		default:
			if rawTextTags[name] {
				k := indexFold(b[i:], "</"+name)
				if k < 0 {
					return h
				}
				i += k
			}
		}
	}
	return h
}

func setOnce(dst *string, v string) {
	if *dst == "" && strings.TrimSpace(v) != "" {
		*dst = v
	}
}

// parseTag liest ein Tag ab b[i] == '<'. Liefert den Namen klein, die Attribute (Namen klein,
// Werte roh, das erste gewinnt), ob es ein schließendes Tag ist, und die Stelle hinter '>'.
func parseTag(b []byte, i int) (string, map[string]string, bool, int) {
	p := i + 1
	closing := false
	if p < len(b) && b[p] == '/' {
		closing = true
		p++
	}
	start := p
	for p < len(b) && isNameByte(b[p]) {
		p++
	}
	if p == start || !isLetter(b[start]) {
		return "", nil, false, i + 1
	}
	name := strings.ToLower(string(b[start:p]))
	attrs := map[string]string{}
	for p < len(b) {
		for p < len(b) && (isSpace(b[p]) || b[p] == '/') {
			p++
		}
		if p >= len(b) {
			break
		}
		if b[p] == '>' {
			return name, attrs, closing, p + 1
		}
		as := p
		for p < len(b) && !isSpace(b[p]) && b[p] != '=' && b[p] != '>' && b[p] != '/' {
			p++
		}
		an := strings.ToLower(string(b[as:p]))
		for p < len(b) && isSpace(b[p]) {
			p++
		}
		val := ""
		if p < len(b) && b[p] == '=' {
			p++
			for p < len(b) && isSpace(b[p]) {
				p++
			}
			if p < len(b) && (b[p] == '"' || b[p] == '\'') {
				q := b[p]
				p++
				vs := p
				for p < len(b) && b[p] != q {
					p++
				}
				val = string(b[vs:p])
				if p < len(b) {
					p++
				}
			} else {
				vs := p
				for p < len(b) && !isSpace(b[p]) && b[p] != '>' {
					p++
				}
				val = string(b[vs:p])
			}
		}
		if an != "" {
			if _, ok := attrs[an]; !ok {
				attrs[an] = val
			}
		}
	}
	return name, attrs, closing, len(b)
}

func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isNameByte(c byte) bool {
	return isLetter(c) || (c >= '0' && c <= '9') || c == '-' || c == ':' || c == '_'
}
func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }

// indexFold sucht needle (ASCII, klein geschrieben) ohne Rücksicht auf Groß/Klein.
func indexFold(b []byte, needle string) int {
	n := len(needle)
	for i := 0; i+n <= len(b); i++ {
		if strings.EqualFold(string(b[i:i+n]), needle) {
			return i
		}
	}
	return -1
}

// win1252 sind die Zeichen 0x80 bis 0x9F von Windows-1252 (Browser lesen ISO-8859-1 und ASCII
// ebenso).
var win1252 = [32]rune{
	0x20AC, 0x81, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021, 0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x8D, 0x017D, 0x8F,
	0x90, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014, 0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x9D, 0x017E, 0x0178,
}

// latin9Diff sind die acht Zeichen, in denen ISO-8859-15 von ISO-8859-1 abweicht.
var latin9Diff = map[byte]rune{0xA4: 0x20AC, 0xA6: 0x0160, 0xA8: 0x0161, 0xB4: 0x017D, 0xB8: 0x017E, 0xBC: 0x0152, 0xBD: 0x0153, 0xBE: 0x0178}

// decodeText wandelt rohe Bytes aus der Seite in Text: Zeichensatz (UTF-8, sonst ISO-8859-1
// und Windows-1252; Unbekanntes als UTF-8 mit entfernten ungültigen Bytes), dann Entitäten.
func decodeText(raw, charset string) string {
	if raw == "" {
		return ""
	}
	var s string
	switch strings.ToLower(strings.Trim(strings.TrimSpace(charset), `"'`)) {
	case "iso-8859-1", "iso8859-1", "latin1", "latin-1", "l1", "cp819", "windows-1252", "cp1252", "us-ascii", "ascii", "iso-8859-15", "latin9":
		latin9 := strings.Contains(charset, "15") || strings.Contains(strings.ToLower(charset), "latin9")
		var sb strings.Builder
		for i := 0; i < len(raw); i++ {
			c := raw[i]
			if r, ok := latin9Diff[c]; latin9 && ok {
				sb.WriteRune(r)
			} else if c >= 0x80 && c <= 0x9F {
				sb.WriteRune(win1252[c-0x80])
			} else {
				sb.WriteRune(rune(c))
			}
		}
		s = sb.String()
	default:
		s = raw
		if !utf8.ValidString(s) {
			s = strings.ToValidUTF8(s, "")
		}
	}
	return html.UnescapeString(s)
}
