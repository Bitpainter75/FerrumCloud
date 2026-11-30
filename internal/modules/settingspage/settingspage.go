// Package settingspage ist das Modul "settings": die Seite mit den Einstellungen der
// Installation, nur für Administratoren. Die Wege dazu liegen im Kern unter
// /api/admin/settings (internal/server); das Modul sorgt nur dafür, dass die Seite in der
// Verwaltung erscheint und unter /m/settings erreichbar ist.
package settingspage

import (
	"net/http"

	"github.com/Bitpainter75/FerrumCloud/internal/modules"
)

type Module struct{}

func New() *Module { return &Module{} }

func (m *Module) Info() modules.Info {
	return modules.Info{ID: "settings", Name: "Settings", Icon: "settings", AdminOnly: true}
}

func (m *Module) Routes() http.Handler { return http.NotFoundHandler() }
