package bookmarks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Abgleich mit Floccus über die Linkwarden-Schnittstelle (docs/lesezeichen-api.md, Abschnitt
// "Floccus über die Linkwarden-Schnittstelle"). Gebaut ist nur, was der Linkwarden-Adapter von
// Floccus aufruft, in der Form, die er erwartet. Die Lesezeichen bleiben in den gewöhnlichen
// Tabellen; Ordner sind Linkwarden-"collections", Lesezeichen "links", Schlagworte "tags".
//
// Nummern: eine Collection hat die Nummer des Ordners plus 1. Die Nummer 1 ist eine gedachte
// Wurzel, die ganze oberste Ebene des Kontos: Floccus gleicht genau einen Teilbaum ab, den es
// über den Namen einer Collection ohne Eltern findet ("Ordner auf dem Server", Vorgabe
// "Floccus"). Die Wurzel heißt deshalb "Floccus", und jedes Anlegen einer Collection ohne
// Eltern liefert sie (unter dem gewünschten Namen) zurück, statt einen Ordner anzulegen. So
// gleicht Floccus immer alle Lesezeichen des Kontos ab, gleich welchen Namen es sucht.

const (
	lwRootID   = 1
	lwRootName = "Floccus"
	// lwVersion meldet Floccus eine Linkwarden-Fassung vor 2.17: dann gleicht es die
	// Reihenfolge nicht ab und fragt weder /users/me noch /links/{id}/order. FerrumCloud kennt
	// keine Reihenfolge der Lesezeichen.
	lwVersion = "2.16.0"
	// lwPageSize Lesezeichen je Seite der Suche; Floccus blättert mit cursor weiter.
	lwPageSize = 500
	// lwFolderFallback ist der Name für Ordner ohne Namen (wie beim Import).
	lwFolderFallback = "Folder"
)

// LinkwardenRoutes sind die Wege für Floccus, ohne das Präfix /linkwarden. Das Konto legt der
// Server nach der Anmeldung mit App-Kennwort in den Kontext (auth.WithUser).
func (m *Module) LinkwardenRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/config", m.lwConfig)
	mux.HandleFunc("GET /api/v1/search", m.lwSearch)
	mux.HandleFunc("GET /api/v1/collections", m.lwCollections)
	mux.HandleFunc("POST /api/v1/collections", m.lwCollectionCreate)
	mux.HandleFunc("GET /api/v1/collections/{id}", m.lwCollectionGet)
	mux.HandleFunc("PUT /api/v1/collections/{id}", m.lwCollectionUpdate)
	mux.HandleFunc("DELETE /api/v1/collections/{id}", m.lwCollectionDelete)
	mux.HandleFunc("POST /api/v1/links", m.lwLinkCreate)
	mux.HandleFunc("GET /api/v1/links/{id}", m.lwLinkGet)
	mux.HandleFunc("PUT /api/v1/links/{id}", m.lwLinkUpdate)
	mux.HandleFunc("DELETE /api/v1/links/{id}", m.lwLinkDelete)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		lwError(w, http.StatusNotFound, "Not found.")
	})
	return m.withUser(mux)
}

// --- Antworten wie bei Linkwarden: {"response": ...}, Fehler mit einem Satz darin ---

func lwJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func lwError(w http.ResponseWriter, status int, msg string) {
	lwJSON(w, status, map[string]string{"response": msg})
}

// lwFail übersetzt die Fehler der Lesezeichen in Antworten für Floccus.
func (m *Module) lwFail(w http.ResponseWriter, err error) {
	var ae apiError
	if errors.As(err, &ae) {
		lwError(w, ae.status, ae.code)
		return
	}
	m.log.Error("bookmarks: linkwarden", "error", err)
	lwError(w, http.StatusInternalServerError, "internal")
}

// lwReadBody liest JSON (höchstens 1 MiB; der Server begrenzt zusätzlich). Unbekannte Felder
// sind erlaubt: Floccus schickt beim Ändern einer Collection alles zurück, was es bekam.
func lwReadBody(w http.ResponseWriter, r *http.Request, v any) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		return errBadRequest
	}
	return nil
}

// flexID nimmt eine Nummer als Zahl oder als Zeichenkette an (Floccus reicht Nummern so weiter,
// wie es sie gespeichert hat); null und fehlend sind unterscheidbar.
type flexID struct {
	set, null bool
	v         int64
}

func (f *flexID) UnmarshalJSON(b []byte) error {
	f.set = true
	s := strings.TrimSpace(string(b))
	if s == "null" {
		f.null = true
		return nil
	}
	s = strings.Trim(s, `"`)
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	f.v = n
	return nil
}

// folderOfCollection: Ordnernummer zu einer Collection (0 ist die oberste Ebene).
func folderOfCollection(cid int64) (int64, bool) {
	if cid == lwRootID {
		return 0, true
	}
	if cid > lwRootID {
		return cid - 1, true
	}
	return 0, false
}

func collectionOfFolder(folder int64) int64 { return folder + 1 }

func lwPathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func isoTime(sec int64) string { return time.Unix(sec, 0).UTC().Format(time.RFC3339) }

// --- Objekte ---

type lwCount struct {
	Links int64 `json:"links"`
}

type lwCollection struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Color       string  `json:"color"`
	ParentID    *int64  `json:"parentId"`
	OwnerID     int64   `json:"ownerId"`
	IsPublic    bool    `json:"isPublic"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
	Count       lwCount `json:"_count"`
}

type lwCollectionRef struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	OwnerID int64  `json:"ownerId"`
}

type lwTag struct {
	Name string `json:"name"`
}

type lwLink struct {
	ID           int64           `json:"id"`
	Name         string          `json:"name"`
	Type         string          `json:"type"`
	Description  string          `json:"description"`
	URL          string          `json:"url"`
	CollectionID int64           `json:"collectionId"`
	Collection   lwCollectionRef `json:"collection"`
	Tags         []lwTag         `json:"tags"`
	CreatedAt    string          `json:"createdAt"`
	UpdatedAt    string          `json:"updatedAt"`
}

func lwRoot(uid int64, name string, count int64) lwCollection {
	if name == "" {
		name = lwRootName
	}
	return lwCollection{ID: lwRootID, Name: name, Color: "#0ea5e9", OwnerID: uid,
		CreatedAt: isoTime(0), UpdatedAt: isoTime(0), Count: lwCount{Links: count}}
}

// lwFolderRow ist ein Ordner mit allem, was eine Collection braucht.
type lwFolderRow struct {
	id, parent, created, count int64
	name                       string
}

func (f lwFolderRow) collection(uid int64) lwCollection {
	parent := collectionOfFolder(f.parent)
	return lwCollection{ID: collectionOfFolder(f.id), Name: f.name, Color: "#0ea5e9", ParentID: &parent, OwnerID: uid,
		CreatedAt: isoTime(f.created), UpdatedAt: isoTime(f.created), Count: lwCount{Links: f.count}}
}

const lwFolderCols = `f.id, IFNULL(f.parent_id, 0), f.created_at, (SELECT COUNT(*) FROM bookmarks b WHERE b.folder_id = f.id), f.name`

func lwGetFolder(ctx context.Context, q querier, uid, id int64) (lwFolderRow, error) {
	var f lwFolderRow
	err := q.QueryRowContext(ctx, `SELECT `+lwFolderCols+` FROM bookmark_folders f WHERE f.id = ? AND f.user_id = ?`, id, uid).
		Scan(&f.id, &f.parent, &f.created, &f.count, &f.name)
	if errors.Is(err, sql.ErrNoRows) {
		return f, errNotFound
	}
	return f, err
}

func lwRootCount(ctx context.Context, q querier, uid int64) (int64, error) {
	var n int64
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM bookmarks WHERE user_id = ? AND folder_id IS NULL`, uid).Scan(&n)
	return n, err
}

// lwCollectionByID liefert die Collection zu einer Nummer (Wurzel oder Ordner des Kontos).
func lwCollectionByID(ctx context.Context, q querier, uid, cid int64) (lwCollection, error) {
	folder, ok := folderOfCollection(cid)
	if !ok {
		return lwCollection{}, errNotFound
	}
	if folder == 0 {
		n, err := lwRootCount(ctx, q, uid)
		return lwRoot(uid, "", n), err
	}
	f, err := lwGetFolder(ctx, q, uid, folder)
	if err != nil {
		return lwCollection{}, err
	}
	return f.collection(uid), nil
}

// lwFolderNames liefert die Namen aller Ordner des Kontos (für collection in den Links).
func lwFolderNames(ctx context.Context, q querier, uid int64) (map[int64]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, name FROM bookmark_folders WHERE user_id = ?`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]string{0: lwRootName}
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}

func toLink(b Bookmark, uid int64, folderName string) lwLink {
	tags := make([]lwTag, 0, len(b.Tags))
	for _, t := range b.Tags {
		tags = append(tags, lwTag{Name: t})
	}
	cid := collectionOfFolder(b.FolderID)
	return lwLink{ID: b.ID, Name: b.Title, Type: "url", Description: b.Description, URL: b.URL, CollectionID: cid,
		Collection: lwCollectionRef{ID: cid, Name: folderName, OwnerID: uid}, Tags: tags,
		CreatedAt: isoTime(b.CreatedAt), UpdatedAt: isoTime(b.UpdatedAt)}
}

// lwLinkOf lädt ein Lesezeichen als Link.
func lwLinkOf(ctx context.Context, q querier, uid, id int64) (lwLink, error) {
	b, err := getBookmark(ctx, q, uid, id)
	if err != nil {
		return lwLink{}, err
	}
	name := lwRootName
	if b.FolderID != 0 {
		if err := q.QueryRowContext(ctx, `SELECT name FROM bookmark_folders WHERE id = ? AND user_id = ?`, b.FolderID, uid).Scan(&name); err != nil {
			return lwLink{}, err
		}
	}
	return toLink(b, uid, name), nil
}

// --- Adressen und Namen ---

// syncURL prüft eine Adresse aus Floccus. http und https wie überall (normalizeURL). Floccus
// gleicht zusätzlich ftp: und javascript: (Bookmarklets) ab; würden sie abgewiesen, scheiterte
// jeder Abgleich an einem einzigen Bookmarklet. Sie werden deshalb unverändert gespeichert, nie
// abgerufen, und die Oberfläche macht aus ihnen keinen anklickbaren Link.
func syncURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	scheme, _, _ := strings.Cut(raw, ":")
	switch strings.ToLower(scheme) {
	case "http", "https":
		return normalizeURL(raw)
	case "javascript":
		if len(raw) > maxURLLen || strings.ContainsAny(raw, "\x00\r\n") || !utf8.ValidString(raw) {
			return "", errInvalidURL
		}
		return "javascript" + raw[len(scheme):], nil
	case "ftp":
		if len(raw) > maxURLLen || strings.ContainsAny(raw, "\x00\r\n\t") {
			return "", errInvalidURL
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || u.User != nil || u.Opaque != "" {
			return "", errInvalidURL
		}
		u.Scheme = "ftp"
		u.Host = strings.ToLower(u.Host)
		return u.String(), nil
	}
	return "", errInvalidURL
}

// syncFolderName: wie folderName, aber ein leerer Name wird "Folder" statt eines Fehlers.
func syncFolderName(s string) (string, error) {
	if cleanLine(s, maxNameLen) == "" {
		return lwFolderFallback, nil
	}
	return folderName(s)
}

// uniqueFolderName: Ordnernamen sind je Elternordner eindeutig, Linkwarden kennt das nicht.
// Ein belegter Name bekommt " (2)", " (3)" usw.; Floccus übernimmt den Namen beim nächsten
// Abgleich in den Browser.
func uniqueFolderName(ctx context.Context, q querier, uid, parent int64, name string, self int64) (string, error) {
	cand := name
	for n := 2; n < 10000; n++ {
		id, err := folderByName(ctx, q, uid, parent, cand)
		if err != nil {
			return "", err
		}
		if id == 0 || id == self {
			return cand, nil
		}
		suffix := fmt.Sprintf(" (%d)", n)
		base := []rune(name)
		if max := maxNameLen - utf8.RuneCountInString(suffix); len(base) > max {
			base = base[:max]
		}
		cand = strings.TrimSpace(string(base)) + suffix
	}
	return "", errFolderExists
}

// --- Wege ---

// lwConfig: Floccus fragt die Fassung, um zu entscheiden, ob es die Reihenfolge abgleicht.
func (m *Module) lwConfig(w http.ResponseWriter, r *http.Request) {
	lwJSON(w, http.StatusOK, map[string]any{"response": map[string]any{"INSTANCE_VERSION": lwVersion}})
}

// lwSearch liefert alle Lesezeichen des Kontos seitenweise nach Nummer. searchQueryString
// schickt Floccus immer leer; er wird nicht ausgewertet. nextCursor ist die letzte Nummer der
// Seite, null auf der letzten Seite.
func (m *Module) lwSearch(w http.ResponseWriter, r *http.Request) {
	ctx, uid := r.Context(), userID(r)
	var cursor int64
	if v := r.URL.Query().Get("cursor"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			lwError(w, http.StatusBadRequest, "invalid_cursor")
			return
		}
		cursor = n
	}
	rows, err := m.db.QueryContext(ctx, `SELECT `+bookmarkCols+` FROM bookmarks b WHERE b.user_id = ? AND b.id > ?
		ORDER BY b.id LIMIT ?`, uid, cursor, lwPageSize+1)
	if err != nil {
		m.lwFail(w, err)
		return
	}
	list := []Bookmark{}
	for rows.Next() {
		b, err := scanBookmark(rows)
		if err != nil {
			rows.Close()
			m.lwFail(w, err)
			return
		}
		list = append(list, b)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		m.lwFail(w, err)
		return
	}
	var next any
	if len(list) > lwPageSize {
		list = list[:lwPageSize]
		next = list[len(list)-1].ID
	}
	if err := attachTags(ctx, m.db, list); err != nil {
		m.lwFail(w, err)
		return
	}
	names, err := lwFolderNames(ctx, m.db, uid)
	if err != nil {
		m.lwFail(w, err)
		return
	}
	links := make([]lwLink, 0, len(list))
	for _, b := range list {
		links = append(links, toLink(b, uid, names[b.FolderID]))
	}
	lwJSON(w, http.StatusOK, map[string]any{"success": true, "message": "", "data": map[string]any{"links": links, "nextCursor": next}})
}

// lwCollections: die Wurzel und alle Ordner des Kontos als flache Liste.
func (m *Module) lwCollections(w http.ResponseWriter, r *http.Request) {
	ctx, uid := r.Context(), userID(r)
	n, err := lwRootCount(ctx, m.db, uid)
	if err != nil {
		m.lwFail(w, err)
		return
	}
	out := []lwCollection{lwRoot(uid, "", n)}
	rows, err := m.db.QueryContext(ctx, `SELECT `+lwFolderCols+` FROM bookmark_folders f WHERE f.user_id = ?
		ORDER BY IFNULL(f.parent_id, 0), f.position, f.name`, uid)
	if err != nil {
		m.lwFail(w, err)
		return
	}
	for rows.Next() {
		var f lwFolderRow
		if err := rows.Scan(&f.id, &f.parent, &f.created, &f.count, &f.name); err != nil {
			rows.Close()
			m.lwFail(w, err)
			return
		}
		out = append(out, f.collection(uid))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": out})
}

type lwCollectionInput struct {
	Name     *string `json:"name"`
	ParentID flexID  `json:"parentId"`
}

// lwCollectionCreate legt einen Ordner an. Ohne parentId (Floccus sucht seinen "Ordner auf dem
// Server" auf oberster Ebene und legt ihn an, wenn es ihn nicht findet) kommt die Wurzel zurück.
func (m *Module) lwCollectionCreate(w http.ResponseWriter, r *http.Request) {
	var in lwCollectionInput
	if err := lwReadBody(w, r, &in); err != nil {
		m.lwFail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	if !in.ParentID.set || in.ParentID.null {
		n, err := lwRootCount(ctx, m.db, uid)
		if err != nil {
			m.lwFail(w, err)
			return
		}
		name := ""
		if in.Name != nil {
			name = cleanLine(*in.Name, maxNameLen)
		}
		lwJSON(w, http.StatusOK, map[string]any{"response": lwRoot(uid, name, n)})
		return
	}
	parent, ok := folderOfCollection(in.ParentID.v)
	if !ok {
		m.lwFail(w, errNotFound)
		return
	}
	name, err := syncFolderName(strOr(in.Name))
	if err != nil {
		m.lwFail(w, err)
		return
	}
	var out lwCollection
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		if err := checkFolder(ctx, tx, uid, parent); err != nil {
			return err
		}
		name, err := uniqueFolderName(ctx, tx, uid, parent, name, 0)
		if err != nil {
			return err
		}
		id, err := insertFolder(ctx, tx, uid, parent, name, m.now().Unix())
		if err != nil {
			return err
		}
		out, err = lwCollectionByID(ctx, tx, uid, collectionOfFolder(id))
		return err
	})
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": out})
}

func (m *Module) lwCollectionGet(w http.ResponseWriter, r *http.Request) {
	cid, ok := lwPathID(r)
	if !ok {
		m.lwFail(w, errNotFound)
		return
	}
	c, err := lwCollectionByID(r.Context(), m.db, userID(r), cid)
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": c})
}

// lwCollectionUpdate benennt einen Ordner um und verschiebt ihn (parentId). Die Wurzel bleibt
// unverändert.
func (m *Module) lwCollectionUpdate(w http.ResponseWriter, r *http.Request) {
	cid, ok := lwPathID(r)
	if !ok {
		m.lwFail(w, errNotFound)
		return
	}
	var in lwCollectionInput
	if err := lwReadBody(w, r, &in); err != nil {
		m.lwFail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	id, _ := folderOfCollection(cid)
	if id == 0 {
		c, err := lwCollectionByID(ctx, m.db, uid, cid)
		if err != nil {
			m.lwFail(w, err)
			return
		}
		lwJSON(w, http.StatusOK, map[string]any{"response": c})
		return
	}
	var out lwCollection
	err := m.inTx(ctx, func(tx *sql.Tx) error {
		cur, err := lwGetFolder(ctx, tx, uid, id)
		if err != nil {
			return err
		}
		name, parent := cur.name, cur.parent
		if in.Name != nil {
			if name, err = syncFolderName(*in.Name); err != nil {
				return err
			}
		}
		if in.ParentID.set {
			target := int64(0)
			if !in.ParentID.null {
				var ok bool
				if target, ok = folderOfCollection(in.ParentID.v); !ok {
					return errNotFound
				}
			}
			if target != parent {
				if err := checkFolder(ctx, tx, uid, target); err != nil {
					return err
				}
				cyc, err := isAncestor(ctx, tx, uid, id, target)
				if err != nil {
					return err
				}
				if cyc {
					return badRequest("folder_cycle")
				}
				parent = target
			}
		}
		if name, err = uniqueFolderName(ctx, tx, uid, parent, name, id); err != nil {
			return err
		}
		if parent != cur.parent {
			// Im neuen Elternordner ans Ende.
			if _, err := tx.ExecContext(ctx, `UPDATE bookmark_folders SET name = ?, parent_id = ?,
				position = (SELECT IFNULL(MAX(position), -1) + 1 FROM bookmark_folders WHERE user_id = ? AND IFNULL(parent_id, 0) = ?)
				WHERE id = ? AND user_id = ?`, name, nullID(parent), uid, parent, id, uid); err != nil {
				return err
			}
		} else if _, err := tx.ExecContext(ctx, `UPDATE bookmark_folders SET name = ? WHERE id = ? AND user_id = ?`, name, id, uid); err != nil {
			return err
		}
		out, err = lwCollectionByID(ctx, tx, uid, cid)
		return err
	})
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": out})
}

// lwCollectionDelete löscht einen Ordner samt Inhalt (wie in der Oberfläche). Einen unbekannten
// oder fremden Ordner beantwortet Linkwarden mit 401 "not accessible", und Floccus wertet genau
// das als "schon weg" (etwa ein Unterordner, der mit seinem Elternordner gelöscht wurde). Mit
// 404 bräche Floccus den Abgleich ab. Die Wurzel lässt sich nicht löschen.
func (m *Module) lwCollectionDelete(w http.ResponseWriter, r *http.Request) {
	cid, ok := lwPathID(r)
	if !ok {
		lwError(w, http.StatusUnauthorized, "Collection is not accessible.")
		return
	}
	id, ok := folderOfCollection(cid)
	if !ok {
		lwError(w, http.StatusUnauthorized, "Collection is not accessible.")
		return
	}
	if id == 0 {
		lwError(w, http.StatusBadRequest, "root_not_deletable")
		return
	}
	ctx, uid := r.Context(), userID(r)
	var out lwCollection
	err := m.inTx(ctx, func(tx *sql.Tx) error {
		f, err := lwGetFolder(ctx, tx, uid, id)
		if err != nil {
			return err
		}
		out = f.collection(uid)
		if _, err := tx.ExecContext(ctx, `DELETE FROM bookmark_folders WHERE id = ? AND user_id = ?`, id, uid); err != nil {
			return err
		}
		return cleanupTags(ctx, tx, uid)
	})
	if errors.Is(err, errNotFound) {
		lwError(w, http.StatusUnauthorized, "Collection is not accessible.")
		return
	}
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": out})
}

type lwLinkInput struct {
	URL        *string  `json:"url"`
	Name       *string  `json:"name"`
	Tags       *[]lwTag `json:"tags"`
	Collection *struct {
		ID flexID `json:"id"`
	} `json:"collection"`
}

func (in lwLinkInput) tagNames() ([]string, error) {
	if in.Tags == nil {
		return nil, nil
	}
	names := make([]string, 0, len(*in.Tags))
	for _, t := range *in.Tags {
		names = append(names, t.Name)
	}
	return cleanTags(names)
}

// folder liefert den Zielordner aus collection.id; ohne Angabe die oberste Ebene.
func (in lwLinkInput) folder() (int64, bool, error) {
	if in.Collection == nil || !in.Collection.ID.set || in.Collection.ID.null {
		return 0, false, nil
	}
	f, ok := folderOfCollection(in.Collection.ID.v)
	if !ok {
		return 0, true, errNotFound
	}
	return f, true, nil
}

// lwLinkCreate legt ein Lesezeichen an, ohne Titel und Symbol abzurufen (Floccus liefert den
// Titel, und bei großen Abgleichen gäbe es sonst einen Abruf je Lesezeichen). Ein leerer Titel
// bleibt leer: Lesezeichen nur mit Symbol in der Leiste des Browsers bekämen sonst den Host.
// Doppelte Adressen sind erlaubt wie bei Linkwarden.
func (m *Module) lwLinkCreate(w http.ResponseWriter, r *http.Request) {
	var in lwLinkInput
	if err := lwReadBody(w, r, &in); err != nil {
		m.lwFail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	u, err := syncURL(strOr(in.URL))
	if err != nil {
		m.lwFail(w, err)
		return
	}
	title := cleanLine(strOr(in.Name), maxTitleLen)
	tags, err := in.tagNames()
	if err != nil {
		m.lwFail(w, err)
		return
	}
	folder, _, err := in.folder()
	if err != nil {
		m.lwFail(w, err)
		return
	}
	now := m.now().Unix()
	var out lwLink
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		if err := checkFolder(ctx, tx, uid, folder); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO bookmarks(user_id, folder_id, url, title, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, uid, nullID(folder), u, title, now, now)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		if err := setTags(ctx, tx, uid, id, tags); err != nil {
			return err
		}
		out, err = lwLinkOf(ctx, tx, uid, id)
		return err
	})
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": out})
}

func (m *Module) lwLinkGet(w http.ResponseWriter, r *http.Request) {
	id, ok := lwPathID(r)
	if !ok {
		m.lwFail(w, errNotFound)
		return
	}
	l, err := lwLinkOf(r.Context(), m.db, userID(r), id)
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": l})
}

// lwLinkUpdate ändert Adresse, Titel, Ordner und Schlagworte (Floccus schickt die Schlagworte
// immer vollständig, sie ersetzen die bisherigen). Beschreibung und Notiz bleiben.
func (m *Module) lwLinkUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := lwPathID(r)
	if !ok {
		m.lwFail(w, errNotFound)
		return
	}
	var in lwLinkInput
	if err := lwReadBody(w, r, &in); err != nil {
		m.lwFail(w, err)
		return
	}
	tags, err := in.tagNames()
	if err != nil {
		m.lwFail(w, err)
		return
	}
	folder, hasFolder, err := in.folder()
	if err != nil {
		m.lwFail(w, err)
		return
	}
	ctx, uid := r.Context(), userID(r)
	var out lwLink
	err = m.inTx(ctx, func(tx *sql.Tx) error {
		cur, err := getBookmark(ctx, tx, uid, id)
		if err != nil {
			return err
		}
		if in.URL != nil && strings.TrimSpace(*in.URL) != cur.URL {
			if cur.URL, err = syncURL(*in.URL); err != nil {
				return err
			}
		}
		if in.Name != nil {
			cur.Title = cleanLine(*in.Name, maxTitleLen)
		}
		if hasFolder {
			if err := checkFolder(ctx, tx, uid, folder); err != nil {
				return err
			}
			cur.FolderID = folder
		}
		if _, err := tx.ExecContext(ctx, `UPDATE bookmarks SET url = ?, title = ?, folder_id = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
			cur.URL, cur.Title, nullID(cur.FolderID), m.now().Unix(), id, uid); err != nil {
			return err
		}
		if in.Tags != nil {
			if err := setTags(ctx, tx, uid, id, tags); err != nil {
				return err
			}
			if err := cleanupTags(ctx, tx, uid); err != nil {
				return err
			}
		}
		out, err = lwLinkOf(ctx, tx, uid, id)
		return err
	})
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": out})
}

func (m *Module) lwLinkDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := lwPathID(r)
	if !ok {
		m.lwFail(w, errNotFound)
		return
	}
	ctx, uid := r.Context(), userID(r)
	var out lwLink
	err := m.inTx(ctx, func(tx *sql.Tx) error {
		var err error
		if out, err = lwLinkOf(ctx, tx, uid, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM bookmarks WHERE id = ? AND user_id = ?`, id, uid); err != nil {
			return err
		}
		return cleanupTags(ctx, tx, uid)
	})
	if err != nil {
		m.lwFail(w, err)
		return
	}
	lwJSON(w, http.StatusOK, map[string]any{"response": out})
}
