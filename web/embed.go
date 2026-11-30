// Package web bindet das gebaute Frontend (web/dist) in das Programm ein.
//
// web/dist entsteht mit "npm run build" im Ordner web. Ohne diesen Schritt enthält der Ordner
// nur die Platzhalterdatei .gitkeep; der Server meldet dann "frontend not built", die API
// funktioniert trotzdem.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist gibt die Dateien des Frontends zurück, mit index.html auf oberster Ebene.
func Dist() (fs.FS, error) {
	return fs.Sub(dist, "dist")
}
