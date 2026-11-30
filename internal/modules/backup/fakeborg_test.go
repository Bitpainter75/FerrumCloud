package backup

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Fake-Borg: testdata/fakeborg, einmal je Testlauf gebaut. Jeder Test bekommt einen eigenen
// Ordner mit einem Symlink "borg" darauf; der Fake liest Regeln aus diesem Ordner (über
// os.Args[0]) und hält jeden Aufruf fest. Die Umgebung, die das Modul Borg gibt, ist knapp;
// über sie ließe sich der Ordner nicht mitgeben.

var fakeBorgBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fakeborg-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fakeBorgBinary = filepath.Join(dir, "fakeborg")
	build := exec.Command("go", "build", "-o", fakeBorgBinary, "./testdata/fakeborg")
	build.Stdout, build.Stderr = os.Stderr, os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "build fakeborg:", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type fakeRule struct {
	Cmd       string   `json:"cmd"`       // erstes Argument (create, info, ...)
	Contains  string   `json:"contains"`  // nur wenn die Argumente dies enthalten
	Count     int      `json:"count"`     // wie oft die Regel gilt, 0 = immer
	RC        int      `json:"rc"`        // Rückgabewert
	Stdout    string   `json:"stdout"`    // Ausgabe
	Stderr    []string `json:"stderr"`    // Zeilen auf stderr
	SleepMS   int      `json:"sleepMs"`   // vor der Antwort warten
	WriteFile string   `json:"writeFile"` // im Arbeitsordner anlegen (extract)
}

type fakeCall struct {
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	Dir     string            `json:"dir"`
	KeyMode string            `json:"keyMode"` // Rechte der Schlüsseldatei aus BORG_RSH
	Start   int64             `json:"start"`
	End     int64             `json:"end"`
}

type fakeBorg struct {
	t    *testing.T
	dir  string
	path string
}

func newFakeBorg(t *testing.T) *fakeBorg {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "borg")
	if err := os.Symlink(fakeBorgBinary, path); err != nil {
		t.Fatal(err)
	}
	f := &fakeBorg{t: t, dir: dir, path: path}
	f.setRules()
	return f
}

func (f *fakeBorg) setRules(rules ...fakeRule) {
	data, _ := json.Marshal(rules)
	if err := os.WriteFile(filepath.Join(f.dir, "rules.json"), data, 0o644); err != nil {
		f.t.Fatal(err)
	}
	used, _ := filepath.Glob(filepath.Join(f.dir, "used-*"))
	for _, p := range used {
		os.Remove(p)
	}
}

func (f *fakeBorg) calls() []fakeCall {
	data, _ := os.ReadFile(filepath.Join(f.dir, "calls.jsonl"))
	var out []fakeCall
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var c fakeCall
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			f.t.Fatalf("bad call line %q", line)
		}
		out = append(out, c)
	}
	return out
}

func (f *fakeBorg) reset() { os.Remove(filepath.Join(f.dir, "calls.jsonl")) }

// cmds sind die Unterbefehle der Aufrufe, "list --short" eigens markiert.
func (f *fakeBorg) cmds() []string {
	var out []string
	for _, c := range f.calls() {
		name := c.Args[0]
		for _, a := range c.Args {
			if a == "--short" {
				name += "-short"
			}
		}
		out = append(out, name)
	}
	return out
}

func itoa(n int) string { return strconv.Itoa(n) }

// Gleiche Antwort wie die Vorgabe des Fakes für create.
const fakeCreate = `{"archive":{"name":"x","stats":{"original_size":300,"compressed_size":200,"deduplicated_size":100,"nfiles":3}}}`
