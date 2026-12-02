package files

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bitpainter75/FerrumCloud/internal/eurooffice"
)

// zipWith baut ein kleines ZIP-Paket aus Name zu Inhalt.
func zipWith(t *testing.T, parts map[string]string) []byte {
	t.Helper()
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

// xlsxWith baut ein kleines XLSX-Paket; extra sind weitere Teile, sheet ersetzt das Blatt.
func xlsxWith(t *testing.T, sheet string, extra map[string]string) []byte {
	t.Helper()
	if sheet == "" {
		sheet = `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1"><v>1</v></c></row></sheetData></worksheet>`
	}
	parts := map[string]string{
		"[Content_Types].xml":      `<Types/>`,
		"xl/workbook.xml":          `<workbook><sheets><sheet name="A" sheetId="1"/></sheets></workbook>`,
		"xl/worksheets/sheet1.xml": sheet,
	}
	for k, v := range extra {
		parts[k] = v
	}
	return zipWith(t, parts)
}

// docxWith baut ein kleines DOCX-Paket mit body im Dokument; extra sind weitere Teile.
func docxWith(t *testing.T, body string, extra map[string]string) []byte {
	t.Helper()
	parts := map[string]string{
		"[Content_Types].xml": `<Types/>`,
		"word/document.xml":   `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>` + body + `</w:body></w:document>`,
	}
	for k, v := range extra {
		parts[k] = v
	}
	return zipWith(t, parts)
}

func officeQuery(area int64, p string, extra ...string) string {
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {p}}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	return q.Encode()
}

// useEditor legt Dateien des Euro-Office-Editors (nur VERSION und Vorlagen) an; ohne sie gibt es
// den Editor nicht.
func useEditor(t *testing.T, sheet []byte) {
	t.Helper()
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "VERSION"), []byte("test\n"), 0o644)
	os.MkdirAll(filepath.Join(d, "templates", "default"), 0o755)
	os.WriteFile(filepath.Join(d, "templates", "default", "new.xlsx"), sheet, 0o644)
	t.Setenv("FERRUMCLOUD_EUROOFFICE", d)
	eurooffice.Reset()
	t.Cleanup(eurooffice.Reset)
}

func TestOfficeWithoutEditor(t *testing.T) {
	t.Setenv("FERRUMCLOUD_EUROOFFICE", t.TempDir())
	eurooffice.Reset()
	t.Cleanup(eurooffice.Reset)
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "t.xlsx", string(xlsxWith(t, "", nil)))
	var info officeInfo
	e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "t.xlsx"), nil).json(t, &info)
	if info.Available || info.Kind != "sheet" {
		t.Fatalf("info: %+v", info)
	}
	var tools map[string]bool
	e.do(e.anna, "GET", "/office/tools", nil).json(t, &tools)
	if tools["sheet"] || tools["doc"] {
		t.Fatalf("tools: %v", tools)
	}
	if r := e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "x.docx"}); r.code != 501 {
		t.Fatalf("new without editor: %d", r.code)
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
	useEditor(t, xlsxWith(t, "", nil))
	e := newEnv(t)
	a := e.personal(e.anna)

	var tools map[string]bool
	e.do(e.anna, "GET", "/office/tools", nil).json(t, &tools)
	if !tools["doc"] || !tools["sheet"] || !tools["slide"] || !tools["csv"] {
		t.Fatalf("tools: %v", tools)
	}

	// Neu anlegen in der Sprache der Oberfläche.
	r := e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "Brief.docx", "lang": "de"})
	var res officeSaveResult
	r.json(t, &res)
	if r.code != 200 || res.Path != "Brief.docx" {
		t.Fatalf("new: %d %s", r.code, r.body)
	}
	var info officeInfo
	r = e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "Brief.docx"), nil)
	r.json(t, &info)
	if r.code != 200 || info.Kind != "doc" || !info.Available || !info.CanWrite || info.SaveAs != "" {
		t.Fatalf("info: %d %+v", r.code, info)
	}

	// Datei so, wie sie ist, mit passendem etag.
	r = e.do(e.anna, "GET", "/office/file?"+officeQuery(a.ID, "Brief.docx"), nil)
	if r.code != 200 || r.header.Get("ETag") != `"`+info.ETag+`"` || textETag(r.body) != info.ETag || r.header.Get("Cache-Control") != "no-store" {
		t.Fatalf("file: %d %v", r.code, r.header)
	}
	if r := e.do(e.ben, "GET", "/office/file?"+officeQuery(a.ID, "Brief.docx"), nil); r.code != 404 {
		t.Fatalf("ben: %d", r.code)
	}

	// Speichern: alter Stand als Version, neues etag; falsches etag ergibt 409.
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
	// Kein Textdokument (Tabelle, kein ZIP) wird nicht gespeichert; nur Format raw.
	for _, body := range [][]byte{xlsxWith(t, "", nil), []byte("kein zip")} {
		if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "etag", saved.ETag, "format", "raw"), body); r.code != 422 {
			t.Fatalf("invalid body: %d", r.code)
		}
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Brief.docx", "etag", saved.ETag, "format", "ironcalc"), next); r.code != 400 {
		t.Fatalf("other format: %d", r.code)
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
}

func TestOfficeSavePermissions(t *testing.T) {
	useEditor(t, xlsxWith(t, "", nil))
	e := newEnv(t)
	a := e.personal(e.anna)
	orig := xlsxWith(t, "", nil)
	next := xlsxWith(t, `<worksheet><sheetData/></worksheet>`, nil)
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Geteilt"})
	e.upload(e.anna, a.ID, "Geteilt", "t.xlsx", string(orig))
	etag := textETag(orig)
	save := func(mode string) resp {
		return e.do(e.ben, "PUT", "/office/save?"+officeQuery(a.ID, "Geteilt/t.xlsx", "etag", etag, "format", "raw", "mode", mode, "name", "k.xlsx"), next)
	}
	if r := save("replace"); r.code != 404 {
		t.Fatalf("no right: %d", r.code)
	}
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Geteilt", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Read})
	var info officeInfo
	r := e.do(e.ben, "GET", "/office/info?"+officeQuery(a.ID, "Geteilt/t.xlsx"), nil)
	r.json(t, &info)
	if r.code != 200 || info.CanWrite {
		t.Fatalf("read info: %d %+v", r.code, info)
	}
	if r := save("replace"); r.code != 403 {
		t.Fatalf("read save: %d", r.code)
	}
	if r := save("copy"); r.code != 403 {
		t.Fatalf("read copy: %d", r.code)
	}
	// Recht nur auf die Datei genügt zum Speichern, nicht für eine Kopie im Ordner.
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Geteilt", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: None})
	e.do(e.anna, "POST", "/acl", aclReq{Area: a.ID, Path: "Geteilt/t.xlsx", PrincipalType: PrincipalUser, PrincipalID: e.ben.ID, Level: Write})
	if r := save("replace"); r.code != 200 {
		t.Fatalf("file write: %d %s", r.code, r.body)
	}
	if r := save("copy"); r.code == 200 {
		t.Fatalf("copy without folder right")
	}
}

func TestOfficeNewAndRestore(t *testing.T) {
	tmpl := xlsxWith(t, "", nil)
	useEditor(t, tmpl)
	e := newEnv(t)
	a := e.personal(e.anna)
	r := e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "Neue Tabelle.xlsx"})
	var res officeSaveResult
	r.json(t, &res)
	if r.code != 200 || res.Path != "Neue Tabelle.xlsx" {
		t.Fatalf("new: %d %s", r.code, r.body)
	}
	r = e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "Neue Tabelle.xlsx"})
	r.json(t, &res)
	if res.Path != "Neue Tabelle (2).xlsx" {
		t.Fatalf("second: %s", res.Path)
	}
	if r := e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "x.txt"}); r.code != 415 {
		t.Fatalf("txt: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "x.odt"}); r.code != 415 {
		t.Fatalf("odt: %d", r.code)
	}
	if r := e.do(e.ben, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "x.xlsx"}); r.code != 404 {
		t.Fatalf("ben: %d", r.code)
	}
	// Ohne Vorlage keine Präsentation.
	if r := e.do(e.anna, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "x.pptx"}); r.code == 200 {
		t.Fatalf("pptx without template")
	}

	// Version zurückholen: der Stand vor dem Speichern kommt wieder.
	root, _ := e.m.areas.Open(a)
	first, _ := root.ReadFile("Neue Tabelle.xlsx")
	root.Close()
	if !bytes.Equal(first, tmpl) {
		t.Fatal("template not used")
	}
	next := xlsxWith(t, `<worksheet><sheetData/></worksheet>`, nil)
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Neue Tabelle.xlsx", "etag", textETag(first), "format", "raw"), next)
	var saved officeSaveResult
	r.json(t, &saved)
	var vid int64
	e.db.QueryRow("SELECT id FROM file_versions WHERE path = 'Neue Tabelle.xlsx'").Scan(&vid)
	r = e.do(e.anna, "POST", fmt.Sprintf("/versions/%d/restore", vid), map[string]string{"etag": saved.ETag})
	if r.code != 200 {
		t.Fatalf("restore: %d %s", r.code, r.body)
	}
	root, _ = e.m.areas.Open(a)
	now, _ := root.ReadFile("Neue Tabelle.xlsx")
	root.Close()
	if !bytes.Equal(now, first) {
		t.Fatal("restore did not bring back the first state")
	}
}
