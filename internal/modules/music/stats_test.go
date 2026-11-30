package music

import (
	"fmt"
	"testing"
	"time"
)

func TestCountsAsPlay(t *testing.T) {
	cases := []struct {
		listened, duration float64
		want               bool
	}{
		{30, 60, true},   // Hälfte
		{29, 60, false},  // knapp drunter
		{240, 900, true}, // vier Minuten bei langem Titel
		{200, 900, false},
		{30, 0, true}, // ohne Dauer 30 Sekunden
		{10, 0, false},
	}
	for _, c := range cases {
		if got := countsAsPlay(c.listened, c.duration); got != c.want {
			t.Errorf("countsAsPlay(%v, %v) = %v", c.listened, c.duration, got)
		}
	}
}

// statsEnv legt zwei Alben mit Genres und Jahren bei anna und eines bei ben an.
func statsEnv(t *testing.T) (*env, int64, int64) {
	e := newEnv(t)
	fakeTags["g1"] = probeResult{Title: "Rock eins", Artist: "Rocker", Album: "Laut", Track: 1, Year: 1994, Genre: "Rock", Duration: 200}
	fakeTags["g2"] = probeResult{Title: "Rock zwei", Artist: "Rocker", Album: "Laut", Track: 2, Year: 1994, Genre: "Rock", Duration: 100}
	fakeTags["j1"] = probeResult{Title: "Jazz eins", Artist: "Bläser", Album: "Leise", Track: 1, Year: 2003, Genre: "Jazz", Duration: 300}
	t.Cleanup(func() { delete(fakeTags, "g1"); delete(fakeTags, "g2"); delete(fakeTags, "j1") })
	e.useFakeProbe()
	a := e.ownArea(e.anna)
	b := e.ownArea(e.ben)
	e.setRoots(e.anna, a, "")
	e.setRoots(e.ben, b, "")
	e.upload(e.anna, a, "Musik/Laut", "01.mp3", []byte("g1 x"))
	e.upload(e.anna, a, "Musik/Laut", "02.mp3", []byte("g2 x"))
	e.upload(e.anna, a, "Musik/Leise", "01.mp3", []byte("j1 x"))
	e.upload(e.ben, b, "Bens", "x.mp3", []byte("x1 x"))
	e.waitIndexed(e.anna, 3)
	e.waitIndexed(e.ben, 1)
	return e, a, b
}

type tracksResp struct {
	Items []struct {
		Path       string `json:"path"`
		Title      string `json:"title"`
		Rating     int    `json:"rating"`
		Favorite   bool   `json:"favorite"`
		Plays      int    `json:"plays"`
		LastPlayed int64  `json:"lastPlayed"`
	} `json:"items"`
	Total int `json:"total"`
}

func TestRatingsPrivateAndMove(t *testing.T) {
	e, a, b := statsEnv(t)
	body := fmt.Sprintf(`{"area":%d,"path":"Musik/Laut/01.mp3","rating":4}`, a)
	if r := e.req(e.h, e.anna, "PUT", "/rating", []byte(body), nil); r.code != 200 {
		t.Fatalf("rating %d %s", r.code, r.body)
	}
	// Herz dazu, Sterne bleiben.
	e.req(e.h, e.anna, "PUT", "/rating", []byte(fmt.Sprintf(`{"area":%d,"path":"Musik/Laut/01.mp3","favorite":true}`, a)), nil)
	// Album eigenständig.
	if r := e.req(e.h, e.anna, "PUT", "/rating", []byte(fmt.Sprintf(`{"area":%d,"dir":"Musik/Leise","rating":5}`, a)), nil); r.code != 200 {
		t.Fatalf("album rating %d %s", r.code, r.body)
	}
	// Ungültige Sterne, fremder Titel, Titel des anderen Kontos.
	if r := e.req(e.h, e.anna, "PUT", "/rating", []byte(fmt.Sprintf(`{"area":%d,"path":"Musik/Laut/01.mp3","rating":7}`, a)), nil); r.code != 400 {
		t.Fatalf("invalid rating %d", r.code)
	}
	if r := e.req(e.h, e.anna, "PUT", "/rating", []byte(fmt.Sprintf(`{"area":%d,"path":"Bens/x.mp3","rating":3}`, b)), nil); r.code != 404 {
		t.Fatalf("foreign rating %d", r.code)
	}
	var tr tracksResp
	e.json(e.req(e.h, e.anna, "GET", "/tracks?rated=1", nil, nil), &tr)
	if tr.Total != 1 || tr.Items[0].Rating != 4 || !tr.Items[0].Favorite {
		t.Fatalf("rated tracks %+v", tr)
	}
	// Ben sieht keine Bewertungen von Anna.
	e.json(e.req(e.h, e.ben, "GET", "/tracks", nil, nil), &tr)
	for _, it := range tr.Items {
		if it.Rating != 0 {
			t.Fatal("foreign rating visible")
		}
	}
	var albums struct {
		Items []struct {
			Title  string `json:"title"`
			Rating int    `json:"rating"`
		} `json:"items"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?sort=rating&order=desc", nil, nil), &albums)
	if albums.Items[0].Title != "Leise" || albums.Items[0].Rating != 5 {
		t.Fatalf("albums by rating %+v", albums.Items)
	}
	// Verschieben zieht Bewertungen mit (Titel und Album).
	r := e.req(e.fh, e.anna, "POST", "/rename", []byte(fmt.Sprintf(`{"area":%d,"path":"Musik","name":"Klang"}`, a)), nil)
	if r.code != 200 {
		t.Fatalf("rename %d %s", r.code, r.body)
	}
	var n int
	e.m.db.QueryRow("SELECT COUNT(*) FROM music_ratings WHERE path IN ('Klang/Laut/01.mp3', 'Klang/Leise')").Scan(&n)
	if n != 2 {
		t.Fatalf("ratings moved %d", n)
	}
	// Löschen räumt ab.
	e.req(e.fh, e.anna, "POST", "/delete", []byte(fmt.Sprintf(`{"area":%d,"paths":["Klang"]}`, a)), nil)
	e.m.db.QueryRow("SELECT COUNT(*) FROM music_ratings").Scan(&n)
	if n != 0 {
		t.Fatalf("ratings left %d", n)
	}
}

func TestPlayedCountsOnceAndSorts(t *testing.T) {
	e, a, _ := statsEnv(t)
	now := time.Now().Unix() - 3600
	play := func(p string, listened float64, at int64) map[string]any {
		var out map[string]any
		body := fmt.Sprintf(`{"area":%d,"path":%q,"listened":%v,"at":%d}`, a, p, listened, at)
		e.json(e.req(e.h, e.anna, "POST", "/played", []byte(body), nil), &out)
		return out
	}
	if out := play("Musik/Laut/02.mp3", 20, now); out["counted"] != false {
		t.Fatalf("short play counted %v", out)
	}
	if out := play("Musik/Laut/02.mp3", 50, now); out["counted"] != true {
		t.Fatalf("play not counted %v", out)
	}
	// Doppelte Meldung (nachgereichte Warteschlange) zählt nicht noch einmal.
	if out := play("Musik/Laut/02.mp3", 50, now+5); out["counted"] != false {
		t.Fatalf("duplicate counted %v", out)
	}
	play("Musik/Laut/02.mp3", 100, now+600)
	play("Musik/Leise/01.mp3", 240, now+1200)
	var tr tracksResp
	e.json(e.req(e.h, e.anna, "GET", "/tracks?sort=plays&order=desc", nil, nil), &tr)
	if tr.Items[0].Path != "Musik/Laut/02.mp3" || tr.Items[0].Plays != 2 {
		t.Fatalf("most played %+v", tr.Items)
	}
	e.json(e.req(e.h, e.anna, "GET", "/tracks?sort=lastPlayed&order=desc&played=1", nil, nil), &tr)
	if tr.Total != 2 || tr.Items[0].Path != "Musik/Leise/01.mp3" {
		t.Fatalf("recently played %+v", tr.Items)
	}
	var albums struct {
		Items []struct {
			Title string `json:"title"`
			Plays int    `json:"plays"`
		} `json:"items"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?sort=played&order=desc", nil, nil), &albums)
	if albums.Items[0].Title != "Laut" || albums.Items[0].Plays != 2 {
		t.Fatalf("albums by plays %+v", albums.Items)
	}
	// Fremder Titel: 404; Verlauf bleibt bei 1000.
	if r := e.req(e.h, e.ben, "POST", "/played", []byte(fmt.Sprintf(`{"area":%d,"path":"Musik/Laut/02.mp3","listened":99}`, a)), nil); r.code != 404 {
		t.Fatalf("foreign play %d", r.code)
	}
}

func TestCategories(t *testing.T) {
	e, _, _ := statsEnv(t)
	var genres []struct {
		Name   string `json:"name"`
		Tracks int    `json:"tracks"`
		Albums int    `json:"albums"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/genres", nil, nil), &genres)
	if len(genres) != 2 || genres[0].Name != "Jazz" || genres[1].Name != "Rock" || genres[1].Tracks != 2 || genres[1].Albums != 1 {
		t.Fatalf("genres %+v", genres)
	}
	var years struct {
		Years   []struct{ Year, Albums, Tracks int }   `json:"years"`
		Decades []struct{ Decade, Albums, Tracks int } `json:"decades"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/years", nil, nil), &years)
	if len(years.Years) != 2 || years.Years[0].Year != 2003 || len(years.Decades) != 2 || years.Decades[1].Decade != 1990 || years.Decades[1].Tracks != 2 {
		t.Fatalf("years %+v", years)
	}
	var tr tracksResp
	e.json(e.req(e.h, e.anna, "GET", "/tracks?genre=rock&sort=title", nil, nil), &tr)
	if tr.Total != 2 || tr.Items[0].Title != "Rock eins" {
		t.Fatalf("genre filter %+v", tr)
	}
	e.json(e.req(e.h, e.anna, "GET", "/tracks?decade=2000", nil, nil), &tr)
	if tr.Total != 1 {
		t.Fatalf("decade filter %+v", tr)
	}
	e.json(e.req(e.h, e.anna, "GET", "/tracks?artist=rocker&sort=duration&order=desc", nil, nil), &tr)
	if tr.Total != 2 || tr.Items[0].Title != "Rock eins" {
		t.Fatalf("artist and duration %+v", tr)
	}
	// Ben sieht nur seinen eigenen Titel.
	e.json(e.req(e.h, e.ben, "GET", "/tracks", nil, nil), &tr)
	if tr.Total != 1 {
		t.Fatalf("ben tracks %d", tr.Total)
	}
	var artists []struct {
		Name           string
		Albums, Tracks int
	}
	e.json(e.req(e.h, e.anna, "GET", "/artists", nil, nil), &artists)
	if len(artists) != 2 || artists[1].Name != "Rocker" || artists[1].Tracks != 2 || artists[1].Albums != 1 {
		t.Fatalf("artists %+v", artists)
	}
	var albums struct {
		Total int `json:"total"`
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?genre=jazz", nil, nil), &albums)
	if albums.Total != 1 {
		t.Fatalf("albums by genre %d", albums.Total)
	}
	e.json(e.req(e.h, e.anna, "GET", "/albums?sort=random&limit=1", nil, nil), &albums)
	if albums.Total != 2 {
		t.Fatalf("random albums %d", albums.Total)
	}
}
