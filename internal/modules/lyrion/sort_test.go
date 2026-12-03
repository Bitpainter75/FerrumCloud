package lyrion

import (
	"fmt"
	"testing"
)

// Nach Interpret: je Interpret Jahr aufsteigend, ohne Jahr am Ende, dann Titel; bei
// Gleichstand entscheidet die Nummer, damit Seiten nichts doppelt liefern.
func TestSortAlbumsArtistYearMissingLast(t *testing.T) {
	list := []album{
		{ID: "1", Artist: "beta", Year: 1990, Title: "B1"},
		{ID: "2", Artist: "Alpha", Year: 0, Title: "Ohne"},
		{ID: "3", Artist: "alpha", Year: 2001, Title: "Z"},
		{ID: "4", Artist: "Alpha", Year: 1999, Title: "Y"},
		{ID: "6", Artist: "Alpha", Year: 2001, Title: "A"},
		{ID: "5", Artist: "Alpha", Year: 2001, Title: "a"},
	}
	sortAlbums(list, "artist", false)
	var got []string
	for _, a := range list {
		got = append(got, a.ID)
	}
	if fmt.Sprint(got) != "[4 5 6 3 2 1]" {
		t.Fatalf("order %v", got)
	}
}
