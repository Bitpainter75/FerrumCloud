package files

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestInspectXLSXReasons(t *testing.T) {
	ws := func(inner string) string {
		return `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData/>` + inner + `</worksheet>`
	}
	cases := []struct {
		name     string
		sheet    string
		extra    map[string]string
		blockers string
		losses   string
	}{
		{"plain", "", nil, "", ""},
		{"empty protection", ws(`<sheetProtection sheet="0"/>`), map[string]string{"xl/workbook.xml": `<workbook><workbookProtection/><sheets/></workbook>`}, "", ""},
		{"sheet protection", ws(`<sheetProtection password="CC1A" sheet="1" objects="1"/>`), nil, "protection", ""},
		{"workbook protection", "", map[string]string{"xl/workbook.xml": `<workbook><workbookProtection lockStructure="1"/><sheets/></workbook>`}, "protection", ""},
		{"filter", ws(`<autoFilter ref="A1:B5"/>`), nil, "filter", ""},
		{"validation x14", ws(`<extLst><ext><x14:dataValidations count="1"/></ext></extLst>`), nil, "validation", ""},
		{"sparklines", ws(`<extLst><ext><x14:sparklineGroups/></ext></extLst>`), nil, "sparklines", ""},
		{"comments", ws(`<legacyDrawing r:id="rId1"/>`), map[string]string{"xl/comments1.xml": "<comments/>", "xl/drawings/vmlDrawing1.vml": "<xml/>"}, "comments,drawings", ""},
		{"image", ws(`<drawing r:id="rId1"/>`), map[string]string{"xl/media/image1.png": "x"}, "drawings", ""},
		{"table", "", map[string]string{"xl/tables/table1.xml": "<table/>"}, "tables", ""},
		{"pivot", "", map[string]string{"xl/pivotTables/pivotTable1.xml": "<p/>", "xl/pivotCache/pivotCacheDefinition1.xml": "<p/>"}, "pivots", ""},
		{"macros", "", map[string]string{"xl/vbaProject.bin": "x"}, "macros", ""},
		{"print", ws(`<pageMargins left="0.7"/><pageSetup paperSize="9" orientation="portrait"/>`), nil, "", "print"},
		{"tab color", `<worksheet><sheetPr><tabColor rgb="FFFF0000"/></sheetPr><sheetData/></worksheet>`, nil, "", "tabColor"},
		{"rich text", "", map[string]string{"xl/sharedStrings.xml": `<sst><si><r><rPr><b/></rPr><t>fett</t></r></si></sst>`}, "", "richText"},
		{"plain strings", "", map[string]string{"xl/sharedStrings.xml": `<sst><si><t>a &lt;r&gt; b</t></si><si><t>x</t><rPh><t>y</t></rPh></si></sst>`}, "", ""},
		{"core title", "", map[string]string{"docProps/core.xml": `<cp:coreProperties><dc:title>Titel</dc:title><dc:creator>x</dc:creator></cp:coreProperties>`}, "", "properties"},
		{"core empty", "", map[string]string{"docProps/core.xml": `<cp:coreProperties><dc:title/><dc:creator>x</dc:creator></cp:coreProperties>`}, "", ""},
		{"text mentions", ws(`<x><is><t>&lt;autoFilter&gt; and &lt;drawing</t></is></x>`), nil, "", ""},
	}
	for _, c := range cases {
		b, l, err := inspectXLSX(xlsxWith(t, c.sheet, c.extra))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if strings.Join(b, ",") != c.blockers || strings.Join(l, ",") != c.losses {
			t.Errorf("%s: blockers %v losses %v, want %q %q", c.name, b, l, c.blockers, c.losses)
		}
	}
	if _, _, err := inspectXLSX([]byte("PK\x03\x04 kaputt")); err == nil {
		t.Error("broken zip accepted")
	}
	// Ein ZIP ohne Mappe ist keine Tabelle (etwa ein umbenanntes Word-Dokument).
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("word/document.xml")
	io.WriteString(w, "<w/>")
	zw.Close()
	if _, _, err := inspectXLSX(buf.Bytes()); err == nil {
		t.Error("docx accepted as sheet")
	}
}

// Ein Element, das genau an der Grenze zweier gelesener Stücke liegt, wird trotzdem erkannt.
func TestInspectXLSXChunkBoundary(t *testing.T) {
	for _, pad := range []int{1<<20 - 20, 1<<20 - 5, 1<<20 - 1, 1 << 20} {
		sheet := `<worksheet><sheetData><row><c><is><t>` + strings.Repeat("x", pad) + `</t></is></c></row></sheetData><sheetProtection sheet="1" algorithmName="SHA-512" hashValue="` + strings.Repeat("A", 200) + `"/></worksheet>`
		b, _, err := inspectXLSX(xlsxWith(t, sheet, nil))
		if err != nil || strings.Join(b, ",") != "protection" {
			t.Errorf("pad %d: %v %v", pad, b, err)
		}
	}
}
