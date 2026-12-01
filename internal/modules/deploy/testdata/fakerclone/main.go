// fakerclone ersetzt rclone und ssh-keyscan in den Tests des Moduls deploy. Er wird über
// Symlinks im Ordner eines Tests aufgerufen ("rclone" bzw. "ssh-keyscan"); aus diesem Ordner liest
// er seine Regeln (rules.json) und schreibt jeden Aufruf mit Argumenten, Umgebung und dem
// Zustand der übergebenen Dateien nach calls.jsonl.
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
	Prog     string   `json:"prog"`     // rclone oder ssh-keyscan
	Cmd      string   `json:"cmd"`      // erstes Argument (sync, copy, lsf, version)
	Contains string   `json:"contains"` // nur wenn die Argumente dies enthalten
	RC       int      `json:"rc"`
	Stdout   string   `json:"stdout"`
	Stderr   []string `json:"stderr"`
	SleepMS  int      `json:"sleepMs"`
}

type call struct {
	Prog       string            `json:"prog"`
	Args       []string          `json:"args"`
	Env        map[string]string `json:"env"`
	KeyMode    string            `json:"keyMode"`
	KeyText    string            `json:"keyText"`
	KnownHosts string            `json:"knownHosts"`
}

func main() {
	dir := filepath.Dir(os.Args[0])
	prog := filepath.Base(os.Args[0])
	args := os.Args[1:]
	c := call{Prog: prog, Args: args, Env: map[string]string{}}
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		c.Env[k] = v
	}
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, "--sftp-key-file="); ok {
			if st, err := os.Stat(v); err == nil {
				c.KeyMode = fmt.Sprintf("%o", st.Mode().Perm())
			}
			b, _ := os.ReadFile(v)
			c.KeyText = string(b)
		}
		if v, ok := strings.CutPrefix(a, "--sftp-known-hosts-file="); ok {
			b, _ := os.ReadFile(v)
			c.KnownHosts = string(b)
		}
	}
	line, _ := json.Marshal(c)
	f, err := os.OpenFile(filepath.Join(dir, "calls.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		f.Write(append(line, '\n'))
		f.Close()
	}

	var rules []rule
	if data, err := os.ReadFile(filepath.Join(dir, "rules.json")); err == nil {
		json.Unmarshal(data, &rules)
	}
	joined := strings.Join(args, " ")
	first := ""
	if len(args) > 0 {
		first = args[0]
	}
	// Wie echtes rclone (1.69): --combined und die übrigen Listen kennt nur sync, copy bricht ab.
	if prog == "rclone" && first == "copy" {
		for _, a := range args {
			if strings.HasPrefix(a, "--combined") {
				fmt.Fprintln(os.Stderr, "Error: unknown flag: --combined")
				os.Exit(2)
			}
		}
	}
	for _, r := range rules {
		if r.Prog != "" && r.Prog != prog {
			continue
		}
		if r.Cmd != "" && r.Cmd != first {
			continue
		}
		if r.Contains != "" && !strings.Contains(joined, r.Contains) {
			continue
		}
		if r.SleepMS > 0 {
			time.Sleep(time.Duration(r.SleepMS) * time.Millisecond)
		}
		fmt.Fprint(os.Stdout, r.Stdout)
		for _, l := range r.Stderr {
			fmt.Fprintln(os.Stderr, l)
		}
		os.Exit(r.RC)
	}
	if prog == "rclone" && first == "version" {
		fmt.Println("rclone v1.69.1")
	}
}
