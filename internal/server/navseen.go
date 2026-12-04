package server

import (
	"errors"
	"net/http"

	"github.com/Bitpainter75/FerrumNix/internal/auth"
)

// Letzter Besuch je Abschnitt der Navigation (auth.NavSeen). Die Oberfläche fragt die Werte mit
// den Zahlen der Leiste ab und reicht sie als since an die Module weiter; beim Öffnen eines
// Abschnitts setzt sie ihn hier auf jetzt.

func (s *Server) handleNavSeenGet(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	seen, err := s.o.Users.NavSeen(r.Context(), u)
	if err != nil {
		s.internal(w, "nav seen", err)
		return
	}
	writeJSON(w, http.StatusOK, seen)
}

func (s *Server) handleNavSeenPost(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Section string `json:"section"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	seen, err := s.o.Users.MarkNavSeen(r.Context(), u, req.Section)
	if errors.Is(err, auth.ErrInvalidSection) {
		writeError(w, http.StatusBadRequest, "invalid_section")
		return
	}
	if err != nil {
		s.internal(w, "nav seen", err)
		return
	}
	writeJSON(w, http.StatusOK, seen)
}

// Anordnung der Symbolleiste je Konto (auth.NavLayout): Reihenfolge und ausgeblendete Einträge.
// GET /api/me liefert sie ebenfalls mit, damit die Leiste beim Start gleich stimmt.

func (s *Server) handleNavLayoutGet(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	l, err := s.o.Users.NavLayout(r.Context(), u)
	if err != nil {
		s.internal(w, "nav layout", err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}

func (s *Server) handleNavLayoutPut(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req auth.NavLayout
	if !readJSON(w, r, &req) {
		return
	}
	l, err := s.o.Users.SetNavLayout(r.Context(), u, req)
	if errors.Is(err, auth.ErrInvalidNavLayout) {
		writeError(w, http.StatusBadRequest, "invalid_nav_layout")
		return
	}
	if err != nil {
		s.internal(w, "nav layout", err)
		return
	}
	writeJSON(w, http.StatusOK, l)
}
