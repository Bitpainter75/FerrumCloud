package mail

import (
	"errors"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func asIMAPError(err error, target **imap.Error) bool { return errors.As(err, target) }
func asAPIError(err error, target *apiError) bool     { return errors.As(err, target) }

// Folder ist ein Ordner des Postfachs.
type Folder struct {
	Path     string `json:"path"`  // voller Name beim Server
	Name     string `json:"name"`  // letzter Teil
	Delim    string `json:"delim"` // Trennzeichen
	Special  string `json:"special,omitempty"`
	Total    int    `json:"total"`
	Unseen   int    `json:"unseen"`
	NoSelect bool   `json:"noSelect,omitempty"`
}

// Sonderordner in der Reihenfolge der Anzeige.
var specialOrder = map[string]int{"inbox": 0, "drafts": 1, "sent": 2, "archive": 3, "junk": 4, "trash": 5}

// specialFromAttrs liest SPECIAL-USE (RFC 6154).
func specialFromAttrs(attrs []imap.MailboxAttr) string {
	for _, a := range attrs {
		switch a {
		case imap.MailboxAttrSent:
			return "sent"
		case imap.MailboxAttrDrafts:
			return "drafts"
		case imap.MailboxAttrTrash:
			return "trash"
		case imap.MailboxAttrJunk:
			return "junk"
		case imap.MailboxAttrArchive:
			return "archive"
		}
	}
	return ""
}

// specialNames sind übliche Namen, falls der Server SPECIAL-USE nicht meldet.
var specialNames = map[string]string{
	"sent": "sent", "sent items": "sent", "sent messages": "sent", "gesendet": "sent",
	"gesendete objekte": "sent", "gesendete elemente": "sent",
	"drafts": "drafts", "draft": "drafts", "entwürfe": "drafts", "entwurf": "drafts",
	"trash": "trash", "deleted items": "trash", "deleted messages": "trash", "papierkorb": "trash",
	"gelöschte objekte": "trash", "gelöschte elemente": "trash", "bin": "trash",
	"junk": "junk", "spam": "junk", "junk-e-mail": "junk", "junk e-mail": "junk",
	"archive": "archive", "archiv": "archive",
}

func lastPart(path string, delim rune) string {
	if delim == 0 {
		return path
	}
	if i := strings.LastIndex(path, string(delim)); i >= 0 {
		return path[i+utf8.RuneLen(delim):]
	}
	return path
}

// listFolders liest alle Ordner samt Zahlen. Mit LIST-STATUS bzw. IMAP4rev2 in einem Zug,
// sonst STATUS je Ordner (höchstens 200 Ordner), alle auf einmal abgeschickt: dann kostet die
// Liste etwa einen Rundlauf statt einen je Ordner (gemessen: 24 Ordner bei 100 ms Laufzeit 2,4 s,
// danach 0,2 s).
func listFolders(pc *pconn) ([]Folder, error) { return listFoldersOpt(pc, true) }

// listFoldersOpt: counts false liest nur Namen und Sonderordner (für specialFolder und das
// Trennzeichen), ohne Zahlen.
func listFoldersOpt(pc *pconn, counts bool) ([]Folder, error) {
	caps := pc.client.Caps()
	statusOpts := &imap.StatusOptions{NumMessages: true, NumUnseen: true}
	opts := &imap.ListOptions{}
	withStatus := caps.Has(imap.CapListStatus) || caps.Has(imap.CapIMAP4rev2)
	if withStatus && counts {
		opts.ReturnStatus = statusOpts
	}
	if caps.Has(imap.CapSpecialUse) {
		opts.ReturnSpecialUse = true
	}
	list, err := pc.client.List("", "*", opts).Collect()
	if err != nil {
		return nil, err
	}
	if len(list) > 200 {
		list = list[:200]
	}
	out := make([]Folder, 0, len(list))
	seenSpecial := map[string]bool{}
	for _, l := range list {
		f := Folder{Path: l.Mailbox, Name: lastPart(l.Mailbox, l.Delim)}
		if l.Delim != 0 {
			f.Delim = string(l.Delim)
		}
		for _, a := range l.Attrs {
			if a == imap.MailboxAttrNoSelect || a == imap.MailboxAttrNonExistent {
				f.NoSelect = true
			}
		}
		if strings.EqualFold(l.Mailbox, "INBOX") {
			f.Special = "inbox"
		} else if s := specialFromAttrs(l.Attrs); s != "" {
			f.Special = s
		}
		if l.Status != nil {
			if l.Status.NumMessages != nil {
				f.Total = int(*l.Status.NumMessages)
			}
			if l.Status.NumUnseen != nil {
				f.Unseen = int(*l.Status.NumUnseen)
			}
		}
		out = append(out, f)
		if f.Special != "" {
			seenSpecial[f.Special] = true
		}
	}
	// Ohne SPECIAL-USE: nach üblichen Namen raten, aber nur für Ordner der obersten Ebenen.
	for i := range out {
		if out[i].Special != "" {
			continue
		}
		s := specialNames[strings.ToLower(out[i].Name)]
		if s != "" && !seenSpecial[s] {
			out[i].Special = s
			seenSpecial[s] = true
		}
	}
	if !withStatus && counts {
		cmds := make([]*imapclient.StatusCommand, len(out))
		for i := range out {
			if !out[i].NoSelect {
				cmds[i] = pc.client.Status(out[i].Path, statusOpts)
			}
		}
		var lineErr error
		for i, cmd := range cmds {
			if cmd == nil {
				continue
			}
			st, err := cmd.Wait()
			if err != nil {
				// Ein Ordner ohne Zahlen verdirbt nicht die Liste, eine tote Leitung schon.
				if !isServerReply(err) && lineErr == nil {
					lineErr = err
				}
				continue
			}
			if st.NumMessages != nil {
				out[i].Total = int(*st.NumMessages)
			}
			if st.NumUnseen != nil {
				out[i].Unseen = int(*st.NumUnseen)
			}
		}
		if lineErr != nil {
			return nil, lineErr
		}
	}
	sortFolders(out)
	return out, nil
}

// sortFolders: Sonderordner oben in fester Reihenfolge, dann alphabetisch nach Pfad.
func sortFolders(fs []Folder) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		ra, oka := specialOrder[a.Special]
		rb, okb := specialOrder[b.Special]
		switch {
		case oka && okb:
			return ra < rb
		case oka:
			return true
		case okb:
			return false
		}
		return strings.ToLower(a.Path) < strings.ToLower(b.Path)
	})
}

// specialFolder sucht den Pfad eines Sonderordners (etwa "trash"); leer, wenn es keinen gibt.
func specialFolder(pc *pconn, special string) (string, error) {
	fs, err := listFoldersOpt(pc, false)
	if err != nil {
		return "", err
	}
	for _, f := range fs {
		if f.Special == special && !f.NoSelect {
			return f.Path, nil
		}
	}
	return "", nil
}

// validFolderName prüft einen neuen Ordnernamen (ein Teil, ohne Trennzeichen).
func validFolderName(name, delim string) bool {
	if name == "" || utf8.RuneCountInString(name) > 200 || strings.ContainsAny(name, "\x00\r\n*%") {
		return false
	}
	if delim != "" && strings.Contains(name, delim) {
		return false
	}
	return strings.TrimSpace(name) == name
}

// validFolderPath prüft einen Ordnerpfad aus einer Anfrage (nur grob: der Server prüft genau).
func validFolderPath(path string) bool {
	return path != "" && len(path) <= 1000 && !strings.ContainsAny(path, "\x00\r\n")
}
