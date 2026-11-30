package contacts

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/emersion/go-vcard"
)

// Ein Kontakt wird als rohe vCard gespeichert, damit Programme wie DAVx5 oder iOS nichts von
// dem verlieren, was FerrumCloud selbst nicht anzeigt. Die Oberfläche bekommt und schickt die
// bekannten Felder als JSON (Fields); beim Speichern ersetzt FerrumCloud nur diese Felder in der
// vorhandenen vCard und lässt alle übrigen stehen.

// MaxCardBytes begrenzt eine vCard samt Foto, MaxPhotoBytes das Foto selbst.
const (
	MaxCardBytes  = 1 << 20
	MaxPhotoBytes = 512 << 10
)

var (
	errTooLarge   = errors.New("card too large")
	errNoName     = errors.New("name required")
	errBadPhoto   = errors.New("unsupported photo")
	errInvalidVal = errors.New("invalid value")
)

// Typed ist ein Eintrag mit Art, etwa eine Telefonnummer "cell".
type Typed struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Address ist eine Anschrift mit Art.
type Address struct {
	Type       string `json:"type"`
	Street     string `json:"street"`
	Extended   string `json:"extended"`
	POBox      string `json:"pobox"`
	City       string `json:"city"`
	Region     string `json:"region"`
	PostalCode string `json:"postalCode"`
	Country    string `json:"country"`
}

// Fields sind die Felder, die FerrumCloud bearbeitet.
type Fields struct {
	FormattedName string    `json:"formattedName"`
	Prefix        string    `json:"prefix"`
	Given         string    `json:"given"`
	Middle        string    `json:"middle"`
	Family        string    `json:"family"`
	Suffix        string    `json:"suffix"`
	Nickname      string    `json:"nickname"`
	Org           string    `json:"org"`
	Department    string    `json:"department"`
	Title         string    `json:"title"`
	Phones        []Typed   `json:"phones"`
	Emails        []Typed   `json:"emails"`
	Addresses     []Address `json:"addresses"`
	URLs          []Typed   `json:"urls"`
	Birthday      string    `json:"birthday"`
	Anniversary   string    `json:"anniversary"`
	Note          string    `json:"note"`
	Groups        []string  `json:"groups"`
}

// knownTypes sind die Arten, die die Oberfläche anbietet; alles andere wird "other".
var knownTypes = map[string]bool{"home": true, "work": true, "cell": true, "fax": true, "pager": true, "other": true, "main": true}

// typeOf liest die Art eines Feldes (erste bekannte aus TYPE, sonst "other"). "voice" und
// "internet" sagen nichts über privat oder Arbeit und zählen nicht.
func typeOf(f *vcard.Field) string {
	for _, t := range f.Params.Types() {
		t = strings.ToLower(t)
		if t == "mobile" {
			return "cell"
		}
		if knownTypes[t] {
			return t
		}
	}
	return "other"
}

// typedField baut ein Feld mit Art; "other" bekommt kein TYPE.
func typedField(t, v string) *vcard.Field {
	f := &vcard.Field{Value: v, Params: vcard.Params{}}
	t = strings.ToLower(strings.TrimSpace(t))
	if t != "" && t != "other" && knownTypes[t] {
		f.Params.Set(vcard.ParamType, t)
	}
	return f
}

// FieldsOf liest die bekannten Felder aus einer vCard.
func FieldsOf(c vcard.Card) Fields {
	var f Fields
	f.FormattedName = c.Value(vcard.FieldFormattedName)
	if n := c.Name(); n != nil {
		f.Family, f.Given, f.Middle, f.Prefix, f.Suffix = n.FamilyName, n.GivenName, n.AdditionalName, n.HonorificPrefix, n.HonorificSuffix
	}
	f.Nickname = c.Value(vcard.FieldNickname)
	if org := c.Value(vcard.FieldOrganization); org != "" {
		parts := strings.SplitN(org, ";", 2)
		f.Org = parts[0]
		if len(parts) > 1 {
			f.Department = strings.ReplaceAll(parts[1], ";", ", ")
		}
	}
	f.Title = c.Value(vcard.FieldTitle)
	for _, x := range c[vcard.FieldTelephone] {
		f.Phones = append(f.Phones, Typed{Type: typeOf(x), Value: strings.TrimPrefix(x.Value, "tel:")})
	}
	for _, x := range c[vcard.FieldEmail] {
		f.Emails = append(f.Emails, Typed{Type: typeOf(x), Value: x.Value})
	}
	for _, a := range c.Addresses() {
		f.Addresses = append(f.Addresses, Address{Type: typeOf(a.Field), Street: a.StreetAddress, Extended: a.ExtendedAddress,
			POBox: a.PostOfficeBox, City: a.Locality, Region: a.Region, PostalCode: a.PostalCode, Country: a.Country})
	}
	for _, x := range c[vcard.FieldURL] {
		f.URLs = append(f.URLs, Typed{Type: typeOf(x), Value: x.Value})
	}
	f.Birthday = normalizeDate(c.Value(vcard.FieldBirthday))
	f.Anniversary = normalizeDate(c.Value(vcard.FieldAnniversary))
	if f.Anniversary == "" {
		// Ältere Programme (Apple, Evolution) schreiben den Jahrestag als X-Feld.
		f.Anniversary = normalizeDate(c.Value("X-ANNIVERSARY"))
	}
	f.Note = c.Value(vcard.FieldNote)
	f.Groups = cleanGroups(c.Categories())
	if f.Phones == nil {
		f.Phones = []Typed{}
	}
	if f.Emails == nil {
		f.Emails = []Typed{}
	}
	if f.Addresses == nil {
		f.Addresses = []Address{}
	}
	if f.URLs == nil {
		f.URLs = []Typed{}
	}
	if f.Groups == nil {
		f.Groups = []string{}
	}
	return f
}

// DisplayName ist der Name zur Anzeige: FN, sonst aus N zusammengesetzt, sonst Firma, sonst
// erste Mail oder Telefonnummer.
func (f Fields) DisplayName() string {
	if s := strings.TrimSpace(f.FormattedName); s != "" {
		return s
	}
	parts := []string{}
	for _, p := range []string{f.Prefix, f.Given, f.Middle, f.Family, f.Suffix} {
		if p = strings.TrimSpace(p); p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) > 0 {
		return strings.Join(parts, " ")
	}
	if s := strings.TrimSpace(f.Org); s != "" {
		return s
	}
	if len(f.Emails) > 0 {
		return f.Emails[0].Value
	}
	if len(f.Phones) > 0 {
		return f.Phones[0].Value
	}
	return ""
}

// SortKey: nach Nachname, sonst nach Anzeigename, klein geschrieben.
func (f Fields) SortKey() string {
	k := strings.TrimSpace(f.Family)
	if k != "" {
		k += " " + strings.TrimSpace(f.Given)
	} else {
		k = f.DisplayName()
	}
	return strings.ToLower(strings.TrimSpace(k))
}

func clean(s string, max int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r", ""))
	if len([]rune(s)) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

// structured entfernt Zeichen, die in zusammengesetzten Feldern (N, ADR, ORG) trennen.
func structured(s string, max int) string {
	return clean(strings.NewReplacer(";", ",", "\n", " ").Replace(s), max)
}

// Apply schreibt die bekannten Felder in eine vCard; übrige Felder bleiben stehen.
func (f Fields) Apply(c vcard.Card) error {
	name := Fields{Prefix: structured(f.Prefix, 100), Given: structured(f.Given, 200), Middle: structured(f.Middle, 200),
		Family: structured(f.Family, 200), Suffix: structured(f.Suffix, 100)}
	f.Prefix, f.Given, f.Middle, f.Family, f.Suffix = name.Prefix, name.Given, name.Middle, name.Family, name.Suffix
	f.FormattedName = clean(f.FormattedName, 300)
	f.Org = structured(f.Org, 300)
	if f.DisplayName() == "" {
		return errNoName
	}
	if f.FormattedName == "" {
		f.FormattedName = f.DisplayName()
	}
	c.SetValue(vcard.FieldFormattedName, f.FormattedName)
	c.SetName(&vcard.Name{FamilyName: f.Family, GivenName: f.Given, AdditionalName: f.Middle, HonorificPrefix: f.Prefix, HonorificSuffix: f.Suffix})
	setOrDelete(c, vcard.FieldNickname, clean(f.Nickname, 200))
	org := f.Org
	if dep := structured(f.Department, 300); dep != "" {
		org += ";" + dep
	}
	setOrDelete(c, vcard.FieldOrganization, org)
	setOrDelete(c, vcard.FieldTitle, clean(f.Title, 300))

	delete(c, vcard.FieldTelephone)
	for _, p := range f.Phones {
		if v := clean(p.Value, 100); v != "" {
			c.Add(vcard.FieldTelephone, typedField(p.Type, v))
		}
	}
	delete(c, vcard.FieldEmail)
	for _, m := range f.Emails {
		if v := clean(m.Value, 320); v != "" {
			c.Add(vcard.FieldEmail, typedField(m.Type, v))
		}
	}
	delete(c, vcard.FieldAddress)
	for _, a := range f.Addresses {
		adr := &vcard.Address{Field: typedField(a.Type, ""), StreetAddress: structured(a.Street, 300), ExtendedAddress: structured(a.Extended, 200),
			PostOfficeBox: structured(a.POBox, 100), Locality: structured(a.City, 200), Region: structured(a.Region, 200),
			PostalCode: structured(a.PostalCode, 40), Country: structured(a.Country, 200)}
		if adr.StreetAddress+adr.ExtendedAddress+adr.PostOfficeBox+adr.Locality+adr.Region+adr.PostalCode+adr.Country == "" {
			continue
		}
		c.AddAddress(adr)
	}
	delete(c, vcard.FieldURL)
	for _, u := range f.URLs {
		if v := clean(u.Value, 2000); v != "" {
			c.Add(vcard.FieldURL, typedField(u.Type, v))
		}
	}
	bday, err := checkDate(f.Birthday)
	if err != nil {
		return err
	}
	setOrDelete(c, vcard.FieldBirthday, vcardDate(bday))
	ann, err := checkDate(f.Anniversary)
	if err != nil {
		return err
	}
	delete(c, "X-ANNIVERSARY")
	setOrDelete(c, vcard.FieldAnniversary, vcardDate(ann))
	setOrDelete(c, vcard.FieldNote, clean(f.Note, 20000))
	groups := []string{}
	seen := map[string]bool{}
	for _, g := range f.Groups {
		g = strings.ReplaceAll(clean(g, 100), ",", " ")
		if g != "" && !seen[strings.ToLower(g)] {
			seen[strings.ToLower(g)] = true
			groups = append(groups, g)
		}
	}
	if len(groups) > 0 {
		c.SetCategories(groups)
	} else {
		delete(c, vcard.FieldCategories)
	}
	return nil
}

func setOrDelete(c vcard.Card, k, v string) {
	if v == "" {
		delete(c, k)
		return
	}
	c.SetValue(k, v)
}

var (
	reFullDate  = regexp.MustCompile(`^(\d{4})-?(\d{2})-?(\d{2})`)
	reNoYear    = regexp.MustCompile(`^--(\d{2})-?(\d{2})`)
	reFormDate  = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})$`)
	reFormNoYer = regexp.MustCompile(`^--(\d{2})-(\d{2})$`)
)

// normalizeDate macht aus den Datumsformen einer vCard (19800501, 1980-05-01, --0501,
// 1980-05-01T00:00:00Z) "JJJJ-MM-TT" bzw. "--MM-TT" ohne Jahr; Unbekanntes wird leer.
func normalizeDate(v string) string {
	v = strings.TrimSpace(v)
	if m := reNoYear.FindStringSubmatch(v); m != nil {
		return "--" + m[1] + "-" + m[2]
	}
	if m := reFullDate.FindStringSubmatch(v); m != nil {
		return m[1] + "-" + m[2] + "-" + m[3]
	}
	return ""
}

// checkDate prüft ein Datum aus dem Formular ("JJJJ-MM-TT" oder "--MM-TT", leer erlaubt).
func checkDate(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	if m := reFormDate.FindStringSubmatch(v); m != nil {
		if _, err := time.Parse("2006-01-02", v); err != nil {
			return "", errInvalidVal
		}
		return v, nil
	}
	if m := reFormNoYer.FindStringSubmatch(v); m != nil {
		if _, err := time.Parse("2006-01-02", "2000-"+m[1]+"-"+m[2]); err != nil {
			return "", errInvalidVal
		}
		return v, nil
	}
	return "", errInvalidVal
}

// vcardDate schreibt ein Datum so, wie vCard 3 und 4 es beide verstehen.
func vcardDate(v string) string {
	if strings.HasPrefix(v, "--") {
		return "--" + strings.ReplaceAll(v[2:], "-", "")
	}
	return v
}

// dateParts zerlegt ein normalisiertes Datum; year 0 heißt ohne Jahr.
func dateParts(v string) (year, month, day int, ok bool) {
	if v == "" {
		return 0, 0, 0, false
	}
	if strings.HasPrefix(v, "--") {
		if _, err := fmt.Sscanf(v, "--%02d-%02d", &month, &day); err != nil {
			return 0, 0, 0, false
		}
		return 0, month, day, true
	}
	if _, err := fmt.Sscanf(v, "%04d-%02d-%02d", &year, &month, &day); err != nil {
		return 0, 0, 0, false
	}
	return year, month, day, true
}

// newUID erzeugt eine UID für neue Kontakte.
func newUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	h := hex.EncodeToString(b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// encodeCard schreibt die vCard; VERSION fehlt nie (Vorgabe 3.0, weil DAVx5, iOS und
// Thunderbird sie alle verstehen).
func encodeCard(c vcard.Card) (string, error) {
	if c.Value(vcard.FieldVersion) == "" {
		c.SetValue(vcard.FieldVersion, "3.0")
	}
	var buf bytes.Buffer
	if err := vcard.NewEncoder(&buf).Encode(c); err != nil {
		return "", err
	}
	if buf.Len() > MaxCardBytes {
		return "", errTooLarge
	}
	return buf.String(), nil
}

func decodeCard(s string) (vcard.Card, error) {
	return vcard.NewDecoder(strings.NewReader(s)).Decode()
}

func etagOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])[:20]
}

// photoOf liefert das Foto einer vCard als Bytes mit Typ, nur eingebettete Bilder (nie eine
// Adresse im Netz, die FerrumCloud sonst abrufen müsste) und nur bekannte Formate.
func photoOf(c vcard.Card) ([]byte, string, bool) {
	f := c.Get(vcard.FieldPhoto)
	if f == nil || f.Value == "" {
		return nil, "", false
	}
	v := f.Value
	var data []byte
	var err error
	switch {
	case strings.HasPrefix(v, "data:"):
		_, b64, found := strings.Cut(v, ",")
		if !found || !strings.Contains(v[:strings.Index(v, ",")], ";base64") {
			return nil, "", false
		}
		data, err = base64.StdEncoding.DecodeString(b64)
	case strings.EqualFold(f.Params.Get("ENCODING"), "b") || strings.EqualFold(f.Params.Get("ENCODING"), "base64"):
		data, err = base64.StdEncoding.DecodeString(strings.Join(strings.Fields(v), ""))
	default:
		return nil, "", false
	}
	if err != nil {
		return nil, "", false
	}
	typ := imageType(data)
	if typ == "" {
		return nil, "", false
	}
	return data, typ, true
}

// imageType erkennt JPEG, PNG, GIF und WebP an den ersten Bytes; sonst leer (SVG nie).
func imageType(b []byte) string {
	switch {
	case len(b) > 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "image/jpeg"
	case len(b) > 8 && bytes.Equal(b[:8], []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case len(b) > 6 && (bytes.Equal(b[:6], []byte("GIF87a")) || bytes.Equal(b[:6], []byte("GIF89a"))):
		return "image/gif"
	case len(b) > 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	}
	return ""
}

// setPhoto bettet ein Foto ein, in der Form der vorhandenen Version (3.0: ENCODING=b;TYPE=,
// 4.0: data-Adresse).
func setPhoto(c vcard.Card, data []byte) error {
	if len(data) > MaxPhotoBytes {
		return errTooLarge
	}
	typ := imageType(data)
	if typ == "" {
		return errBadPhoto
	}
	b64 := base64.StdEncoding.EncodeToString(data)
	if strings.HasPrefix(c.Value(vcard.FieldVersion), "4") {
		c.Set(vcard.FieldPhoto, &vcard.Field{Value: "data:" + typ + ";base64," + b64, Params: vcard.Params{}})
		return nil
	}
	p := vcard.Params{}
	p.Set("ENCODING", "b")
	p.Set(vcard.ParamType, strings.ToUpper(strings.TrimPrefix(typ, "image/")))
	c.Set(vcard.FieldPhoto, &vcard.Field{Value: b64, Params: p})
	return nil
}

// cleanGroups entfernt leere Gruppen. Manche Programme (etwa Open-Xchange bei IONOS) schreiben
// für "keine Gruppe" wörtlich CATEGORIES:[]; das ist kein Gruppenname. Die vCard selbst bleibt
// dabei unverändert.
func cleanGroups(all []string) []string {
	out := make([]string, 0, len(all))
	for _, g := range all {
		if g = strings.TrimSpace(g); g != "" && g != "[]" {
			out = append(out, g)
		}
	}
	return out
}

// sortedGroups liefert die Gruppen ohne Doppel, sortiert ohne Groß/Klein.
func sortedGroups(all []string) []string {
	seen := map[string]string{}
	for _, g := range cleanGroups(all) {
		if g != "" {
			if _, ok := seen[strings.ToLower(g)]; !ok {
				seen[strings.ToLower(g)] = g
			}
		}
	}
	out := make([]string, 0, len(seen))
	for _, g := range seen {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}
