package files

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"
	"unicode/utf8"
)

// internalDir ist der Ordner von FerrumCloud in jedem Bereich (Papierkorb, Zwischendateien beim
// Hochladen). Er erscheint in keiner Liste und ist über die API nicht ansprechbar.
const internalDir = ".ferrumnix"

var (
	errBadPath = errors.New("invalid path")
	errBadName = errors.New("invalid name")
)

// isInternalName erkennt den internen Ordner ohne Rücksicht auf Groß- und Kleinschreibung: auf
// eingebundenen Dateisystemen, die beides nicht unterscheiden, ist ".FerrumNix" derselbe Ordner.
func isInternalName(name string) bool {
	return strings.EqualFold(name, internalDir)
}

// nasSystemNames sind Ordner und Dateien, die NAS-Systeme und Programme in Freigaben anlegen:
// Vorschaubilder und Metadaten (@eaDir, @__thumb), Papierkörbe (#recycle, @Recycle, .Trash*),
// Schnappschüsse (#snapshot, @Recently-Snapshot), Verwaltung von Syncthing (.stfolder,
// .stversions, .stignore), Markierungen für Medienscanner (.nomedia, .noimage,
// .photoviewignore) und Reste anderer Betriebssysteme. Sie gehören nicht zu den eigenen Daten und
// erscheinen weder in Listen noch im Index, in der Suche oder in ZIP-Dateien.
var nasSystemNames = map[string]bool{
	"@eadir":                    true,
	"#recycle":                  true,
	"#snapshot":                 true,
	"@recycle":                  true,
	"@recently-snapshot":        true,
	"@__thumb":                  true,
	".@__thumb":                 true,
	".@__qini":                  true,
	"@sharebin":                 true,
	"@tmp":                      true,
	".ds_store":                 true,
	".appledouble":              true,
	"thumbs.db":                 true,
	"desktop.ini":               true,
	"$recycle.bin":              true,
	"system volume information": true,
	".spotlight-v100":           true,
	".fseventsd":                true,
	".temporaryitems":           true,
	".documentrevisions-v100":   true,
	".stfolder":                 true,
	".stversions":               true,
	".stignore":                 true,
	".nomedia":                  true,
	".noimage":                  true,
	".photoviewignore":          true,
}

// isNASSystemName erkennt solche Namen ohne Rücksicht auf Groß- und Kleinschreibung, auf jeder
// Ebene eines Bereichs.
func isNASSystemName(name string) bool {
	l := strings.ToLower(name)
	// Papierkörbe der Desktops: .Trash, .Trashes, .Trash-1000 und ähnliche.
	return nasSystemNames[l] || strings.HasPrefix(l, ".trash")
}

// isHiddenName: der interne Ordner (nur an der Wurzel gemeint, hier überall geprüft) oder ein
// Systemname des NAS.
func isHiddenName(name string) bool {
	return isInternalName(name) || isNASSystemName(name)
}

// checkNoSymlink prüft jede vorhandene Komponente eines Pfads im Bereich und weist ihn ab, wenn
// eine davon ein Symlink ist. os.Root verhindert nur Symlinks, die aus dem Bereich hinauszeigen;
// einem Symlink innerhalb des Bereichs folgt es. Rechte und Freigaben hängen aber am Pfad: über
// "Fotos/oben -> .." käme man sonst mit einem Recht auf Fotos an den ganzen Bereich. Fehlt der
// Rest des Pfads, ist das kein Fehler (etwa beim Anlegen).
func checkNoSymlink(root *os.Root, p string) error {
	if p == "" {
		return nil
	}
	cur := ""
	for _, part := range strings.Split(p, "/") {
		cur = join(cur, part)
		st, err := root.Lstat(cur)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if st.Mode()&fs.ModeSymlink != 0 {
			return errBadPath
		}
	}
	return nil
}

// cleanRel macht aus einer Pfadangabe der API einen relativen Pfad im Bereich: ohne führenden
// oder abschließenden Schrägstrich, "" für die Wurzel. ".." und der interne Ordner sind
// verboten. Die eigentliche Absicherung gegen Ausbrüche leistet os.Root; diese Prüfung sorgt
// dafür, dass Pfade in Datenbank und Rechten eindeutig geschrieben sind.
func cleanRel(p string) (string, error) {
	if strings.ContainsRune(p, 0) || !utf8.ValidString(p) {
		return "", errBadPath
	}
	p = strings.Trim(p, "/")
	if p == "" {
		return "", nil
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return "", errBadPath
		}
	}
	if first, _, _ := strings.Cut(p, "/"); isInternalName(first) {
		return "", errBadPath
	}
	return p, nil
}

// validName prüft einen einzelnen Datei- oder Ordnernamen.
func validName(name string) error {
	if name == "" || name == "." || name == ".." || isInternalName(name) || len(name) > 255 ||
		strings.ContainsAny(name, "/\x00") || !utf8.ValidString(name) || strings.TrimSpace(name) == "" {
		return errBadName
	}
	return nil
}

// join hängt einen Namen an einen relativen Pfad.
func join(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

// parentOf gibt den Elternordner eines relativen Pfads zurück, "" für Einträge in der Wurzel.
func parentOf(p string) string {
	d := path.Dir(p)
	if d == "." || d == "/" {
		return ""
	}
	return d
}

// isWithin sagt, ob p gleich base ist oder darunter liegt. base "" ist die Wurzel und enthält
// alles.
func isWithin(p, base string) bool {
	return base == "" || p == base || strings.HasPrefix(p, base+"/")
}

// rebase ersetzt den Anfang oldBase von p durch newBase. p muss in oldBase liegen.
func rebase(p, oldBase, newBase string) string {
	if p == oldBase {
		return newBase
	}
	rest := strings.TrimPrefix(p, oldBase+"/")
	if oldBase == "" {
		rest = p
	}
	return join(newBase, rest)
}

// uniqueName findet zu name einen freien Namen nach dem Muster "Bericht (2).pdf", solange
// exists für den Kandidaten wahr ist.
func uniqueName(name string, exists func(string) bool) string {
	if !exists(name) {
		return name
	}
	base, ext := name, ""
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		base, ext = name[:i], name[i:]
	}
	for n := 2; ; n++ {
		candidate := base + " (" + itoa(n) + ")" + ext
		if !exists(candidate) {
			return candidate
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
