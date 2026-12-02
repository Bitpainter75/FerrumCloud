package files

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
	"time"
)

// Office-Dateien im Browser bearbeiten (Editor-Seite /office/edit). Allgemein für jede Art:
// Angaben samt Prüfung (was ginge beim Speichern verloren), Speichern mit Versionen,
// Konfliktschutz über etag, Schreibrecht wie beim Texteditor (writePathFor) und atomarem
// Schreiben über .ferrumnix/tmp, Anlegen leerer Dateien. Was je Art anders ist (Umwandlung,
// Prüfung, leere Datei), steht in officeKinds und den Funktionen dazu; eine weitere Art (etwa
// Textdokumente) braucht nur einen Eintrag dort und ihren Editor in der Oberfläche.
//
// Textdokumente (DOCX): der Editor im Browser liest und schreibt die Datei selbst (Format "raw",
// officedocx.go).
//
// Tabellen (XLSX): der Editor im Browser rechnet mit einem internen Format. Die Umwandlung
// zwischen XLSX und diesem Format macht das Hilfsprogramm sheetconv (docker/sheetconv) aus
// derselben Bibliothek und Fassung wie der Editor; Eingabe auf stdin, Ergebnis auf stdout.

const (
	maxOfficeEdit    = 50 << 20 // größte Datei, die der Editor öffnet und speichert
	sheetconvTimeout = 2 * time.Minute
)

var (
	errNotOffice        = apiError{http.StatusUnsupportedMediaType, "not_office"}
	errOfficeTooLarge   = apiError{http.StatusRequestEntityTooLarge, "too_large"}
	errOfficeInvalid    = apiError{http.StatusUnprocessableEntity, "office_invalid"}
	errSheetToolMissing = apiError{http.StatusNotImplemented, "sheet_tools_missing"}
	errSheetFailed      = apiError{http.StatusUnprocessableEntity, "sheet_failed"}
	errBadFormat        = apiError{http.StatusBadRequest, "invalid_format"}
)

// officeKind beschreibt eine Art von Office-Datei.
type officeKind struct {
	name string // Art für die Oberfläche: "sheet", "doc"
	// format ist das Format, in dem der Editor speichert ("ironcalc": internes Format der
	// Tabellen, "raw": die Datei selbst).
	format string
}

// officeKinds: Endung zu Art. Nur was hier steht, öffnet der Office-Editor.
var officeKinds = map[string]officeKind{
	".xlsx": {name: "sheet", format: "ironcalc"},
	".docx": {name: "doc", format: "raw"},
}

func officeKindOf(p string) (officeKind, bool) {
	k, ok := officeKinds[strings.ToLower(path.Ext(p))]
	return k, ok
}

// sheetLocales: Gebietsschemata, die der Tabelleneditor kennt (Zahlen, Datum, Trennzeichen).
var sheetLocales = map[string]bool{"en": true, "en-GB": true, "de": true, "fr": true, "it": true, "es": true}

// initOffice sucht sheetconv: zuerst FERRUMCLOUD_SHEETCONV, dann im Suchpfad.
func (m *Module) initOffice() {
	p := os.Getenv("FERRUMCLOUD_SHEETCONV")
	if p == "" {
		p, _ = exec.LookPath("sheetconv")
	}
	if p != "" {
		if _, err := os.Stat(p); err == nil {
			m.sheetconvPath = p
		}
	}
	m.runSheetconv = m.execSheetconv
	m.sheetSem = make(chan struct{}, 2)
}

func (m *Module) routesOffice(mux *http.ServeMux) {
	mux.HandleFunc("GET /office/tools", m.handleOfficeTools)
	mux.HandleFunc("GET /office/info", m.handleOfficeInfo)
	mux.HandleFunc("GET /office/sheet", m.handleOfficeSheet)
	mux.HandleFunc("GET /office/file", m.handleOfficeFile)
	mux.HandleFunc("PUT /office/save", m.handleOfficeSave)
	mux.HandleFunc("POST /office/new", m.handleOfficeNew)
}

// execSheetconv ruft sheetconv ohne Shell auf, die Eingabe auf stdin.
func (m *Module) execSheetconv(ctx context.Context, args []string, in []byte, out io.Writer) error {
	cmd := exec.CommandContext(ctx, m.sheetconvPath, args...)
	cmd.Stdin = bytes.NewReader(in)
	cmd.Stdout = out
	cmd.Env = []string{}
	var stderr limitedBuffer
	stderr.max = 4096
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("sheetconv: %w: %s", err, lastLine(stderr.String()))
	}
	return nil
}

// sheetconv führt einen Aufruf mit Frist aus, höchstens zwei zugleich.
func (m *Module) sheetconv(ctx context.Context, args []string, in []byte) ([]byte, error) {
	if !m.sheetAvailable() {
		return nil, errSheetToolMissing
	}
	select {
	case m.sheetSem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-m.sheetSem }()
	cctx, cancel := context.WithTimeout(ctx, sheetconvTimeout)
	defer cancel()
	var out bytes.Buffer
	if err := m.runSheetconv(cctx, args, in, &out); err != nil {
		m.log.Warn("sheetconv", "mode", args[0], "error", err)
		return nil, errSheetFailed
	}
	return out.Bytes(), nil
}

func (m *Module) sheetAvailable() bool { return m.sheetconvPath != "" }

// sheetTZ ist die Zeitzone für Formeln wie JETZT(): die des Containers, sonst UTC.
func sheetTZ() string {
	tz := os.Getenv("TZ")
	if tz == "" || strings.ContainsAny(tz, " \x00") {
		return "UTC"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return "UTC"
	}
	return tz
}

// isZip: Office-Dateien sind ZIP-Pakete.
func isZip(data []byte) bool { return bytes.HasPrefix(data, []byte("PK\x03\x04")) }

// readOffice liest eine Office-Datei; ok ist falsch, wenn es sie nicht gibt.
func readOffice(root *os.Root, p string) (data []byte, info os.FileInfo, ok bool, err error) {
	st, err := root.Lstat(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, false, nil
	}
	if err != nil {
		return nil, nil, false, err
	}
	if !st.Mode().IsRegular() {
		return nil, nil, false, errNotFound
	}
	if st.Size() > maxOfficeEdit {
		return nil, nil, false, errOfficeTooLarge
	}
	f, err := root.Open(p)
	if err != nil {
		return nil, nil, false, err
	}
	defer f.Close()
	data, err = io.ReadAll(io.LimitReader(f, maxOfficeEdit+1))
	if err != nil {
		return nil, nil, false, err
	}
	if len(data) > maxOfficeEdit {
		return nil, nil, false, errOfficeTooLarge
	}
	return data, st, true, nil
}

// officeTarget prüft eine vorhandene Office-Datei mit mindestens need und liest sie.
func (m *Module) officeTarget(r *http.Request, need Level) (*Viewer, target, officeKind, []byte, os.FileInfo, error) {
	v, err := m.viewer(r)
	if err != nil {
		return nil, target{}, officeKind{}, nil, nil, err
	}
	t, err := m.resolve(r.Context(), v, queryArea(r), r.URL.Query().Get("path"), need)
	if err != nil {
		return nil, target{}, officeKind{}, nil, nil, err
	}
	kind, ok := officeKindOf(t.path)
	if t.path == "" || !ok {
		return nil, target{}, officeKind{}, nil, nil, errNotOffice
	}
	root, err := m.areas.Open(t.area)
	if err != nil {
		return nil, target{}, officeKind{}, nil, nil, err
	}
	defer root.Close()
	data, st, exists, err := readOffice(root, t.path)
	if err != nil {
		return nil, target{}, officeKind{}, nil, nil, err
	}
	if !exists {
		return nil, target{}, officeKind{}, nil, nil, errNotFound
	}
	return v, t, kind, data, st, nil
}

type officeInfo struct {
	Kind      string   `json:"kind"`
	Area      int64    `json:"area"`
	Path      string   `json:"path"`
	Name      string   `json:"name"`
	ETag      string   `json:"etag"`
	Size      int64    `json:"size"`
	Mtime     int64    `json:"mtime"`
	CanWrite  bool     `json:"canWrite"`
	CanCopy   bool     `json:"canCopy"` // darf neben der Datei eine neue anlegen
	Available bool     `json:"available"`
	Blockers  []string `json:"blockers"`
	Losses    []string `json:"losses"`
}

// inspectOffice nennt je Art, was beim Speichern verloren ginge.
func inspectOffice(kind officeKind, data []byte) (blockers, losses []string, err error) {
	switch kind.name {
	case "sheet":
		return inspectXLSX(data)
	case "doc":
		return inspectDOCX(data)
	}
	return nil, nil, nil
}

// handleOfficeTools sagt je Art, ob ihr Editor auf diesem Server geht.
func (m *Module) handleOfficeTools(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"sheet": m.sheetAvailable(), "doc": true})
}

func (m *Module) handleOfficeInfo(w http.ResponseWriter, r *http.Request) {
	v, t, kind, data, st, err := m.officeTarget(r, Read)
	if err != nil {
		m.fail(w, err)
		return
	}
	blockers, losses, err := inspectOffice(kind, data)
	if err != nil {
		m.fail(w, err)
		return
	}
	if blockers == nil {
		blockers = []string{}
	}
	if losses == nil {
		losses = []string{}
	}
	writeJSON(w, http.StatusOK, officeInfo{
		Kind:      kind.name,
		Area:      t.area.ID,
		Path:      t.path,
		Name:      lastSegment(t.path),
		ETag:      textETag(data),
		Size:      st.Size(),
		Mtime:     st.ModTime().Unix(),
		CanWrite:  v.Level(t.area, t.path) >= Write,
		CanCopy:   v.Level(t.area, parentOf(t.path)) >= Write,
		Available: kind.format != "ironcalc" || m.sheetAvailable(),
		Blockers:  blockers,
		Losses:    losses,
	})
}

// handleOfficeSheet liefert eine Tabelle im internen Format des Editors; das etag der Datei
// steht in der Kopfzeile ETag.
func (m *Module) handleOfficeSheet(w http.ResponseWriter, r *http.Request) {
	_, t, kind, data, _, err := m.officeTarget(r, Read)
	if err != nil {
		m.fail(w, err)
		return
	}
	if kind.format != "ironcalc" {
		m.fail(w, errNotOffice)
		return
	}
	if !m.sheetAvailable() {
		m.fail(w, errSheetToolMissing)
		return
	}
	locale := r.URL.Query().Get("locale")
	if !sheetLocales[locale] {
		locale = "en"
	}
	name := strings.TrimSuffix(lastSegment(t.path), path.Ext(t.path))
	out, err := m.sheetconv(r.Context(), []string{"import", name, locale, sheetTZ()}, data)
	if err != nil {
		m.fail(w, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("ETag", `"`+textETag(data)+`"`)
	w.Write(out)
}

// handleOfficeFile liefert eine Office-Datei, die der Editor selbst liest (Format "raw"), samt
// etag in der Kopfzeile ETag; so passen Inhalt und etag sicher zusammen.
func (m *Module) handleOfficeFile(w http.ResponseWriter, r *http.Request) {
	_, _, kind, data, _, err := m.officeTarget(r, Read)
	if err != nil {
		m.fail(w, err)
		return
	}
	if kind.format != "raw" {
		m.fail(w, errNotOffice)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	h.Set("ETag", `"`+textETag(data)+`"`)
	w.Write(data)
}

type officeSaveResult struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	ETag  string `json:"etag"`
	Mtime int64  `json:"mtime"`
	Size  int64  `json:"size"`
}

// officeBytes macht aus dem Körper einer Speicheranfrage die Datei: im internen Format über
// sheetconv, sonst die Datei selbst. Beides muss am Ende ein ZIP-Paket sein.
func (m *Module) officeBytes(ctx context.Context, kind officeKind, format string, body []byte) ([]byte, error) {
	switch format {
	case "raw":
		if kind.name == "doc" && !validDOCX(body) {
			return nil, errOfficeInvalid
		}
	case "ironcalc":
		if kind.format != "ironcalc" {
			return nil, errBadFormat
		}
		if !m.sheetAvailable() {
			return nil, errSheetToolMissing
		}
		out, err := m.sheetconv(ctx, []string{"export"}, body)
		if err != nil {
			return nil, err
		}
		body = out
	default:
		return nil, errBadFormat
	}
	if !isZip(body) {
		return nil, errOfficeInvalid
	}
	if len(body) > maxOfficeEdit {
		return nil, errOfficeTooLarge
	}
	return body, nil
}

// handleOfficeSave speichert eine Office-Datei. mode=replace (Vorgabe) überschreibt die Datei mit
// Konfliktprüfung über etag und legt den alten Stand als Version ab; mode=copy legt eine neue
// Datei neben ihr an (name, belegt "Name (2)"), etwa für "Als Kopie bearbeiten".
func (m *Module) handleOfficeSave(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	q := r.URL.Query()
	clean, err := cleanRel(q.Get("path"))
	if err != nil || clean == "" {
		m.fail(w, errBadPath)
		return
	}
	kind, ok := officeKindOf(clean)
	if !ok {
		m.fail(w, errNotOffice)
		return
	}
	a, err := m.areas.Get(r.Context(), queryArea(r))
	if err != nil {
		m.fail(w, errNoSuchArea)
		return
	}
	mode := q.Get("mode")
	var copyName string
	switch mode {
	case "", "replace":
		if _, err := m.resolve(r.Context(), v, a.ID, clean, Write); err != nil {
			m.fail(w, err)
			return
		}
	case "copy":
		copyName = q.Get("name")
		if copyName == "" {
			copyName = lastSegment(clean)
		}
		if err := validName(copyName); err != nil || strings.Contains(copyName, "/") {
			m.fail(w, errBadPath)
			return
		}
		if k, ok := officeKindOf(copyName); !ok || k != kind {
			m.fail(w, errNotOffice)
			return
		}
		if _, err := m.resolve(r.Context(), v, a.ID, parentOf(clean), Write); err != nil {
			m.fail(w, err)
			return
		}
	default:
		m.fail(w, errBadRequest)
		return
	}
	// Das interne Format ist etwas größer als die XLSX-Datei, deshalb das Doppelte.
	body, err := io.ReadAll(io.LimitReader(r.Body, 2*maxOfficeEdit+1))
	if err != nil || len(body) == 0 {
		m.fail(w, errBadRequest)
		return
	}
	if len(body) > 2*maxOfficeEdit {
		m.fail(w, errOfficeTooLarge)
		return
	}
	format := q.Get("format")
	if format == "" {
		format = "raw"
	}
	data, err := m.officeBytes(r.Context(), kind, format, body)
	if err != nil {
		m.fail(w, err)
		return
	}
	var res officeSaveResult
	if mode == "copy" {
		res, err = m.createOffice(a, parentOf(clean), copyName, data)
	} else {
		res, err = m.writeOffice(r.Context(), a, clean, data, q.Get("etag"), v.User.ID)
	}
	if err != nil {
		m.failText(w, err)
		return
	}
	m.kickIfInbox(r.Context(), a.ID, parentOf(res.Path))
	writeJSON(w, http.StatusOK, res)
}

// writeOffice überschreibt eine vorhandene Office-Datei: Konfliktprüfung über etag, alter Stand
// als Version (wie beim Texteditor höchstens eine je Konto und zehn Minuten), atomar geschrieben.
func (m *Module) writeOffice(ctx context.Context, a Area, p string, data []byte, etag string, authorID int64) (officeSaveResult, error) {
	return m.writeOfficeNote(ctx, a, p, data, etag, "", true, authorID)
}

func (m *Module) writeOfficeNote(ctx context.Context, a Area, p string, data []byte, etag, note string, coalesce bool, authorID int64) (officeSaveResult, error) {
	m.textMu.Lock()
	defer m.textMu.Unlock()
	root, err := m.areas.Open(a)
	if err != nil {
		return officeSaveResult{}, err
	}
	defer root.Close()
	if err := checkNoSymlink(root, p); err != nil {
		return officeSaveResult{}, err
	}
	old, _, exists, err := readOffice(root, p)
	if err != nil {
		return officeSaveResult{}, err
	}
	if !exists {
		return officeSaveResult{}, errNotFound
	}
	if etag != textETag(old) {
		return officeSaveResult{}, errConflict{etag: textETag(old)}
	}
	if !bytes.Equal(old, data) {
		if err := m.saveVersion(ctx, a.ID, p, old, note, authorID, coalesce); err != nil {
			return officeSaveResult{}, err
		}
	}
	if err := writeAtomic(root, p, data); err != nil {
		return officeSaveResult{}, err
	}
	st, err := root.Lstat(p)
	if err != nil {
		return officeSaveResult{}, err
	}
	m.reindex(a, p)
	return officeSaveResult{Path: p, Name: lastSegment(p), ETag: textETag(data), Mtime: st.ModTime().Unix(), Size: st.Size()}, nil
}

// createOffice legt eine neue Datei im Ordner dir an, belegte Namen bekommen "Name (2)".
func (m *Module) createOffice(a Area, dir, name string, data []byte) (officeSaveResult, error) {
	root, err := m.areas.Open(a)
	if err != nil {
		return officeSaveResult{}, err
	}
	defer root.Close()
	if dir != "" {
		if err := checkNoSymlink(root, dir); err != nil {
			return officeSaveResult{}, err
		}
		if st, err := root.Lstat(dir); err != nil || !st.IsDir() {
			return officeSaveResult{}, errNotFound
		}
	}
	p, err := writeUpload(root, dir, name, bytes.NewReader(data), false)
	if err != nil {
		return officeSaveResult{}, err
	}
	st, err := root.Lstat(p)
	if err != nil {
		return officeSaveResult{}, err
	}
	m.reindex(a, p)
	return officeSaveResult{Path: p, Name: lastSegment(p), ETag: textETag(data), Mtime: st.ModTime().Unix(), Size: st.Size()}, nil
}

// handleOfficeNew legt eine leere Office-Datei an ({area, dir, name}, Art nach der Endung).
func (m *Module) handleOfficeNew(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var req struct {
		Area int64  `json:"area"`
		Dir  string `json:"dir"`
		Name string `json:"name"`
		Lang string `json:"lang"` // Sprache der Oberfläche für neue Textdokumente
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		m.fail(w, errBadRequest)
		return
	}
	if err := validName(req.Name); err != nil || strings.Contains(req.Name, "/") {
		m.fail(w, errBadPath)
		return
	}
	kind, ok := officeKindOf(req.Name)
	if !ok {
		m.fail(w, errNotOffice)
		return
	}
	t, err := m.resolve(r.Context(), v, req.Area, req.Dir, Write)
	if err != nil {
		m.fail(w, err)
		return
	}
	var data []byte
	switch kind.name {
	case "sheet":
		if !m.sheetAvailable() {
			m.fail(w, errSheetToolMissing)
			return
		}
		stem := strings.TrimSuffix(req.Name, path.Ext(req.Name))
		data, err = m.sheetconv(r.Context(), []string{"new", stem, "en", sheetTZ()}, nil)
		if err == nil && !isZip(data) {
			err = errSheetFailed
		}
	case "doc":
		data, err = newDOCX(req.Lang)
	default:
		err = errNotOffice
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	res, err := m.createOffice(t.area, t.path, req.Name, data)
	if err != nil {
		m.fail(w, err)
		return
	}
	m.kickIfInbox(r.Context(), t.area.ID, t.path)
	writeJSON(w, http.StatusOK, res)
}
