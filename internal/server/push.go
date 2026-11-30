package server

import (
	"errors"
	"net/http"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
	"github.com/Bitpainter75/FerrumCloud/internal/push"
)

// Wege für Web-Push (angemeldet). Ein Gerät abonniert mit dem öffentlichen VAPID-Schlüssel beim
// Push-Dienst seines Browsers und meldet das Abo hier an; ab dann gehen Hinweise auch dorthin.

func (s *Server) pushRoutes(mux *http.ServeMux) {
	if s.o.Push == nil {
		return
	}
	mux.Handle("GET /api/push/key", s.requireUser(false, http.HandlerFunc(s.handlePushKey)))
	mux.Handle("POST /api/push/subscribe", s.requireUser(false, http.HandlerFunc(s.handlePushSubscribe)))
	mux.Handle("POST /api/push/unsubscribe", s.requireUser(false, http.HandlerFunc(s.handlePushUnsubscribe)))
	mux.Handle("POST /api/push/status", s.requireUser(false, http.HandlerFunc(s.handlePushStatus)))
	mux.Handle("POST /api/push/test", s.requireUser(false, http.HandlerFunc(s.handlePushTest)))
}

func (s *Server) handlePushKey(w http.ResponseWriter, r *http.Request) {
	key, err := s.o.Push.PublicKey(r.Context())
	if err != nil {
		s.internal(w, "push key", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"key": key})
}

type pushSubscription struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
	Lang     string `json:"lang"`
}

func (s *Server) handlePushSubscribe(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req pushSubscription
	if !readJSON(w, r, &req) {
		return
	}
	err := s.o.Push.Subscribe(r.Context(), u.ID, req.Endpoint, req.P256dh, req.Auth, r.UserAgent(), req.Lang)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	case errors.Is(err, push.ErrInvalidSubscription):
		writeError(w, http.StatusBadRequest, "invalid_subscription")
	case errors.Is(err, push.ErrTooManyDevices):
		writeError(w, http.StatusConflict, "too_many_devices")
	default:
		s.internal(w, "push subscribe", err)
	}
}

func (s *Server) handlePushUnsubscribe(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Endpoint string `json:"endpoint"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	if err := s.o.Push.Unsubscribe(r.Context(), u.ID, req.Endpoint); err != nil {
		s.internal(w, "push unsubscribe", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handlePushStatus sagt, ob das Abo dieses Geräts beim Server für das eigene Konto bekannt ist.
func (s *Server) handlePushStatus(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	var req struct {
		Endpoint string `json:"endpoint"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"subscribed": s.o.Push.Has(r.Context(), u.ID, req.Endpoint)})
}

// handlePushTest schickt allen Geräten des eigenen Kontos eine Testnachricht.
func (s *Server) handlePushTest(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFrom(r.Context())
	n, err := s.o.Push.SendToUser(r.Context(), u.ID, func(lang string) push.Message {
		return push.MessageFor(lang, "test", "", "", "/")
	})
	if err != nil && n == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"sent": 0, "error": "push_failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sent": n})
}
