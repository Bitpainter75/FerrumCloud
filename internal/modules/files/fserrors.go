package files

import (
	"errors"
	"io/fs"
	"net/http"
	"syscall"
)

// fsErrorCode übersetzt Fehler des Dateisystems, die nicht an FerrumCloud liegen, sondern an
// den Rechten oder dem Zustand des Datenträgers auf dem Server, in verständliche Codes statt
// "internal". Typisch: Ordner, die ein anderes Programm (etwa ein Container als root) angelegt
// hat und in die FerrumCloud mit PUID/PGID nicht schreiben darf, oder ein schreibgeschützt
// eingehängter Ordner.
func fsErrorCode(err error) (int, string, bool) {
	switch {
	case err == nil:
		return 0, "", false
	case errors.Is(err, fs.ErrPermission), errors.Is(err, syscall.EROFS):
		return http.StatusForbidden, "fs_denied", true
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT):
		return http.StatusInsufficientStorage, "disk_full", true
	}
	return 0, "", false
}
