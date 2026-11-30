//go:build !linux

package system

// statDisk gibt es nur unter Linux; anderswo bleibt der Platz 0.
func statDisk(dir string) (dev uint64, total, free uint64, ok bool) { return 0, 0, 0, false }
