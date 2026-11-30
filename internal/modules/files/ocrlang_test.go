package files

import "testing"

func TestUsableOCRLanguages(t *testing.T) {
	cases := []struct {
		conf      string
		installed []string
		want      string
	}{
		{"deu+eng", []string{"deu", "osd"}, "deu"},
		{"deu+eng", []string{"deu", "eng", "osd"}, "deu+eng"},
		{"deu+eng", nil, "deu+eng"},
		{"eng", []string{"deu"}, "eng"},
	}
	for _, c := range cases {
		if got := usableOCRLanguages(c.conf, c.installed); got != c.want {
			t.Errorf("usableOCRLanguages(%q, %v) = %q, want %q", c.conf, c.installed, got, c.want)
		}
	}
}

func TestOCRErrorLine(t *testing.T) {
	in := "OCR engine does not have language data for the following requested languages:\neng\nNote: most languages are identified by a 3-digit ISO 639-2 Code.\nSimplified Chinese is 'chi_sim' and Traditional Chinese is 'chi_tra'."
	if got := ocrErrorLine(in); got != "OCR engine does not have language data for the following requested languages:" {
		t.Errorf("got %q", got)
	}
	if got := ocrErrorLine("first\nsecond"); got != "second" {
		t.Errorf("got %q", got)
	}
}
