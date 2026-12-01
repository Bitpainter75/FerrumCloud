// fakeborg ist ein Ersatz für Borg in den Tests des Moduls backup. Er wird über einen Symlink
// im Ordner eines Tests aufgerufen; aus diesem Ordner liest er seine Regeln (rules.json) und
// schreibt jeden Aufruf mit Argumenten, Umgebung und Arbeitsordner nach calls.jsonl.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type rule struct {
	Cmd       string   `json:"cmd"`
	Contains  string   `json:"contains"`
	Count     int      `json:"count"`
	RC        int      `json:"rc"`
	Stdout    string   `json:"stdout"`
	Stderr    []string `json:"stderr"`
	SleepMS   int      `json:"sleepMs"`
	WriteFile string   `json:"writeFile"`
}

type call struct {
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	Dir     string            `json:"dir"`
	KeyMode string            `json:"keyMode"`
	Start   int64             `json:"start"`
	End     int64             `json:"end"`
}

const (
	fakeInfo = `{"cache":{"stats":{"total_size":5000,"unique_csize":1200}},"encryption":{"mode":"repokey-blake2"},"repository":{"id":"abc"}}`
	fakeList = `{"archives":[{"name":"docs-2026-11-28T03:00:00Z","start":"2026-11-28T03:00:00.000000"},{"name":"docs-2026-11-29T03:00:00Z","start":"2026-11-29T03:00:00.000000"}]}`
	// Ausgabe von borg diff --json-lines (Borg 1.4): Ordner mit nur geänderten Zeiten,
	// geänderter Inhalt, Rechte, neuer Ordner mit Datei, entfernter Ordner mit Datei, Besitzer.
	fakeDiff = `{"changes": [{"new_mtime": "2026-12-02T00:34:27.096678", "old_mtime": "2026-12-02T00:34:26.945675", "type": "mtime"}], "path": "src"}
{"changes": [{"added": 9, "removed": 4, "type": "modified"}, {"new_mtime": "2026-12-02T00:34:27.091677", "old_mtime": "2026-12-02T00:34:26.945675", "type": "mtime"}], "path": "src/a/b/f2"}
{"changes": [{"new_mode": "-rw-------", "old_mode": "-rw-r--r--", "type": "mode"}], "path": "src/a/f1"}
{"changes": [{"type": "added directory"}], "path": "src/new"}
{"changes": [{"size": 5000, "type": "added"}], "path": "src/new/big"}
{"changes": [{"type": "removed directory"}], "path": "src/c"}
{"changes": [{"size": 3, "type": "removed"}], "path": "src/c/gone"}
{"changes": [{"new_group": "users", "new_user": "anna", "old_group": "users", "old_user": "root", "type": "owner"}], "path": "src/a/owned"}
{"changes": [{"type": "changed link"}], "path": "src/a/link"}
`
	fakeCreate = `{"archive":{"name":"x","stats":{"original_size":300,"compressed_size":200,"deduplicated_size":100,"nfiles":3}}}`
)

func main() {
	dir := filepath.Dir(os.Args[0])
	args := os.Args[1:]
	c := call{Args: args, Env: map[string]string{}, Start: time.Now().UnixMilli()}
	c.Dir, _ = os.Getwd()
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "BORG_") || k == "HOME" {
			c.Env[k] = v
		}
	}
	if rsh := c.Env["BORG_RSH"]; rsh != "" {
		f := strings.Fields(rsh)
		for i := range f {
			if f[i] == "-i" && i+1 < len(f) {
				if st, err := os.Stat(strings.Trim(f[i+1], "'")); err == nil {
					c.KeyMode = fmt.Sprintf("%o", st.Mode().Perm())
				}
			}
		}
	}
	var rules []rule
	data, _ := os.ReadFile(filepath.Join(dir, "rules.json"))
	json.Unmarshal(data, &rules)
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	joined := strings.Join(args, " ")
	var r *rule
	for i := range rules {
		x := &rules[i]
		if x.Cmd != cmd || (x.Contains != "" && !strings.Contains(joined, x.Contains)) {
			continue
		}
		used := filepath.Join(dir, fmt.Sprintf("used-%d", i))
		n := 0
		if b, err := os.ReadFile(used); err == nil {
			fmt.Sscan(string(b), &n)
		}
		if x.Count > 0 && n >= x.Count {
			continue
		}
		os.WriteFile(used, []byte(fmt.Sprint(n+1)), 0o644)
		r = x
		break
	}
	if r == nil {
		r = &rule{}
		switch cmd {
		case "info":
			r.Stdout = fakeInfo
		case "list":
			if !strings.Contains(joined, "--short") {
				r.Stdout = fakeList
			}
		case "diff":
			r.Stdout = fakeDiff
		case "create":
			r.Stdout = fakeCreate
			r.Stderr = []string{`{"type":"archive_progress","original_size":100,"compressed_size":80,"deduplicated_size":50,"nfiles":1,"path":"src/a","finished":false}`}
		}
	}
	for _, l := range r.Stderr {
		fmt.Fprintln(os.Stderr, l)
	}
	if r.SleepMS > 0 {
		time.Sleep(time.Duration(r.SleepMS) * time.Millisecond)
	}
	if r.WriteFile != "" {
		os.WriteFile(r.WriteFile, []byte("restored"), 0o644)
	}
	fmt.Print(r.Stdout)
	c.End = time.Now().UnixMilli()
	line, _ := json.Marshal(c)
	if fh, err := os.OpenFile(filepath.Join(dir, "calls.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fh.Write(append(line, '\n'))
		fh.Close()
	}
	os.Exit(r.RC)
}
