package deploy

import (
	"context"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/pkg/sftp"

	"github.com/Bitpainter75/FerrumCloud/internal/auth"
)

// Löschen und Verschieben auf dem Server im Hintergrund: mit "background": true laufen
// POST /remote/{ref}/delete und /move als Übertragung (gleiche Wege für Stand und Abbrechen,
// /transfers/{id}). Löschen zählt die Dateien vorher und meldet jede gelöschte; Abbrechen hört
// nach der aktuellen Datei auf (auf dem Server gibt es keinen Papierkorb, was weg ist, bleibt
// weg). Verschieben zählt Einträge, jeder ist ein Umbenennen.

const (
	dirDelete     = "delete"
	dirRemoteMove = "remoteMove"
)

// startRemoteOp startet Löschen bzw. Verschieben im Hintergrund und antwortet mit 202 {id}.
func (m *Module) startRemoteOp(w http.ResponseWriter, r *http.Request, req transferReq) {
	u, ok := auth.UserFrom(r.Context())
	if !ok {
		m.fail(w, errForbidden)
		return
	}
	spec, err := m.specFor(r.Context(), r.PathValue("ref"))
	if err != nil {
		m.fail(w, err)
		return
	}
	id, err := m.startTransfer(u, spec, req)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]int64{"id": id})
}

// runRemoteOp erledigt Löschen bzw. Verschieben einer Übertragung (Verbindung steht schon).
func (x *transferRun) runRemoteOp(ctx context.Context) {
	if x.req.Direction == dirRemoteMove {
		x.lt.set(func(t *Transfer) { t.TotalFiles, t.Status = int64(len(x.req.Paths)), trRunning })
		to := x.req.RemoteDir
		for _, p := range x.req.Paths {
			if ctx.Err() != nil {
				return
			}
			x.current(p)
			if p == to || strings.HasPrefix(to+"/", p+"/") {
				x.lt.addError(p, badRequest("invalid_target"))
			} else if err := remoteRename(x.c, p, rjoin(to, path.Base(p))); err != nil {
				if ctx.Err() != nil {
					return
				}
				x.lt.addError(p, err)
			}
			x.fileDone(p)
		}
		return
	}
	// Löschen: erst zählen, dann Datei für Datei.
	var total int64
	for _, p := range x.req.Paths {
		if ctx.Err() != nil {
			return
		}
		fi, err := x.c.Lstat(p)
		if err != nil {
			continue
		}
		if !fi.IsDir() {
			total++
			continue
		}
		n := 0
		x.walkRemote(ctx, p, func(_ string, fi os.FileInfo) {
			n++
			if !fi.IsDir() && n < maxTreeEntries {
				total++
			}
		})
	}
	x.lt.set(func(t *Transfer) { t.TotalFiles, t.Status = total, trRunning })
	for _, p := range x.req.Paths {
		if ctx.Err() != nil {
			return
		}
		x.current(p)
		err := removeRemoteCtx(ctx, x.c, p, func(name string) {
			x.current(name)
			x.fileDone(name)
		})
		if err != nil && ctx.Err() == nil {
			x.lt.addError(p, err)
		}
	}
}

// removeRemoteCtx löscht wie removeRemote, meldet jede gelöschte Datei und hört beim Abbrechen
// vor der nächsten auf.
func removeRemoteCtx(ctx context.Context, c *sftp.Client, p string, onFile func(string)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	fi, err := c.Lstat(p)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		if err := c.Remove(p); err != nil {
			return err
		}
		onFile(p)
		return nil
	}
	infos, err := c.ReadDir(p)
	if err != nil {
		return err
	}
	for _, e := range infos {
		if err := removeRemoteCtx(ctx, c, rjoin(p, e.Name()), onFile); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.RemoveDirectory(p)
}
