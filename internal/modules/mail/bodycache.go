package mail

import (
	"container/list"
	"context"
	"strings"
	"sync"
	"time"

	"github.com/emersion/go-imap/v2"
)

// Zwischenspeicher der zerlegten Mails: der Inhalt einer Mail ändert sich bei IMAP für eine UID
// nie (solange UIDVALIDITY gleich bleibt). Wer zwischen schon gesehenen Mails wechselt, ein
// zweites Gerät nutzt oder neu lädt, bekommt sie so ohne neuen Abruf vom IMAP-Server. Nur im
// Arbeitsspeicher, nie auf der Platte und nie im Log; gilt höchstens bodyCacheTTL lang, über alle
// Konten zusammen höchstens bodyCacheMax Bytes (die am längsten nicht gelesenen fallen zuerst).
const (
	bodyCacheTTL = 15 * time.Minute
	bodyCacheMax = 100 << 20
)

// bodyKey: Konto, Postfach, Ordner, UIDVALIDITY und UID. Das Konto steht mit im Schlüssel, damit
// eine wiederverwendete Nummer eines Postfachs nie fremde Inhalte trifft.
type bodyKey struct {
	user, account int64
	folder        string
	validity      uint32
	uid           uint32
}

type bodyEntry struct {
	key     bodyKey
	p       *parsedMail
	size    int64
	created time.Time
}

type bodyCache struct {
	mu    sync.Mutex
	max   int64
	ttl   time.Duration
	now   func() time.Time
	size  int64
	lru   *list.List // vorn die zuletzt gelesenen
	items map[bodyKey]*list.Element
}

func newBodyCache(max int64, ttl time.Duration, now func() time.Time) *bodyCache {
	return &bodyCache{max: max, ttl: ttl, now: now, lru: list.New(), items: map[bodyKey]*list.Element{}}
}

// mailSize schätzt den Speicherbedarf einer zerlegten Mail (Texte und eingebettete Bilder).
func mailSize(p *parsedMail) int64 {
	n := int64(len(p.Subject) + len(p.Text) + len(p.HTML) + len(p.MessageID) + len(p.calendar) + 512)
	for _, a := range [][]Address{p.From, p.To, p.Cc, p.ReplyTo} {
		for _, x := range a {
			n += int64(len(x.Name) + len(x.Addr) + 32)
		}
	}
	for _, a := range p.Atts {
		n += int64(len(a.Name) + len(a.Type) + len(a.Preview) + 64)
	}
	for k, v := range p.cids {
		n += int64(len(k) + len(v) + 32)
	}
	return n
}

func (c *bodyCache) get(k bodyKey) (*parsedMail, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[k]
	if !ok {
		return nil, false
	}
	e := el.Value.(*bodyEntry)
	if c.now().Sub(e.created) > c.ttl {
		c.remove(el)
		return nil, false
	}
	c.lru.MoveToFront(el)
	return e.p, true
}

// put legt eine zerlegte Mail ab. Mails mit Inhalten der Anhänge werden nie abgelegt; eine Mail
// über einem Viertel der Grenze auch nicht (sie würde fast alles andere verdrängen).
func (c *bodyCache) put(k bodyKey, p *parsedMail) {
	if p == nil {
		return
	}
	for _, d := range p.attData {
		if d != nil {
			return
		}
	}
	size := mailSize(p)
	if size > c.max/4 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[k]; ok {
		c.remove(el)
	}
	c.items[k] = c.lru.PushFront(&bodyEntry{key: k, p: p, size: size, created: c.now()})
	c.size += size
	for c.size > c.max {
		c.remove(c.lru.Back())
	}
}

func (c *bodyCache) remove(el *list.Element) {
	e := el.Value.(*bodyEntry)
	c.lru.Remove(el)
	delete(c.items, e.key)
	c.size -= e.size
}

// dropUIDs verwirft Mails eines Ordners (gelöscht, verschoben), gleich unter welcher UIDVALIDITY.
func (c *bodyCache) dropUIDs(account int64, folder string, uids []imap.UID) {
	want := map[uint32]bool{}
	for _, u := range uids {
		want[uint32(u)] = true
	}
	c.drop(func(k bodyKey) bool { return k.account == account && k.folder == folder && want[k.uid] })
}

// dropFolder verwirft alle Mails eines Ordners, mit sub auch die seiner Unterordner.
func (c *bodyCache) dropFolder(account int64, folder string, sub bool) {
	c.drop(func(k bodyKey) bool {
		return k.account == account && (k.folder == folder || sub && isSubfolder(k.folder, folder))
	})
}

// isSubfolder: könnte path unter parent liegen? Wie likePrefix ohne Blick auf den Trenner;
// zu viel zu verwerfen schadet nicht.
func isSubfolder(path, parent string) bool {
	return len(path) > len(parent)+1 && strings.HasPrefix(path, parent)
}

func (c *bodyCache) drop(match func(bodyKey) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, el := range c.items {
		if match(k) {
			c.remove(el)
		}
	}
}

// cachedBody sucht eine Mail im Zwischenspeicher. Sie gilt nur, wenn die Liste des Ordners sie
// noch kennt (sonst ist sie gelöscht oder verschoben, auch von einem anderen Gerät) und die
// UIDVALIDITY dieselbe ist; die Markierungen kommen dann aus der Liste.
func (m *Module) cachedBody(ctx context.Context, key poolKey, folder string, uid imap.UID) (p *parsedMail, seen, flagged bool, ok bool) {
	var validity uint32
	err := m.db.QueryRowContext(ctx, `SELECT s.uidvalidity, h.seen, h.flagged FROM mail_folder_state s
		JOIN mail_headers h ON h.mailbox_id = s.mailbox_id AND h.folder = s.folder
		WHERE s.mailbox_id = ? AND s.folder = ? AND h.uid = ?`, key.account, folder, uint32(uid)).Scan(&validity, &seen, &flagged)
	if err != nil {
		return nil, false, false, false
	}
	p, ok = m.bodies.get(bodyKey{user: key.user, account: key.account, folder: folder, validity: validity, uid: uint32(uid)})
	return p, seen, flagged, ok
}

// knownSize ist die Größe einer Mail laut Kopfliste (0: unbekannt). Sie ändert sich für eine UID
// nie; readMessage holt kleine Mails damit in einem Rundlauf.
func (m *Module) knownSize(ctx context.Context, account int64, folder string, uid imap.UID) int64 {
	var size int64
	m.db.QueryRowContext(ctx, "SELECT size FROM mail_headers WHERE mailbox_id = ? AND folder = ? AND uid = ?",
		account, folder, uint32(uid)).Scan(&size)
	return size
}
