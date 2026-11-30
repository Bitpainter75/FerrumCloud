package music

import (
	"fmt"
	"net/url"
	"testing"
)

func TestDiscOfFolder(t *testing.T) {
	for in, want := range map[string]int{"CD1": 1, "CD 2": 2, "cd02": 2, "Disc 3 - Bonus": 3, "Disk_4": 4,
		"CD1 (Remastered)": 1, "CD Singles": 0, "Vol. 2": 0, "Teil 2": 0, "CD123": 0, "Album": 0} {
		if got := discOfFolder(in); got != want {
			t.Errorf("%q: %d, want %d", in, got, want)
		}
	}
	if d, n := albumDirOf("Musik/Album/CD2/01.mp3"); d != "Musik/Album" || n != 2 {
		t.Fatalf("albumDirOf: %q %d", d, n)
	}
	if d, n := albumDirOf("CD1/01.mp3"); d != "CD1" || n != 0 {
		t.Fatalf("root disc folder: %q %d", d, n)
	}
}

// TestMultiDiscAlbum: Titel in CD1 und CD2 bilden ein Album; die CD kommt aus dem Ordner, auch
// wenn die Tags nichts sagen. Der Weg über einen CD-Ordner führt zum selben Album.
func TestMultiDiscAlbum(t *testing.T) {
	e := newEnv(t)
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	e.setRoots(e.anna, a, "")
	e.upload(e.anna, a, "Musik/Erstes/CD1", "01 eins.flac", []byte("a1 audio"))
	e.upload(e.anna, a, "Musik/Erstes/CD2", "01 zwei.mp3", []byte("a2 audio"))
	e.upload(e.anna, a, "Musik/Erstes/CD1", "02 auch.mp3", []byte("a2 audio"))
	e.waitIndexed(e.anna, 3)

	var list struct {
		Items []albumOut `json:"items"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?sort=album", nil, nil), &list)
	if len(list.Items) != 1 || list.Items[0].Dir != "Musik/Erstes" || list.Items[0].Tracks != 3 {
		t.Fatalf("albums: %+v", list.Items)
	}
	var one struct {
		Album  albumOut `json:"album"`
		Tracks []track  `json:"tracks"`
	}
	q := url.Values{"area": {fmt.Sprint(a)}, "dir": {"Musik/Erstes/CD2"}}
	e.json(e.req(e.h, e.anna, "GET", "/albums?"+q.Encode(), nil, nil), &one)
	if one.Album.Dir != "Musik/Erstes" || len(one.Tracks) != 3 {
		t.Fatalf("album at disc dir: %+v", one)
	}
	got := ""
	for _, tr := range one.Tracks {
		got += fmt.Sprintf("%d.%d ", tr.Disc, tr.Track)
	}
	if got != "1.1 1.2 2.2 " {
		t.Fatalf("order: %q", got)
	}

	// Der Tag-Editor des Albums umfasst beide CDs und schlägt die CD-Nummer vor.
	var tags struct {
		Tracks  []trackTags    `json:"tracks"`
		Suggest tagSuggestions `json:"suggest"`
	}
	q = url.Values{"area": {fmt.Sprint(a)}, "dir": {"Musik/Erstes"}}
	r := e.req(e.h, e.anna, "GET", "/tags?"+q.Encode(), nil, nil)
	if r.code != 200 {
		t.Fatalf("tags: %d %s", r.code, r.body)
	}
	e.json(r, &tags)
	if len(tags.Tracks) != 3 || tags.Tracks[2].Name != "CD2/01 zwei.mp3" {
		t.Fatalf("tag tracks: %+v", tags.Tracks)
	}
	if tags.Suggest.Tracks["CD2/01 zwei.mp3"]["disc"] != "2" {
		t.Fatalf("disc suggestion: %+v", tags.Suggest.Tracks)
	}
}
