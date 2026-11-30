package auth

import (
	"sync"
	"time"
)

// Limiter sperrt einen Schlüssel (in der Regel die Absenderadresse) nach zu vielen
// Fehlversuchen innerhalb eines Zeitfensters. Die Sperre endet mit dem Fenster von selbst.
// Der Zustand liegt nur im Speicher; ein Neustart hebt alle Sperren auf.
type Limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	now    func() time.Time
	fails  map[string]*limitEntry
}

type limitEntry struct {
	count int
	first time.Time
}

// NewLimiter erlaubt max Fehlversuche je Schlüssel innerhalb von window.
func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, now: time.Now, fails: map[string]*limitEntry{}}
}

// Allowed sagt, ob für key gerade ein Versuch zulässig ist.
func (l *Limiter) Allowed(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(key)
	return e == nil || e.count < l.max
}

// Attempt prüft und bucht einen Versuch in einem Schritt: zulässig, wenn die Grenze noch nicht
// erreicht ist, und dann sofort gezählt. Allowed und Fail getrennt ließen viele gleichzeitige
// Anfragen alle an der Sperre vorbei, weil zwischen beiden die teure Kennwortprüfung läuft.
// Nach einem Erfolg setzt der Aufrufer mit Reset zurück.
func (l *Limiter) Attempt(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.entry(key)
	if e != nil && e.count >= l.max {
		return false
	}
	l.book(key, e)
	return true
}

// Fail zählt einen Fehlversuch für key.
func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.book(key, l.entry(key))
}

// book zählt einen Versuch; e ist der gültige Eintrag oder nil. Hält l.mu.
func (l *Limiter) book(key string, e *limitEntry) {
	if e == nil {
		// Bei der Gelegenheit abgelaufene Einträge wegräumen, damit die Tabelle bei vielen
		// wechselnden Absendern nicht unbegrenzt wächst.
		if len(l.fails) > 10000 {
			l.sweep()
		}
		e = &limitEntry{first: l.now()}
		l.fails[key] = e
	}
	e.count++
}

// Reset vergisst die Fehlversuche für key, etwa nach einer erfolgreichen Anmeldung.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, key)
}

// entry liefert den noch gültigen Eintrag für key und entfernt einen abgelaufenen.
func (l *Limiter) entry(key string) *limitEntry {
	e, ok := l.fails[key]
	if !ok {
		return nil
	}
	if l.now().Sub(e.first) >= l.window {
		delete(l.fails, key)
		return nil
	}
	return e
}

func (l *Limiter) sweep() {
	now := l.now()
	for k, e := range l.fails {
		if now.Sub(e.first) >= l.window {
			delete(l.fails, k)
		}
	}
}
