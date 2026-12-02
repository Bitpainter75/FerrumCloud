package files

import (
	"archive/zip"
	"bytes"
	"io"
	"regexp"
	"sort"
	"strings"
)

// Prüfung einer Tabelle vor dem Bearbeiten: was enthält die Datei, das der Tabelleneditor beim
// Speichern nicht erhalten kann? Grundlage sind Rundreisen mit Beispieldateien (XLSX laden, eine
// Zelle ändern, speichern, vergleichen); was dabei verloren ging, steht hier.
//
// Zwei Stufen:
//   - blockers: Inhalt ginge verloren (Diagramme, Bilder, Kommentare, Tabellenobjekte,
//     Pivot-Tabellen, Datenüberprüfung, Filter, Schutz, Makros, ...). Die Datei öffnet nur zum
//     Lesen; bearbeiten geht als Kopie.
//   - losses: nur Gestaltung oder Angaben am Rand (Druckeinstellungen, Farbe der Blattreiter,
//     Formatierung innerhalb einer Zelle, Dokumenteigenschaften). Bearbeiten geht, die
//     Oberfläche nennt sie und fragt vor dem ersten Speichern.
//
// Die Schlüssel übersetzt die Oberfläche (office.reason.<schlüssel>).

// sheetPartRules: Teile des Pakets, deren Inhalt beim Speichern wegfiele.
var sheetPartRules = []struct {
	prefix string
	reason string
}{
	{"xl/charts/", "charts"},
	{"xl/chartsheets/", "charts"},
	{"xl/drawings/", "drawings"},
	{"xl/media/", "drawings"},
	{"xl/comments", "comments"},
	{"xl/threadedcomments/", "comments"},
	{"xl/persons/", "comments"},
	{"xl/tables/", "tables"},
	{"xl/pivottables/", "pivots"},
	{"xl/pivotcache/", "pivots"},
	{"xl/vbaproject.bin", "macros"},
	{"xl/macrosheets/", "macros"},
	{"xl/dialogsheets/", "macros"},
	{"xl/externallinks/", "externalLinks"},
	{"xl/embeddings/", "objects"},
	{"xl/activex/", "objects"},
	{"xl/ctrlprops/", "objects"},
	{"xl/slicers/", "slicers"},
	{"xl/slicercaches/", "slicers"},
	{"xl/timelines/", "slicers"},
	{"xl/timelinecaches/", "slicers"},
	{"xl/querytables/", "connections"},
	{"xl/connections.xml", "connections"},
	{"customxml/", "properties"},
	{"docprops/custom.xml", "properties"},
}

// Elemente in Blättern und Mappe. Text in XML steht immer maskiert ("&lt;"), ein "<" mit
// Elementnamen ist also stets ein echtes Element.
var (
	sheetBlockElems = map[string]string{
		"dataValidations":  "validation",
		"dataValidation":   "validation",
		"autoFilter":       "filter",
		"sortState":        "filter",
		"sheetProtection":  "protection",
		"protectedRanges":  "protection",
		"sparklineGroups":  "sparklines",
		"legacyDrawing":    "comments",
		"legacyDrawingHF":  "print",
		"drawing":          "drawings",
		"oleObjects":       "objects",
		"controls":         "objects",
		"scenarios":        "other",
		"dataConsolidate":  "other",
		"customProperties": "properties",
		"pageSetup":        "print",
		"headerFooter":     "print",
		"printOptions":     "print",
		"rowBreaks":        "print",
		"colBreaks":        "print",
		"tabColor":         "tabColor",
		"customSheetViews": "views",
	}
	workbookElems = map[string]string{
		"workbookProtection":  "protection",
		"fileSharing":         "protection",
		"customWorkbookViews": "views",
	}
	// Elemente, die nur Gestaltung oder Angaben am Rand betreffen (zweite Stufe).
	lossReasons = map[string]bool{"print": true, "tabColor": true, "richText": true, "properties": true, "views": true}
	// Schutz ist nur mit diesen Angaben eingeschaltet.
	protectionOn = map[string]*regexp.Regexp{
		"sheetProtection":    regexp.MustCompile(`\bsheet="(1|true)"`),
		"workbookProtection": regexp.MustCompile(`\b(lockStructure|lockWindows|lockRevision)="(1|true)"|\b(workbookPassword|workbookHashValue|revisionsPassword)=`),
	}
	protectionPattern = regexp.MustCompile(`<(?:[A-Za-z0-9_]+:)?(sheetProtection|workbookProtection)\b([^<>]*)>`)
	// Gruppe 1 ist das Präfix, Gruppe 2 der Elementname. Gesucht wird nach dem Namen allein und,
	// für Namen, die es in mehreren Namensräumen gibt, mit Präfix (etwa "w14:shadow" neben
	// "w:shadow").
	elemPattern = regexp.MustCompile(`<(?:([A-Za-z0-9_]+):)?([A-Za-z]+)[\s/>]`)
	// Angaben in docProps/core.xml, die der Editor nicht zurückschreibt.
	coreProps = regexp.MustCompile(`<(?:[A-Za-z0-9_]+:)?(title|subject|description|keywords|category)\b[^>]*>[^<\s]`)
)

// maxInspectPart begrenzt, wie viel eines einzelnen Teils entpackt gelesen wird.
const maxInspectPart = 512 << 20

// inspectXLSX nennt, was beim Speichern einer XLSX-Datei verloren ginge. Ein Fehler heißt: keine
// lesbare XLSX-Datei.
func inspectXLSX(data []byte) (blockers, losses []string, err error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, errOfficeInvalid
	}
	found := map[string]bool{}
	hasWorkbook := false
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		if name == "xl/workbook.xml" {
			hasWorkbook = true
		}
		for _, r := range sheetPartRules {
			if strings.HasPrefix(name, r.prefix) {
				found[r.reason] = true
			}
		}
		switch {
		case strings.HasPrefix(name, "xl/worksheets/") && strings.HasSuffix(name, ".xml"):
			if err := scanElems(f, sheetBlockElems, found); err != nil {
				return nil, nil, err
			}
		case name == "xl/workbook.xml":
			if err := scanElems(f, workbookElems, found); err != nil {
				return nil, nil, err
			}
		case name == "xl/sharedstrings.xml":
			// Formatierte Teile innerhalb einer Zelle (Elemente <r>) werden zu schlichtem Text.
			if err := scanElems(f, map[string]string{"r": "richText"}, found); err != nil {
				return nil, nil, err
			}
		case name == "docprops/core.xml":
			if hit, err := partMatches(f, coreProps); err != nil {
				return nil, nil, err
			} else if hit {
				found["properties"] = true
			}
		}
	}
	if !hasWorkbook {
		return nil, nil, errOfficeInvalid
	}
	for r := range found {
		if lossReasons[r] {
			losses = append(losses, r)
		} else {
			blockers = append(blockers, r)
		}
	}
	sort.Strings(blockers)
	sort.Strings(losses)
	return blockers, losses, nil
}

// scanElems sucht in einem Teil nach den Elementen aus elems und merkt deren Gründe. Gelesen
// wird in Stücken mit Überlappung, damit große Blätter nicht ganz im Speicher liegen.
func scanElems(f *zip.File, elems map[string]string, found map[string]bool) error {
	rc, err := f.Open()
	if err != nil {
		return errOfficeInvalid
	}
	defer rc.Close()
	const chunk = 1 << 20
	const overlap = 4096
	buf := make([]byte, 0, chunk+overlap)
	var total int64
	tmp := make([]byte, chunk)
	for {
		n, rerr := rc.Read(tmp)
		total += int64(n)
		if total > maxInspectPart {
			return errOfficeTooLarge
		}
		buf = append(buf, tmp[:n]...)
		for _, m := range elemPattern.FindAllSubmatch(buf, -1) {
			local := string(m[2])
			if _, ok := protectionOn[local]; ok {
				continue
			}
			if r, ok := elems[local]; ok {
				found[r] = true
			} else if len(m[1]) > 0 {
				if r, ok := elems[string(m[1])+":"+local]; ok {
					found[r] = true
				}
			}
		}
		// Schutz zählt nur, wenn er eingeschaltet ist; manche Programme schreiben ein leeres
		// Element.
		for _, m := range protectionPattern.FindAllSubmatch(buf, -1) {
			if _, ok := elems[string(m[1])]; ok && protectionOn[string(m[1])].Match(m[2]) {
				found["protection"] = true
			}
		}
		if len(buf) > overlap {
			buf = append(buf[:0], buf[len(buf)-overlap:]...)
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return errOfficeInvalid
		}
	}
}

func partMatches(f *zip.File, re *regexp.Regexp) (bool, error) {
	rc, err := f.Open()
	if err != nil {
		return false, errOfficeInvalid
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, 4<<20))
	if err != nil {
		return false, errOfficeInvalid
	}
	return re.Match(data), nil
}
