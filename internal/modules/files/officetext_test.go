package files

import (
	"archive/zip"
	"bytes"
	"context"
	"net/url"
	"strings"
	"testing"
)

// textZip baut ein ZIP aus Name und Inhalt, in der gegebenen Reihenfolge.
func textZip(t *testing.T, entries ...string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i+1 < len(entries); i += 2 {
		w, err := zw.Create(entries[i])
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(entries[i+1]))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func testDocx(t *testing.T) []byte {
	return textZip(t,
		"[Content_Types].xml", `<Types/>`,
		"word/document.xml", `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>
<w:p><w:r><w:t>Rechnung</w:t></w:r><w:r><w:tab/><w:t xml:space="preserve"> Nr. 4711 &amp; mehr</w:t></w:r></w:p>
<w:p><w:r><w:delText>geloescht</w:delText><w:instrText>PAGE</w:instrText><w:t>Datum 15.03.2026</w:t></w:r></w:p>
</w:body></w:document>`,
		"word/header1.xml", `<w:hdr xmlns:w="x"><w:p><w:r><w:t>Kopfzeile Stadtwerke</w:t></w:r></w:p></w:hdr>`,
		"word/footnotes.xml", `<w:footnotes xmlns:w="x"><w:footnote><w:p><w:r><w:t>Fussnote</w:t></w:r></w:p></w:footnote></w:footnotes>`,
	)
}

func TestOfficeTextFormats(t *testing.T) {
	text := func(ext string, data []byte) string {
		t.Helper()
		s, err := officeText(bytes.NewReader(data), int64(len(data)), ext)
		if err != nil {
			t.Fatalf("%s: %v", ext, err)
		}
		return s
	}

	got := text(".docx", testDocx(t))
	if got != "Rechnung\t Nr. 4711 & mehr\nDatum 15.03.2026\nKopfzeile Stadtwerke\nFussnote" {
		t.Fatalf("docx: %q", got)
	}

	xlsx := textZip(t,
		"xl/sharedStrings.xml", `<sst><si><t>Kunde</t></si><si><r><t>Mei</t></r><r><t>er</t></r><rPh><t>yomi</t></rPh></si></sst>`,
		"xl/worksheets/sheet10.xml", `<worksheet><sheetData><row><c><v>99</v></c></row></sheetData></worksheet>`,
		"xl/worksheets/sheet2.xml", `<worksheet><sheetData><row><c t="s"><v>0</v></c><c><v>42.5</v></c><c t="inlineStr"><is><t>inline</t></is></c><c t="str"><f>A1</f><v>Formel</v></c></row></sheetData></worksheet>`,
	)
	got = text(".xlsx", xlsx)
	if got != "Kunde\nMeier\n42.5\tinline\tFormel\n99" {
		t.Fatalf("xlsx: %q", got)
	}

	pptx := textZip(t,
		"ppt/slides/slide10.xml", `<p:sld xmlns:a="a" xmlns:p="p"><a:p><a:r><a:t>Zehn</a:t></a:r></a:p></p:sld>`,
		"ppt/slides/slide2.xml", `<p:sld xmlns:a="a" xmlns:p="p"><a:p><a:r><a:t>Zwei</a:t></a:r><a:br/><a:r><a:t>Zeile</a:t></a:r></a:p></p:sld>`,
		"ppt/notesSlides/notesSlide2.xml", `<p:notes xmlns:a="a" xmlns:p="p"><a:p><a:r><a:t>Notiz</a:t></a:r></a:p></p:notes>`,
	)
	got = text(".pptx", pptx)
	if got != "Zwei\nZeile\nZehn\nNotiz" {
		t.Fatalf("pptx: %q", got)
	}

	odt := textZip(t,
		"mimetype", "application/vnd.oasis.opendocument.text",
		"content.xml", `<office:document-content xmlns:office="o" xmlns:text="t"><office:automatic-styles><style>x</style></office:automatic-styles>
<office:body><office:text><text:h>Titel</text:h><text:p>Hallo<text:s text:c="3"/>Welt<text:tab/>Ende<text:line-break/>neu <text:span>Zeile</text:span></text:p></office:text></office:body></office:document-content>`,
	)
	got = text(".odt", odt)
	if got != "Titel\nHallo   Welt\tEnde\nneu Zeile" {
		t.Fatalf("odt: %q", got)
	}

	rtf := []byte(`{\rtf1\ansi\deff0{\fonttbl{\f0 Arial;}}{\colortbl;\red0\green0\blue0;}{\*\generator Foo;}` +
		`{\info{\title Geheim}}\f0\fs24 Rechnung f\'fcr M\u228?rz\par Betrag \{100\} \b fett\b0\line Ende}`)
	got = text(".rtf", rtf)
	if got != "Rechnung für März\nBetrag {100} fett\nEnde" {
		t.Fatalf("rtf: %q", got)
	}
}

func TestOfficeTextLimits(t *testing.T) {
	// Kein ZIP: Fehler, kein Absturz.
	if _, err := officeText(strings.NewReader("kein zip"), 8, ".docx"); err == nil {
		t.Fatal("garbage accepted")
	}
	// Tief verschachteltes XML wird abgebrochen, Text davor bleibt.
	deep := `<w:document><w:body><w:p><w:r><w:t>vorher</w:t></w:r></w:p>` + strings.Repeat("<x>", 5000) + `<w:t>tief</w:t>`
	data := textZip(t, "word/document.xml", deep)
	got, err := officeText(bytes.NewReader(data), int64(len(data)), ".docx")
	if err != nil || got != "vorher" {
		t.Fatalf("deep: %q %v", got, err)
	}
	// Ein Eintrag, der entpackt größer ist als das Budget, liefert höchstens das Budget.
	big := `<w:document><w:body><w:p><w:r><w:t>` + strings.Repeat("a", maxOfficeUnpacked+1000) + `</w:t></w:r></w:p></w:body></w:document>`
	data = textZip(t, "word/document.xml", big)
	got, _ = officeText(bytes.NewReader(data), int64(len(data)), ".docx")
	if len(got) > maxText {
		t.Fatalf("text not capped: %d", len(got))
	}
}

// Office-Dateien landen im Suchindex; schon indexierte bekommen ihren Text einmal nachgetragen.
func TestOfficeTextSearch(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "Briefe", "vertrag.docx", string(testDocx(t)))
	if _, err := e.m.index.ScanAll(ctx); err != nil {
		t.Fatal(err)
	}
	search := func(q string) []SearchHit {
		var hits []SearchHit
		e.do(e.anna, "GET", "/search?q="+url.QueryEscape(q), nil).json(t, &hits)
		return hits
	}
	if hits := search("Stadtwerke"); len(hits) != 1 || hits[0].Path != "Briefe/vertrag.docx" {
		t.Fatalf("office text not found: %+v", hits)
	}

	// Stand vor dieser Fassung nachstellen: Datei ohne Text, Fassung 1.
	if _, err := e.m.db.Exec("UPDATE files SET text_state = ? WHERE name = 'vertrag.docx'", textNone); err != nil {
		t.Fatal(err)
	}
	e.m.db.Exec("DELETE FROM files_fts")
	e.m.db.Exec("DELETE FROM settings WHERE key = ?", textVersionKey)
	e.m.index.verDone = false
	if _, err := e.m.index.ScanAll(ctx); err != nil {
		t.Fatal(err)
	}
	if hits := search("Rechnung"); len(hits) != 1 {
		t.Fatalf("existing office file not reindexed: %+v", hits)
	}
	var v string
	e.m.db.QueryRow("SELECT value FROM settings WHERE key = ?", textVersionKey).Scan(&v)
	if v != "2" {
		t.Fatalf("text version: %q", v)
	}
}

func TestDocTextExtensionsHaveReader(t *testing.T) {
	for ext := range docTextExtensions {
		if !textExtensions[ext] && !officeExtensions[ext] {
			t.Errorf("%s has no text reader", ext)
		}
	}
	for ext := range officeExtensions {
		found := false
		for _, list := range textVersionExts {
			for _, x := range list {
				found = found || x == ext
			}
		}
		if !found {
			t.Errorf("%s missing in textVersionExts", ext)
		}
	}
}
