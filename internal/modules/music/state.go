package music

import (
	"database/sql"
	"encoding/json"
	"math"
	"net/http"
)

// playerState ist der Zustand des Players je Konto (Warteschlange, Position, Einstellungen),
// damit auf einem anderen Gerät weitergehört werden kann.
type playerState struct {
	Queue      []item  `json:"queue"`
	Index      int     `json:"index"`
	Position   float64 `json:"position"`
	Shuffle    bool    `json:"shuffle"`
	Repeat     string  `json:"repeat"`
	ReplayGain string  `json:"replayGain"`
	Volume     float64 `json:"volume"`
	UpdatedAt  int64   `json:"updatedAt"`
}

func defaultState() playerState {
	return playerState{Queue: []item{}, Repeat: "off", ReplayGain: "auto", Volume: 1}
}

var (
	repeatModes = map[string]bool{"off": true, "all": true, "one": true}
	gainModes   = map[string]bool{"off": true, "track": true, "album": true, "auto": true}
)

func (m *Module) handleStateGet(w http.ResponseWriter, r *http.Request) {
	st := defaultState()
	var data string
	var updated int64
	err := m.db.QueryRowContext(r.Context(), "SELECT data, updated_at FROM music_state WHERE user_id = ?", userOf(r).ID).Scan(&data, &updated)
	switch {
	case err == sql.ErrNoRows:
	case err != nil:
		m.fail(w, err)
		return
	default:
		if json.Unmarshal([]byte(data), &st) != nil {
			st = defaultState()
		}
		st.UpdatedAt = updated
	}
	if st.Queue == nil {
		st.Queue = []item{}
	}
	writeJSON(w, http.StatusOK, st)
}

func (m *Module) handleStatePut(w http.ResponseWriter, r *http.Request) {
	st := defaultState()
	if err := readJSON(w, r, &st, 2<<20); err != nil {
		m.fail(w, err)
		return
	}
	queue, err := validItems(st.Queue, maxQueueItems)
	if err != nil {
		m.fail(w, err)
		return
	}
	st.Queue = queue
	if !repeatModes[st.Repeat] || !gainModes[st.ReplayGain] {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_state"})
		return
	}
	if math.IsNaN(st.Volume) || st.Volume < 0 || st.Volume > 1 || math.IsNaN(st.Position) || math.IsInf(st.Position, 0) || st.Position < 0 {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_state"})
		return
	}
	if len(queue) == 0 {
		st.Index = 0
	} else if st.Index < 0 || st.Index >= len(queue) {
		m.fail(w, apiError{http.StatusBadRequest, "invalid_state"})
		return
	}
	st.UpdatedAt = m.now().Unix()
	data, err := json.Marshal(st)
	if err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.db.ExecContext(r.Context(), `INSERT INTO music_state(user_id, data, updated_at) VALUES(?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET data = excluded.data, updated_at = excluded.updated_at`,
		userOf(r).ID, string(data), st.UpdatedAt); err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}
