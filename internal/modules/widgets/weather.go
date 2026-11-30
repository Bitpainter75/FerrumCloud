package widgets

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Bitpainter75/FerrumCloud/internal/netguard"
	"github.com/Bitpainter75/FerrumCloud/internal/server"
)

// Wetter von Open-Meteo (Daten unter CC BY 4.0, die Kachel nennt die Quelle). Es fragt nur der
// Server, nie der Browser: nur https, nur öffentliche Adressen (netguard, nach der
// Namensauflösung, auch nach Weiterleitungen), ohne Cookies, mit einem User-Agent ohne Angaben
// zu Konto oder Installation. Übertragen werden nur die auf zwei Nachkommastellen gerundeten
// Koordinaten bzw. der Suchbegriff der Ortssuche. Die Vorhersage je gerundetem Ort bleibt 30
// Minuten im Speicher; mehrere Konten mit demselben Ort teilen sie.

const (
	netTimeout    = 10 * time.Second
	maxBody       = 1 << 20
	maxRedirects  = 3
	weatherTTL    = 30 * time.Minute
	maxCacheItems = 500
	forecastDays  = 6
)

type weatherEntry struct {
	data Weather
	at   time.Time
}

// Current ist das Wetter jetzt. Fehlende Werte bleiben null.
type Current struct {
	Time          string   `json:"time"`
	Temperature   *float64 `json:"temperature"`
	Apparent      *float64 `json:"apparent"`
	Code          *int     `json:"code"`
	IsDay         bool     `json:"isDay"`
	Wind          *float64 `json:"wind"`
	WindDir       *float64 `json:"windDir"`
	Precipitation *float64 `json:"precipitation"`
	Humidity      *float64 `json:"humidity"`
}

// Day ist die Vorhersage eines Tages.
type Day struct {
	Date       string   `json:"date"`
	Code       *int     `json:"code"`
	Min        *float64 `json:"min"`
	Max        *float64 `json:"max"`
	PrecipProb *float64 `json:"precipProb"`
}

// Weather ist die Antwort an die Oberfläche.
type Weather struct {
	Place     *Place  `json:"place"`
	Timezone  string  `json:"timezone,omitempty"`
	Current   Current `json:"current"`
	Days      []Day   `json:"days"`
	FetchedAt int64   `json:"fetchedAt"`
}

// round2 rundet auf zwei Nachkommastellen (etwa 1 km); -0 wird 0.
func round2(x float64) float64 {
	r := math.Round(x*100) / 100
	if r == 0 {
		return 0
	}
	return r
}

func coord(x float64) string { return strconv.FormatFloat(round2(x), 'f', 2, 64) }

// newClient baut den Client für den Wetterdienst. tlsConf nur in Tests (Zertifikat des
// httptest-Servers).
func newClient(tlsConf *tls.Config) *http.Client {
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           netguard.DialContext(netTimeout),
		TLSHandshakeTimeout:   netTimeout,
		ResponseHeaderTimeout: netTimeout,
		TLSClientConfig:       tlsConf,
		ForceAttemptHTTP2:     true,
		// Keine wiederverwendeten Verbindungen: jede Verbindung geht durch die Prüfung.
		DisableKeepAlives: true,
	}
	return &http.Client{Transport: transport, Timeout: netTimeout,
		// Ohne Jar: keine Cookies.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" {
				return errors.New("redirect scheme not allowed")
			}
			return nil
		}}
}

func (m *Module) userAgent() string {
	v := m.version
	if v == "" {
		v = "dev"
	}
	return "FerrumCloud/" + v + " ( " + server.SourceURL + " )"
}

var errRemote = errors.New("weather service failed")

// fetchJSON holt eine Adresse des Wetterdienstes und liest die Antwort als JSON.
func (m *Module) fetchJSON(ctx context.Context, base string, q url.Values, v any) error {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "https" {
		return errRemote
	}
	u.RawQuery = q.Encode()
	ctx = netguard.WithPolicy(ctx, netguard.Policy{Loopback: m.testLoopback})
	ctx, cancel := context.WithTimeout(ctx, netTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return errRemote
	}
	req.Header.Set("User-Agent", m.userAgent())
	req.Header.Set("Accept", "application/json")
	res, err := m.client.Do(req)
	if err != nil {
		m.log.Warn("widgets: weather request", "error", err)
		return errRemote
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		m.log.Warn("widgets: weather request", "status", res.StatusCode)
		return errRemote
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil || len(data) > maxBody {
		return errRemote
	}
	if json.Unmarshal(data, v) != nil {
		return errRemote
	}
	return nil
}

type omForecast struct {
	Timezone string `json:"timezone"`
	Current  struct {
		Time          string   `json:"time"`
		Temperature   *float64 `json:"temperature_2m"`
		Apparent      *float64 `json:"apparent_temperature"`
		Code          *int     `json:"weather_code"`
		IsDay         *int     `json:"is_day"`
		Wind          *float64 `json:"wind_speed_10m"`
		WindDir       *float64 `json:"wind_direction_10m"`
		Precipitation *float64 `json:"precipitation"`
		Humidity      *float64 `json:"relative_humidity_2m"`
	} `json:"current"`
	Daily struct {
		Time       []string   `json:"time"`
		Code       []*int     `json:"weather_code"`
		Max        []*float64 `json:"temperature_2m_max"`
		Min        []*float64 `json:"temperature_2m_min"`
		PrecipProb []*float64 `json:"precipitation_probability_max"`
	} `json:"daily"`
}

func at[T any](list []*T, i int) *T {
	if i < len(list) {
		return list[i]
	}
	return nil
}

// forecast liefert die Vorhersage für einen Ort, aus dem Zwischenspeicher, wenn sie jünger als
// 30 Minuten ist.
func (m *Module) forecast(ctx context.Context, lat, lon float64) (Weather, error) {
	key := coord(lat) + "," + coord(lon)
	now := m.now()
	m.mu.Lock()
	if e, ok := m.cache[key]; ok && now.Sub(e.at) < weatherTTL {
		m.mu.Unlock()
		return e.data, nil
	}
	m.mu.Unlock()

	q := url.Values{}
	q.Set("latitude", coord(lat))
	q.Set("longitude", coord(lon))
	q.Set("current", "temperature_2m,apparent_temperature,weather_code,is_day,wind_speed_10m,wind_direction_10m,precipitation,relative_humidity_2m")
	q.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max")
	q.Set("timezone", "auto")
	q.Set("forecast_days", strconv.Itoa(forecastDays))
	var f omForecast
	if err := m.fetchJSON(ctx, m.forecastURL, q, &f); err != nil {
		return Weather{}, err
	}
	w := Weather{Timezone: limitText(f.Timezone, 64), FetchedAt: now.Unix(), Days: []Day{}}
	c := f.Current
	w.Current = Current{Time: limitText(c.Time, 32), Temperature: c.Temperature, Apparent: c.Apparent, Code: c.Code,
		IsDay: c.IsDay == nil || *c.IsDay != 0, Wind: c.Wind, WindDir: c.WindDir, Precipitation: c.Precipitation, Humidity: c.Humidity}
	for i, d := range f.Daily.Time {
		if i >= 16 {
			break
		}
		w.Days = append(w.Days, Day{Date: limitText(d, 16), Code: at(f.Daily.Code, i), Min: at(f.Daily.Min, i),
			Max: at(f.Daily.Max, i), PrecipProb: at(f.Daily.PrecipProb, i)})
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.cache) >= maxCacheItems {
		for k, e := range m.cache {
			if now.Sub(e.at) >= weatherTTL {
				delete(m.cache, k)
			}
		}
		// Immer noch voll: alles verwerfen statt unbegrenzt zu wachsen.
		if len(m.cache) >= maxCacheItems {
			m.cache = map[string]weatherEntry{}
		}
	}
	m.cache[key] = weatherEntry{data: w, at: now}
	return w, nil
}

func limitText(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (m *Module) handleWeather(w http.ResponseWriter, r *http.Request) {
	c, err := m.loadConfig(r.Context(), userOf(r))
	if err != nil {
		m.internal(w, "load config", err)
		return
	}
	if c.Weather == nil {
		writeJSON(w, http.StatusOK, Weather{Days: []Day{}})
		return
	}
	data, err := m.forecast(r.Context(), c.Weather.Lat, c.Weather.Lon)
	if err != nil {
		writeError(w, http.StatusBadGateway, "weather_unavailable")
		return
	}
	data.Place = c.Weather
	writeJSON(w, http.StatusOK, data)
}

type omPlaces struct {
	Results []struct {
		Name        string  `json:"name"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Country     string  `json:"country"`
		CountryCode string  `json:"country_code"`
		Admin1      string  `json:"admin1"`
	} `json:"results"`
}

// placeLanguage: Sprache des Kontos, sonst die der Oberfläche (Abfrage lang), sonst Englisch.
func placeLanguage(accountLang, queryLang string) string {
	for _, l := range []string{accountLang, queryLang} {
		l = strings.ToLower(strings.TrimSpace(l))
		if i := strings.IndexAny(l, "-_"); i > 0 {
			l = l[:i]
		}
		if len(l) == 2 && l[0] >= 'a' && l[0] <= 'z' && l[1] >= 'a' && l[1] <= 'z' {
			return l
		}
	}
	return "en"
}

func (m *Module) handlePlaces(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	name, ok := cleanText(r.URL.Query().Get("q"), 100)
	if !ok {
		writeError(w, http.StatusBadRequest, "bad_request")
		return
	}
	if len([]rune(name)) < 2 {
		writeJSON(w, http.StatusOK, []Place{})
		return
	}
	q := url.Values{}
	q.Set("name", name)
	q.Set("count", "8")
	q.Set("language", placeLanguage(u.Language, r.URL.Query().Get("lang")))
	q.Set("format", "json")
	var res omPlaces
	if err := m.fetchJSON(r.Context(), m.geocodeURL, q, &res); err != nil {
		writeError(w, http.StatusBadGateway, "weather_unavailable")
		return
	}
	out := []Place{}
	for _, p := range res.Results {
		pl := Place{Name: p.Name, Admin: p.Admin1, Country: p.Country, Lat: p.Latitude, Lon: p.Longitude}
		c := Config{Weather: &pl}
		if normalizeConfig(&c) != nil {
			continue
		}
		out = append(out, *c.Weather)
		if len(out) >= 8 {
			break
		}
	}
	writeJSON(w, http.StatusOK, out)
}
