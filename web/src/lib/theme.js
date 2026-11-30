// Erscheinungsbild: Thema, Akzentfarbe und Akzentstärke wie in FerrumPix. Gespeichert am Konto
// (POST /api/me/settings); der Browser merkt sich den letzten Stand zusätzlich, damit beim Laden
// nichts in den falschen Farben aufblitzt. Der Speicher des Browsers kann fehlen oder gesperrt
// sein; dann gilt die Vorgabe.

const KEY = 'fnx-appearance'
const OLD_THEME_KEY = 'fnx-theme'

export const themes = ['dark', 'light', 'gray-dark', 'gray-light', 'blue-gray']

// Die neun Akzentfarben aus FerrumPix, die erste ist die Vorgabe.
export const accentColors = ['#F08A1A', '#E74C3C', '#F03B88', '#8B5CF6', '#3B82F6', '#0891B2', '#0F766E', '#22C55E', '#FACC15']
export const accentStrengths = [100, 75, 50, 25, 0]
export const defaultAccent = accentColors[0]

// Farbe der Browserleiste je Thema (Bg.Root aus FerrumPix).
const themeColor = { dark: '#0b0e11', light: '#fcfcfc', 'gray-dark': '#1b1f20', 'gray-light': '#33383b', 'blue-gray': '#161920' }

export function normalizeTheme(v) {
  return themes.includes(v) ? v : 'dark'
}

export function normalizeAccent(v) {
  const up = String(v || '').toUpperCase()
  return accentColors.includes(up) ? up : ''
}

export function normalizeStrength(v) {
  const n = Number(v)
  return accentStrengths.includes(n) ? n : 100
}

function parseHex(hex) {
  const h = hex.replace('#', '')
  return [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16))
}

function toHex(rgb) {
  return '#' + rgb.map((c) => Math.round(Math.max(0, Math.min(255, c))).toString(16).padStart(2, '0')).join('').toUpperCase()
}

// withStrength mischt die Farbe mit einem Grau derselben Helligkeit, genau wie
// WithAccentStrength in FerrumPix: 100 ist die Farbe selbst, 0 das Grau.
export function withStrength(hex, strength) {
  const amount = Math.max(0, Math.min(100, strength)) / 100
  const [r, g, b] = parseHex(hex)
  if (amount >= 1) return toHex([r, g, b])
  const lum = Math.round(0.299 * r + 0.587 * g + 0.114 * b)
  return toHex([r, g, b].map((c) => lum + (c - lum) * amount))
}

// textOnAccent wählt dunkle oder helle Schrift auf der Akzentfarbe, je nachdem was besser lesbar ist.
export function textOnAccent(hex) {
  const [r, g, b] = parseHex(hex)
  const lum = (0.299 * r + 0.587 * g + 0.114 * b) / 255
  return lum > 0.55 ? '#0B0E11' : '#FFFFFF'
}

// stored liest den zuletzt angewendeten Stand aus dem Browser; ein älterer Stand mit nur dem
// Thema wird übernommen.
export function storedAppearance() {
  try {
    const raw = localStorage.getItem(KEY)
    if (raw) {
      const v = JSON.parse(raw)
      return { theme: normalizeTheme(v.theme), accent: normalizeAccent(v.accent), strength: normalizeStrength(v.strength) }
    }
    return { theme: normalizeTheme(localStorage.getItem(OLD_THEME_KEY)), accent: '', strength: 100 }
  } catch {
    return { theme: 'dark', accent: '', strength: 100 }
  }
}

// applyAppearance setzt Thema und Akzent sofort. Ohne eigene Akzentfarbe und bei voller Stärke
// gelten die Farben aus theme.css (dort hat das helle Thema ein etwas dunkleres Orange).
export function applyAppearance({ theme, accent, strength }) {
  theme = normalizeTheme(theme)
  accent = normalizeAccent(accent)
  strength = normalizeStrength(strength)
  const root = document.documentElement
  root.dataset.theme = theme
  if (!accent && strength === 100) {
    for (const v of ['--accent', '--accent-soft', '--accent-text']) root.style.removeProperty(v)
  } else {
    const color = withStrength(accent || defaultAccent, strength)
    const [r, g, b] = parseHex(color)
    root.style.setProperty('--accent', color)
    root.style.setProperty('--accent-soft', `rgb(${r} ${g} ${b} / 0.16)`)
    root.style.setProperty('--accent-text', textOnAccent(color))
  }
  const meta = document.querySelector('meta[name="theme-color"]')
  if (meta) meta.setAttribute('content', themeColor[theme])
  try {
    localStorage.setItem(KEY, JSON.stringify({ theme, accent, strength }))
  } catch {
    // Ohne Speicher gilt die Wahl nur bis zum Neuladen.
  }
}

// appearanceOf liest das Erscheinungsbild aus dem Konto (GET /api/me); leere Angaben heißen:
// Vorgabe der Installation (Standard-Erscheinungsbild und Standard-Akzentfarbe aus den
// Einstellungen, ab Werk dunkel mit Orange).
export function appearanceOf(me, fallbackTheme = 'dark', fallbackAccent = '') {
  return {
    theme: me?.theme || fallbackTheme,
    accent: me?.accent || normalizeAccent(fallbackAccent),
    strength: me?.accentStrength ?? 100,
  }
}

// Ältere Aufrufer (vor dem Erscheinungsbild am Konto).
export function storedTheme() {
  return storedAppearance().theme
}

export function applyTheme(theme) {
  applyAppearance({ ...storedAppearance(), theme })
}

// Kleine Einstellungen der Oberfläche (Ansicht, Sortierung), je Browser.
export function loadPref(key, fallback) {
  try {
    const v = localStorage.getItem('fnx-' + key)
    return v === null ? fallback : JSON.parse(v)
  } catch {
    return fallback
  }
}

export function savePref(key, value) {
  try {
    localStorage.setItem('fnx-' + key, JSON.stringify(value))
  } catch {
    // ohne Speicher nicht gemerkt
  }
}
