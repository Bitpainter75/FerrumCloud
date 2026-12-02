// E-Books: Aufrufe der Bibliothek, des Lesestands und der Markierungen sowie Hilfen ohne
// Svelte und ohne Netz (für sich testbar). Angezeigt werden die Bücher mit foliate-js
// (lib/bookreader.js, erst beim Öffnen geladen).
import { api, get } from './api.js'

const base = '/m/files/books'

export const booksPath = '/books'

// Kachelgrößen der Bibliothek: Mindestbreite eines Covers in Pixeln (je Browser gemerkt unter
// fnx-book-tiles). Mittel entspricht der früheren festen Breite.
export const bookTileSizes = { small: 110, medium: 140, large: 190, xlarge: 260 }

export function bookTileWidth(size) {
  return bookTileSizes[size] || bookTileSizes.medium
}

// Endungen, die der Leser öffnet.
export const bookExtensions = ['epub', 'mobi', 'azw3', 'azw', 'cbz', 'fb2']

export function isBookName(name) {
  const i = (name || '').lastIndexOf('.')
  return i > 0 && bookExtensions.includes(name.slice(i + 1).toLowerCase())
}

// Bücher mit Cover-Vorschau (EPUB, CBZ, MOBI, AZW3 und PDF mit der ersten Seite).
export function hasCoverThumb(name) {
  const i = (name || '').lastIndexOf('.')
  const ext = i > 0 ? name.slice(i + 1).toLowerCase() : ''
  return ['epub', 'cbz', 'pdf', 'mobi', 'azw3', 'azw'].includes(ext)
}

// Bücherordner des Kontos (wie die Musikordner).
export const getBookRoots = () => get(`${base}/roots`)
export const putBookRoots = (roots, hidden) =>
  api('PUT', `${base}/roots`, {
    roots: roots.map((r) => ({ area: r.area, path: r.path || '' })),
    ...(hidden ? { hidden } : {}),
  })

// libraryOfflineItem ist der Eintrag für "Offline verfügbar": PDF als gewöhnliche Datei (ohne
// Lesestand), E-Books samt Lesestand und Markierungen.
export function libraryOfflineItem(b) {
  if (b.kind === 'pdf') return { kind: 'file', area: b.areaId, path: b.path, name: b.name, mtime: b.mtime, size: b.size }
  return bookOfflineItem(b.areaId, b.path, b.name, b.mtime, b.size)
}

export function libraryQuery({ q = '', author = '', series = '', status = '', sort = '' } = {}) {
  const p = new URLSearchParams()
  if (q.trim()) p.set('q', q.trim())
  if (author) p.set('author', author)
  if (series) p.set('series', series)
  if (status) p.set('status', status)
  if (sort) p.set('sort', sort)
  const s = p.toString()
  return s ? '?' + s : ''
}

export const getLibrary = (opts) => get(base + libraryQuery(opts))

const fileQuery = (area, path) => new URLSearchParams({ area: String(area), path }).toString()

// bookOfflineItem ist der Eintrag für "Offline verfügbar" (lib/offline.js): die Datei samt
// Lesestand und Markierungen, damit der Leser auch ohne Netz weiß, wo man war.
export function bookOfflineItem(area, path, name, mtime = 0, size = 0) {
  const q = fileQuery(area, path)
  return {
    kind: 'book',
    area,
    path,
    name,
    mtime,
    size,
    extraUrls: [`/api${base}/progress?${q}`, `/api${base}/annotations?${q}`],
  }
}

export const getProgress = (area, path) => get(`${base}/progress?${fileQuery(area, path)}`)
export const saveProgress = (area, path, location, fraction, finished) =>
  api('PUT', `${base}/progress`, { area, path, location, fraction, ...(finished === undefined ? {} : { finished }) })

export const getAnnotations = (area, path) => get(`${base}/annotations?${fileQuery(area, path)}`)
export const createAnnotation = (area, path, a) => api('POST', `${base}/annotations`, { area, path, ...a })
export const updateAnnotation = (id, fields) => api('PUT', `${base}/annotations/${id}`, fields)
export const deleteAnnotation = (id) => api('DELETE', `${base}/annotations/${id}`)

// Farben der Markierungen mit ihrem Farbwert (halbdurchsichtig über dem Text).
export const highlightColors = [
  { id: 'yellow', value: '#facc15' },
  { id: 'green', value: '#22c55e' },
  { id: 'blue', value: '#3b82f6' },
  { id: 'pink', value: '#f03b88' },
  { id: 'orange', value: '#f08a1a' },
]

export function colorValue(id) {
  return (highlightColors.find((c) => c.id === id) || highlightColors[0]).value
}

// percent macht aus einem Anteil 0..1 eine ganze Prozentzahl.
export function percent(fraction) {
  const n = Number(fraction)
  if (!Number.isFinite(n) || n <= 0) return 0
  return Math.min(100, Math.round(n * 100))
}

// shouldOfferResume: lohnt "Weiterlesen bei ..."? Nur mit Stelle und nicht am Anfang oder Ende.
export function shouldOfferResume(progress) {
  if (!progress || !progress.location) return false
  return progress.fraction > 0.01 && !progress.finished
}

// throttle ruft fn höchstens alle ms Millisekunden auf, mit dem letzten Stand; flush schickt
// einen noch offenen Aufruf sofort (etwa beim Schließen des Lesers).
export function throttle(fn, ms) {
  let timer = null
  let pending = null
  let last = 0
  const run = () => {
    timer = null
    last = Date.now()
    const args = pending
    pending = null
    if (args) fn(...args)
  }
  const wrapped = (...args) => {
    pending = args
    if (timer) return
    const wait = Math.max(0, ms - (Date.now() - last))
    timer = setTimeout(run, wait)
  }
  wrapped.flush = () => {
    if (timer) clearTimeout(timer)
    if (pending) run()
  }
  wrapped.cancel = () => {
    if (timer) clearTimeout(timer)
    timer = null
    pending = null
  }
  return wrapped
}

// Einstellungen des Lesers, je Browser gemerkt.
export const readerDefaults = {
  theme: 'light', // light (Vorgabe: helles Papier, dunkle Schrift), auto (wie die App), dark, sepia
  font: 'book', // book (wie im Buch), serif, sans
  size: 100, // Prozent
  lineHeight: 1.5,
  margin: 'normal', // narrow, normal, wide
  flow: 'paginated', // paginated, scrolled
}

const sizes = [80, 90, 100, 110, 120, 135, 150, 175, 200]

export function normalizeReaderSettings(s) {
  const out = { ...readerDefaults }
  if (!s || typeof s !== 'object') return out
  if (['auto', 'light', 'dark', 'sepia'].includes(s.theme)) out.theme = s.theme
  if (['book', 'serif', 'sans'].includes(s.font)) out.font = s.font
  if (sizes.includes(Number(s.size))) out.size = Number(s.size)
  const lh = Number(s.lineHeight)
  if (Number.isFinite(lh) && lh >= 1 && lh <= 2.2) out.lineHeight = Math.round(lh * 10) / 10
  if (['narrow', 'normal', 'wide'].includes(s.margin)) out.margin = s.margin
  if (['paginated', 'scrolled'].includes(s.flow)) out.flow = s.flow
  return out
}

// stepSize geht eine Stufe größer (+1) oder kleiner (-1).
export function stepSize(size, dir) {
  const i = sizes.indexOf(Number(size))
  const j = Math.min(sizes.length - 1, Math.max(0, (i < 0 ? sizes.indexOf(100) : i) + dir))
  return sizes[j]
}

export const marginWidth = { narrow: 1100, normal: 760, wide: 620 }

// themeColors liefert Text und Hintergrund der Buchseiten; auto folgt dem Thema der App.
export function themeColors(theme, appDark) {
  switch (theme) {
    case 'light':
      return { fg: '#1b1f23', bg: '#ffffff', link: '#1d4ed8' }
    case 'dark':
      return { fg: '#e7ecf0', bg: '#121518', link: '#93c5fd' }
    case 'sepia':
      return { fg: '#433422', bg: '#f4ecd8', link: '#7c4a10' }
    default:
      return appDark ? themeColors('dark') : themeColors('light')
  }
}

// bookCSS sind die Stile, die der Leser in die Buchseiten legt.
export function bookCSS(settings, appDark) {
  const s = normalizeReaderSettings(settings)
  const c = themeColors(s.theme, appDark)
  const family = s.font === 'serif' ? 'Georgia, "Times New Roman", serif' : s.font === 'sans' ? 'system-ui, sans-serif' : ''
  return `
    html { color-scheme: ${c.bg === '#ffffff' || c.bg === '#f4ecd8' ? 'light' : 'dark'}; }
    html, body { color: ${c.fg} !important; background: ${c.bg} !important; }
    body { font-size: ${s.size}% !important; ${family ? `font-family: ${family} !important;` : ''} }
    p, li, blockquote, dd { line-height: ${s.lineHeight} !important; }
    a:link, a:visited { color: ${c.link} !important; }
    pre { white-space: pre-wrap !important; }
    img, svg { max-width: 100%; height: auto; }
  `
}

// tocFlat macht aus dem verschachtelten Inhaltsverzeichnis von foliate-js eine flache Liste mit
// Ebene, für die Anzeige als eingerückte Liste.
export function tocFlat(toc, level = 0, out = []) {
  for (const item of toc || []) {
    out.push({ label: (item.label || '').trim(), href: item.href, level })
    if (item.subitems?.length) tocFlat(item.subitems, level + 1, out)
  }
  return out
}

// formatAuthors macht aus den Angaben von foliate-js (Text, Objekt mit Sprachen, Liste) Text.
export function formatContributor(x) {
  if (!x) return ''
  if (typeof x === 'string') return x
  if (Array.isArray(x)) return x.map(formatContributor).filter(Boolean).join(', ')
  if (typeof x.name !== 'undefined') return formatContributor(x.name)
  const keys = Object.keys(x)
  return keys.length ? String(x[keys[0]]) : ''
}

// Gefährliche Teile in Buchseiten: Elemente, die Code ausführen oder fremde Inhalte einbetten,
// und Attribute mit Ereignissen oder javascript:-Adressen. Die Inhaltsrichtlinie der App
// blockiert Skripte ohnehin; das hier ist die zweite Sicherung.
export const dangerousElements = ['script', 'iframe', 'frame', 'frameset', 'object', 'embed', 'applet', 'form', 'base', 'meta']

export function isDangerousAttribute(name, value) {
  const n = (name || '').toLowerCase()
  if (n.startsWith('on')) return true
  if (n === 'http-equiv') return true
  if (['href', 'src', 'xlink:href', 'action', 'formaction', 'data'].includes(n)) {
    const v = (value || '').replace(/[\u0000- ]/g, '').toLowerCase()
    if (v.startsWith('javascript:') || v.startsWith('vbscript:') || v.startsWith('data:text/html')) return true
  }
  return false
}

// wheelStep sammelt Bewegungen des Mausrads (auch kleine Schritte vom Touchpad) und meldet
// höchstens alle pause Millisekunden einen Seitenwechsel: 1 vor, -1 zurück, sonst 0. state ist
// ein Objekt, das der Aufrufer hält ({} zu Beginn). deltaMode 1 (Zeilen) und 2 (Seiten) werden
// in Punkte umgerechnet.
export function wheelStep(state, e, now, { threshold = 40, pause = 450 } = {}) {
  const scale = e.deltaMode === 1 ? 16 : e.deltaMode === 2 ? 400 : 1
  const dx = (e.deltaX || 0) * scale
  const dy = (e.deltaY || 0) * scale
  const d = Math.abs(dy) >= Math.abs(dx) ? dy : dx
  if (now - (state.last ?? -Infinity) < pause) {
    state.sum = 0
    return 0
  }
  if (now - (state.at ?? -Infinity) > 250) state.sum = 0
  state.at = now
  state.sum = (state.sum || 0) + d
  if (Math.abs(state.sum) < threshold) return 0
  const dir = Math.sign(state.sum)
  state.sum = 0
  state.last = now
  return dir
}
