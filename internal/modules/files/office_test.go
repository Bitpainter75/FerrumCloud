package files

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// xlsxWith baut ein kleines XLSX-Paket; extra sind weitere Teile (Name zu Inhalt), sheet ersetzt
// das Blatt.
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

// fakeSheetconv ersetzt sheetconv: import liefert "IC:" und die Datei, export macht daraus
// wieder ein Paket mit dem Inhalt als Blatt, new ein leeres Paket.
func fakeSheetconv(t *testing.T, e *env) *[]string {
	calls := &[]string{}
	e.m.sheetconvPath = "fake"
	e.m.runSheetconv = func(ctx context.Context, args []string, in []byte, out io.Writer) error {
		*calls = append(*calls, strings.Join(args, " "))
		switch args[0] {
		case "import":
			out.Write(append([]byte("IC:"), in...))
		case "export":
			if bytes.HasPrefix(in, []byte("BROKEN")) {
				return errors.New("bad input")
			}
			out.Write(xlsxWith(t, "<worksheet>"+string(in)+"</worksheet>", nil))
		case "new":
			out.Write(xlsxWith(t, "", nil))
		}
		return nil
	}
	return calls
}

func officeQuery(area int64, p string, extra ...string) string {
	q := url.Values{"area": {fmt.Sprint(area)}, "path": {p}}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	return q.Encode()
}

func TestOfficeInfoAndInspection(t *testing.T) {
	e := newEnv(t)
	fakeSheetconv(t, e)
	a := e.personal(e.anna)
	e.upload(e.anna, a.ID, "", "plain.xlsx", string(xlsxWith(t, "", nil)))
	e.upload(e.anna, a.ID, "", "chart.xlsx", string(xlsxWith(t, `<worksheet><sheetData/><dataValidations count="1"><dataValidation/></dataValidations><pageSetup orientation="landscape"/></worksheet>`,
		map[string]string{"xl/charts/chart1.xml": "<c/>", "xl/sharedStrings.xml": `<sst><si><r><t>a</t></r></si></sst>`})))
	e.upload(e.anna, a.ID, "", "kaputt.xlsx", "kein zip")
	e.upload(e.anna, a.ID, "", "notiz.txt", "x")

	var info officeInfo
	r := e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "plain.xlsx"), nil)
	r.json(t, &info)
	if r.code != 200 || info.Kind != "sheet" || !info.CanWrite || !info.Available || len(info.Blockers) != 0 || len(info.Losses) != 0 || info.ETag == "" {
		t.Fatalf("plain: %d %+v", r.code, info)
	}
	r = e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "chart.xlsx"), nil)
	info = officeInfo{}
	r.json(t, &info)
	if strings.Join(info.Blockers, ",") != "charts,validation" || strings.Join(info.Losses, ",") != "print,richText" {
		t.Fatalf("chart: %+v", info)
	}
	if r := e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "kaputt.xlsx"), nil); r.code != 422 || r.errCode() != "office_invalid" {
		t.Fatalf("broken: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "GET", "/office/info?"+officeQuery(a.ID, "notiz.txt"), nil); r.code != 415 {
		t.Fatalf("txt: %d", r.code)
	}
	// Fremde ohne Recht sehen nichts.
	if r := e.do(e.ben, "GET", "/office/info?"+officeQuery(a.ID, "plain.xlsx"), nil); r.code != 404 {
		t.Fatalf("ben: %d", r.code)
	}
}

func TestOfficeSheetLoadAndSave(t *testing.T) {
	e := newEnv(t)
	calls := fakeSheetconv(t, e)
	a := e.personal(e.anna)
	orig := xlsxWith(t, "", nil)
	e.upload(e.anna, a.ID, "", "t.xlsx", string(orig))
	etag := textETag(orig)

	r := e.do(e.anna, "GET", "/office/sheet?"+officeQuery(a.ID, "t.xlsx", "locale", "de"), nil)
	if r.code != 200 || !bytes.Equal(r.body, append([]byte("IC:"), orig...)) || r.header.Get("ETag") != `"`+etag+`"` {
		t.Fatalf("load: %d %q", r.code, r.header.Get("ETag"))
	}
	if !strings.HasPrefix((*calls)[0], "import t de ") {
		t.Fatalf("args: %v", *calls)
	}

	// Speichern mit passendem etag: neuer Inhalt, alter als Version.
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "t.xlsx", "etag", etag, "format", "ironcalc"), []byte("NEU"))
	var res officeSaveResult
	r.json(t, &res)
	if r.code != 200 || res.Path != "t.xlsx" || res.ETag == etag {
		t.Fatalf("save: %d %s", r.code, r.body)
	}
	root, _ := e.m.areas.Open(a)
	data, _ := root.ReadFile("t.xlsx")
	root.Close()
	if !isZip(data) || !bytes.Contains(data, []byte("NEU")) && textETag(data) != res.ETag {
		t.Fatalf("file not written")
	}
	var n int
	e.db.QueryRow("SELECT count(*) FROM file_versions WHERE area_id = ? AND path = 't.xlsx'", a.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("versions: %d", n)
	}

	// Altes etag: Konflikt mit aktuellem Stand.
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "t.xlsx", "etag", etag, "format", "ironcalc"), []byte("ANDERS"))
	if r.code != 409 || r.errCode() != "conflict" || !strings.Contains(string(r.body), res.ETag) {
		t.Fatalf("conflict: %d %s", r.code, r.body)
	}
	// Scheitert die Umwandlung, bleibt die Datei unverändert.
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "t.xlsx", "etag", res.ETag, "format", "ironcalc"), []byte("BROKEN"))
	if r.code != 422 || r.errCode() != "sheet_failed" {
		t.Fatalf("broken: %d %s", r.code, r.body)
	}
	// raw muss ein ZIP sein, unbekannte Formate gibt es nicht.
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "t.xlsx", "etag", res.ETag, "format", "raw"), []byte("text")); r.code != 422 {
		t.Fatalf("raw text: %d", r.code)
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "t.xlsx", "etag", res.ETag, "format", "x"), []byte("x")); r.code != 400 {
		t.Fatalf("format: %d", r.code)
	}

	// Als Kopie: neue Datei mit freiem Namen, Original bleibt.
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "t.xlsx", "mode", "copy", "name", "t.xlsx", "format", "ironcalc"), []byte("KOPIE"))
	res = officeSaveResult{}
	r.json(t, &res)
	if r.code != 200 || res.Path != "t (2).xlsx" {
		t.Fatalf("copy: %d %s", r.code, r.body)
	}
	if r := e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "t.xlsx", "mode", "copy", "name", "x.txt", "format", "ironcalc"), []byte("K")); r.code != 415 {
		t.Fatalf("copy other ext: %d", r.code)
	}

	// Ohne Programm: 501, die Oberfläche bietet dann kein Bearbeiten an.
	e.m.sheetconvPath = ""
	if r := e.do(e.anna, "GET", "/office/sheet?"+officeQuery(a.ID, "t.xlsx"), nil); r.code != 501 || r.errCode() != "sheet_tools_missing" {
		t.Fatalf("missing: %d %s", r.code, r.body)
	}
}

func TestOfficeSavePermissions(t *testing.T) {
	e := newEnv(t)
	fakeSheetconv(t, e)
	a := e.personal(e.anna)
	orig := xlsxWith(t, "", nil)
	e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Geteilt"})
	e.upload(e.anna, a.ID, "Geteilt", "t.xlsx", string(orig))
	etag := textETag(orig)
	save := func(mode string) resp {
		return e.do(e.ben, "PUT", "/office/save?"+officeQuery(a.ID, "Geteilt/t.xlsx", "etag", etag, "format", "ironcalc", "mode", mode, "name", "k.xlsx"), []byte("X"))
	}
	// Ohne Recht: nicht vorhanden.
	if r := save("replace"); r.code != 404 {
		t.Fatalf("no right: %d", r.code)
	}
	// Lesen: laden ja, speichern nein, canWrite falsch.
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
	e := newEnv(t)
	fakeSheetconv(t, e)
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
	if r := e.do(e.ben, "POST", "/office/new", map[string]any{"area": a.ID, "dir": "", "name": "x.xlsx"}); r.code != 404 {
		t.Fatalf("ben: %d", r.code)
	}

	// Version zurückholen: der Stand vor dem Speichern kommt wieder, der bisherige wird Version.
	root, _ := e.m.areas.Open(a)
	first, _ := root.ReadFile("Neue Tabelle.xlsx")
	root.Close()
	r = e.do(e.anna, "PUT", "/office/save?"+officeQuery(a.ID, "Neue Tabelle.xlsx", "etag", textETag(first), "format", "ironcalc"), []byte("ZWEI"))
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

// TestRealSheetconv prüft mit dem echten Hilfsprogramm (FERRUMCLOUD_SHEETCONV oder sheetconv im
// Suchpfad): leere Tabelle anlegen, einlesen, zurückwandeln, Prüfung ohne Befund.
func TestRealSheetconv(t *testing.T) {
	p := os.Getenv("FERRUMCLOUD_SHEETCONV")
	if p == "" {
		p, _ = exec.LookPath("sheetconv")
	}
	if p == "" {
		t.Skip("sheetconv not installed")
	}
	e := newEnv(t)
	e.m.sheetconvPath = p
	ctx := context.Background()
	blank, err := e.m.sheetconv(ctx, []string{"new", "Leer", "en", "UTC"}, nil)
	if err != nil || !isZip(blank) {
		t.Fatalf("new: %v", err)
	}
	if b, l, err := inspectXLSX(blank); err != nil || len(b) != 0 || len(l) != 0 {
		t.Fatalf("inspect blank: %v %v %v", b, l, err)
	}
	ic, err := e.m.sheetconv(ctx, []string{"import", "Leer", "de", "Europe/Berlin"}, blank)
	if err != nil || len(ic) == 0 {
		t.Fatalf("import: %v", err)
	}
	back, err := e.m.sheetconv(ctx, []string{"export"}, ic)
	if err != nil || !isZip(back) {
		t.Fatalf("export: %v", err)
	}
	if _, err := e.m.sheetconv(ctx, []string{"import", "x", "en", "UTC"}, []byte("kein zip")); err == nil {
		t.Fatal("garbage accepted")
	}
}

// Die Fassung von sheetconv und des Editors im Browser muss gleich sein, sonst kann der eine das
// interne Format des anderen nicht lesen.
func TestSheetconvMatchesEditorVersion(t *testing.T) {
	cargo, err := os.ReadFile("../../../docker/sheetconv/Cargo.toml")
	if err != nil {
		t.Skip(err)
	}
	pkg, err := os.ReadFile("../../../web/package.json")
	if err != nil {
		t.Skip(err)
	}
	ver := ""
	for _, line := range strings.Split(string(cargo), "\n") {
		if strings.HasPrefix(line, "ironcalc = ") {
			ver = strings.Trim(strings.TrimPrefix(line, "ironcalc = "), `"=`)
		}
	}
	if ver == "" || !strings.Contains(string(pkg), `"@ironcalc/wasm": "`+ver+`"`) || !strings.Contains(string(pkg), `"@ironcalc/workbook": "`+ver+`"`) {
		t.Fatalf("version mismatch: sheetconv %q, web/package.json must pin @ironcalc/wasm and @ironcalc/workbook to it", ver)
	}
}
