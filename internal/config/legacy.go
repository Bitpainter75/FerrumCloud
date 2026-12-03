package config

import (
	"os"
	"sort"
	"strings"
)

// Prefix ist der Anfang aller Umgebungsvariablen von FerrumNix.
const Prefix = "FERRUMNIX_"

// LegacyPrefix ist der Anfang der Umgebungsvariablen aus der Zeit, als das Produkt FerrumCloud
// hieß (bis 0.7.0). Sie gelten weiter als Rückfall, damit vorhandene Compose-Dateien nicht
// brechen; der neue Name geht immer vor.
const LegacyPrefix = "FERRUMCLOUD_"

// WithLegacy liefert eine getenv-Funktion, die für FERRUMNIX_X ohne Wert den Wert von
// FERRUMCLOUD_X liefert. Andere Namen reicht sie unverändert durch.
func WithLegacy(getenv func(string) string) func(string) string {
	return func(key string) string {
		v := getenv(key)
		if strings.TrimSpace(v) != "" || !strings.HasPrefix(key, Prefix) {
			return v
		}
		return getenv(LegacyPrefix + strings.TrimPrefix(key, Prefix))
	}
}

// ApplyLegacyEnv übernimmt in die Umgebung des Prozesses jede Variable FERRUMCLOUD_X als
// FERRUMNIX_X, wenn diese fehlt oder leer ist. So lesen alle Stellen, die os.Getenv mit dem neuen
// Namen fragen (Schema der Einstellungen, Geheimnisse, Hilfsprogramme), auch die alten Namen.
// Zurück kommen die übernommenen alten Namen, sortiert, für einen Hinweis im Log.
func ApplyLegacyEnv() []string {
	return applyLegacy(os.Environ(), os.Getenv, os.Setenv)
}

func applyLegacy(environ []string, getenv func(string) string, setenv func(string, string) error) []string {
	var used []string
	for _, kv := range environ {
		name, value, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(name, LegacyPrefix) || strings.TrimSpace(value) == "" {
			continue
		}
		newName := Prefix + strings.TrimPrefix(name, LegacyPrefix)
		if strings.TrimSpace(getenv(newName)) != "" {
			continue
		}
		if err := setenv(newName, value); err == nil {
			used = append(used, name)
		}
	}
	sort.Strings(used)
	return used
}
