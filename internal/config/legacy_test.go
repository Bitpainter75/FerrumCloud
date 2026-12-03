package config

import (
	"reflect"
	"testing"
)

func TestLegacyEnvIsFallback(t *testing.T) {
	c, err := Load(nil, env(map[string]string{
		"FERRUMCLOUD_LISTEN":         ":9000",
		"FERRUMCLOUD_DATA":           "/old",
		"FERRUMNIX_DATA":             "/new",
		"FERRUMCLOUD_SECURE_COOKIES": "true",
	}))
	if err != nil {
		t.Fatal(err)
	}
	// Alter Name gilt, solange der neue fehlt; der neue geht vor.
	if c.Listen != ":9000" || c.DataDir != "/new" || !c.SecureCookies {
		t.Fatalf("legacy fallback wrong: %+v", c)
	}
}

func TestWithLegacyOnlyForOwnPrefix(t *testing.T) {
	get := WithLegacy(env(map[string]string{"FERRUMCLOUD_X": "a", "OTHER": "b"}))
	if get("FERRUMNIX_X") != "a" || get("OTHER") != "b" || get("X") != "" {
		t.Fatal("unexpected lookup")
	}
}

func TestApplyLegacy(t *testing.T) {
	vars := map[string]string{
		"FERRUMCLOUD_NAME":       "Alt",
		"FERRUMCLOUD_PUBLIC_URL": "https://alt.example",
		"FERRUMNIX_PUBLIC_URL":   "https://neu.example",
		"FERRUMCLOUD_EMPTY":      " ",
		"PATH":                   "/bin",
	}
	var environ []string
	for k, v := range vars {
		environ = append(environ, k+"="+v)
	}
	set := func(k, v string) error { vars[k] = v; return nil }
	used := applyLegacy(environ, func(k string) string { return vars[k] }, set)
	if !reflect.DeepEqual(used, []string{"FERRUMCLOUD_NAME"}) {
		t.Fatalf("used = %v", used)
	}
	if vars["FERRUMNIX_NAME"] != "Alt" || vars["FERRUMNIX_PUBLIC_URL"] != "https://neu.example" {
		t.Fatalf("vars = %v", vars)
	}
	if _, ok := vars["FERRUMNIX_EMPTY"]; ok {
		t.Fatal("empty legacy value copied")
	}
}
