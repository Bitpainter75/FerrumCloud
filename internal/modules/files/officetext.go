package files

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// Text aus Office-Dateien und RTF für den Suchindex, rein in Go. Gelesen wird nur, was Text
// trägt; Absätze werden zu Zeilenumbrüchen. Die Grenzen schützen vor ZIP-Bomben und tiefem XML.

// officeExtensions: Formate, deren Text officeText liest.
var officeExtensions = map[string]bool{
	".docx": true, ".xlsx": true, ".pptx": true, ".odt": true, ".ods": true, ".odp": true, ".rtf": true,
}

const (
	// maxOfficeFile begrenzt die Office-Datei selbst.
	maxOfficeFile = 200 << 20
	// maxOfficeUnpacked begrenzt, was über alle gelesenen Einträge entpackt wird.
	maxOfficeUnpacked = 50 << 20
	// maxOfficeEntries: mehr Einträge im ZIP sind verdächtig.
	maxOfficeEntries = 20000
	// maxOfficeParts: höchstens so viele Folien, Tabellenblätter, Kopf- und Fußzeilen.
	maxOfficeParts = 2000
	// maxXMLDepth: tiefer verschachteltes XML wird nicht weiter gelesen.
	maxXMLDepth = 256
	// maxRTF begrenzt eine RTF-Datei.
	maxRTF = 20 << 20
)

var errOfficeText = errors.New("no office text")

// textSink sammelt Text bis maxText Bytes und meldet, wann genug da ist.
type textSink struct {
	b strings.Builder
}

func (s *textSink) full() bool { return s.b.Len() >= maxText }

func (s *textSink) write(t string) {
	if room := maxText - s.b.Len(); room > 0 {
		if len(t) > room {
			t = t[:room]
		}
		s.b.WriteString(t)
	}
}

// newline beendet die Zeile; leere Zeilen entstehen nicht.
func (s *textSink) newline() {
	if s.b.Len() == 0 || strings.HasSuffix(s.b.String(), "\n") {
		return
	}
	s.write("\n")
}

func (s *textSink) String() string {
	return strings.TrimSpace(strings.ToValidUTF8(s.b.String(), " "))
}

// officeText liest den Text einer Office-Datei (ext mit Punkt, klein).
func officeText(r io.ReaderAt, size int64, ext string) (string, error) {
	if ext == ".rtf" {
		if size > maxRTF {
			return "", errOfficeText
		}
		data, err := io.ReadAll(io.NewSectionReader(r, 0, size))
		if err != nil {
			return "", err
		}
		return rtfText(data), nil
	}
	if size > maxOfficeFile {
		return "", errOfficeText
	}
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return "", errOfficeText
	}
	if len(zr.File) > maxOfficeEntries {
		return "", errOfficeText
	}
	o := &officeReader{zr: zr, budget: maxOfficeUnpacked}
	switch ext {
	case ".docx":
		o.docx()
	case ".xlsx":
		o.xlsx()
	case ".pptx":
		o.pptx()
	case ".odt", ".ods", ".odp":
		o.odf()
	default:
		return "", errOfficeText
	}
	return o.out.String(), nil
}

type officeReader struct {
	zr     *zip.Reader
	budget int64 // noch erlaubte entpackte Bytes
	out    textSink
}

// entry sucht einen Eintrag (Groß/Klein egal, Rückstriche wie Schrägstriche).
func (o *officeReader) entry(name string) *zip.File {
	for _, f := range o.zr.File {
		if strings.EqualFold(strings.ReplaceAll(f.Name, "\\", "/"), name) {
			return f
		}
	}
	return nil
}

// numbered liefert Einträge prefix<n>suffix nach n sortiert (slide1, slide2, slide10).
func (o *officeReader) numbered(prefix, suffix string) []*zip.File {
	type item struct {
		n int
		f *zip.File
	}
	var list []item
	for _, f := range o.zr.File {
		name := strings.ToLower(strings.ReplaceAll(f.Name, "\\", "/"))
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		n, err := strconv.Atoi(name[len(prefix) : len(name)-len(suffix)])
		if err != nil || n < 0 {
			continue
		}
		list = append(list, item{n, f})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].n < list[j].n })
	if len(list) > maxOfficeParts {
		list = list[:maxOfficeParts]
	}
	out := make([]*zip.File, len(list))
	for i, it := range list {
		out[i] = it.f
	}
	return out
}

// xmlHandler bekommt die Ereignisse eines XML-Eintrags: Anfang und Ende eines Elements (nur der
// lokale Name, klein) und Text. Der Stapel der offenen Elemente liegt in stack.
type xmlHandler struct {
	start func(name string, attrs []xml.Attr, stack []string)
	end   func(name string, stack []string)
	text  func(data []byte, stack []string)
}

// parse liest einen Eintrag als XML-Strom. Fehler beenden nur diesen Eintrag; was bis dahin
// gelesen ist, bleibt.
func (o *officeReader) parse(f *zip.File, h xmlHandler) {
	if f == nil || o.budget <= 0 || o.out.full() {
		return
	}
	rc, err := f.Open()
	if err != nil {
		return
	}
	defer rc.Close()
	lr := &io.LimitedReader{R: rc, N: o.budget}
	defer func() { o.budget = lr.N }()
	d := xml.NewDecoder(lr)
	d.Strict = false
	d.Entity = xml.HTMLEntity
	var stack []string
	for !o.out.full() {
		tok, err := d.RawToken()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if len(stack) >= maxXMLDepth {
				return
			}
			name := strings.ToLower(t.Name.Local)
			stack = append(stack, name)
			if h.start != nil {
				h.start(name, t.Attr, stack)
			}
		case xml.EndElement:
			if len(stack) == 0 {
				return
			}
			name := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if h.end != nil {
				h.end(name, stack)
			}
		case xml.CharData:
			if h.text != nil && len(stack) > 0 {
				h.text(t, stack)
			}
		}
	}
}

func inside(stack []string, name string) bool {
	for _, s := range stack {
		if s == name {
			return true
		}
	}
	return false
}

// wordprocessingML: Text steht in w:t, Absätze sind w:p. Gelöschter Text (w:delText) und
// Feldbefehle (w:instrText) zählen nicht.
func (o *officeReader) wordPart(f *zip.File) {
	o.parse(f, xmlHandler{
		start: func(name string, _ []xml.Attr, _ []string) {
			switch name {
			case "tab":
				o.out.write("\t")
			case "br", "cr":
				o.out.write("\n")
			}
		},
		end: func(name string, _ []string) {
			if name == "p" {
				o.out.newline()
			}
		},
		text: func(data []byte, stack []string) {
			if stack[len(stack)-1] == "t" {
				o.out.write(string(data))
			}
		},
	})
	o.out.newline()
}

// docx: Haupttext, dann Kopf- und Fußzeilen, Fuß- und Endnoten.
func (o *officeReader) docx() {
	o.wordPart(o.entry("word/document.xml"))
	for _, f := range o.numbered("word/header", ".xml") {
		o.wordPart(f)
	}
	for _, f := range o.numbered("word/footer", ".xml") {
		o.wordPart(f)
	}
	o.wordPart(o.entry("word/footnotes.xml"))
	o.wordPart(o.entry("word/endnotes.xml"))
}

// xlsx: gemeinsame Zeichenketten, dann je Tabellenblatt Zahlen, Formel-Ergebnisse als Text und
// Zeichenketten direkt in der Zelle. Verweise auf gemeinsame Zeichenketten (t="s") sind nur
// Nummern und bleiben weg.
func (o *officeReader) xlsx() {
	o.parse(o.entry("xl/sharedstrings.xml"), xmlHandler{
		end: func(name string, _ []string) {
			if name == "si" {
				o.out.newline()
			}
		},
		text: func(data []byte, stack []string) {
			// rPh: Lesehilfen für japanischen Text, kein eigener Inhalt.
			if stack[len(stack)-1] == "t" && !inside(stack, "rph") {
				o.out.write(string(data))
			}
		},
	})
	o.out.newline()
	for _, f := range o.numbered("xl/worksheets/sheet", ".xml") {
		// Zellen mit Inhalt einer Zeile durch Tabulatoren getrennt.
		cellType := ""
		rowText, cellText := false, false
		cell := func(data []byte) {
			if rowText && !cellText {
				o.out.write("\t")
			}
			rowText, cellText = true, true
			o.out.write(string(data))
		}
		o.parse(f, xmlHandler{
			start: func(name string, attrs []xml.Attr, _ []string) {
				switch name {
				case "c":
					cellType, cellText = "", false
					for _, a := range attrs {
						if a.Name.Local == "t" {
							cellType = a.Value
						}
					}
				case "row":
					rowText = false
				}
			},
			end: func(name string, _ []string) {
				if name == "row" {
					o.out.newline()
				}
			},
			text: func(data []byte, stack []string) {
				switch top := stack[len(stack)-1]; {
				case top == "v" && (cellType == "" || cellType == "n" || cellType == "str"):
					cell(data)
				case top == "t" && inside(stack, "is"):
					cell(data)
				}
			},
		})
		o.out.newline()
	}
}

// drawingML (Folien und Notizen): Text in a:t, Absätze a:p, Umbrüche a:br.
func (o *officeReader) drawingPart(f *zip.File) {
	o.parse(f, xmlHandler{
		start: func(name string, _ []xml.Attr, _ []string) {
			if name == "br" {
				o.out.write("\n")
			}
		},
		end: func(name string, _ []string) {
			if name == "p" {
				o.out.newline()
			}
		},
		text: func(data []byte, stack []string) {
			if stack[len(stack)-1] == "t" {
				o.out.write(string(data))
			}
		},
	})
	o.out.newline()
}

// pptx: Folien in ihrer Reihenfolge, danach die Notizen.
func (o *officeReader) pptx() {
	for _, f := range o.numbered("ppt/slides/slide", ".xml") {
		o.drawingPart(f)
	}
	for _, f := range o.numbered("ppt/notesslides/notesslide", ".xml") {
		o.drawingPart(f)
	}
}

// odf: content.xml; Text in Absätzen und Überschriften (text:p, text:h), text:s ist ein
// Leerzeichen, text:tab ein Tabulator, text:line-break ein Umbruch.
func (o *officeReader) odf() {
	o.parse(o.entry("content.xml"), xmlHandler{
		start: func(name string, attrs []xml.Attr, _ []string) {
			switch name {
			case "s":
				n := 1
				for _, a := range attrs {
					if a.Name.Local == "c" {
						if v, err := strconv.Atoi(a.Value); err == nil && v > 0 && v < 100 {
							n = v
						}
					}
				}
				o.out.write(strings.Repeat(" ", n))
			case "tab":
				o.out.write("\t")
			case "line-break":
				o.out.write("\n")
			}
		},
		end: func(name string, _ []string) {
			if name == "p" || name == "h" {
				o.out.newline()
			}
		},
		text: func(data []byte, stack []string) {
			if inside(stack, "p") || inside(stack, "h") {
				o.out.write(string(data))
			}
		},
	})
}

// rtfSkipGroups: Gruppen ohne lesbaren Text (Schriften, Farben, Bilder, Angaben).
var rtfSkipGroups = map[string]bool{
	"fonttbl": true, "colortbl": true, "stylesheet": true, "info": true, "pict": true, "object": true,
	"themedata": true, "datastore": true, "xmlnstbl": true, "listtable": true, "listoverridetable": true,
	"rsidtbl": true, "generator": true, "latentstyles": true, "header": true, "footer": true,
	"headerl": true, "headerr": true, "headerf": true, "footerl": true, "footerr": true, "footerf": true,
	"filetbl": true, "revtbl": true, "fldinst": true, "mmathpr": true, "colorschememapping": true,
}

// rtfText entfernt die Steuerwörter einer RTF-Datei. Sonderzeichen über \'hh (Windows-1252)
// und \uN; Gruppen mit \* und die aus rtfSkipGroups werden übersprungen.
func rtfText(data []byte) string {
	var out textSink
	type group struct {
		skip   bool
		ucSkip int
	}
	stack := []group{{ucSkip: 1}}
	cur := func() *group { return &stack[len(stack)-1] }
	pendingSkip := 0 // Ersatzzeichen nach \uN, die noch zu überspringen sind
	dec := charmap.Windows1252
	emit := func(s string) {
		if !cur().skip {
			out.write(s)
		}
	}
	for i := 0; i < len(data) && !out.full(); {
		c := data[i]
		switch c {
		case '{':
			if len(stack) >= maxXMLDepth {
				return out.String()
			}
			stack = append(stack, *cur())
			i++
			continue
		case '}':
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
			pendingSkip = 0
			i++
			continue
		case '\r', '\n':
			i++
			continue
		case '\\':
		default:
			if pendingSkip > 0 {
				pendingSkip--
			} else {
				// Text bis zum nächsten Sonderzeichen in einem Stück, als Windows-1252.
				j := i
				for j < len(data) && data[j] != '\\' && data[j] != '{' && data[j] != '}' && data[j] != '\r' && data[j] != '\n' {
					j++
				}
				if s, err := dec.NewDecoder().Bytes(data[i:j]); err == nil {
					emit(string(s))
				}
				i = j
				continue
			}
			i++
			continue
		}
		// Steuerwort oder Steuerzeichen.
		i++
		if i >= len(data) {
			break
		}
		c = data[i]
		switch {
		case c == '\\' || c == '{' || c == '}':
			if pendingSkip > 0 {
				pendingSkip--
			} else {
				emit(string(c))
			}
			i++
		case c == '\'':
			if i+2 < len(data) {
				if v, err := strconv.ParseUint(string(data[i+1:i+3]), 16, 8); err == nil {
					if pendingSkip > 0 {
						pendingSkip--
					} else if s, err := dec.NewDecoder().Bytes([]byte{byte(v)}); err == nil {
						emit(string(s))
					}
				}
			}
			i += 3
		case c == '*':
			cur().skip = true
			i++
		case c == '~':
			emit(" ")
			i++
		case c == '-' || c == '_':
			i++
		case c == '\r' || c == '\n':
			emit("\n")
			i++
		case isASCIILetter(c):
			j := i
			for j < len(data) && isASCIILetter(data[j]) {
				j++
			}
			word := string(data[i:j])
			k := j
			if k < len(data) && (data[k] == '-' || (data[k] >= '0' && data[k] <= '9')) {
				k++
				for k < len(data) && data[k] >= '0' && data[k] <= '9' {
					k++
				}
			}
			param, hasParam := 0, k > j
			if hasParam {
				param, _ = strconv.Atoi(string(data[j:k]))
			}
			if k < len(data) && data[k] == ' ' {
				k++
			}
			i = k
			switch {
			case rtfSkipGroups[word]:
				cur().skip = true
			case word == "par" || word == "line" || word == "sect" || word == "page" || word == "row":
				emit("\n")
			case word == "tab" || word == "cell":
				emit("\t")
			case word == "uc" && hasParam:
				cur().ucSkip = param
			case word == "u" && hasParam:
				if param < 0 {
					param += 65536
				}
				r := rune(param)
				if !utf8.ValidRune(r) {
					r = utf8.RuneError
				}
				emit(string(r))
				pendingSkip = cur().ucSkip
			case word == "emdash":
				emit("-")
			case word == "endash":
				emit("-")
			case word == "lquote" || word == "rquote":
				emit("'")
			case word == "ldblquote" || word == "rdblquote":
				emit("\"")
			case word == "bullet":
				emit("*")
			}
		default:
			i++
		}
	}
	s := out.String()
	// Zeilen nur aus Leerraum zusammenfassen.
	lines := strings.Split(s, "\n")
	var keep bytes.Buffer
	blank := false
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			if blank {
				continue
			}
			blank = true
		} else {
			blank = false
		}
		keep.WriteString(l)
		keep.WriteByte('\n')
	}
	return strings.TrimSpace(keep.String())
}

func isASCIILetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// isOfficeName: Datei, deren Text officeText liest.
func isOfficeName(name string) bool {
	return officeExtensions[strings.ToLower(path.Ext(name))]
}
