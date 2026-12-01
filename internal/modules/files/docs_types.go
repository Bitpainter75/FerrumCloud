package files

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// Dokumententypen der Sicht Dokumente (etwa "Rechnung", "Vertrag"): gemeinsam für alle, anlegen
// darf jedes Konto, ändern und löschen nur Administratoren (wie Korrespondenten). Ein Typ kann
// einen Speicherpfad als Vorgabe tragen; der Platzhalter {{ document_type }} setzt seinen Namen
// ein.

// DocType ist ein Dokumententyp, wie ihn die Oberfläche bekommt.
type DocType struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	StoragePathID int64  `json:"storagePathId"`
	// Count: Zahl der Dokumente mit diesem Typ, die das Konto lesen darf.
	Count int `json:"count"`
	// GrantCount: Zahl der Rechte an diesem Typ.
	GrantCount int `json:"grantCount"`
}

func (m *Module) allDocTypes(ctx context.Context) ([]DocType, error) {
	rows, err := m.db.QueryContext(ctx, "SELECT id, name, ifnull(storage_path_id, 0) FROM doc_types ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DocType{}
	for rows.Next() {
		var t DocType
		if err := rows.Scan(&t.ID, &t.Name, &t.StoragePathID); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (m *Module) docTypeByID(ctx context.Context, id int64) (DocType, error) {
	var t DocType
	err := m.db.QueryRowContext(ctx, "SELECT id, name, ifnull(storage_path_id, 0) FROM doc_types WHERE id = ?", id).
		Scan(&t.ID, &t.Name, &t.StoragePathID)
	if err != nil {
		return DocType{}, errNotFound
	}
	return t, nil
}

func (m *Module) docTypeExists(ctx context.Context, id int64) bool {
	var one int
	return m.db.QueryRowContext(ctx, "SELECT 1 FROM doc_types WHERE id = ?", id).Scan(&one) == nil
}

func (m *Module) handleDocTypes(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	res, err := m.findDocs(r.Context(), v, docFilter{})
	if err != nil {
		m.fail(w, err)
		return
	}
	counts := map[int64]int{}
	for _, h := range res.hits {
		if h.d.DocTypeID != 0 {
			counts[h.d.DocTypeID]++
		}
	}
	list, err := m.allDocTypes(r.Context())
	if err != nil {
		m.fail(w, err)
		return
	}
	grants := m.grantCounts(r.Context(), grantDocType)
	for i := range list {
		list[i].Count = counts[list[i].ID]
		list[i].GrantCount = grants[list[i].ID]
	}
	writeJSON(w, http.StatusOK, list)
}

type docTypeReq struct {
	Name string `json:"name"`
	// StoragePathID: Speicherpfad als Vorgabe (fehlt: unverändert bzw. keiner, 0: keiner). Nur
	// gemeinsame Speicherpfade, der Typ gilt für alle.
	StoragePathID *int64 `json:"storagePathId"`
}

// checkTypeStoragePath: 0 oder ein gemeinsamer Speicherpfad.
func (m *Module) checkTypeStoragePath(ctx context.Context, id int64) error {
	if id == 0 {
		return nil
	}
	sp, err := m.storagePathByID(ctx, id)
	if err != nil || sp.Private {
		return errInvalidStoragePath
	}
	return nil
}

func (m *Module) handleDocTypeCreate(w http.ResponseWriter, r *http.Request) {
	var req docTypeReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	if _, err := m.viewer(r); err != nil {
		m.fail(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if !validLabel(name) {
		m.fail(w, errInvalidLabel)
		return
	}
	var sp int64
	if req.StoragePathID != nil {
		sp = *req.StoragePathID
	}
	if err := m.checkTypeStoragePath(r.Context(), sp); err != nil {
		m.fail(w, err)
		return
	}
	res, err := m.db.ExecContext(r.Context(), "INSERT INTO doc_types(name, storage_path_id, created_at) VALUES(?, ?, ?)",
		name, nullID(sp), m.now().Unix())
	if err != nil {
		m.fail(w, uniqueErr(err, errTypeNameTaken))
		return
	}
	id, _ := res.LastInsertId()
	writeJSON(w, http.StatusCreated, DocType{ID: id, Name: name, StoragePathID: sp})
}

func (m *Module) handleDocTypeUpdate(w http.ResponseWriter, r *http.Request) {
	var req docTypeReq
	if err := readBody(w, r, &req); err != nil {
		m.fail(w, err)
		return
	}
	if err := m.requireAdmin(r); err != nil {
		m.fail(w, err)
		return
	}
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	ctx := r.Context()
	old, err := m.docTypeByID(ctx, pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = old.Name
	}
	if !validLabel(name) {
		m.fail(w, errInvalidLabel)
		return
	}
	sp := old.StoragePathID
	if req.StoragePathID != nil {
		sp = *req.StoragePathID
		if err := m.checkTypeStoragePath(ctx, sp); err != nil {
			m.fail(w, err)
			return
		}
	}
	if _, err := m.db.ExecContext(ctx, "UPDATE doc_types SET name = ?, storage_path_id = ? WHERE id = ?", name, nullID(sp), old.ID); err != nil {
		m.fail(w, uniqueErr(err, errTypeNameTaken))
		return
	}
	// Name oder Speicherpfad können Ablagepfade ändern: abgelegte Dokumente ziehen nach.
	if name != old.Name || sp != old.StoragePathID {
		m.refileAll(v)
	}
	t, err := m.docTypeByID(ctx, old.ID)
	if err != nil {
		m.fail(w, err)
		return
	}
	t.GrantCount = m.grantCounts(ctx, grantDocType)[t.ID]
	writeJSON(w, http.StatusOK, t)
}

func (m *Module) handleDocTypeDelete(w http.ResponseWriter, r *http.Request) {
	if err := m.requireAdmin(r); err != nil {
		m.fail(w, err)
		return
	}
	// Verweise an Dokumenten und Regeln fallen über ON DELETE SET NULL weg, die Rechte über den
	// Trigger; die Dateien bleiben, wo sie sind.
	res, err := m.db.ExecContext(r.Context(), "DELETE FROM doc_types WHERE id = ?", pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		m.fail(w, errNotFound)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleDocTypeAffected: Vorschau für einen neuen Namen oder Speicherpfad eines Typs.
func (m *Module) handleDocTypeAffected(w http.ResponseWriter, r *http.Request) {
	v, err := m.viewer(r)
	if err != nil {
		m.fail(w, err)
		return
	}
	t, err := m.docTypeByID(r.Context(), pathID(r))
	if err != nil {
		m.fail(w, err)
		return
	}
	ov := &overrides{typeNames: map[int64]string{}, typeSP: map[int64]int64{}}
	if n := strings.TrimSpace(r.URL.Query().Get("name")); n != "" {
		ov.typeNames[t.ID] = n
	}
	if s := r.URL.Query().Get("storagePathId"); s != "" {
		sp, _ := strconv.ParseInt(s, 10, 64)
		ov.typeSP[t.ID] = sp
	}
	m.writeAffected(w, r, v, ov)
}
