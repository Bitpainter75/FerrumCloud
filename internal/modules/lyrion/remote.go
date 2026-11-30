package lyrion

import (
	"net/http"
	"regexp"
	"strconv"
)

// Fernbedienung eines Lyrion-Geräts. Das Gerät spielt selbst; FerrumCloud schickt nur Befehle und
// fragt den Zustand ab (die Oberfläche etwa jede Sekunde, solange die Seite sichtbar ist).

var playerPattern = regexp.MustCompile(`^[0-9A-Za-z:._-]{1,64}$`)

type playerView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Model     string `json:"model"`
	Connected bool   `json:"connected"`
	Power     bool   `json:"power"`
}

func (m *Module) handlePlayers(w http.ResponseWriter, r *http.Request) {
	s, err := m.serverFor(r)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	res, err := m.rpc(r.Context(), userOf(r), s, "", "players", "0", "100")
	if err != nil {
		m.fail(w, r, err)
		return
	}
	out := []playerView{}
	for _, row := range loop(res, "players_loop") {
		id := str(row["playerid"])
		if !playerPattern.MatchString(id) {
			continue
		}
		out = append(out, playerView{
			ID:        id,
			Name:      first(row, "name", "playerid"),
			Model:     first(row, "modelname", "model"),
			Connected: integer(row["connected"]) != 0,
			Power:     integer(row["power"]) != 0,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

type playerStatus struct {
	Mode     string     `json:"mode"` // play, pause, stop
	Volume   int        `json:"volume"`
	Muted    bool       `json:"muted"`
	Time     float64    `json:"time"`
	Duration float64    `json:"duration"`
	Shuffle  bool       `json:"shuffle"`
	Repeat   int        `json:"repeat"` // 0 aus, 1 Titel, 2 alle
	Index    int        `json:"index"`
	Count    int        `json:"count"`
	Power    bool       `json:"power"`
	Track    *trackInfo `json:"track"`
}

type trackInfo struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	Album   string `json:"album"`
	AlbumID string `json:"albumId"`
	CoverID string `json:"coverId"`
}

func playerFor(r *http.Request) (string, error) {
	p := r.PathValue("player")
	if !playerPattern.MatchString(p) {
		return "", errNotFound
	}
	return p, nil
}

func (m *Module) handlePlayerStatus(w http.ResponseWriter, r *http.Request) {
	s, err := m.serverFor(r)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	p, err := playerFor(r)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	res, err := m.rpc(r.Context(), userOf(r), s, p, "status", "-", "1", "tags:aledJ")
	if err != nil {
		m.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, statusOf(res))
}

func statusOf(res map[string]any) playerStatus {
	vol := int(integer(res["mixer volume"]))
	st := playerStatus{
		Mode:     str(res["mode"]),
		Volume:   vol,
		Muted:    vol < 0,
		Time:     num(res["time"]),
		Duration: num(res["duration"]),
		Shuffle:  integer(res["playlist shuffle"]) != 0,
		Repeat:   int(integer(res["playlist repeat"])),
		Index:    int(integer(res["playlist_cur_index"])),
		Count:    int(integer(res["playlist_tracks"])),
		Power:    integer(res["power"]) != 0,
	}
	if st.Volume < 0 {
		st.Volume = -st.Volume
	}
	if st.Mode == "" {
		st.Mode = "stop"
	}
	if rows := loop(res, "playlist_loop"); len(rows) > 0 {
		row := rows[0]
		t := &trackInfo{
			ID:      str(row["id"]),
			Title:   first(row, "title"),
			Artist:  first(row, "artist", "albumartist"),
			Album:   first(row, "album"),
			AlbumID: str(row["album_id"]),
			CoverID: first(row, "artwork_track_id", "coverid", "id"),
		}
		st.Track = t
	}
	return st
}

type controlReq struct {
	Action  string  `json:"action"`
	Value   float64 `json:"value"`
	On      bool    `json:"on"`
	AlbumID string  `json:"albumId"`
	TrackID string  `json:"trackId"`
}

// commandsFor übersetzt eine Aktion in Lyrion-Befehle. mode ist der aktuelle Zustand des Geräts
// (bei play nötig: aus "stop" heraus tut "pause 0" nichts).
func commandsFor(req controlReq, mode string) ([][]string, error) {
	itoa := func(f float64) string { return strconv.Itoa(int(f)) }
	switch req.Action {
	case "play":
		if mode == "stop" {
			return [][]string{{"play"}}, nil
		}
		return [][]string{{"pause", "0"}}, nil
	case "pause":
		return [][]string{{"pause", "1"}}, nil
	case "stop":
		return [][]string{{"stop"}}, nil
	case "next":
		return [][]string{{"playlist", "index", "+1"}}, nil
	case "previous":
		return [][]string{{"playlist", "index", "-1"}}, nil
	case "index":
		if req.Value < 0 {
			return nil, errBadRequest
		}
		return [][]string{{"playlist", "index", itoa(req.Value)}}, nil
	case "seek":
		if req.Value < 0 {
			return nil, errBadRequest
		}
		return [][]string{{"time", strconv.FormatFloat(req.Value, 'f', 1, 64)}}, nil
	case "volume":
		if req.Value < 0 || req.Value > 100 {
			return nil, errBadRequest
		}
		return [][]string{{"mixer", "volume", itoa(req.Value)}}, nil
	case "mute":
		v := "0"
		if req.On {
			v = "1"
		}
		return [][]string{{"mixer", "muting", v}}, nil
	case "shuffle":
		v := "0"
		if req.On {
			v = "1"
		}
		return [][]string{{"playlist", "shuffle", v}}, nil
	case "repeat":
		if req.Value < 0 || req.Value > 2 {
			return nil, errBadRequest
		}
		return [][]string{{"playlist", "repeat", itoa(req.Value)}}, nil
	case "power":
		v := "0"
		if req.On {
			v = "1"
		}
		return [][]string{{"power", v}}, nil
	case "loadAlbum":
		// Album als neue Warteschlange des Geräts, ab Titel value.
		if !idPattern.MatchString(req.AlbumID) || req.Value < 0 {
			return nil, errBadRequest
		}
		cmds := [][]string{{"playlistcontrol", "cmd:load", "album_id:" + req.AlbumID}}
		if req.Value > 0 {
			cmds = append(cmds, []string{"playlist", "index", itoa(req.Value)})
		}
		return cmds, nil
	case "addAlbum":
		if !idPattern.MatchString(req.AlbumID) {
			return nil, errBadRequest
		}
		return [][]string{{"playlistcontrol", "cmd:add", "album_id:" + req.AlbumID}}, nil
	case "loadTrack":
		if !idPattern.MatchString(req.TrackID) {
			return nil, errBadRequest
		}
		return [][]string{{"playlistcontrol", "cmd:load", "track_id:" + req.TrackID}}, nil
	}
	return nil, errBadRequest
}

func (m *Module) handleControl(w http.ResponseWriter, r *http.Request) {
	s, err := m.serverFor(r)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	p, err := playerFor(r)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	var req controlReq
	if err := readJSON(w, r, &req); err != nil {
		m.fail(w, r, err)
		return
	}
	u := userOf(r)
	mode := ""
	if req.Action == "play" {
		res, err := m.rpc(r.Context(), u, s, p, "mode", "?")
		if err != nil {
			m.fail(w, r, err)
			return
		}
		mode = str(res["_mode"])
	}
	cmds, err := commandsFor(req, mode)
	if err != nil {
		m.fail(w, r, err)
		return
	}
	for _, c := range cmds {
		if _, err := m.rpc(r.Context(), u, s, p, c...); err != nil {
			m.fail(w, r, err)
			return
		}
	}
	res, err := m.rpc(r.Context(), u, s, p, "status", "-", "1", "tags:aledJ")
	if err != nil {
		m.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, statusOf(res))
}
