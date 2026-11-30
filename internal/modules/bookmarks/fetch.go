package bookmarks

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/netguard"
)

// Grenzen für den Abruf von Titel und Symbol.
const (
	fetchTimeout  = 8 * time.Second
	maxRedirects  = 5
	maxHTMLBytes  = 1 << 20
	maxIconBytes  = 256 << 10
	maxIconTries  = 3
	userAgent     = "FerrumCloud-Bookmarks"
	acceptHeader  = "text/html,application/xhtml+xml;q=0.9,*/*;q=0.5"
	iconAcceptHdr = "image/png,image/x-icon,image/vnd.microsoft.icon,image/gif,image/jpeg,image/webp;q=0.9,*/*;q=0.1"
)

// pageMeta ist das Ergebnis eines Abrufs.
type pageMeta struct {
	URL         string // nach Weiterleitungen
	Title       string
	Description string
	Icon        []byte
	IconType    string
}

// fetcher holt Seiten mit eigenem Client: keine Cookies, kein Proxy aus der Umgebung, keine
// wiederverwendeten Verbindungen, und jede Verbindung wird nach der Namensauflösung geprüft.
type fetcher struct {
	client       *http.Client
	allowPrivate func() bool
	// allowLoopback ist nur für Tests (httptest lauscht auf 127.0.0.1).
	allowLoopback bool
	sem           chan struct{}
}

// errTargetRefused meldet eine verbotene Zieladresse (gemeinsame Prüfung in netguard).
var errTargetRefused = netguard.ErrRefused

func newFetcher(allowPrivate func() bool) *fetcher {
	f := &fetcher{allowPrivate: allowPrivate, sem: make(chan struct{}, maxParallelFetch)}
	transport := &http.Transport{
		Proxy:                  nil,
		DialContext:            netguard.DialContext(fetchTimeout),
		TLSHandshakeTimeout:    fetchTimeout,
		ResponseHeaderTimeout:  fetchTimeout,
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: 64 << 10,
	}
	f.client = &http.Client{Transport: transport, CheckRedirect: checkRedirect}
	return f
}

// checkRedirect: höchstens fünf Weiterleitungen, nur http und https, keine Zugangsdaten.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return errors.New("too many redirects")
	}
	if (req.URL.Scheme != "http" && req.URL.Scheme != "https") || req.URL.User != nil {
		return errors.New("redirect to unsupported address")
	}
	return nil
}

// acquire wartet auf einen der vier Plätze für Abrufe.
func (f *fetcher) acquire(ctx context.Context) (func(), error) {
	select {
	case f.sem <- struct{}{}:
		return func() { <-f.sem }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (f *fetcher) withPolicy(ctx context.Context) context.Context {
	return netguard.WithPolicy(ctx, netguard.Policy{Private: f.allowPrivate(), Loopback: f.allowLoopback})
}

// fetch holt Titel, Beschreibung und Symbol einer Seite. Ein fehlendes Symbol ist kein Fehler.
func (f *fetcher) fetch(ctx context.Context, rawURL string) (pageMeta, error) {
	release, err := f.acquire(ctx)
	if err != nil {
		return pageMeta{}, err
	}
	defer release()
	ctx = f.withPolicy(ctx)

	meta := pageMeta{URL: rawURL}
	pctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(pctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return meta, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", acceptHeader)
	resp, err := f.client.Do(req)
	if err != nil {
		return meta, err
	}
	defer resp.Body.Close()
	final := resp.Request.URL
	meta.URL = final.String()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return meta, fmt.Errorf("http status %d", resp.StatusCode)
	}

	var head headInfo
	ctype, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	isHTML := ctype == "" || ctype == "text/html" || ctype == "application/xhtml+xml"
	if isHTML {
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxHTMLBytes))
		if err != nil && len(body) == 0 {
			return meta, err
		}
		head = parseHead(body)
		charset := params["charset"]
		if bytes.HasPrefix(body, []byte("\xEF\xBB\xBF")) {
			charset = "utf-8"
		}
		if charset == "" {
			charset = head.charset
		}
		meta.Title = cleanLine(firstNonEmpty(decodeText(head.ogTitle, charset), decodeText(head.title, charset),
			decodeText(head.twitterTitle, charset)), maxTitleLen)
		meta.Description = cleanLine(firstNonEmpty(decodeText(head.ogDescription, charset),
			decodeText(head.description, charset)), maxDescriptionLen)
	}
	resp.Body.Close()

	base := final
	if head.base != "" {
		if b, err := final.Parse(decodeText(head.base, "utf-8")); err == nil && (b.Scheme == "http" || b.Scheme == "https") {
			base = b
		}
	}
	meta.Icon, meta.IconType = f.findIcon(ctx, base, final, head.icons)
	return meta, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// findIcon probiert die Symbole aus dem Kopf der Seite (rel icon vor apple-touch-icon, nie SVG)
// und zuletzt /favicon.ico. Das erste, das ein erlaubtes Bild ist, gewinnt.
func (f *fetcher) findIcon(ctx context.Context, base, page *url.URL, links []iconLink) ([]byte, string) {
	var cands []string
	for _, pass := range []func(iconLink) bool{
		func(l iconLink) bool { return l.hasRel("icon") },
		func(l iconLink) bool { return l.hasRel("apple-touch-icon") || l.hasRel("apple-touch-icon-precomposed") },
	} {
		for _, l := range links {
			if !pass(l) || strings.Contains(strings.ToLower(l.typ), "svg") {
				continue
			}
			href := decodeText(l.href, "utf-8")
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(href)), "data:") {
				if data, typ, ok := decodeDataIcon(href); ok {
					return data, typ
				}
				continue
			}
			u, err := base.Parse(strings.TrimSpace(href))
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
				strings.HasSuffix(strings.ToLower(u.Path), ".svg") {
				continue
			}
			cands = append(cands, u.String())
		}
	}
	if len(cands) > maxIconTries {
		cands = cands[:maxIconTries]
	}
	if fav, err := page.Parse("/favicon.ico"); err == nil {
		cands = append(cands, fav.String())
	}
	seen := map[string]bool{}
	for _, c := range cands {
		if seen[c] {
			continue
		}
		seen[c] = true
		if data, typ, err := f.fetchIcon(ctx, c); err == nil {
			return data, typ
		}
	}
	return nil, ""
}

func (f *fetcher) fetchIcon(ctx context.Context, rawURL string) ([]byte, string, error) {
	ictx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ictx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", iconAcceptHdr)
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, "", fmt.Errorf("http status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxIconBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxIconBytes {
		return nil, "", errors.New("icon too large")
	}
	typ := sniffIcon(data)
	if typ == "" {
		return nil, "", errors.New("unsupported icon type")
	}
	return data, typ, nil
}

// sniffIcon erkennt den Bildtyp an den ersten Bytes. Nur PNG, ICO, GIF, JPEG, WebP; SVG (und
// alles andere) nie, weil es Skripte enthalten kann.
func sniffIcon(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case len(b) >= 6 && bytes.HasPrefix(b, []byte{0, 0, 1, 0}) && (b[4] != 0 || b[5] != 0):
		return "image/x-icon"
	case bytes.HasPrefix(b, []byte("GIF87a")), bytes.HasPrefix(b, []byte("GIF89a")):
		return "image/gif"
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg"
	case len(b) >= 12 && bytes.HasPrefix(b, []byte("RIFF")) && string(b[8:12]) == "WEBP":
		return "image/webp"
	}
	return ""
}

// decodeDataIcon liest ein Symbol aus einer data-Adresse (Kopf der Seite oder ICON im Import).
// Der angegebene Typ zählt nicht, nur die Bytes.
func decodeDataIcon(s string) ([]byte, string, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 5 || !strings.EqualFold(s[:5], "data:") {
		return nil, "", false
	}
	comma := strings.IndexByte(s, ',')
	if comma < 0 || comma > 200 {
		return nil, "", false
	}
	header, payload := strings.ToLower(s[5:comma]), s[comma+1:]
	if len(payload) > maxIconBytes*2 {
		return nil, "", false
	}
	var data []byte
	if strings.HasSuffix(header, ";base64") {
		payload = strings.Map(func(r rune) rune {
			if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
				return -1
			}
			return r
		}, payload)
		var err error
		data, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			data, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(payload, "="))
			if err != nil {
				return nil, "", false
			}
		}
	} else {
		dec, err := url.PathUnescape(payload)
		if err != nil {
			return nil, "", false
		}
		data = []byte(dec)
	}
	if len(data) == 0 || len(data) > maxIconBytes {
		return nil, "", false
	}
	typ := sniffIcon(data)
	if typ == "" {
		return nil, "", false
	}
	return data, typ, true
}
