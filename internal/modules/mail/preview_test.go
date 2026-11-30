package mail

import "testing"

func TestPreviewType(t *testing.T) {
	cases := []struct {
		name, declared, file string
		data                 string
		want                 string
	}{
		{"pdf als octet-stream", "application/octet-stream", "rechnung.pdf", "%PDF-1.7\n...", "application/pdf"},
		{"pdf ohne endung", "application/octet-stream", "rechnung", "%PDF-1.4", "application/pdf"},
		{"png", "image/png", "a.png", "\x89PNG\r\n\x1a\nxxxx", "image/png"},
		{"jpeg", "image/jpeg", "a.jpg", "\xff\xd8\xff\xe0", "image/jpeg"},
		{"webp", "image/webp", "a.webp", "RIFF\x00\x00\x00\x00WEBPVP8 ", "image/webp"},
		{"svg nie", "image/svg+xml", "a.svg", "<svg xmlns='http://www.w3.org/2000/svg'><script/></svg>", ""},
		{"html getarnt als pdf", "application/pdf", "a.pdf", "<html><script>x</script></html>", ""},
		{"html als text", "text/plain", "a.txt", "<html><script>x</script>", ""},
		{"text", "text/plain", "notiz.txt", "Hallo\nWelt\tmit Umlaut äöü", "text/plain"},
		{"binär als text", "text/plain", "a.txt", "ab\x00cd", ""},
		{"zip", "application/zip", "a.zip", "PK\x03\x04", ""},
	}
	for _, c := range cases {
		if got := previewType(c.declared, c.file, []byte(c.data)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
