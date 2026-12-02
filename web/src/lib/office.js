// Office-Editor: Hilfen ohne Oberfläche. Die Editor-Seite liegt unter /office/edit?area&path
// (eigener Einstieg office.html, nur dort ist WebAssembly erlaubt). Allgemein für jede Art; die
// Art bestimmt die Endung, der Editor je Art steht in src/office/.

import { api, ApiError } from './api.js'

// Endung zu Art. Muss zu officeKinds im Server (internal/modules/files/office.go) passen.
const kinds = { xlsx: 'sheet', docx: 'doc' }

// officeKindOf nennt die Art einer Datei ('sheet', 'doc') oder ''.
export function officeKindOf(name) {
  const i = (name || '').lastIndexOf('.')
  if (i <= 0) return ''
  return kinds[name.slice(i + 1).toLowerCase()] || ''
}

// Endung neuer Dateien je Art.
export const officeExt = { sheet: '.xlsx', doc: '.docx' }

// Symbol je Art (Leiste des Editors, Betrachter, Kontextmenü).
export const officeIcon = { sheet: 'table', doc: 'file-text' }

// officePath ist die Adresse der Editor-Seite für eine Datei.
export function officePath(area, path) {
  return `/office/edit?${new URLSearchParams({ area: String(area), path })}`
}

// parseOfficeQuery liest Bereich und Pfad aus der Adresse der Editor-Seite.
export function parseOfficeQuery(search) {
  const q = new URLSearchParams(search || '')
  const area = Number(q.get('area'))
  const path = q.get('path') || ''
  if (!Number.isInteger(area) || area <= 0 || !path || path.split('/').includes('..')) return null
  return { area, path }
}

// withExt hängt die Endung an, wenn sie fehlt (ohne Rücksicht auf Groß und Klein).
export function withExt(name, ext) {
  const n = (name || '').trim()
  if (!n) return ''
  return n.toLowerCase().endsWith(ext) ? n : n + ext
}

// copyName: "Bericht.xlsx" mit Zusatz "Kopie" wird "Bericht (Kopie).xlsx".
export function copyName(name, suffix) {
  const i = name.lastIndexOf('.')
  const base = i > 0 ? name.slice(0, i) : name
  const ext = i > 0 ? name.slice(i) : ''
  return `${base} (${suffix})${ext}`
}

// sheetLocale: Gebietsschema der Tabelle (Dezimalzeichen, Datum, Namen der Funktionen) nach der
// Sprache der Oberfläche.
export function sheetLocale(lang) {
  return lang === 'de' ? 'de' : 'en'
}

// sheetLanguage: Sprache der Oberfläche des Tabelleneditors.
export function sheetLanguage(lang) {
  return lang === 'de' ? 'de-DE' : 'en-US'
}

// reasonKeys: Schlüssel der Gründe aus der Prüfung des Servers, in fester Reihenfolge.
export const reasonKeys = [
  'charts', 'drawings', 'comments', 'tables', 'pivots', 'validation', 'filter', 'protection', 'sparklines',
  'macros', 'externalLinks', 'objects', 'slicers', 'connections', 'other',
  'print', 'tabColor', 'richText', 'properties', 'views',
  // Textdokumente
  'endnotes', 'chunks', 'subdocs', 'docProtection', 'shapes', 'effects', 'math',
]

// sortReasons ordnet Gründe nach reasonKeys; unbekannte ans Ende.
export function sortReasons(list) {
  const rank = (k) => {
    const i = reasonKeys.indexOf(k)
    return i < 0 ? reasonKeys.length : i
  }
  return [...(list || [])].sort((a, b) => rank(a) - rank(b))
}

// editState: wie der Editor eine Datei öffnet.
//   'unavailable': der Editor für diese Art fehlt auf dem Server
//   'readonly':    kein Schreibrecht
//   'protected':   Inhalt, den das Speichern zerstören würde; nur lesen, bearbeiten als Kopie
//   'edit':        bearbeiten (losses nennt, was am Rand verloren geht)
export function editState(info) {
  if (!info?.available) return 'unavailable'
  if (info.blockers?.length) return 'protected'
  if (!info.canWrite) return 'readonly'
  return 'edit'
}

// themeVariables übernimmt Akzent und Schrift der App in den Tabelleneditor (Werte der
// CSS-Variablen, über get gelesen). Die Tabelle selbst bleibt immer hell wie Papier: Dateien
// tragen fast immer schwarze Schrift als feste Farbe, auf dunklem Grund wäre sie unlesbar.
export function themeVariables(get) {
  const v = (name, fallback) => (get(name) || '').trim() || fallback
  const accent = v('--accent', '#f08a1a')
  return {
    '--typography-font-family': v('--font-sans', 'sans-serif'),
    '--palette-primary-main': accent,
    '--palette-primary-dark': accent,
    '--palette-sheet-outline-color': accent,
    // Die Fläche der Auswahl zeichnet der Editor auf eine Leinwand: Hex mit Deckkraft.
    ...(/^#[0-9a-f]{6}$/i.test(accent) ? { '--palette-sheet-outline-background-color': accent + '26' } : {}),
    '--palette-sheet-header-selected-color': accent,
  }
}

// --- Aufrufe ---

export function officeInfo(area, path) {
  return api('GET', `/m/files/office/info?${new URLSearchParams({ area: String(area), path })}`)
}

// officeTools fragt einmal je Seitenaufruf, welche Editoren der Server anbietet ({sheet, doc}).
let toolsPromise = null
export function officeTools() {
  if (!toolsPromise) toolsPromise = api('GET', '/m/files/office/tools').catch(() => ({ sheet: false, doc: false }))
  return toolsPromise
}

// openOffice öffnet den Editor. Eigene Seite (eigener Einstieg), also ein echter Seitenwechsel.
export function openOffice(area, path) {
  location.assign(officePath(area, path))
}

// newOffice legt eine leere Datei an (Art nach der Endung); lang bestimmt bei Textdokumenten
// Sprache und Papierformat.
export function newOffice(area, dir, name, lang = '') {
  return api('POST', '/m/files/office/new', lang ? { area, dir, name, lang } : { area, dir, name })
}

async function failure(res) {
  let data = null
  try {
    data = await res.json()
  } catch {
    data = null
  }
  const code = (data && data.error) || ([502, 503, 504].includes(res.status) ? 'server_unreachable' : '')
  const err = new ApiError(res.status, code)
  err.data = data
  if (data?.etag) err.etag = data.etag
  return err
}

// loadSheet holt eine Tabelle im internen Format des Editors samt etag der Datei.
export async function loadSheet(area, path, locale, fetchImpl = globalThis.fetch) {
  const q = new URLSearchParams({ area: String(area), path, locale })
  let res
  try {
    res = await fetchImpl(`/api/m/files/office/sheet?${q}`, { credentials: 'same-origin' })
  } catch {
    throw new ApiError(0, 'server_unreachable')
  }
  if (!res.ok) throw await failure(res)
  const etag = (res.headers.get('ETag') || '').replace(/^"|"$/g, '')
  return { bytes: new Uint8Array(await res.arrayBuffer()), etag }
}

// loadOfficeFile holt eine Datei, die der Editor selbst liest (Textdokumente), samt etag.
export async function loadOfficeFile(area, path, fetchImpl = globalThis.fetch) {
  const q = new URLSearchParams({ area: String(area), path })
  let res
  try {
    res = await fetchImpl(`/api/m/files/office/file?${q}`, { credentials: 'same-origin' })
  } catch {
    throw new ApiError(0, 'server_unreachable')
  }
  if (!res.ok) throw await failure(res)
  const etag = (res.headers.get('ETag') || '').replace(/^"|"$/g, '')
  return { bytes: new Uint8Array(await res.arrayBuffer()), etag }
}

// docToolbarIds: Einträge der Werkzeugleiste des Textdokument-Editors, deren Beschriftung aus den
// Sprachdateien kommt (office.doc.tb.<id>).
export const docToolbarIds = [
  'bold', 'italic', 'underline', 'strikethrough', 'fontFamily', 'fontSize', 'color', 'highlight', 'search', 'link',
  'image', 'tableOfContents', 'table', 'tableActions', 'addRowBefore', 'addRowAfter', 'addColumnBefore',
  'addColumnAfter', 'deleteRow', 'deleteColumn', 'deleteTable', 'removeBorders', 'mergeCells', 'splitCell',
  'fixTables', 'textAlign', 'bulletList', 'numberedList', 'indentLeft', 'indentRight', 'directionLtr',
  'directionRtl', 'zoom', 'undo', 'redo', 'trackChanges', 'trackChangesAccept', 'trackChangesReject',
  'trackChangesOriginal', 'trackChangesFinal', 'clearFormatting', 'copyFormat', 'lineHeight', 'formatText',
  'ruler', 'formattingMarks', 'pageBreak', 'documentEditingMode', 'documentSuggestingMode',
  'documentViewingMode', 'documentEditingModeDescription', 'documentSuggestingModeDescription',
  'documentViewingModeDescription', 'linkedStyles', 'ai',
]

// docToolbarTexts baut die Beschriftungen der Werkzeugleiste in der Sprache der Oberfläche.
export function docToolbarTexts(t) {
  return Object.fromEntries(docToolbarIds.map((id) => [id, t('office.doc.tb.' + id)]))
}

// saveOffice speichert: body sind die Bytes, format 'ironcalc' (Tabellen) oder 'raw'. mode
// 'replace' braucht etag (sonst 409 mit err.etag), 'copy' legt name neben der Datei an.
export async function saveOffice(area, path, { body, format, etag = '', mode = 'replace', name = '' }, fetchImpl = globalThis.fetch) {
  const q = new URLSearchParams({ area: String(area), path, format, mode })
  if (mode === 'replace') q.set('etag', etag)
  if (name) q.set('name', name)
  let res
  try {
    res = await fetchImpl(`/api/m/files/office/save?${q}`, {
      method: 'PUT',
      credentials: 'same-origin',
      headers: { 'X-FerrumNix': '1', 'Content-Type': 'application/octet-stream' },
      body,
    })
  } catch {
    throw new ApiError(0, 'server_unreachable')
  }
  if (!res.ok) throw await failure(res)
  return res.json()
}
