package mail

import (
	"bufio"
	"bytes"
	"errors"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message"
	"github.com/emersion/go-message/textproto"
)

// Eine Mail zum Lesen holen, ohne mehr zu übertragen als nötig.
//
// Bisher kam jede Mail ganz (BODY.PEEK[]), samt aller Anhänge, bevor etwas angezeigt wurde:
// bei 2 MB/s dauerte eine Mail mit 10 MB Anhang knapp 8 s, und eine Mail über 25 MB ließ sich gar
// nicht lesen. Jetzt:
//
//   - Kleine Mails (bis partsFrom, Größe aus der Liste bekannt): ein einziger FETCH mit FLAGS und
//     BODY.PEEK[]; \Seen setzen geht im selben Rundlauf mit (STORE ohne Warten abgeschickt).
//   - Sonst erst FLAGS, RFC822.SIZE und BODYSTRUCTURE. Ist die Mail klein oder nicht mehrteilig,
//     kommt sie ganz wie bisher. Sonst holt ein zweiter FETCH nur die Köpfe aller Teile
//     (BODY[HEADER], BODY[n.MIME]), die Text- und HTML-Teile, Kalenderteile und eingebettete
//     Bilder (bis maxInlineTotal) ganz, von den übrigen Anhängen nur den Anfang (partPreview, für
//     die Erkennung der Vorschau). Daraus wird eine verkürzte Mail gleichen Aufbaus
//     zusammengesetzt und mit parseMail zerlegt: so bleiben Bereinigung, Reihenfolge und Nummern
//     der Anhänge dieselben wie beim ganzen Abruf. Die Größe der angelesenen Anhänge kommt aus
//     BODYSTRUCTURE.
//   - Herunterladen eines Anhangs holt nur die Köpfe und dann genau diesen Teil.
//
// Ob eine Mail ganz oder in Teilen gelesen wird, hängt nur an ihrer Größe und ihrem Aufbau, die
// sich für eine UID nie ändern; Anzeige, Herunterladen und "In die Ablage" nummerieren die
// Anhänge also immer gleich. Welche eingebetteten Bilder eingebettet bleiben, entscheidet der
// Plan aus BODYSTRUCTURE mit einer oberen Schätzung der Größe; Bilder darüber bekommen keine
// Content-ID und werden Anhänge, wie es parseMail bei zu vielen Bildern ohnehin tut.
const (
	partsFrom    = 512 << 10 // ab dieser Größe nur die nötigen Teile
	partPreview  = 4 << 10   // Anfang eines Anhangs (kodiert) für die Erkennung der Vorschau
	calendarFull = 2 << 20   // Kalenderteile bis zu dieser Größe ganz
	maxParts     = 500       // wie parseMail
)

type loadMode int

const (
	loadView  loadMode = iota // Text, eingebettete Bilder, Kalender; Anhänge nur angelesen
	loadAll                   // alles mit Inhalt (Anhänge in die Ablage)
	loadIndex                 // ein Anhang mit Inhalt (Herunterladen)
)

type readReq struct {
	folder    string
	uid       imap.UID
	mode      loadMode
	index     int   // loadIndex: Nummer des Anhangs
	limit     int64 // höchstens so viele Bytes holen; 0: maxMessageSize
	knownSize int64 // Größe aus der Liste, 0: unbekannt
	markSeen  bool
}

type readResult struct {
	p        *parsedMail
	flags    []imap.Flag
	validity uint32
	tooLarge bool  // nur loadView: zu groß, nichts geholt
	bytes    int64 // übertragene Bytes des Inhalts
}

var errPartsUnusable = errors.New("parts unusable")

// readMessage holt und zerlegt eine Mail (siehe oben). Nicht gefunden: errNotFound; zu groß bei
// loadAll und loadIndex: errTooLarge.
func readMessage(pc *pconn, q readReq) (*readResult, error) {
	sel, err := selectFolder(pc, q.folder, false)
	if err != nil {
		return nil, err
	}
	if q.limit <= 0 {
		q.limit = maxMessageSize
	}
	res := &readResult{validity: sel.UIDValidity}
	set := imap.UIDSetNum(q.uid)
	keep := q.mode != loadView
	if q.knownSize > 0 && q.knownSize <= partsFrom && q.knownSize <= q.limit {
		pc.tr.setMode("whole")
		return res, readWhole(pc, set, q, res, keep, true)
	}
	msg, err := fetchOne(pc, set, &imap.FetchOptions{UID: true, Flags: true, RFC822Size: true,
		BodyStructure: &imap.FetchItemBodyStructure{Extended: true}}, false)
	if err != nil {
		return nil, err
	}
	res.flags = msg.Flags
	mp, multi := msg.BodyStructure.(*imap.BodyStructureMultiPart)
	whole := func() (*readResult, error) {
		if msg.RFC822Size > q.limit {
			if q.mode == loadView {
				res.tooLarge = true
				return res, nil
			}
			return nil, errTooLarge
		}
		pc.tr.setMode("whole")
		return res, readWhole(pc, set, q, res, keep, false)
	}
	if msg.RFC822Size <= partsFrom || !multi {
		return whole()
	}
	pc.tr.setMode("parts")
	err = readParts(pc, set, mp, q, res)
	if errors.Is(err, errPartsUnusable) {
		return whole()
	}
	if err != nil {
		return nil, err
	}
	if q.markSeen && !res.tooLarge && !hasFlag(res.flags, imap.FlagSeen) {
		res.flags = append(res.flags, imap.FlagSeen)
	}
	return res, nil
}

// fetchOne schickt einen FETCH für eine UID; markSeen setzt \Seen im selben Rundlauf mit
// (STORE gleich hinterher abgeschickt, ohne auf den FETCH zu warten).
func fetchOne(pc *pconn, set imap.UIDSet, opts *imap.FetchOptions, markSeen bool) (*imapclient.FetchMessageBuffer, error) {
	start := time.Now()
	cmd := pc.client.Fetch(set, opts)
	var store *imapclient.FetchCommand
	if markSeen {
		store = pc.client.Store(set, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagSeen}}, nil)
	}
	msgs, err := cmd.Collect()
	var serr error
	if store != nil {
		serr = store.Close()
	}
	n := 0
	var found *imapclient.FetchMessageBuffer
	for _, m := range msgs {
		for _, b := range m.BodySection {
			n += len(b.Bytes)
		}
		// Unaufgeforderte Antworten (etwa geänderte Markierungen) tragen keine UID-Daten der
		// Anfrage; genommen wird die erste passende.
		if found == nil && (m.UID != 0 || len(m.BodySection) > 0 || m.BodyStructure != nil) {
			found = m
		}
	}
	pc.tr.addFetch(time.Since(start), n)
	if err != nil {
		return nil, err
	}
	if serr != nil {
		return nil, serr
	}
	if found == nil {
		return nil, errNotFound
	}
	if markSeen && !hasFlag(found.Flags, imap.FlagSeen) {
		found.Flags = append(found.Flags, imap.FlagSeen)
	}
	return found, nil
}

// readWhole holt die ganze Mail. withFlags: FLAGS im selben Abruf (sonst schon in res).
func readWhole(pc *pconn, set imap.UIDSet, q readReq, res *readResult, keep, withFlags bool) error {
	whole := &imap.FetchItemBodySection{Peek: true}
	if withFlags {
		// Die Größe stammt aus der Liste; gegen eine falsche (anderer Stand) schützt die Grenze.
		whole.Partial = &imap.SectionPartial{Offset: 0, Size: q.limit + 1}
	}
	msg, err := fetchOne(pc, set, &imap.FetchOptions{UID: true, Flags: withFlags, BodySection: []*imap.FetchItemBodySection{whole}}, q.markSeen)
	if err != nil {
		return err
	}
	if withFlags {
		res.flags = msg.Flags
	} else if q.markSeen && !hasFlag(res.flags, imap.FlagSeen) {
		res.flags = append(res.flags, imap.FlagSeen)
	}
	raw := msg.FindBodySection(whole)
	if raw == nil {
		return errNotFound
	}
	if int64(len(raw)) > q.limit {
		if q.mode == loadView {
			res.tooLarge, res.p = true, nil
			return nil
		}
		return errTooLarge
	}
	res.bytes = int64(len(raw))
	p, err := parseMail(raw, keep)
	if err != nil {
		return apiError{status: 422, code: "mail_unreadable"}
	}
	res.p = p
	if q.mode == loadIndex && q.index >= len(p.Atts) {
		return errNotFound
	}
	return nil
}

// partLeaf ist ein Teil ohne Unterteile (Reihenfolge wie beim Zerlegen der ganzen Mail).
type partLeaf struct {
	path   []int
	sp     *imap.BodyStructureSinglePart
	inline bool // Plan: als eingebettetes Bild ganz holen und eingebettet lassen
	view   bool // in der Anzeige ganz holen (Text, Kalender, eingebettetes Bild)
}

type partPlan struct {
	leaves []partLeaf
	multis [][]int // Pfade mehrteiliger Unterteile (ohne die Wurzel)
}

// planParts ordnet die Teile wie parseMail sie sieht und entscheidet nur aus BODYSTRUCTURE,
// welche ganz geholt werden.
func planParts(mp *imap.BodyStructureMultiPart) (*partPlan, bool) {
	pl := &partPlan{}
	ok := true
	var budget int64
	mp.Walk(func(path []int, part imap.BodyStructure) bool {
		switch p := part.(type) {
		case *imap.BodyStructureMultiPart:
			if len(path) > 0 {
				pl.multis = append(pl.multis, append([]int(nil), path...))
			}
			return true
		case *imap.BodyStructureSinglePart:
			if len(pl.leaves) >= maxParts {
				ok = false
				return false
			}
			l := partLeaf{path: append([]int(nil), path...), sp: p}
			mt := strings.ToLower(p.MediaType())
			disp := ""
			if d := p.Disposition(); d != nil {
				disp = strings.ToLower(d.Value)
			}
			switch {
			case isCalendarPart(mt, p.Filename()):
				l.view = int64(p.Size) <= calendarFull
			case strings.HasPrefix(mt, "text/") && disp != "attachment":
				l.view = true
			case p.ID != "" && inlineImageTypes[mt] && disp != "attachment":
				est := decodedMax(p)
				if budget+est <= maxInlineTotal {
					budget += est
					l.inline, l.view = true, true
				}
			}
			pl.leaves = append(pl.leaves, l)
		}
		return true
	})
	return pl, ok && len(pl.leaves) > 0
}

// decodedMax ist eine obere Schranke der Größe nach dem Dekodieren.
func decodedMax(p *imap.BodyStructureSinglePart) int64 {
	if strings.EqualFold(p.Encoding, "base64") {
		return int64(p.Size) * 3 / 4
	}
	return int64(p.Size)
}

// decodedGuess schätzt die Größe nach dem Dekodieren (für die Anzeige der Anhänge).
func decodedGuess(p *imap.BodyStructureSinglePart) int {
	n := int64(p.Size)
	if strings.EqualFold(p.Encoding, "base64") {
		lines := (n + 77) / 78
		n = max(0, n-2*lines) * 3 / 4
	}
	return int(n)
}

func headerSection() *imap.FetchItemBodySection {
	return &imap.FetchItemBodySection{Specifier: imap.PartSpecifierHeader, Peek: true}
}

func mimeSection(path []int) *imap.FetchItemBodySection {
	return &imap.FetchItemBodySection{Specifier: imap.PartSpecifierMIME, Part: path, Peek: true}
}

func bodySection(path []int, partial int64) *imap.FetchItemBodySection {
	s := &imap.FetchItemBodySection{Part: path, Peek: true}
	if partial > 0 {
		s.Partial = &imap.SectionPartial{Offset: 0, Size: partial}
	}
	return s
}

// partData sind die geholten Köpfe und Inhalte.
type partData struct {
	root   []byte
	mimes  map[string][]byte
	bodies map[string][]byte
	cut    map[string]bool // Inhalt fehlt oder ist nur angelesen
}

func pathKey(p []int) string {
	var b strings.Builder
	for i, n := range p {
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(itoa(n))
	}
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// fetchParts holt Köpfe und die Inhalte nach want (Pfad: 0 nichts, -1 ganz, n die ersten n Bytes).
func fetchParts(pc *pconn, set imap.UIDSet, pl *partPlan, want func(l partLeaf) int64, markSeen bool) (*partData, error) {
	var secs []*imap.FetchItemBodySection
	hdr := headerSection()
	secs = append(secs, hdr)
	for _, p := range pl.multis {
		secs = append(secs, mimeSection(p))
	}
	type bodyReq struct {
		leaf partLeaf
		sec  *imap.FetchItemBodySection
		cut  bool
	}
	var reqs []bodyReq
	for _, l := range pl.leaves {
		secs = append(secs, mimeSection(l.path))
		switch n := want(l); {
		case n < 0:
			s := bodySection(l.path, 0)
			secs = append(secs, s)
			reqs = append(reqs, bodyReq{l, s, false})
		case n > 0:
			s := bodySection(l.path, n)
			secs = append(secs, s)
			reqs = append(reqs, bodyReq{l, s, int64(l.sp.Size) > n})
		}
	}
	msg, err := fetchOne(pc, set, &imap.FetchOptions{UID: true, BodySection: secs}, markSeen)
	if err != nil {
		return nil, err
	}
	d := &partData{mimes: map[string][]byte{}, bodies: map[string][]byte{}, cut: map[string]bool{}}
	if d.root = msg.FindBodySection(hdr); d.root == nil {
		return nil, errPartsUnusable
	}
	for _, p := range pl.multis {
		h := msg.FindBodySection(mimeSection(p))
		if h == nil {
			return nil, errPartsUnusable
		}
		d.mimes[pathKey(p)] = h
	}
	for _, l := range pl.leaves {
		h := msg.FindBodySection(mimeSection(l.path))
		if h == nil {
			return nil, errPartsUnusable
		}
		d.mimes[pathKey(l.path)] = h
		d.cut[pathKey(l.path)] = true
	}
	for _, r := range reqs {
		b := msg.FindBodySection(r.sec)
		k := pathKey(r.leaf.path)
		if r.cut {
			// Nur bis zum letzten Zeilenende: Base64 und Quoted-Printable bleiben dekodierbar.
			if i := bytes.LastIndexByte(b, '\n'); i >= 0 {
				b = b[:i+1]
			}
		}
		d.bodies[k] = b
		d.cut[k] = r.cut
	}
	return d, nil
}

// readParts liest eine große mehrteilige Mail in Teilen.
func readParts(pc *pconn, set imap.UIDSet, mp *imap.BodyStructureMultiPart, q readReq, res *readResult) error {
	pl, ok := planParts(mp)
	if !ok {
		return errPartsUnusable
	}
	switch q.mode {
	case loadView:
		var total int64
		want := func(l partLeaf) int64 {
			if l.view {
				return -1
			}
			return partPreview
		}
		for _, l := range pl.leaves {
			if n := want(l); n < 0 {
				total += int64(l.sp.Size)
			} else {
				total += min(int64(l.sp.Size), n)
			}
		}
		if total > q.limit {
			res.tooLarge = true
			return nil
		}
		d, err := fetchParts(pc, set, pl, want, q.markSeen)
		if err != nil {
			return err
		}
		p, err := assembleAndParse(pl, d, false)
		if err != nil {
			return err
		}
		res.p, res.bytes = p, d.size()
	case loadAll:
		var total int64
		for _, l := range pl.leaves {
			total += int64(l.sp.Size)
		}
		if total > q.limit {
			return errTooLarge
		}
		d, err := fetchParts(pc, set, pl, func(partLeaf) int64 { return -1 }, q.markSeen)
		if err != nil {
			return err
		}
		p, err := assembleAndParse(pl, d, true)
		if err != nil {
			return err
		}
		res.p, res.bytes = p, d.size()
	case loadIndex:
		// Erst nur die Köpfe: welcher Teil ist Anhang Nummer index?
		d, err := fetchParts(pc, set, pl, func(partLeaf) int64 { return 0 }, false)
		if err != nil {
			return err
		}
		p, err := assembleAndParse(pl, d, false)
		if err != nil {
			return err
		}
		if q.index < 0 || q.index >= len(p.Atts) {
			return errNotFound
		}
		li := p.attLeaf[q.index]
		target := pl.leaves[li]
		if int64(target.sp.Size) > q.limit {
			return errTooLarge
		}
		sec := bodySection(target.path, 0)
		msg, err := fetchOne(pc, set, &imap.FetchOptions{UID: true, BodySection: []*imap.FetchItemBodySection{sec}}, false)
		if err != nil {
			return err
		}
		k := pathKey(target.path)
		d.bodies[k] = msg.FindBodySection(sec)
		d.cut[k] = false
		p, err = assembleAndParse(pl, d, true)
		if err != nil {
			return err
		}
		if q.index >= len(p.Atts) || p.attLeaf[q.index] != li {
			return errPartsUnusable
		}
		res.p, res.bytes = p, int64(len(d.bodies[k]))
	}
	return nil
}

func (d *partData) size() int64 {
	n := int64(len(d.root))
	for _, b := range d.mimes {
		n += int64(len(b))
	}
	for _, b := range d.bodies {
		n += int64(len(b))
	}
	return n
}

// assembleAndParse setzt die verkürzte Mail zusammen und zerlegt sie. Passt die Zahl der Teile
// nicht zu BODYSTRUCTURE (Server und Mail sehen den Aufbau verschieden), errPartsUnusable.
func assembleAndParse(pl *partPlan, d *partData, keep bool) (*parsedMail, error) {
	leafIndex := map[string]int{}
	for i, l := range pl.leaves {
		leafIndex[pathKey(l.path)] = i
	}
	var buf bytes.Buffer
	if err := writePart(&buf, nil, d.root, pl, d, leafIndex); err != nil {
		return nil, errPartsUnusable
	}
	p, err := parseMail(buf.Bytes(), keep)
	if err != nil || p.leaves != len(pl.leaves) {
		return nil, errPartsUnusable
	}
	// Größen der nicht ganz geholten Anhänge aus BODYSTRUCTURE.
	for i := range p.Atts {
		l := pl.leaves[p.attLeaf[i]]
		if d.cut[pathKey(l.path)] {
			p.Atts[i].Size = decodedGuess(l.sp)
		}
	}
	return p, nil
}

func readHeader(raw []byte) (textproto.Header, error) {
	return textproto.ReadHeader(bufio.NewReader(bytes.NewReader(raw)))
}

// writePart schreibt Kopf und Inhalt eines Teils; mehrteilige mit ihrer Grenze.
func writePart(w *bytes.Buffer, path []int, rawHeader []byte, pl *partPlan, d *partData, leafIndex map[string]int) error {
	h, err := readHeader(rawHeader)
	if err != nil {
		return err
	}
	mh := message.Header{Header: h}
	k := pathKey(path)
	if li, isLeaf := leafIndex[k]; isLeaf && len(path) > 0 {
		l := pl.leaves[li]
		ct, _, _ := mh.ContentType()
		disp, _, _ := mh.ContentDisposition()
		cid := strings.Trim(mh.Get("Content-Id"), "<> ")
		// Wie parseMail: ein eingebettetes Bild; ohne Platz im Plan wird es ein Anhang.
		if cid != "" && inlineImageTypes[strings.ToLower(ct)] && strings.ToLower(disp) != "attachment" && !l.inline {
			h.Del("Content-Id")
		}
		if err := textproto.WriteHeader(w, h); err != nil {
			return err
		}
		w.Write(d.bodies[k])
		return nil
	}
	ct, params, err := mh.ContentType()
	if err != nil || !strings.HasPrefix(strings.ToLower(ct), "multipart/") || params["boundary"] == "" {
		return errPartsUnusable
	}
	boundary := params["boundary"]
	if err := textproto.WriteHeader(w, h); err != nil {
		return err
	}
	// Kinder in der Reihenfolge des Aufbaus: direkte Unterpfade.
	n := 0
	for child := 1; ; child++ {
		cp := append(append([]int(nil), path...), child)
		ck := pathKey(cp)
		raw, ok := d.mimes[ck]
		if !ok {
			break
		}
		n++
		w.WriteString("--" + boundary + "\r\n")
		if err := writePart(w, cp, raw, pl, d, leafIndex); err != nil {
			return err
		}
		w.WriteString("\r\n")
	}
	if n == 0 {
		return errPartsUnusable
	}
	w.WriteString("--" + boundary + "--\r\n")
	return nil
}
