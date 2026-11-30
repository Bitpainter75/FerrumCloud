package files

import (
	"os"
	"runtime"
)

// Hilfsprogramme wie pdftotext und pdftoppm bekommen die Datei nicht über ihren Pfad, sondern als
// schon geöffnete Datei (ExtraFiles). Mit dem Pfad läge zwischen der Prüfung über os.Root und
// dem Öffnen durch das Programm ein Zeitfenster, in dem jemand mit Schreibzugriff von außen einen
// Symlink unterschieben könnte; das Programm läse dann eine Datei außerhalb des Bereichs.

// toolInputPath ist der Pfad, unter dem das Hilfsprogramm die übergebene Datei liest:
// ExtraFiles[0] ist im Kindprozess der Dateideskriptor 3.
const toolInputPath = "/proc/self/fd/3"

// toolsSupported: nur Linux hat /proc/self/fd. Anderswo gibt es keine PDF-Texte und keine
// PDF-Vorschauen.
func toolsSupported() bool { return runtime.GOOS == "linux" }

// openForTool öffnet eine gewöhnliche Datei im Bereich, ohne Symlink auf dem ganzen Weg.
func openForTool(root *os.Root, p string) (*os.File, error) {
	if err := checkNoSymlink(root, p); err != nil {
		return nil, err
	}
	f, err := root.Open(p)
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		f.Close()
		return nil, errNotFound
	}
	return f, nil
}
