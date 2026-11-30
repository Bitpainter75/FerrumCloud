//go:build linux

package files

import (
	"os"
	"syscall"
)

// diskSpace gibt freien und gesamten Platz des Dateisystems zurück, auf dem dir liegt. Der
// Ordner wird bei Bedarf angelegt; scheitert etwas, kommt zweimal 0 zurück.
func diskSpace(dir string) (free, total uint64) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return 0, 0
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, 0
	}
	return st.Bavail * uint64(st.Bsize), st.Blocks * uint64(st.Bsize)
}
