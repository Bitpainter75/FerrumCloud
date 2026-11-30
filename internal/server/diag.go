package server

import (
	"io"
	"net/http"
	"time"
)

// diagRoutes sind die Wege der Diagnose, nur für Administratoren.
//
// Der Stapelabzug über HTTP braucht eine Anmeldung und damit die Datenbank. Hängt genau die,
// schreibt der Wächter den Abzug ohnehin selbst (spätestens nach 15 Sekunden), und von außen
// geht es über das Signal SIGUSR1 (kill -USR1 bzw. docker kill -s USR1). Ein eigener Weg mit
// Schlüssel aus einer Datei wäre ein zweiter Zugang an der Anmeldung vorbei; den gibt es bewusst
// nicht.
func (s *Server) diagRoutes(mux *http.ServeMux) {
	if s.o.Diag == nil {
		return
	}
	admin := func(h http.HandlerFunc) http.Handler { return s.requireUser(false, requireAdmin(h)) }
	mux.Handle("GET /api/admin/diag", admin(s.handleDiag))
	mux.Handle("GET /api/admin/diag/file", admin(s.handleDiagFile))
	mux.Handle("DELETE /api/admin/diag/file", admin(s.handleDiagDelete))
	mux.Handle("GET /api/admin/diag/stacks", admin(s.handleDiagStacks))
	mux.Handle("POST /api/admin/diag/stacks", admin(s.handleDiagDump))
}

func (s *Server) handleDiag(w http.ResponseWriter, r *http.Request) {
	d := s.o.Diag
	hang := d.LastHang()
	out := map[string]any{"config": d.Config(), "files": d.Files(), "lastHang": nil}
	if !hang.At.IsZero() {
		out["lastHang"] = hang
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleDiagFile(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	f, err := s.o.Diag.Open(name)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	defer f.Close()
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="`+name+`"`)
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	io.Copy(w, f)
}

func (s *Server) handleDiagDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.o.Diag.Remove(r.URL.Query().Get("name")); err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleDiagStacks liefert einen Stapelabzug sofort als Text, ohne ihn abzulegen.
func (s *Server) handleDiagStacks(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("Content-Disposition", `attachment; filename="stacks-`+time.Now().Format("20060102-150405")+`.txt"`)
	h.Set("Cache-Control", "no-store")
	w.Write(s.o.Diag.Stacks("requested by administrator"))
}

// handleDiagDump legt einen Stapelabzug als Datei im Log-Ordner ab.
func (s *Server) handleDiagDump(w http.ResponseWriter, r *http.Request) {
	name, err := s.o.Diag.DumpStacks("requested by administrator")
	if err != nil {
		s.internal(w, "stack dump", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": name})
}
