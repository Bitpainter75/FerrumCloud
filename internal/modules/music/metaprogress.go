package music

import (
	"net/http"
	"runtime"
	"sync"
	"time"
)

// Fortschritt des Einlesens (Job music-meta). Bei großen Sammlungen (100 000 Titel und mehr)
// dauert der erste Durchgang eine Weile; die Oberfläche zeigt deshalb, wie weit er ist.
const (
	// metaRunBudget: so lange liest ein Lauf höchstens, dann ist der Scheduler wieder frei.
	metaRunBudget = 4 * time.Minute
	// metaBusyInterval: Abstand zwischen zwei Läufen, solange noch Dateien fehlen.
	metaBusyInterval = 20 * time.Second
	metaIdleInterval = 5 * time.Minute
	// metaBlock: so viele Dateien je Block, danach stimmt der Fortschritt wieder.
	metaBlock = 40
	// metaRebuildEvery: nach so vielen gelesenen Dateien wird die Bibliothek neu aufgebaut.
	metaRebuildEvery = 2000
	// libCacheTTL: so lange gilt die Bibliothek eines Kontos im Speicher. Ihr Aufbau dauert bei
	// großen Sammlungen Sekunden (77 000 Titel: gut 3 s). Neu gelesene Angaben, geänderte
	// Musikordner und Tags verwerfen sie ohnehin (dropLibCache), ebenso der Job music-meta, wenn
	// sich der Bestand der Musikdateien geändert hat (neue, gelöschte, verschobene; höchstens
	// metaIdleInterval später). Die Zeit hier fängt nur ab, was keiner davon sieht (etwa
	// geänderte Rechte). Mit 2 Minuten wurde die Bibliothek fast bei jeder Anfrage neu gebaut.
	libCacheTTL = 30 * time.Minute
	// libStaleForCover: so alt darf die gemerkte Bibliothek für /cover sein (cachedLibrary).
	libStaleForCover = time.Hour
)

// probeWorkers: gleichzeitige ffprobe-Aufrufe, je nach Prozessor 2 bis 6 (die Hälfte der Kerne).
var probeWorkers = min(max(runtime.NumCPU()/2, 2), 6)

type metaProgress struct {
	mu      sync.Mutex
	total   int  // Musikdateien in den Musikordnern aller Konten beim letzten Lauf
	pending int  // davon noch ohne aktuelle Angaben
	running bool // ein Lauf liest gerade
	known   bool // mindestens ein Lauf hat gezählt
}

func (p *metaProgress) set(total, pending int, running bool) {
	p.mu.Lock()
	p.total, p.pending, p.running, p.known = total, pending, running, true
	p.mu.Unlock()
}

func (p *metaProgress) snapshot() (total, pending int, running, known bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.total, p.pending, p.running, p.known
}

// metaInterval: kurz, solange noch etwas fehlt oder noch nie gezählt wurde, sonst fünf Minuten.
func (m *Module) metaInterval() time.Duration {
	_, pending, _, known := m.progress.snapshot()
	if !known || pending > 0 {
		return metaBusyInterval
	}
	return metaIdleInterval
}

// SetMetaKicker gibt dem Modul einen Weg, das Einlesen sofort anzustoßen (etwa nach dem Wählen
// neuer Musikordner); main.go reicht dafür den Scheduler herein.
func (m *Module) SetMetaKicker(f func()) { m.kickMeta = f }

func (m *Module) kickMetaNow() {
	if m.kickMeta != nil {
		go m.kickMeta()
	}
	m.progress.mu.Lock()
	m.progress.known = false
	m.progress.mu.Unlock()
}

// GET /meta-status: {total, read, pending, running, known}. Zahlen über die Musikordner aller
// Konten (nur Anzahlen, keine Namen oder Pfade).
func (m *Module) handleMetaStatus(w http.ResponseWriter, r *http.Request) {
	total, pending, running, known := m.progress.snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"total":   total,
		"read":    total - pending,
		"pending": pending,
		"running": running,
		"known":   known,
	})
}
