package backup

import (
	"net/http"
	"strconv"
)

// Wege des Vergleichs zweier Archive (diff.go). Nur Administratoren wie das ganze Modul.

// handleDiffStart: POST /repositories/{id}/diff {older, newer}. 200 mit fertigem Ergebnis aus
// dem Zwischenspeicher, sonst 202 mit dem laufenden Vergleich.
func (m *Module) handleDiffStart(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	var req struct {
		Older string `json:"older"`
		Newer string `json:"newer"`
	}
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	d, err := m.startDiff(r.Context(), id, req.Older, req.Newer)
	if err != nil {
		m.fail(w, err)
		return
	}
	status := http.StatusOK
	if d.Status == diffRunning {
		status = http.StatusAccepted
	}
	writeJSON(w, status, d)
}

func diffPathID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !validDiffID(id) {
		return "", errNotFound
	}
	return id, nil
}

func (m *Module) handleDiff(w http.ResponseWriter, r *http.Request) {
	id, err := diffPathID(r)
	if err == nil {
		var d Diff
		if d, err = m.diffStatus(id); err == nil {
			writeJSON(w, http.StatusOK, d)
			return
		}
	}
	m.fail(w, err)
}

func (m *Module) handleDiffCancel(w http.ResponseWriter, r *http.Request) {
	id, err := diffPathID(r)
	if err == nil {
		err = m.cancelDiff(id)
	}
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// diffResult holt ein fertiges Ergebnis und den Filter aus der Abfrage.
func (m *Module) diffResult(r *http.Request) (*diffFile, diffFilter, error) {
	id, err := diffPathID(r)
	if err != nil {
		return nil, diffFilter{}, err
	}
	q := r.URL.Query()
	f, err := parseDiffFilter(q.Get("change"), q.Get("q"), q.Get("dir"))
	if err != nil {
		return nil, f, err
	}
	res, err := m.loadDiff(id)
	if err != nil {
		// Läuft er noch, gibt es noch keine Einträge.
		if d, e := m.diffStatus(id); e == nil && d.Status != diffOK {
			return nil, f, apiError{status: 409, code: "diff_not_ready"}
		}
		return nil, f, err
	}
	return res, f, nil
}

// handleDiffEntries: GET /diffs/{id}/entries?change=&q=&dir=&sort=path|size&desc=1&offset=&limit=
func (m *Module) handleDiffEntries(w http.ResponseWriter, r *http.Request) {
	res, f, err := m.diffResult(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	q := r.URL.Query()
	sortBy := q.Get("sort")
	if sortBy != "" && sortBy != "path" && sortBy != "size" {
		m.fail(w, badRequest("invalid_sort"))
		return
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 {
		limit = 200
	}
	if limit > diffPageMax {
		limit = diffPageMax
	}
	total, items := diffPage(res.Items, f, sortBy, q.Get("desc") == "1", offset, limit)
	writeJSON(w, http.StatusOK, map[string]any{"total": total, "offset": offset, "items": items})
}

// handleDiffTree: GET /diffs/{id}/tree?dir=&change=&q=&auto=1
func (m *Module) handleDiffTree(w http.ResponseWriter, r *http.Request) {
	res, f, err := m.diffResult(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, diffTree(res.Items, f, r.URL.Query().Get("auto") == "1"))
}
