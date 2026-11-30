package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	// ErrInvalidGroupName: leer, zu lang oder mit Steuerzeichen.
	ErrInvalidGroupName = errors.New("invalid group name")
	// ErrGroupNameTaken: eine Gruppe mit diesem Namen gibt es schon.
	ErrGroupNameTaken = errors.New("group name taken")
)

// Group ist eine Gruppe von Konten. Rechte in der Ablage lassen sich an Gruppen vergeben;
// wer hinzukommt, bekommt sie damit automatisch.
type Group struct {
	ID        int64
	Name      string
	MemberIDs []int64
	CreatedAt time.Time
}

// Groups ist der Zugriff auf die Tabellen groups und group_members.
type Groups struct {
	db  *sql.DB
	now func() time.Time
}

func NewGroups(db *sql.DB) *Groups { return &Groups{db: db, now: time.Now} }

// ValidateGroupName prüft einen Gruppennamen: 1 bis 64 Zeichen, ohne Steuerzeichen und ohne
// Leerraum am Anfang oder Ende. Leerzeichen in der Mitte sind erlaubt.
func ValidateGroupName(name string) error {
	if name == "" || utf8.RuneCountInString(name) > 64 || strings.TrimSpace(name) != name {
		return ErrInvalidGroupName
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return ErrInvalidGroupName
		}
	}
	return nil
}

// List gibt alle Gruppen nach Namen sortiert zurück, jeweils mit den Nummern ihrer Mitglieder.
func (g *Groups) List(ctx context.Context) ([]Group, error) {
	rows, err := g.db.QueryContext(ctx, "SELECT id, name, created_at FROM groups ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	out := []Group{}
	index := map[int64]int{}
	for rows.Next() {
		var gr Group
		var created int64
		if err := rows.Scan(&gr.ID, &gr.Name, &created); err != nil {
			rows.Close()
			return nil, err
		}
		gr.CreatedAt = time.Unix(created, 0)
		gr.MemberIDs = []int64{}
		index[gr.ID] = len(out)
		out = append(out, gr)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Erst nach dem Schließen der ersten Abfrage: die Datenbank hat nur eine Verbindung.
	members, err := g.db.QueryContext(ctx, "SELECT group_id, user_id FROM group_members ORDER BY group_id, user_id")
	if err != nil {
		return nil, err
	}
	defer members.Close()
	for members.Next() {
		var gid, uid int64
		if err := members.Scan(&gid, &uid); err != nil {
			return nil, err
		}
		if i, ok := index[gid]; ok {
			out[i].MemberIDs = append(out[i].MemberIDs, uid)
		}
	}
	return out, members.Err()
}

// Create legt eine Gruppe an.
func (g *Groups) Create(ctx context.Context, name string) (Group, error) {
	if err := ValidateGroupName(name); err != nil {
		return Group{}, err
	}
	now := g.now()
	res, err := g.db.ExecContext(ctx, "INSERT INTO groups(name, created_at) VALUES(?, ?)", name, now.Unix())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return Group{}, ErrGroupNameTaken
		}
		return Group{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Group{}, err
	}
	return Group{ID: id, Name: name, MemberIDs: []int64{}, CreatedAt: time.Unix(now.Unix(), 0)}, nil
}

// Delete löscht eine Gruppe; Mitgliedschaften und Rechte der Gruppe verschwinden mit ihr.
func (g *Groups) Delete(ctx context.Context, id int64) error {
	res, err := g.db.ExecContext(ctx, "DELETE FROM groups WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetMember nimmt ein Konto in eine Gruppe auf oder entfernt es. Beides ist wiederholbar
// ohne Fehler; nur eine unbekannte Gruppe oder ein unbekanntes Konto ist einer.
func (g *Groups) SetMember(ctx context.Context, groupID, userID int64, member bool) error {
	var exists int
	if err := g.db.QueryRowContext(ctx,
		"SELECT (SELECT COUNT(*) FROM groups WHERE id = ?) + (SELECT COUNT(*) FROM users WHERE id = ?)",
		groupID, userID).Scan(&exists); err != nil {
		return err
	}
	if exists != 2 {
		return ErrNotFound
	}
	var err error
	if member {
		_, err = g.db.ExecContext(ctx, "INSERT OR IGNORE INTO group_members(group_id, user_id) VALUES(?, ?)", groupID, userID)
	} else {
		_, err = g.db.ExecContext(ctx, "DELETE FROM group_members WHERE group_id = ? AND user_id = ?", groupID, userID)
	}
	return err
}

// GroupIDsOf gibt die Gruppen zurück, in denen ein Konto Mitglied ist.
func (g *Groups) GroupIDsOf(ctx context.Context, userID int64) ([]int64, error) {
	rows, err := g.db.QueryContext(ctx, "SELECT group_id FROM group_members WHERE user_id = ? ORDER BY group_id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
