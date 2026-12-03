// Package config liest die Einstellungen beim Start: aus Startparametern und aus
// Umgebungsvariablen FERRUMNIX_* (die früheren Namen FERRUMCLOUD_* gelten als Rückfall, siehe
// legacy.go). Ein Startparameter gewinnt gegen die Umgebung, die Umgebung gegen den eingebauten
// Wert. Die Umgebung ist der Weg für Container und Dienste.
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Config hält alle Einstellungen, die vor dem Start feststehen müssen. Alles, was sich zur
// Laufzeit ändern lässt, gehört in die Datenbank und nicht hierher.
type Config struct {
	// Listen ist die Adresse, auf der der HTTP-Server lauscht, etwa ":8080".
	Listen string
	// DataDir ist der Ordner für Datenbank und alle Daten der Module.
	DataDir string
	// SecureCookies setzt das Secure-Merkmal am Sitzungs-Cookie. Muss an sein, sobald
	// FerrumNix über HTTPS erreicht wird, auch hinter einem Reverse Proxy.
	SecureCookies bool
	// TrustProxy lässt die Absenderadresse aus X-Forwarded-For gelten. Nur einschalten, wenn
	// ein Reverse Proxy davor steht; sonst kann jeder Aufrufer seine Adresse fälschen und die
	// Sperre nach Fehlversuchen umgehen.
	TrustProxy bool
}

// Load liest die Einstellungen. getenv wird hineingereicht, damit Tests ohne echte Umgebung
// auskommen.
func Load(args []string, getenv func(string) string) (Config, error) {
	getenv = WithLegacy(getenv)
	c := Config{
		Listen:  envString(getenv, "FERRUMNIX_LISTEN", ":8080"),
		DataDir: envString(getenv, "FERRUMNIX_DATA", "./data"),
	}
	var err error
	if c.SecureCookies, err = envBool(getenv, "FERRUMNIX_SECURE_COOKIES", false); err != nil {
		return Config{}, err
	}
	if c.TrustProxy, err = envBool(getenv, "FERRUMNIX_TRUST_PROXY", false); err != nil {
		return Config{}, err
	}

	fs := flag.NewFlagSet("ferrumnix", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&c.Listen, "listen", c.Listen, "address to listen on")
	fs.StringVar(&c.DataDir, "data", c.DataDir, "data directory")
	fs.BoolVar(&c.SecureCookies, "secure-cookies", c.SecureCookies, "mark session cookies as Secure (HTTPS)")
	fs.BoolVar(&c.TrustProxy, "trust-proxy", c.TrustProxy, "trust X-Forwarded-For from a reverse proxy")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("unexpected argument: %s", fs.Arg(0))
	}

	if strings.TrimSpace(c.Listen) == "" {
		return Config{}, errors.New("listen address must not be empty")
	}
	if strings.TrimSpace(c.DataDir) == "" {
		return Config{}, errors.New("data directory must not be empty")
	}
	return c, nil
}

func envString(getenv func(string) string, key, fallback string) string {
	if v := strings.TrimSpace(getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(getenv func(string) string, key string, fallback bool) (bool, error) {
	v := strings.TrimSpace(getenv(key))
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s: %q is not a boolean", key, v)
	}
	return b, nil
}
