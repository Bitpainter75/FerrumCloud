//go:build linux

package system

import "syscall"

// statDisk liefert Gerät, Gesamtgröße und freien Platz (für normale Benutzer verfügbar).
func statDisk(dir string) (dev uint64, total, free uint64, ok bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, 0, 0, false
	}
	var s syscall.Stat_t
	if err := syscall.Stat(dir, &s); err != nil {
		return 0, 0, 0, false
	}
	return uint64(s.Dev), st.Blocks * uint64(st.Bsize), st.Bavail * uint64(st.Bsize), true
}
