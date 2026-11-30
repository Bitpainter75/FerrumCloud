//go:build !linux

package files

// diskSpace ist nur unter Linux umgesetzt; anderswo bleibt die Anzeige des freien Platzes leer.
func diskSpace(dir string) (free, total uint64) { return 0, 0 }
