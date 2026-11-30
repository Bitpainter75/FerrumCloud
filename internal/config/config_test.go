package config

import "testing"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(nil, env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != ":8080" || c.DataDir != "./data" || c.SecureCookies || c.TrustProxy {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestLoadEnvironment(t *testing.T) {
	c, err := Load(nil, env(map[string]string{
		"FERRUMCLOUD_LISTEN":         "127.0.0.1:9000",
		"FERRUMCLOUD_DATA":           "/srv/ferrumnix",
		"FERRUMCLOUD_SECURE_COOKIES": "true",
		"FERRUMCLOUD_TRUST_PROXY":    "1",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != "127.0.0.1:9000" || c.DataDir != "/srv/ferrumnix" || !c.SecureCookies || !c.TrustProxy {
		t.Fatalf("environment not applied: %+v", c)
	}
}

func TestFlagsWinOverEnvironment(t *testing.T) {
	c, err := Load([]string{"-listen", ":7000", "-secure-cookies=false"}, env(map[string]string{
		"FERRUMCLOUD_LISTEN":         ":9000",
		"FERRUMCLOUD_SECURE_COOKIES": "true",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != ":7000" || c.SecureCookies {
		t.Fatalf("flags did not win: %+v", c)
	}
}

func TestLoadRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name string
		args []string
		env  map[string]string
	}{
		{"bad bool", nil, map[string]string{"FERRUMCLOUD_SECURE_COOKIES": "vielleicht"}},
		{"unknown flag", []string{"-unknown"}, nil},
		{"stray argument", []string{"extra"}, nil},
		{"empty data dir", []string{"-data", " "}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Load(tc.args, env(tc.env)); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
