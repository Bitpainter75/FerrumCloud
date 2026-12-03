package music

import (
	"fmt"
	"math/rand"
	"net/url"
	"testing"
)

// Seiten über offset und limit müssen zusammen jede Zeile genau einmal liefern, auch wenn die
// Bibliothek zwischen zwei Seiten in anderer Reihenfolge aufgebaut wird. Dafür braucht jede
// Sortierung bei Gleichstand eine feste Reihenfolge.

func pagedAlbumIDs(list []*album, by string, desc bool, size int) []string {
	cp := append([]*album(nil), list...)
	sortAlbums(cp, by, desc)
	var out []string
	for off := 0; off < len(cp); off += size {
		q := url.Values{"offset": {fmt.Sprint(off)}, "limit": {fmt.Sprint(size)}}
		a, b := pageOf(q, len(cp))
		for _, x := range cp[a:b] {
			out = append(out, x.ID)
		}
	}
	return out
}

func TestAlbumPagesStableWithTies(t *testing.T) {
	var base []*album
	for i := range 60 {
		// Viele Gleichstände: drei Titel, zwei Interpreten, zwei Jahre, zwei Zeitpunkte.
		base = append(base, &album{ID: fmt.Sprintf("id%02d", i), Title: []string{"A", "a", "B"}[i%3],
			Artist: []string{"X", "y"}[i%2], Year: 2000 + i%2, AddedAt: int64(i % 2)})
	}
	rng := rand.New(rand.NewSource(1))
	for _, by := range []string{"added", "artist", "album", "year"} {
		for _, desc := range []bool{false, true} {
			want := pagedAlbumIDs(base, by, desc, 7)
			if len(want) != len(base) {
				t.Fatalf("%s/%v: %d ids, want %d", by, desc, len(want), len(base))
			}
			seen := map[string]bool{}
			for _, id := range want {
				if seen[id] {
					t.Fatalf("%s/%v: %s twice", by, desc, id)
				}
				seen[id] = true
			}
			for range 5 {
				shuffled := append([]*album(nil), base...)
				rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
				if got := pagedAlbumIDs(shuffled, by, desc, 7); fmt.Sprint(got) != fmt.Sprint(want) {
					t.Fatalf("%s/%v: order depends on input order", by, desc)
				}
			}
		}
	}
}

func TestAlbumViewAndTrackSortStableWithTies(t *testing.T) {
	var views []albumView
	var tracks []trackView
	for i := range 40 {
		views = append(views, albumView{album: album{ID: fmt.Sprintf("id%02d", i), Title: "Same"}, stat: stat{Plays: i % 2, Rating: i % 3}})
		tracks = append(tracks, trackView{track: track{AreaID: int64(i % 2), Path: fmt.Sprintf("p%02d.mp3", i), Title: "Same", Artist: "A"}})
	}
	rng := rand.New(rand.NewSource(2))
	for _, by := range []string{"played", "rating", "recentPlayed"} {
		a := append([]albumView(nil), views...)
		sortAlbumViews(a, by, true)
		b := append([]albumView(nil), views...)
		rng.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
		sortAlbumViews(b, by, true)
		for i := range a {
			if a[i].ID != b[i].ID {
				t.Fatalf("albums %s: order depends on input order", by)
			}
		}
	}
	for _, by := range []string{"title", "artist", "album", "year", "plays", "added"} {
		a := append([]trackView(nil), tracks...)
		sortTrackViews(a, by, false)
		b := append([]trackView(nil), tracks...)
		rng.Shuffle(len(b), func(i, j int) { b[i], b[j] = b[j], b[i] })
		sortTrackViews(b, by, false)
		for i := range a {
			if a[i].AreaID != b[i].AreaID || a[i].Path != b[i].Path {
				t.Fatalf("tracks %s: order depends on input order", by)
			}
		}
	}
}

// Nach Interpret: je Interpret nach Jahr aufsteigend, ohne Jahr am Ende, dann Titel; Groß- und
// Kleinschreibung zählt nicht (Sortierung der Suchtreffer).
func TestAlbumSortArtistYearMissingLast(t *testing.T) {
	list := []*album{
		{ID: "1", Artist: "beta", Year: 1990, Title: "B1"},
		{ID: "2", Artist: "Alpha", Year: 0, Title: "Ohne"},
		{ID: "3", Artist: "alpha", Year: 2001, Title: "Z"},
		{ID: "4", Artist: "Alpha", Year: 1999, Title: "Y"},
		{ID: "5", Artist: "Alpha", Year: 2001, Title: "A"},
	}
	sortAlbums(list, "artist", false)
	var got []string
	for _, a := range list {
		got = append(got, a.ID)
	}
	if fmt.Sprint(got) != "[4 5 3 2 1]" {
		t.Fatalf("order %v", got)
	}
}

func TestPageOfBounds(t *testing.T) {
	cases := []struct {
		q          url.Values
		total      int
		start, end int
	}{
		{url.Values{}, 1000, 0, 200},
		{url.Values{"limit": {"500"}}, 1000, 0, 500},
		{url.Values{"limit": {"501"}}, 1000, 0, 200},
		{url.Values{"offset": {"900"}, "limit": {"500"}}, 1000, 900, 1000},
		{url.Values{"offset": {"5000"}}, 1000, 1000, 1000},
		{url.Values{"offset": {"-3"}}, 10, 0, 10},
	}
	for _, c := range cases {
		if a, b := pageOf(c.q, c.total); a != c.start || b != c.end {
			t.Errorf("pageOf(%v, %d) = %d, %d; want %d, %d", c.q, c.total, a, b, c.start, c.end)
		}
	}
}
