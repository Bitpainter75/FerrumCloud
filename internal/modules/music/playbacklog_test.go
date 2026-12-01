package music

import (
	"bufio"
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

// syncBuffer: Puffer für das Log, sicher für mehrere Goroutinen.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// captureLog leitet das Log des Moduls als JSON in einen Puffer um (ab debug).
func captureLog(m *Module) *syncBuffer {
	buf := &syncBuffer{}
	m.log = slog.New(slog.NewJSONHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return buf
}

func logLines(t *testing.T, s string) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		var v map[string]any
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			t.Fatalf("log line %q: %v", sc.Text(), err)
		}
		if v["msg"] == "music playback" {
			out = append(out, v)
		}
	}
	return out
}

const goodEvent = `{"kind":"stall","source":"files","mode":"opus","ext":"wma","pos":12.34,"dur":240,"attempt":0,` +
	`"code":0,"net":2,"ready":2,"stallMs":2500,"ahead":0.4,"reason":"","browser":"firefox","hidden":true,"sw":true,"online":true}`

func TestPlaybackLogValidAndLogged(t *testing.T) {
	e := newEnv(t)
	logs := captureLog(e.m)
	body := []byte(`{"events":[` + goodEvent + `,{"kind":"retry","source":"lyrion","mode":"direct","ext":"","pos":0,"dur":0,` +
		`"attempt":2,"net":3,"ready":0,"reason":"ended_early","browser":"chrome"}]}`)
	if r := e.req(e.h, e.anna, "POST", "/playback-log", body, nil); r.code != 204 {
		t.Fatalf("post %d %s", r.code, r.body)
	}
	lines := logLines(t, logs.String())
	if len(lines) != 2 {
		t.Fatalf("lines %v", lines)
	}
	l := lines[0]
	if l["level"] != "WARN" || l["kind"] != "stall" || l["stall_ms"] != 2500.0 || l["transcoded"] != true ||
		l["user"] != float64(e.anna.ID) || l["pos"] != 12.3 || l["ext"] != "wma" || l["hidden"] != true {
		t.Fatalf("line %v", l)
	}
	if lines[1]["level"] != "INFO" || lines[1]["reason"] != "ended_early" || lines[1]["transcoded"] != false {
		t.Fatalf("line %v", lines[1])
	}
	// Nur bekannte Schlüssel, keine Werte mit Pfadzeichen.
	allowed := map[string]bool{"time": true, "level": true, "msg": true, "user": true, "kind": true, "source": true,
		"mode": true, "transcoded": true, "ext": true, "pos": true, "dur": true, "attempt": true, "code": true,
		"net": true, "ready": true, "stall_ms": true, "ahead": true, "reason": true, "browser": true,
		"hidden": true, "sw": true, "online": true}
	for _, l := range lines {
		for k, v := range l {
			if !allowed[k] {
				t.Fatalf("unexpected key %s", k)
			}
			if s, ok := v.(string); ok && k != "time" && (strings.ContainsAny(s, "/\\.") || len(s) > 20) {
				t.Fatalf("suspicious value %s=%q", k, s)
			}
		}
	}
}

func TestPlaybackLogValidation(t *testing.T) {
	e := newEnv(t)
	logs := captureLog(e.m)
	bad := []string{
		`{}`,
		`{"events":[]}`,
		`not json`,
		`{"events":[` + strings.Replace(goodEvent, `"stall"`, `"boom"`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"wma"`, `"../a"`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"wma"`, `"mysong"`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"files"`, `"web"`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"opus"`, `"wav"`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"firefox"`, `"Mozilla/5.0"`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"pos":12.34`, `"pos":-1`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"dur":240`, `"dur":1e9`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"code":0`, `"code":9`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"stallMs":2500`, `"stallMs":-5`, 1) + `]}`,
		`{"events":[` + strings.Replace(goodEvent, `"attempt":0`, `"attempt":99`, 1) + `]}`,
		// Unbekannte Felder (etwa ein Pfad oder Titel) werden abgewiesen.
		`{"events":[` + strings.Replace(goodEvent, `"kind"`, `"path":"Musik/a.mp3","kind"`, 1) + `]}`,
		`{"events":[` + goodEvent + `],"title":"x"}`,
	}
	for _, b := range bad {
		if r := e.req(e.h, e.anna, "POST", "/playback-log", []byte(b), nil); r.code != 400 {
			t.Fatalf("%s: %d", b, r.code)
		}
	}
	many := strings.Repeat(goodEvent+",", 21)
	if r := e.req(e.h, e.anna, "POST", "/playback-log", []byte(`{"events":[`+many[:len(many)-1]+`]}`), nil); r.code != 400 && r.code != 413 {
		t.Fatalf("too many %d", r.code)
	}
	huge := `{"events":[` + goodEvent + `],"pad":"` + strings.Repeat("x", 9000) + `"}`
	if r := e.req(e.h, e.anna, "POST", "/playback-log", []byte(huge), nil); r.code != 413 {
		t.Fatalf("too large %d", r.code)
	}
	if n := len(logLines(t, logs.String())); n != 0 {
		t.Fatalf("logged %d", n)
	}
}

func TestPlaybackLogRateLimit(t *testing.T) {
	e := newEnv(t)
	logs := captureLog(e.m)
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	e.m.now = func() time.Time { return now }
	batch := []byte(`{"events":[` + strings.TrimSuffix(strings.Repeat(goodEvent+",", 20), ",") + `]}`)
	for i := 0; i < 4; i++ {
		if r := e.req(e.h, e.anna, "POST", "/playback-log", batch, nil); r.code != 204 {
			t.Fatalf("batch %d: %d", i, r.code)
		}
	}
	if n := len(logLines(t, logs.String())); n != 60 {
		t.Fatalf("anna logged %d", n)
	}
	// Andere Konten haben ihr eigenes Kontingent.
	if r := e.req(e.h, e.ben, "POST", "/playback-log", batch, nil); r.code != 204 {
		t.Fatal(r.code)
	}
	if n := len(logLines(t, logs.String())); n != 80 {
		t.Fatalf("with ben %d", n)
	}
	// Nach einer Minute geht es weiter.
	now = now.Add(61 * time.Second)
	e.req(e.h, e.anna, "POST", "/playback-log", batch, nil)
	if n := len(logLines(t, logs.String())); n != 100 {
		t.Fatalf("after minute %d", n)
	}
}
