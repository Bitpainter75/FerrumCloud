package lyrion

import (
	"encoding/json"
	"testing"
)

// TestTrackCoverID: ohne Bild (coverart 0) und für Titel aus dem Netz gibt es keine Kennung, damit
// die Oberfläche keine Adresse baut, die nur 404 liefert.
func TestTrackCoverID(t *testing.T) {
	cases := []struct {
		row  map[string]any
		want string
	}{
		{map[string]any{"id": json.Number("12"), "artwork_track_id": "5f3a9c21"}, "5f3a9c21"},
		{map[string]any{"id": json.Number("12"), "coverid": "ab12"}, "ab12"},
		{map[string]any{"id": json.Number("12"), "coverart": json.Number("1")}, "12"},
		{map[string]any{"id": json.Number("12")}, "12"},
		{map[string]any{"id": json.Number("12"), "coverart": json.Number("0")}, ""},
		{map[string]any{"id": json.Number("12"), "artwork_track_id": "0", "coverart": json.Number("0")}, ""},
		{map[string]any{"id": json.Number("-94485648")}, ""},
		{map[string]any{"id": "http://radio.example/x"}, ""},
		{map[string]any{}, ""},
	}
	for i, c := range cases {
		if got := trackCoverID(c.row); got != c.want {
			t.Errorf("case %d: got %q, want %q", i, got, c.want)
		}
	}
}
