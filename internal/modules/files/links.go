package files

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Links in Markdown-Dateien: erkennen, auflösen und umschreiben. Gebraucht für "Was verlinkt
// hierher" (md_links) und zum Mitziehen relativer Links, wenn FerrumCloud Dateien umbenennt oder
// verschiebt. Erkannt werden Inline-Links [text](ziel) und Bilder ![alt](ziel), nicht in
// Codeblöcken und nicht in Inline-Code. Referenz-Links ([text][ref]) bleiben außen vor.

// linkRef ist ein gefundenes Ziel: Lage des Ziels im Text (ohne spitze Klammern) und das Ziel,
// wie es dasteht.
type linkRef struct {
	start, end int
	raw        string
	angle      bool
}

// isMarkdown sagt, ob ein Dateiname eine Markdown-Datei bezeichnet.
func isMarkdown(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, ".md") || strings.HasSuffix(n, ".markdown")
}

// scanLinks findet alle Inline-Links und Bilder außerhalb von Code.
func scanLinks(src string) []linkRef {
	var out []linkRef
	var fenceChar byte
	fenceLen := 0
	offset := 0
	for _, line := range strings.SplitAfter(src, "\n") {
		lineStart := offset
		offset += len(line)

		if c, n, ok := fenceMarker(line); ok {
			switch {
			case fenceChar == 0:
				fenceChar, fenceLen = c, n
				continue
			case c == fenceChar && n >= fenceLen && strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(line), string(c))) == "":
				fenceChar, fenceLen = 0, 0
				continue
			}
		}
		if fenceChar != 0 {
			continue
		}
		out = append(out, scanLine(line, lineStart)...)
	}
	return out
}

// fenceMarker erkennt den Anfang oder das Ende eines Codeblocks: bis zu drei Leerzeichen, dann
// mindestens drei gleiche Backticks oder Tilden.
func fenceMarker(line string) (byte, int, bool) {
	i := 0
	for i < len(line) && i < 3 && line[i] == ' ' {
		i++
	}
	if i >= len(line) || (line[i] != '`' && line[i] != '~') {
		return 0, 0, false
	}
	c := line[i]
	n := 0
	for i+n < len(line) && line[i+n] == c {
		n++
	}
	if n < 3 {
		return 0, 0, false
	}
	// Hinter Backticks eines öffnenden Zauns darf kein weiterer Backtick stehen.
	if c == '`' && strings.ContainsRune(line[i+n:], '`') {
		return 0, 0, false
	}
	return c, n, true
}

// scanLine sucht Links in einer Zeile außerhalb von Codeblöcken.
func scanLine(line string, base int) []linkRef {
	var out []linkRef
	i := 0
	for i < len(line) {
		switch line[i] {
		case '\\':
			i += 2
		case '`':
			n := run(line, i, '`')
			if end := closingRun(line, i+n, n); end >= 0 {
				i = end + n
			} else {
				i += n
			}
		case '[':
			if ref, ok := parseLinkAt(line, i); ok {
				ref.start += base
				ref.end += base
				out = append(out, ref)
			}
			// Weiter hinter der öffnenden Klammer: so werden auch Bilder im Linktext gefunden.
			i++
		default:
			i++
		}
	}
	return out
}

func run(s string, i int, c byte) int {
	n := 0
	for i+n < len(s) && s[i+n] == c {
		n++
	}
	return n
}

// closingRun findet ab from einen Lauf von genau n Backticks.
func closingRun(s string, from, n int) int {
	for i := from; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		m := run(s, i, '`')
		if m == n {
			return i
		}
		i += m
	}
	return -1
}

// parseLinkAt prüft, ob bei i ("[") ein Inline-Link beginnt, und gibt die Lage des Ziels zurück.
func parseLinkAt(s string, i int) (linkRef, bool) {
	depth := 0
	j := i
	for ; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case '[':
			depth++
		case ']':
			depth--
		case '\n':
			return linkRef{}, false
		}
		if depth == 0 {
			break
		}
	}
	if j >= len(s) || s[j] != ']' || j+1 >= len(s) || s[j+1] != '(' {
		return linkRef{}, false
	}
	k := j + 2
	for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
		k++
	}
	var ref linkRef
	if k < len(s) && s[k] == '<' {
		start := k + 1
		e := start
		for e < len(s) && s[e] != '>' && s[e] != '\n' && s[e] != '<' {
			if s[e] == '\\' {
				e++
			}
			e++
		}
		if e >= len(s) || s[e] != '>' {
			return linkRef{}, false
		}
		ref = linkRef{start: start, end: e, raw: s[start:e], angle: true}
		k = e + 1
	} else {
		start := k
		parens := 0
		e := k
	loop:
		for e < len(s) {
			switch c := s[e]; {
			case c == '\\':
				e += 2
				continue
			case c == '(':
				parens++
			case c == ')':
				if parens == 0 {
					break loop
				}
				parens--
			case c == ' ' || c == '\t' || c == '\n' || c < 0x20:
				break loop
			}
			e++
		}
		if e > len(s) {
			e = len(s)
		}
		ref = linkRef{start: start, end: e, raw: s[start:e]}
		k = e
	}
	// Wahlweise ein Titel in "...", '...' oder (...).
	for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
		k++
	}
	if k < len(s) && (s[k] == '"' || s[k] == '\'' || s[k] == '(') {
		closer := s[k]
		if closer == '(' {
			closer = ')'
		}
		e := k + 1
		for e < len(s) && s[e] != closer && s[e] != '\n' {
			if s[e] == '\\' {
				e++
			}
			e++
		}
		if e >= len(s) || s[e] != closer {
			return linkRef{}, false
		}
		k = e + 1
		for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
			k++
		}
	}
	if k >= len(s) || s[k] != ')' {
		return linkRef{}, false
	}
	return ref, true
}

var schemePattern = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.\-]*:`)

// splitTarget trennt ein Ziel in den Pfadteil und den Rest ab dem ersten "#" oder "?". ok ist
// falsch für alles, was kein relativer Pfad ist: externe Adressen, absolute Pfade, reine Anker.
func splitTarget(raw string) (pathPart, suffix string, ok bool) {
	if raw == "" || raw[0] == '/' || raw[0] == '#' || raw[0] == '?' || schemePattern.MatchString(raw) {
		return "", "", false
	}
	if i := strings.IndexAny(raw, "#?"); i >= 0 {
		return raw[:i], raw[i:], raw[:i] != ""
	}
	return raw, "", true
}

// unescapeTarget entfernt Backslash-Maskierungen und dekodiert %-Kodierung.
func unescapeTarget(p string) string {
	if strings.ContainsRune(p, '\\') {
		var b strings.Builder
		for i := 0; i < len(p); i++ {
			if p[i] == '\\' && i+1 < len(p) && strings.ContainsRune("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", rune(p[i+1])) {
				i++
			}
			b.WriteByte(p[i])
		}
		p = b.String()
	}
	if d, err := url.PathUnescape(p); err == nil {
		return d
	}
	return p
}

// resolveLink löst ein Ziel relativ zum Ordner dir (relativer Pfad im Bereich) auf. Zeigt es
// aus dem Bereich hinaus oder auf die Wurzel selbst, ist ok falsch.
func resolveLink(dir, raw string) (string, bool) {
	p, _, ok := splitTarget(raw)
	if !ok {
		return "", false
	}
	p = unescapeTarget(p)
	var stack []string
	if dir != "" {
		stack = strings.Split(dir, "/")
	}
	for _, seg := range strings.Split(p, "/") {
		switch seg {
		case "", ".":
		case "..":
			if len(stack) == 0 {
				return "", false
			}
			stack = stack[:len(stack)-1]
		default:
			stack = append(stack, seg)
		}
	}
	if len(stack) == 0 {
		return "", false
	}
	return strings.Join(stack, "/"), true
}

// extractLinks gibt die aufgelösten Ziele aller relativen Links einer Datei zurück, sortiert
// und ohne Doppel.
func extractLinks(src, filePath string) []string {
	dir := parentOf(filePath)
	seen := map[string]bool{}
	for _, ref := range scanLinks(src) {
		if target, ok := resolveLink(dir, ref.raw); ok {
			seen[target] = true
		}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

// relativeTarget baut den relativen Weg vom Ordner dir zur Datei target.
func relativeTarget(dir, target string) string {
	var from, to []string
	if dir != "" {
		from = strings.Split(dir, "/")
	}
	to = strings.Split(target, "/")
	common := 0
	for common < len(from) && common < len(to)-1 && from[common] == to[common] {
		common++
	}
	parts := make([]string, 0, len(from)-common+len(to)-common)
	for range from[common:] {
		parts = append(parts, "..")
	}
	parts = append(parts, to[common:]...)
	return strings.Join(parts, "/")
}

// formatTarget schreibt ein neues Ziel möglichst in der Art des alten: "./" bleibt, wenn es da
// war; war ein Leerzeichen als %20 kodiert, wird es wieder so geschrieben. Ohne spitze Klammern
// werden Leerzeichen und Klammern immer kodiert, sonst wäre der Link kaputt.
func formatTarget(oldRaw, newPath, suffix string, angle bool) string {
	out := newPath
	if strings.HasPrefix(oldRaw, "./") && !strings.HasPrefix(out, "../") {
		out = "./" + out
	}
	if strings.Contains(oldRaw, "%20") || !angle {
		out = strings.ReplaceAll(out, " ", "%20")
	}
	if !angle {
		out = strings.NewReplacer("(", "%28", ")", "%29").Replace(out)
	}
	return out + suffix
}

// rewriteLinks ersetzt Ziele. fn bekommt das Ziel, wie es dasteht, und gibt das neue zurück,
// oder false, wenn es bleiben soll.
func rewriteLinks(src string, fn func(ref linkRef) (string, bool)) string {
	refs := scanLinks(src)
	if len(refs) == 0 {
		return src
	}
	var b strings.Builder
	last := 0
	for _, ref := range refs {
		repl, ok := fn(ref)
		if !ok || repl == ref.raw {
			continue
		}
		b.WriteString(src[last:ref.start])
		b.WriteString(repl)
		last = ref.end
	}
	if last == 0 {
		return src
	}
	b.WriteString(src[last:])
	return b.String()
}

// relinkContent schreibt die Links einer Datei um, nachdem Dateien im selben Bereich von
// oldBase nach newBase gewandert sind. oldDir ist der Ordner, in dem die Datei vorher lag,
// newDir der, in dem sie jetzt liegt (gleich, wenn sie selbst nicht gewandert ist). Ein Link
// wird nur angefasst, wenn er vom neuen Ort aus nicht mehr auf dieselbe Datei zeigen würde.
func relinkContent(src, oldDir, newDir, oldBase, newBase string) string {
	return rewriteLinks(src, func(ref linkRef) (string, bool) {
		target, ok := resolveLink(oldDir, ref.raw)
		if !ok {
			return "", false
		}
		if isWithin(target, oldBase) {
			target = rebase(target, oldBase, newBase)
		}
		if now, ok := resolveLink(newDir, ref.raw); ok && now == target {
			return "", false
		}
		_, suffix, _ := splitTarget(ref.raw)
		return formatTarget(ref.raw, relativeTarget(newDir, target), suffix, ref.angle), true
	})
}
