package files

import (
	"archive/zip"
	"bytes"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Textdokumente (DOCX) im Office-Editor. Der Editor im Browser liest und schreibt die Datei
// selbst (Format "raw"); der Server prüft beim Öffnen, was beim Speichern verloren ginge, und legt
// neue, leere Dokumente an.
//
// Grundlage der Prüfung sind Rundreisen mit Beispieldateien (DOCX laden, ein Wort ändern,
// speichern, Teile vergleichen). Erhalten blieben dabei Formatvorlagen, Zeichen- und
// Absatzformate, Listen, Tabellen (auch verbundene und verschachtelte), Bilder (auch in Kopf- und
// Fußzeilen und als VML), Kopf- und Fußzeilen samt Feldern, Fußnoten, Kommentare, nachverfolgte
// Änderungen, Seiteneinrichtung, Abschnitte, Inhaltsverzeichnis und andere Felder, Lesezeichen,
// Links, Textfelder, Formen, Diagramme, Inhaltssteuerelemente, alte Formularfelder,
// Dokumenteigenschaften, Thema und weitere Teile des Pakets.
//
// Zwei Stufen wie bei Tabellen:
//   - blockers: Inhalt ginge verloren oder die Datei wäre danach beschädigt (Verweise auf
//     Endnoten fallen weg, eingebettete Objekte und Fremdinhalte verlieren ihre Beziehung,
//     Dokumentschutz verhindert jede Änderung, Makros, Filialdokumente). Nur lesen, bearbeiten
//     als Kopie.
//   - losses: nur Darstellung am Rand (Ersatzdarstellung von Textfeldern und Formen für alte
//     Programme, Texteffekte, Absatzformat um Formeln). Bearbeiten mit einmaliger Rückfrage.

var (
	// docPartRules: Teile des Pakets, deren Inhalt beim Speichern wegfiele.
	docPartRules = []struct {
		prefix string
		reason string
	}{
		{"word/embeddings/", "objects"},
		{"word/activex/", "objects"},
		{"word/vbaproject.bin", "macros"},
		{"word/vbadata.xml", "macros"},
	}
	// Elemente in Textteilen (Dokument, Kopf- und Fußzeilen, Fußnoten).
	docElems = map[string]string{
		"endnoteReference": "endnotes",
		"OLEObject":        "objects",
		"control":          "objects",
		"altChunk":         "chunks",
		"subDoc":           "subdocs",
		"Fallback":         "shapes",
		"oMathPara":        "math",
		// Texteffekte aus Word 2010 (Kontur, Füllung, Schatten, Leuchten, Spiegelung, 3D); das
		// ältere w:shadow bleibt erhalten.
		"w14:textOutline": "effects",
		"w14:textFill":    "effects",
		"w14:glow":        "effects",
		"w14:shadow":      "effects",
		"w14:reflection":  "effects",
		"w14:props3d":     "effects",
		"w14:scene3d":     "effects",
	}
	docLossReasons = map[string]bool{"shapes": true, "effects": true, "math": true}
	// Dokumentschutz zählt nur, wenn er durchgesetzt ist.
	docProtection = regexp.MustCompile(`<(?:[A-Za-z0-9_]+:)?documentProtection\b[^<>]*\benforcement="(1|true|on)"`)
)

// isDocTextPart: Teile mit Text des Dokuments.
func isDocTextPart(name string) bool {
	if !strings.HasPrefix(name, "word/") || !strings.HasSuffix(name, ".xml") || strings.Count(name, "/") != 1 {
		return false
	}
	base := strings.TrimPrefix(name, "word/")
	return base == "document.xml" || strings.HasPrefix(base, "header") || strings.HasPrefix(base, "footer") ||
		base == "footnotes.xml" || base == "endnotes.xml" || base == "comments.xml"
}

// inspectDOCX nennt, was beim Speichern eines Textdokuments verloren ginge. Ein Fehler heißt: kein
// lesbares Textdokument.
func inspectDOCX(data []byte) (blockers, losses []string, err error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, nil, errOfficeInvalid
	}
	found := map[string]bool{}
	hasDocument := false
	for _, f := range zr.File {
		name := strings.ToLower(f.Name)
		if name == "word/document.xml" {
			hasDocument = true
		}
		for _, r := range docPartRules {
			if strings.HasPrefix(name, r.prefix) {
				found[r.reason] = true
			}
		}
		switch {
		case isDocTextPart(name):
			if err := scanElems(f, docElems, found); err != nil {
				return nil, nil, err
			}
		case name == "word/settings.xml":
			if hit, err := partMatches(f, docProtection); err != nil {
				return nil, nil, err
			} else if hit {
				found["docProtection"] = true
			}
		}
	}
	if !hasDocument {
		return nil, nil, errOfficeInvalid
	}
	for r := range found {
		if docLossReasons[r] {
			losses = append(losses, r)
		} else {
			blockers = append(blockers, r)
		}
	}
	sort.Strings(blockers)
	sort.Strings(losses)
	return blockers, losses, nil
}

// validDOCX prüft eine gespeicherte Datei: ein ZIP-Paket mit word/document.xml.
func validDOCX(data []byte) bool {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, f := range zr.File {
		if strings.EqualFold(f.Name, "word/document.xml") {
			return true
		}
	}
	return false
}

// newDOCX baut ein leeres Textdokument: ein leerer Absatz, Formatvorlagen für Standard, Titel und
// Überschriften, Papierformat A4 (Deutsch) bzw. Letter (Englisch), Sprache der Oberfläche.
func newDOCX(lang string) ([]byte, error) {
	langTag, pgSz := "en-US", `<w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/>`
	if lang == "de" {
		langTag, pgSz = "de-DE", `<w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1417" w:right="1417" w:bottom="1134" w:left="1417" w:header="708" w:footer="708" w:gutter="0"/>`
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	const w = `xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`
	const rel = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	heading := func(id, name string, level, size int) string {
		return `<w:style w:type="paragraph" w:styleId="` + id + `"><w:name w:val="` + name + `"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:uiPriority w:val="9"/><w:qFormat/>` +
			`<w:pPr><w:keepNext/><w:keepLines/><w:spacing w:before="240" w:after="80"/><w:outlineLvl w:val="` + strconv.Itoa(level) + `"/></w:pPr>` +
			`<w:rPr><w:b/><w:sz w:val="` + strconv.Itoa(size) + `"/><w:szCs w:val="` + strconv.Itoa(size) + `"/></w:rPr></w:style>`
	}
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
			`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
			`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>` +
			`<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>` +
			`<Override PartName="/word/settings.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.settings+xml"/>` +
			`<Override PartName="/word/fontTable.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.fontTable+xml"/>` +
			`<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>` +
			`<Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + rel + `/officeDocument" Target="word/document.xml"/>` +
			`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>` +
			`<Relationship Id="rId3" Type="` + rel + `/extended-properties" Target="docProps/app.xml"/></Relationships>`},
		{"word/document.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<w:document ` + w + ` xmlns:r="` + rel + `"><w:body><w:p><w:pPr><w:pStyle w:val="Normal"/></w:pPr></w:p>` +
			`<w:sectPr>` + pgSz + `<w:cols w:space="708"/></w:sectPr></w:body></w:document>`},
		{"word/_rels/document.xml.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Type="` + rel + `/styles" Target="styles.xml"/>` +
			`<Relationship Id="rId2" Type="` + rel + `/settings" Target="settings.xml"/>` +
			`<Relationship Id="rId3" Type="` + rel + `/fontTable" Target="fontTable.xml"/></Relationships>`},
		{"word/styles.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<w:styles ` + w + `><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Calibri" w:eastAsia="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/>` +
			`<w:sz w:val="22"/><w:szCs w:val="22"/><w:lang w:val="` + langTag + `" w:eastAsia="en-US" w:bidi="ar-SA"/></w:rPr></w:rPrDefault>` +
			`<w:pPrDefault><w:pPr><w:spacing w:after="160" w:line="259" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>` +
			`<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>` +
			`<w:style w:type="character" w:default="1" w:styleId="DefaultParagraphFont"><w:name w:val="Default Paragraph Font"/><w:uiPriority w:val="1"/><w:semiHidden/><w:unhideWhenUsed/></w:style>` +
			`<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:uiPriority w:val="10"/><w:qFormat/>` +
			`<w:pPr><w:spacing w:after="80" w:line="240" w:lineRule="auto"/></w:pPr><w:rPr><w:sz w:val="56"/><w:szCs w:val="56"/></w:rPr></w:style>` +
			heading("Heading1", "heading 1", 0, 32) + heading("Heading2", "heading 2", 1, 28) + heading("Heading3", "heading 3", 2, 24) +
			`<w:style w:type="table" w:default="1" w:styleId="TableNormal"><w:name w:val="Normal Table"/><w:uiPriority w:val="99"/><w:semiHidden/><w:unhideWhenUsed/>` +
			`<w:tblPr><w:tblInd w:w="0" w:type="dxa"/><w:tblCellMar><w:top w:w="0" w:type="dxa"/><w:left w:w="108" w:type="dxa"/><w:bottom w:w="0" w:type="dxa"/><w:right w:w="108" w:type="dxa"/></w:tblCellMar></w:tblPr></w:style>` +
			`</w:styles>`},
		{"word/settings.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<w:settings ` + w + `><w:zoom w:percent="100"/><w:defaultTabStop w:val="708"/><w:characterSpacingControl w:val="doNotCompress"/>` +
			`<w:compat><w:compatSetting w:name="compatibilityMode" w:uri="http://schemas.microsoft.com/office/word" w:val="15"/></w:compat></w:settings>`},
		{"word/fontTable.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<w:fonts ` + w + `><w:font w:name="Calibri"><w:family w:val="swiss"/><w:pitch w:val="variable"/></w:font></w:fonts>`},
		{"docProps/core.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">` +
			`<dcterms:created xsi:type="dcterms:W3CDTF">` + now + `</dcterms:created><dcterms:modified xsi:type="dcterms:W3CDTF">` + now + `</dcterms:modified></cp:coreProperties>`},
		{"docProps/app.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" +
			`<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"><Application>FerrumCloud</Application></Properties>`},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, p := range parts {
		fw, err := zw.Create(p.name)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(fw, p.body); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
