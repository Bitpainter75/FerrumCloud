package files

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeKit ersetzt pdfkit.py: "info" liefert feste Angaben, "build" schreibt ein "PDF" mit der
// Anweisung. So lässt sich prüfen, was das Modul übergibt, ohne Python und pikepdf.
type fakeKit struct {
	mu     sync.Mutex
	broken bool
	reqs   []pdfKitBuild
	inputs []int
}

func (f *fakeKit) run(_ context.Context, req []byte, inputs []*os.File, out io.Writer) error {
	var probe struct {
		Op string `json:"op"`
	}
	json.Unmarshal(req, &probe)
	if probe.Op == "info" {
		io.WriteString(out, `{"pages":[{"w":595,"h":842},{"w":842,"h":595}],"meta":{"title":"Alt","author":"","subject":"","keywords":""}}`)
		return nil
	}
	var b pdfKitBuild
	if err := json.Unmarshal(req, &b); err != nil {
		return err
	}
	f.mu.Lock()
	f.reqs = append(f.reqs, b)
	f.inputs = append(f.inputs, len(inputs))
	f.mu.Unlock()
	if f.broken {
		io.WriteString(out, "kaputt")
		return nil
	}
	io.WriteString(out, "%PDF-1.7\n")
	out.Write(req)
	return nil
}

func (f *fakeKit) last() pdfKitBuild {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reqs[len(f.reqs)-1]
}

// fakeRaster schreibt statt eines Bildes "page <n> <dpi> <format>".
func fakeRaster(_ context.Context, _ *os.File, page, dpi int, format, outFile string) error {
	return os.WriteFile(outFile, []byte(fmt.Sprintf("page %d %d %s", page, dpi, format)), 0o640)
}

func kitEnv(t *testing.T) (*env, *fakeKit, Area) {
	e := newEnv(t)
	kit := &fakeKit{}
	e.m.pdfkitOK = true
	e.m.runPDFKit = kit.run
	e.m.rasterPage = fakeRaster
	a := e.personal(e.anna)
	for name, content := range map[string]string{"scan.pdf": "%PDF-scan", "zwei.pdf": "%PDF-zwei", "foto.jpg": "jpeg", "notiz.txt": "text"} {
		if r := e.upload(e.anna, a.ID, "", name, content); r.code != 201 {
			t.Fatalf("upload %s: %d %s", name, r.code, r.body)
		}
	}
	return e, kit, a
}

func TestPDFKitToolsAndInfo(t *testing.T) {
	e, _, a := kitEnv(t)
	var tools map[string]bool
	e.do(e.anna, "GET", "/pdf/tools", nil).json(t, &tools)
	if !tools["kit"] || !tools["available"] || !tools["raster"] {
		t.Fatalf("tools: %v", tools)
	}
	var info struct {
		Pages int           `json:"pages"`
		Sizes []pdfPageSize `json:"sizes"`
		Meta  pdfMeta       `json:"meta"`
	}
	r := e.do(e.anna, "GET", fmt.Sprintf("/pdf/info?area=%d&path=scan.pdf", a.ID), nil)
	if r.code != 200 {
		t.Fatalf("info: %d %s", r.code, r.body)
	}
	r.json(t, &info)
	if info.Pages != 2 || info.Sizes[1].W != 842 || info.Meta.Title != "Alt" {
		t.Fatalf("info: %+v", info)
	}
}

func TestPDFBuildNew(t *testing.T) {
	e, kit, a := kitEnv(t)
	req := pdfBuildReq{
		Sources: []pdfSource{{a.ID, "scan.pdf"}, {a.ID, "zwei.pdf"}, {a.ID, "foto.jpg"}},
		Pages: []pdfBuildPage{
			{Src: 0, N: 1, Crop: &pdfCrop{0, 0, 0.5, 1}},
			{Src: 0, N: 1, Crop: &pdfCrop{0.5, 0, 1, 1}},
			{Blank: &pdfBlank{595, 842}},
			{Src: 1, N: 3, Rotate: 90},
			{Src: 2, N: 1, Rotate: 270},
		},
	}
	r := e.do(e.anna, "POST", "/pdf/build", req)
	if r.code != 200 {
		t.Fatalf("build: %d %s", r.code, r.body)
	}
	var out map[string]string
	r.json(t, &out)
	if out["path"] != "scan (bearbeitet).pdf" {
		t.Fatalf("path: %v", out)
	}
	got := kit.last()
	if len(got.Sources) != 3 || got.Sources[2].Kind != "image" || got.Sources[0].Kind != "pdf" {
		t.Fatalf("sources: %+v", got.Sources)
	}
	if got.KeepMetaFrom == nil || *got.KeepMetaFrom != 0 || got.Meta != nil {
		t.Fatalf("Metadaten der ersten PDF sollen bleiben: %+v", got)
	}
	if len(got.Pages) != 5 || got.Pages[1].Crop.X0 != 0.5 || got.Pages[2].Blank == nil || got.Pages[3].Rotate != 90 {
		t.Fatalf("pages: %+v", got.Pages)
	}
	if kit.inputs[len(kit.inputs)-1] != 3 {
		t.Fatalf("Deskriptoren: %v", kit.inputs)
	}
	if !strings.HasPrefix(readArea(t, e, a, out["path"]), "%PDF-") {
		t.Fatal("Ergebnis fehlt")
	}
	if readArea(t, e, a, "scan.pdf") != "%PDF-scan" {
		t.Fatal("Original verändert")
	}

	// Mit Metadaten, eigenem Namen und anderem Zielordner.
	if r := e.do(e.anna, "POST", "/mkdir", map[string]any{"area": a.ID, "path": "", "name": "Ziel"}); r.code != 201 && r.code != 200 {
		t.Fatalf("mkdir: %d %s", r.code, r.body)
	}
	req.Meta = &pdfMeta{Title: "Neu", Author: "Patrick"}
	req.Target = pdfTarget{Dir: strPtr("Ziel"), Name: "Brief"}
	r = e.do(e.anna, "POST", "/pdf/build", req)
	r.json(t, &out)
	if r.code != 200 || out["path"] != "Ziel/Brief.pdf" {
		t.Fatalf("Ziel: %d %v", r.code, out)
	}
	if got := kit.last(); got.Meta == nil || got.Meta.Title != "Neu" || got.KeepMetaFrom != nil {
		t.Fatalf("meta: %+v", got)
	}
}

func TestPDFBuildReplaceGoesToTrash(t *testing.T) {
	e, _, a := kitEnv(t)
	r := e.do(e.anna, "POST", "/pdf/build", pdfBuildReq{
		Sources: []pdfSource{{a.ID, "scan.pdf"}},
		Pages:   []pdfBuildPage{{Src: 0, N: 2}, {Src: 0, N: 1}},
		Target:  pdfTarget{Mode: "replace"},
	})
	if r.code != 200 {
		t.Fatalf("replace: %d %s", r.code, r.body)
	}
	if !strings.HasPrefix(readArea(t, e, a, "scan.pdf"), "%PDF-1.7") {
		t.Fatal("nicht ersetzt")
	}
	var items []trashItem
	e.do(e.anna, "GET", fmt.Sprintf("/trash?area=%d", a.ID), nil).json(t, &items)
	if len(items) != 1 || items[0].OrigPath != "scan.pdf" {
		t.Fatalf("Papierkorb: %+v", items)
	}
	// Ersetzen geht nur mit einer PDF als erster Quelle.
	r = e.do(e.anna, "POST", "/pdf/build", pdfBuildReq{
		Sources: []pdfSource{{a.ID, "foto.jpg"}}, Pages: []pdfBuildPage{{Src: 0, N: 1}}, Target: pdfTarget{Mode: "replace"},
	})
	if r.code != 400 {
		t.Fatalf("Bild ersetzen: %d", r.code)
	}
}

func TestPDFBuildRights(t *testing.T) {
	e, _, a := kitEnv(t)
	body := pdfBuildReq{Sources: []pdfSource{{a.ID, "scan.pdf"}}, Pages: []pdfBuildPage{{Src: 0, N: 1}}}
	if r := e.do(e.ben, "POST", "/pdf/build", body); r.code != 404 {
		t.Fatalf("fremde Quelle: %d", r.code)
	}
	// Ben darf lesen, aber nicht schreiben: neue Datei neben der Quelle geht nicht.
	if err := e.m.access.Set(context.Background(), a.ID, "", PrincipalUser, e.ben.ID, Read); err != nil {
		t.Fatal(err)
	}
	if r := e.do(e.ben, "POST", "/pdf/build", body); r.code != 403 {
		t.Fatalf("ohne Schreibrecht: %d %s", r.code, r.body)
	}
	body.Target = pdfTarget{Mode: "replace"}
	if r := e.do(e.ben, "POST", "/pdf/build", body); r.code != 403 {
		t.Fatalf("ersetzen ohne Schreibrecht: %d", r.code)
	}
	// In den eigenen Bereich darf Ben aus Annas Quelle bauen.
	own := e.personal(e.ben)
	body.Target = pdfTarget{Area: own.ID, Dir: strPtr("")}
	if r := e.do(e.ben, "POST", "/pdf/build", body); r.code != 200 {
		t.Fatalf("in eigenen Bereich: %d %s", r.code, r.body)
	}
}

func TestPDFBuildValidation(t *testing.T) {
	e, kit, a := kitEnv(t)
	src := []pdfSource{{a.ID, "scan.pdf"}, {a.ID, "foto.jpg"}}
	many := make([]pdfBuildPage, maxBuildPages+1)
	for i := range many {
		many[i] = pdfBuildPage{Src: 0, N: 1}
	}
	tooManySources := make([]pdfSource, maxBuildSources+1)
	for i := range tooManySources {
		tooManySources[i] = pdfSource{a.ID, "scan.pdf"}
	}
	cases := map[string]pdfBuildReq{
		"leer":           {Sources: src},
		"drehung":        {Sources: src, Pages: []pdfBuildPage{{Src: 0, N: 1, Rotate: 45}}},
		"zuschnitt":      {Sources: src, Pages: []pdfBuildPage{{Src: 0, N: 1, Crop: &pdfCrop{0.5, 0, 0.51, 1}}}},
		"zuschnitt raus": {Sources: src, Pages: []pdfBuildPage{{Src: 0, N: 1, Crop: &pdfCrop{-0.1, 0, 1, 1}}}},
		"leerseite":      {Sources: src, Pages: []pdfBuildPage{{Blank: &pdfBlank{10, 842}}}},
		"bild seite 2":   {Sources: src, Pages: []pdfBuildPage{{Src: 1, N: 2}}},
		"quelle fehlt":   {Sources: src, Pages: []pdfBuildPage{{Src: 5, N: 1}}},
		"zu viele":       {Sources: src, Pages: many},
		"quellen":        {Sources: tooManySources, Pages: []pdfBuildPage{{Src: 0, N: 1}}},
		"text":           {Sources: []pdfSource{{a.ID, "notiz.txt"}}, Pages: []pdfBuildPage{{Src: 0, N: 1}}},
		"meta":           {Sources: src, Pages: []pdfBuildPage{{Src: 0, N: 1}}, Meta: &pdfMeta{Title: strings.Repeat("x", maxMetaLen+1)}},
		"modus":          {Sources: src, Pages: []pdfBuildPage{{Src: 0, N: 1}}, Target: pdfTarget{Mode: "x"}},
	}
	for name, body := range cases {
		if r := e.do(e.anna, "POST", "/pdf/build", body); r.code != 400 {
			t.Errorf("%s: %d %s", name, r.code, r.body)
		}
	}
	if len(kit.reqs) != 0 {
		t.Fatalf("ungültige Anfragen haben pdfkit aufgerufen: %d", len(kit.reqs))
	}
}

func TestPDFBuildBrokenAndMissing(t *testing.T) {
	e, kit, a := kitEnv(t)
	body := pdfBuildReq{Sources: []pdfSource{{a.ID, "scan.pdf"}}, Pages: []pdfBuildPage{{Src: 0, N: 1}}}
	kit.broken = true
	if r := e.do(e.anna, "POST", "/pdf/build", body); r.code != 422 {
		t.Fatalf("kaputt: %d", r.code)
	}
	if !e.tmpEmpty(t, a) {
		t.Fatal("Zwischendatei liegen geblieben")
	}
	e.m.pdfkitOK = false
	if r := e.do(e.anna, "POST", "/pdf/build", body); r.code != 501 {
		t.Fatalf("ohne pikepdf: %d", r.code)
	}
	if r := e.do(e.anna, "POST", "/pdf/export", body); r.code != 501 {
		t.Fatalf("Export ohne pikepdf: %d", r.code)
	}
}

func TestPDFExport(t *testing.T) {
	e, _, a := kitEnv(t)
	body := pdfExportReq{
		pdfBuildReq: pdfBuildReq{Sources: []pdfSource{{a.ID, "scan.pdf"}}, Pages: []pdfBuildPage{{Src: 0, N: 2}, {Src: 0, N: 1, Rotate: 90}}},
		Format:      "png", DPI: 300, Labels: []int{2, 5},
	}
	r := e.do(e.anna, "POST", "/pdf/export", body)
	if r.code != 200 {
		t.Fatalf("export: %d %s", r.code, r.body)
	}
	var out struct {
		Paths []string `json:"paths"`
	}
	r.json(t, &out)
	if strings.Join(out.Paths, "|") != "scan Seite 2.png|scan Seite 5.png" {
		t.Fatalf("names: %v", out.Paths)
	}
	// Gerastert wird das gebaute Ergebnis, Seite für Seite.
	if got := readArea(t, e, a, "scan Seite 5.png"); got != "page 2 300 png" {
		t.Fatalf("Inhalt: %q", got)
	}
	// Ein zweiter Export bekommt freie Namen; JPEG endet auf .jpg.
	body.Format, body.Labels = "jpeg", nil
	r = e.do(e.anna, "POST", "/pdf/export", body)
	r.json(t, &out)
	if strings.Join(out.Paths, "|") != "scan Seite 1.jpg|scan Seite 2.jpg" {
		t.Fatalf("jpeg: %v", out.Paths)
	}
	for name, b := range map[string]pdfExportReq{
		"dpi":    {pdfBuildReq: body.pdfBuildReq, DPI: 96},
		"format": {pdfBuildReq: body.pdfBuildReq, Format: "gif"},
		"labels": {pdfBuildReq: body.pdfBuildReq, Labels: []int{1}},
	} {
		if r := e.do(e.anna, "POST", "/pdf/export", b); r.code != 400 {
			t.Errorf("%s: %d", name, r.code)
		}
	}
	if !e.tmpEmpty(t, a) {
		t.Fatal("Zwischendatei liegen geblieben")
	}
}

// pageImage baut eine weiße Seite mit einem dunklen Rechteck und Staubkörnern.
func pageImage(w, h int, rect image.Rectangle) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := rect.Min.X; x < rect.Max.X; x++ {
			img.SetGray(x, y, color.Gray{Y: 20})
		}
	}
	img.SetGray(2, 2, color.Gray{Y: 0})
	img.SetGray(w-3, h-3, color.Gray{Y: 0})
	return img
}

func TestWhiteBounds(t *testing.T) {
	c, ok := whiteBounds(pageImage(200, 400, image.Rect(50, 100, 150, 300)), 235, 0)
	if !ok || c != (pdfCrop{0.25, 0.25, 0.75, 0.75}) {
		t.Fatalf("bounds: %+v %v", c, ok)
	}
	c, _ = whiteBounds(pageImage(200, 400, image.Rect(50, 100, 150, 300)), 235, 0.1)
	if c != (pdfCrop{0.15, 0.15, 0.85, 0.85}) {
		t.Fatalf("margin: %+v", c)
	}
	c, _ = whiteBounds(pageImage(100, 100, image.Rect(0, 0, 100, 100)), 235, 0.05)
	if c != (pdfCrop{0, 0, 1, 1}) {
		t.Fatalf("voll: %+v", c)
	}
	if _, ok := whiteBounds(pageImage(100, 100, image.Rectangle{}), 235, 0); ok {
		t.Fatal("leere Seite mit Staub gilt als Inhalt")
	}
}

func TestPDFAutocrop(t *testing.T) {
	e, _, a := kitEnv(t)
	e.m.rasterPage = func(_ context.Context, _ *os.File, page, dpi int, format, outFile string) error {
		if format != "gray" {
			return fmt.Errorf("format %s", format)
		}
		var buf bytes.Buffer
		png.Encode(&buf, pageImage(100, 200, image.Rect(10, 20, 90, 180)))
		return os.WriteFile(outFile, buf.Bytes(), 0o640)
	}
	var out struct {
		Crop  pdfCrop `json:"crop"`
		Empty bool    `json:"empty"`
	}
	r := e.do(e.anna, "GET", fmt.Sprintf("/pdf/autocrop?area=%d&path=scan.pdf&page=1", a.ID), nil)
	if r.code != 200 {
		t.Fatalf("autocrop: %d %s", r.code, r.body)
	}
	r.json(t, &out)
	if out.Empty || out.Crop != (pdfCrop{0.09, 0.09, 0.91, 0.91}) {
		t.Fatalf("crop: %+v", out)
	}
	if r := e.do(e.ben, "GET", fmt.Sprintf("/pdf/autocrop?area=%d&path=scan.pdf&page=1", a.ID), nil); r.code != 404 {
		t.Fatalf("fremd: %d", r.code)
	}
	if r := e.do(e.anna, "GET", fmt.Sprintf("/pdf/autocrop?area=%d&path=foto.jpg&page=1", a.ID), nil); r.code != 400 {
		t.Fatalf("Bild: %d", r.code)
	}
}

// TestPDFKitReal läuft nur, wenn python3 mit pikepdf und img2pdf da ist: echtes pdfkit.py.
func TestPDFKitReal(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil || !toolsSupported() {
		t.Skip("python3 fehlt")
	}
	script, _ := filepath.Abs("../../../docker/pdfkit.py")
	if exec.Command(python, "-I", script, "--check").Run() != nil {
		t.Skip("pikepdf oder img2pdf fehlt")
	}
	t.Setenv(EnvPDFKit, script)
	e := newEnv(t)
	e.m.pdfkitOK = true
	e.m.runPDFKit = e.m.execPDFKit
	a := e.personal(e.anna)
	// Eine kleine PDF baut pdfkit.py selbst: zwei Leerseiten aus einem Bild.
	var buf bytes.Buffer
	png.Encode(&buf, pageImage(60, 80, image.Rect(10, 10, 50, 70)))
	if r := e.upload(e.anna, a.ID, "", "bild.png", buf.String()); r.code != 201 {
		t.Fatalf("upload: %d", r.code)
	}
	r := e.do(e.anna, "POST", "/pdf/build", pdfBuildReq{
		Sources: []pdfSource{{a.ID, "bild.png"}},
		Pages:   []pdfBuildPage{{Src: 0, N: 1}, {Blank: &pdfBlank{200, 300}}, {Src: 0, N: 1, Rotate: 90, Crop: &pdfCrop{0, 0, 0.5, 1}}},
		Meta:    &pdfMeta{Title: "Echt"},
		Target:  pdfTarget{Name: "echt"},
	})
	if r.code != 200 {
		t.Fatalf("build: %d %s", r.code, r.body)
	}
	var info struct {
		Pages int           `json:"pages"`
		Sizes []pdfPageSize `json:"sizes"`
		Meta  pdfMeta       `json:"meta"`
	}
	e.do(e.anna, "GET", fmt.Sprintf("/pdf/info?area=%d&path=echt.pdf", a.ID), nil).json(t, &info)
	if info.Pages != 3 || info.Meta.Title != "Echt" || info.Sizes[1].W != 200 {
		t.Fatalf("info: %+v", info)
	}
}
