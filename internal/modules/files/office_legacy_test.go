package files

import (
	"testing"
)

// Alte Formate (Euro-Office-Editor): nie zurückschreiben, sondern als neue Datei im modernen
// Format daneben; CSV darf ausdrücklich als CSV überschrieben werden.
func TestOfficeLegacyFormats(t *testing.T) {
	useEditor(t, xlsxWith(t, "", nil))
	e := newEnv(t)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "Alt.doc", "\xd0\xcf\x11\xe0 old word")
	e.upload(e.anna, a.ID, "", "Liste.csv", "a;b\n1;2\n")

	var info officeInfo
	r := e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "Alt.doc"), nil)
	r.json(t, &info)
	if r.code != 200 || info.Kind != "doc97" || info.SaveAs != ".docx" {
		t.Fatalf("info: %d %+v", r.code, info)
	}
	// Datei so, wie sie ist (der Editor wandelt im Browser um).
	if r := e.do(e.anna, "GET", "/office/file?"+officeQuery(a.ID, "Alt.doc"), nil); r.code != 200 || string(r.body) != "\xd0\xcf\x11\xe0 old word" {
		t.Fatalf("file: %d", r.code)
	}

	docx := docxWith(t, `<w:p><w:r><w:t>Neu</w:t></w:r></w:p>`, nil)
	// Überschreiben des alten Formats geht nie.
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Alt.doc", "etag", info.ETag, "format", "raw"), docx); r.code != 400 {
		t.Fatalf("replace doc: %d", r.code)
	}
	// Als DOCX daneben, belegter Name ergibt "Name (2)".
	for _, want := range []string{"Alt.docx", "Alt (2).docx"} {
		var res officeSaveResult
		r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Alt.doc", "format", "raw", "mode", "copy", "name", "Alt.docx"), docx)
		r.json(t, &res)
		if r.code != 200 || res.Path != want {
			t.Fatalf("copy: %d %+v (want %s)", r.code, res, want)
		}
	}
	// Nur in die passende moderne Endung, und nur gültige Dateien.
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Alt.doc", "format", "raw", "mode", "copy", "name", "Alt.xlsx"), docx); r.code != 415 {
		t.Fatalf("copy wrong ext: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Alt.doc", "format", "raw", "mode", "copy", "name", "Alt.docx"), []byte("kein zip")); r.code != 422 {
		t.Fatalf("copy invalid: %d", r.code)
	}

	// CSV: als XLSX daneben oder ausdrücklich als CSV (Text, UTF-8, ohne NUL).
	r = e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "Liste.csv"), nil)
	r.json(t, &info)
	if info.Kind != "csv" || info.SaveAs != ".xlsx" {
		t.Fatalf("csv info: %+v", info)
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Liste.csv", "format", "raw", "mode", "copy", "name", "Liste.xlsx"), xlsxWith(t, "", nil)); r.code != 200 {
		t.Fatalf("csv copy: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Liste.csv", "etag", info.ETag, "format", "raw"), []byte("a;b\n1;3\n")); r.code != 200 {
		t.Fatalf("csv replace: %d %s", r.code, r.body)
	}
	for _, bad := range []string{"a\x00b", "\xff\xfe"} {
		if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Liste.csv", "format", "raw"), []byte(bad)); r.code != 422 {
			t.Fatalf("csv bad %q: %d", bad, r.code)
		}
	}

	var tools map[string]bool
	e.do(e.anna, "GET", "/office/tools", nil).json(t, &tools)
	if !tools["doc97"] || !tools["csv"] {
		t.Fatalf("tools: %v", tools)
	}
}
