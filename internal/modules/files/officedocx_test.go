package files

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

// docxWith baut ein kleines DOCX-Paket; body ist der Inhalt von w:body, extra sind weitere Teile.
func docxWith(t *testing.T, body string, extra map[string]string) []byte {
	t.Helper()
	parts := map[string]string{
		"[Content_Types].xml": `<Types/>`,
		"word/document.xml": `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:w14="http://schemas.microsoft.com/office/word/2010/wordml"><w:body>` +
			body + `<w:sectPr/></w:body></w:document>`,
		"word/styles.xml": `<w:styles/>`,
	}
	for k, v := range extra {
		parts[k] = v
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range parts {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, content)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Die Fälle folgen den Rundreisen mit dem Editor (siehe officedocx.go).
func TestInspectDOCXReasons(t *testing.T) {
	para := `<w:p><w:r><w:t>Hallo</w:t></w:r></w:p>`
	cases := []struct {
		name     string
		body     string
		extra    map[string]string
		blockers string
		losses   string
	}{
		{"plain", para, nil, "", ""},
		// Erhalten: Kommentare, Änderungen, Fußnoten, Bilder, Felder, Textfelder ohne Ersatz.
		{"kept", para + `<w:p><w:commentRangeStart w:id="0"/><w:ins w:id="1"><w:r><w:t>x</w:t></w:r></w:ins><w:del w:id="2"><w:r><w:delText>y</w:delText></w:r></w:del>` +
			`<w:r><w:footnoteReference w:id="1"/></w:r><w:r><w:drawing/></w:r><w:fldSimple w:instr=" PAGE "/><w:r><w:rPr><w:shadow/><w14:ligatures w14:val="standard"/></w:rPr></w:r></w:p>`,
			map[string]string{"word/comments.xml": "<w:comments/>", "word/footnotes.xml": "<w:footnotes/>", "word/media/image1.png": "x", "word/charts/chart1.xml": "<c/>"}, "", ""},
		{"endnote", `<w:p><w:r><w:endnoteReference w:id="1"/></w:r></w:p>`, map[string]string{"word/endnotes.xml": "<w:endnotes/>"}, "endnotes", ""},
		{"endnotes part only", para, map[string]string{"word/endnotes.xml": `<w:endnotes><w:endnote w:type="separator" w:id="-1"/></w:endnotes>`}, "", ""},
		{"ole", `<w:p><w:r><w:object><o:OLEObject Type="Embed" r:id="rId9"/></w:object></w:r></w:p>`, map[string]string{"word/embeddings/oleObject1.bin": "x"}, "objects", ""},
		{"activex", `<w:p><w:r><w:object><w:control r:id="rId9"/></w:object></w:r></w:p>`, nil, "objects", ""},
		{"altchunk", para + `<w:altChunk r:id="rId9"/>`, nil, "chunks", ""},
		{"subdoc", `<w:p><w:subDoc r:id="rId9"/></w:p>`, nil, "subdocs", ""},
		{"macros", para, map[string]string{"word/vbaProject.bin": "x"}, "macros", ""},
		{"protection", para, map[string]string{"word/settings.xml": `<w:settings><w:documentProtection w:edit="readOnly" w:enforcement="1"/></w:settings>`}, "docProtection", ""},
		{"protection off", para, map[string]string{"word/settings.xml": `<w:settings><w:documentProtection w:edit="readOnly" w:enforcement="0"/></w:settings>`}, "", ""},
		{"fallback", `<w:p><w:r><mc:AlternateContent><mc:Choice Requires="wps"><w:drawing/></mc:Choice><mc:Fallback><w:pict/></mc:Fallback></mc:AlternateContent></w:r></w:p>`, nil, "", "shapes"},
		{"effects", `<w:p><w:r><w:rPr><w14:glow w14:rad="1"/></w:rPr><w:t>x</w:t></w:r></w:p>`, nil, "", "effects"},
		{"effects in header", para, map[string]string{"word/header1.xml": `<w:hdr><w:p><w:r><w:rPr><w14:textOutline/></w:rPr></w:r></w:p></w:hdr>`}, "", "effects"},
		{"math", `<w:p><m:oMathPara><m:oMath/></m:oMathPara></w:p>`, nil, "", "math"},
		{"text mentions", `<w:p><w:r><w:t>&lt;w:altChunk&gt; &lt;mc:Fallback&gt;</w:t></w:r></w:p>`, nil, "", ""},
		{"both", `<w:p><w:r><w:endnoteReference w:id="1"/></w:r><w:r><w:rPr><w14:shadow/></w:rPr></w:r></w:p>`, nil, "endnotes", "effects"},
	}
	for _, c := range cases {
		b, l, err := inspectDOCX(docxWith(t, c.body, c.extra))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if strings.Join(b, ",") != c.blockers || strings.Join(l, ",") != c.losses {
			t.Errorf("%s: blockers %v losses %v, want %q %q", c.name, b, l, c.blockers, c.losses)
		}
	}
	if _, _, err := inspectDOCX([]byte("PK\x03\x04 kaputt")); err == nil {
		t.Error("broken zip accepted")
	}
	// Eine Tabelle ist kein Textdokument.
	if _, _, err := inspectDOCX(xlsxWith(t, "", nil)); err == nil {
		t.Error("xlsx accepted as document")
	}
}

func TestNewDOCX(t *testing.T) {
	for _, lang := range []string{"de", "en", ""} {
		data, err := newDOCX(lang)
		if err != nil {
			t.Fatal(err)
		}
		if !validDOCX(data) {
			t.Fatalf("%s: not a docx", lang)
		}
		b, l, err := inspectDOCX(data)
		if err != nil || len(b) != 0 || len(l) != 0 {
			t.Fatalf("%s: %v %v %v", lang, b, l, err)
		}
		zr, _ := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		var styles, doc string
		for _, f := range zr.File {
			rc, _ := f.Open()
			s, _ := io.ReadAll(rc)
			rc.Close()
			switch f.Name {
			case "word/styles.xml":
				styles = string(s)
			case "word/document.xml":
				doc = string(s)
			}
		}
		wantLang, wantW := `w:val="en-US"`, `w:w="12240"`
		if lang == "de" {
			wantLang, wantW = `w:val="de-DE"`, `w:w="11906"`
		}
		if !strings.Contains(styles, wantLang) || !strings.Contains(doc, wantW) || !strings.Contains(styles, `w:styleId="Heading1"`) {
			t.Fatalf("%s: language or page size missing", lang)
		}
	}
}

func TestOfficeDocxFlow(t *testing.T) {
	e := newEnv(t)
	a := e.personal(e.anna)

	// Werkzeuge: Textdokumente gehen immer, auch ohne sheetconv.
	var tools map[string]bool
	e.do(e.anna, "GET", "/office/tools", nil).json(t, &tools)
	if !tools["doc"] || tools["sheet"] {
		t.Fatalf("tools: %v", tools)
	}

	// Neu anlegen in der Sprache der Oberfläche.
	r := e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "Brief.docx", "lang": "de"})
	var res officeSaveResult
	r.json(t, &res)
	if r.code != 200 || res.Path != "Brief.docx" {
		t.Fatalf("new: %d %s", r.code, r.body)
	}

	// Angaben: Art doc, verfügbar ohne sheetconv, keine Befunde.
	var info officeInfo
	r = e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "Brief.docx"), nil)
	r.json(t, &info)
	if r.code != 200 || info.Kind != "doc" || !info.Available || !info.CanWrite || len(info.Blockers)+len(info.Losses) != 0 {
		t.Fatalf("info: %d %+v", r.code, info)
	}

	// Datei so, wie sie ist, mit passendem etag.
	r = e.do(e.anna, "GET", "/office/file?"+officeQuery(a.ID, "Brief.docx"), nil)
	if r.code != 200 || r.header.Get("ETag") != `"`+info.ETag+`"` || textETag(r.body) != info.ETag || r.header.Get("Cache-Control") != "no-store" {
		t.Fatalf("file: %d %v", r.code, r.header)
	}
	// Tabellen gehen nicht über diesen Weg, Textdokumente nicht über /office/sheet.
	e.upload(e.anna, a.ID, "", "t.xlsx", string(xlsxWith(t, "", nil)))
	if r := e.do(e.anna, "GET", "/office/file?"+officeQuery(a.ID, "t.xlsx"), nil); r.code != 415 {
		t.Fatalf("xlsx via file: %d", r.code)
	}
	if r := e.do(e.anna, "GET", "/office/sheet?"+officeQuery(a.ID, "Brief.docx"), nil); r.code != 415 {
		t.Fatalf("docx via sheet: %d", r.code)
	}
	if r := e.do(e.ben, "GET", "/office/file?"+officeQuery(a.ID, "Brief.docx"), nil); r.code != 404 {
		t.Fatalf("ben: %d", r.code)
	}

	// Speichern (raw): alter Stand als Version, neues etag; falsches etag ergibt 409.
	next := docxWith(t, `<w:p><w:r><w:t>Hallo</w:t></w:r></w:p>`, nil)
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "etag", info.ETag, "format", "raw"), next)
	var saved officeSaveResult
	r.json(t, &saved)
	if r.code != 200 || saved.ETag != textETag(next) {
		t.Fatalf("save: %d %s", r.code, r.body)
	}
	var n int
	e.db.QueryRow("SELECT COUNT(*) FROM file_versions WHERE path = 'Brief.docx'").Scan(&n)
	if n != 1 {
		t.Fatalf("versions: %d", n)
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "etag", info.ETag, "format", "raw"), next); r.code != 409 {
		t.Fatalf("stale etag: %d", r.code)
	}
	// Kein Textdokument (Tabelle, kein ZIP) wird nicht gespeichert; das interne Format der
	// Tabellen gilt hier nicht.
	for _, body := range [][]byte{xlsxWith(t, "", nil), []byte("kein zip")} {
		if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "etag", saved.ETag, "format", "raw"), body); r.code != 422 {
			t.Fatalf("invalid body: %d", r.code)
		}
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "etag", saved.ETag, "format", "ironcalc"), next); r.code != 400 {
		t.Fatalf("ironcalc for docx: %d", r.code)
	}
	// Als Kopie: neue Datei daneben, das Original bleibt.
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "format", "raw", "mode", "copy", "name", "Brief (Kopie).docx"), next)
	r.json(t, &res)
	if r.code != 200 || res.Path != "Brief (Kopie).docx" {
		t.Fatalf("copy: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "format", "raw", "mode", "copy", "name", "Brief.xlsx"), next); r.code != 415 {
		t.Fatalf("copy other kind: %d", r.code)
	}

	// Befunde einer Datei mit Endnoten.
	e.upload(e.anna, a.ID, "", "noten.docx", string(docxWith(t, `<w:p><w:r><w:endnoteReference w:id="1"/></w:r></w:p>`, nil)))
	info = officeInfo{}
	e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "noten.docx"), nil).json(t, &info)
	if strings.Join(info.Blockers, ",") != "endnotes" {
		t.Fatalf("endnotes: %+v", info)
	}
}
