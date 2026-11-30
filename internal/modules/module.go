// Package modules ist der Rahmen für die Module von FerrumCloud (Container, Sicherung,
// Webseiten, Dokumente, Dateien, Wiki). Ein Modul bringt seine eigenen API-Routen mit; der
// Server hängt sie unter /api/m/<id>/ ein und stellt Anmeldung und Rechte davor.
package modules

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
)

// Info beschreibt ein Modul für die Navigation der Oberfläche.
type Info struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	AdminOnly bool   `json:"adminOnly"`
}

// Module ist ein Baustein von FerrumCloud.
type Module interface {
	Info() Info
	// Routes gibt die API des Moduls zurück. Die Pfade sind relativ zu /api/m/<id>, also etwa
	// "GET /items". Die Anfrage trägt das angemeldete Konto im Kontext (auth.UserFrom).
	Routes() http.Handler
}

// PublicModule ist ein Modul, das zusätzlich Wege ohne Anmeldung anbietet, etwa für
// Freigabelinks. Der Server hängt sie unter /api/p/<id>/ ein, ohne Anmeldung davor; jede
// Prüfung (Ablauf, Kennwort, Rechte) liegt beim Modul selbst.
type PublicModule interface {
	Module
	PublicRoutes() http.Handler
}

// RequestInfo sind Angaben des Servers zu einer Anfrage, die Module nicht selbst ermitteln
// sollen: die Absenderadresse (hinter einem Reverse Proxy richtig bestimmt) und ob Cookies das
// Secure-Merkmal tragen müssen.
type RequestInfo struct {
	ClientIP      string
	SecureCookies bool
}

type requestInfoKey struct{}

// WithRequestInfo legt die Angaben in den Kontext einer Anfrage.
func WithRequestInfo(ctx context.Context, ri RequestInfo) context.Context {
	return context.WithValue(ctx, requestInfoKey{}, ri)
}

// RequestInfoFrom holt die Angaben aus dem Kontext; fehlen sie, kommt der leere Wert.
func RequestInfoFrom(ctx context.Context) RequestInfo {
	ri, _ := ctx.Value(requestInfoKey{}).(RequestInfo)
	return ri
}

var validID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// Registry hält die Module in der Reihenfolge der Anmeldung; so erscheinen sie auch in der
// Navigation.
type Registry struct {
	modules []Module
	ids     map[string]bool
}

func NewRegistry() *Registry { return &Registry{ids: map[string]bool{}} }

// Add meldet ein Modul an.
func (r *Registry) Add(m Module) error {
	info := m.Info()
	if !validID.MatchString(info.ID) {
		return fmt.Errorf("invalid module id %q", info.ID)
	}
	if r.ids[info.ID] {
		return errors.New("duplicate module id " + info.ID)
	}
	r.ids[info.ID] = true
	r.modules = append(r.modules, m)
	return nil
}

// All gibt alle Module zurück.
func (r *Registry) All() []Module { return append([]Module(nil), r.modules...) }

// VisibleTo gibt die Beschreibungen der Module zurück, die ein Konto sehen darf.
func (r *Registry) VisibleTo(isAdmin bool) []Info {
	out := []Info{}
	for _, m := range r.modules {
		info := m.Info()
		if info.AdminOnly && !isAdmin {
			continue
		}
		out = append(out, info)
	}
	return out
}
