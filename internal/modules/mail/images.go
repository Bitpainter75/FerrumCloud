package mail

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/netguard"
)

// Bilder aus dem Netz lädt der Server, nicht der Browser, und bettet sie als data-Adressen in
// die Mail ein. So erfährt der Absender weder die Adresse noch das Gerät des Lesers und kann
// keine Zähl-Pixel je Gerät auswerten; die Mail im Browser lädt selbst nie etwas aus dem Netz
// (Inhaltsrichtlinie der Seite und des Rahmens). Nur öffentliche Adressen (netguard), nur
// http und https, kein SVG.
const (
	maxRemoteImages     = 60
	maxRemoteImageBytes = 5 << 20
	maxRemoteTotal      = 20 << 20
	remoteImageTimeout  = 8 * time.Second
	remoteParallel      = 4
)

var remoteImageTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true, "image/bmp": true}

type imageFetcher struct {
	client *http.Client
	policy netguard.Policy // in Tests mit Loopback
}

func newImageFetcher() *imageFetcher {
	tr := &http.Transport{
		Proxy:                  nil,
		DialContext:            netguard.DialContext(remoteImageTimeout),
		TLSHandshakeTimeout:    remoteImageTimeout,
		ResponseHeaderTimeout:  remoteImageTimeout,
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: 64 << 10,
	}
	return &imageFetcher{client: &http.Client{
		Transport: tr,
		Timeout:   remoteImageTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "http" && req.URL.Scheme != "https" {
				return errors.New("redirect scheme not allowed")
			}
			return nil
		},
	}}
}

// fetchAll lädt die Bilder (höchstens maxRemoteImages, zusammen maxRemoteTotal) und liefert
// Adresse auf data-Adresse; was nicht geht, fehlt einfach.
func (f *imageFetcher) fetchAll(ctx context.Context, urls []string) map[string]string {
	out := map[string]string{}
	if len(urls) > maxRemoteImages {
		urls = urls[:maxRemoteImages]
	}
	ctx = netguard.WithPolicy(ctx, f.policy)
	var mu sync.Mutex
	total := 0
	sem := make(chan struct{}, remoteParallel)
	var wg sync.WaitGroup
	for _, u := range urls {
		wg.Add(1)
		sem <- struct{}{}
		go func(u string) {
			defer wg.Done()
			defer func() { <-sem }()
			data, ct, err := f.fetch(ctx, u)
			if err != nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if total+len(data) > maxRemoteTotal {
				return
			}
			total += len(data)
			out[u] = "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(data)
		}(u)
	}
	wg.Wait()
	return out
}

func (f *imageFetcher) fetch(ctx context.Context, u string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "FerrumCloud-Mail")
	req.Header.Set("Accept", "image/*")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", errors.New("status " + resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxRemoteImageBytes+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) > maxRemoteImageBytes {
		return nil, "", errors.New("image too large")
	}
	// Typ nur nach den Bytes, nie nach der Angabe des Servers (SVG ginge sonst durch).
	ct := http.DetectContentType(data)
	if !remoteImageTypes[ct] {
		return nil, "", errors.New("not an image")
	}
	return data, ct, nil
}
