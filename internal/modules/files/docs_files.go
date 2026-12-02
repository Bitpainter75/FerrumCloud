package files

import (
	"net/http"
	"strconv"
)

// Dateien eines Dokuments für die Sicht Dokumente: ausgeliefert nach der Zugriffsregel der Sicht
// Dokumente (docAccess, mindestens Lesen) statt nach dem Ordnerrecht, über dieselben Funktionen
// wie die Ablage (serveFile, serveThumb, servePDFPage, servePDFInfo) mit denselben Prüfungen:
// nur der Pfad des Dokuments selbst, kein Symlink auf dem Weg, nur gewöhnliche Dateien, eigene
// Inhaltsrichtlinie.

// docFileTarget prüft ein Dokument über die Nummer im Pfad.
func (m *Module) docFileTarget(w http.ResponseWriter, r *http.Request) (target, bool) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return target{}, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.fail(w, errNotFound)
		return target{}, false
	}
	t, _, err := m.docTarget(r.Context(), v, id, 0, "", Read)
	if err != nil {
		m.fail(w, err)
		return target{}, false
	}
	return t, true
}

// GET /docs/{id}/file[?download=1]
func (m *Module) handleDocFileGet(w http.ResponseWriter, r *http.Request) {
	if t, ok := m.docFileTarget(w, r); ok {
		m.serveFile(w, r, t, r.URL.Query().Get("download") == "1")
	}
}

// GET /docs/{id}/thumb?size=
func (m *Module) handleDocThumb(w http.ResponseWriter, r *http.Request) {
	if t, ok := m.docFileTarget(w, r); ok {
		m.serveThumb(w, r, t, r.URL.Query().Get("size"))
	}
}

// GET /docs/{id}/preview: große Vorschau für RAW, HEIC und TIFF im Betrachter.
func (m *Module) handleDocPreview(w http.ResponseWriter, r *http.Request) {
	if t, ok := m.docFileTarget(w, r); ok {
		m.servePreview(w, r, t)
	}
}

// GET /docs/{id}/pdfpage?page=&size=
func (m *Module) handleDocPDFPage(w http.ResponseWriter, r *http.Request) {
	if t, ok := m.docFileTarget(w, r); ok {
		m.servePDFPage(w, r, t)
	}
}

// GET /docs/{id}/info: Seitenzahl und Seitengrößen für den PDF-Betrachter (wie /pdf/info).
func (m *Module) handleDocInfo(w http.ResponseWriter, r *http.Request) {
	if t, ok := m.docFileTarget(w, r); ok {
		m.servePDFInfo(w, r, t)
	}
}
