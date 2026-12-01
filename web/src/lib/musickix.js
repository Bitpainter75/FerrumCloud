// Tags und Konvertieren wie in FerrumKix (Patricks Desktop-Player): Einstellungen je Konto,
// Vorbelegung und Felder des Tag-Editors (TagEditorPanel), Tracknummern mit Nullen, Album Artist
// und Album-Sortierung folgen anderen Feldern, Genre-Vorgaben mit Vervollständigung, Dateinamen
// nach Muster (TagWriteService.BuildFileName), Zeilen des Konverters (ConverterPanel), Cover aus
// gezogenen Bildern, Auswahl in Titellisten.
import { get, api } from './api.js'
import { t } from './i18n.js'

const base = '/m/music'

export const getTagPrefs = () => get(`${base}/tagprefs`)
export const putTagPrefs = (prefs) => api('PUT', `${base}/tagprefs`, prefs)
export const coverFromUrl = (url) => api('POST', `${base}/tagcover/url`, { url })
export const convertCheck = (body) => api('POST', `${base}/convert/check`, body)
export const coverOriginalUrl = (area, dir) => `/api${base}/cover?${new URLSearchParams({ area: String(area), dir: dir || '', size: 'orig' })}`

// Vorgaben wie in FerrumKix (AppSettingsService); der Server liefert dieselben.
export const defaultTagPrefs = {
  coverSize: 800,
  coverQuality: 95,
  namePattern: '%artist% - %track% - %title%',
  albumArtistFollows: true,
  albumSortFollows: true,
  removeOther: true,
  padTrack: true,
  genres: [],
  convFormat: 'mp3',
  convBitrate: 192,
  convVbr: false,
  convMode: 'single',
  convPattern: '%track% - %artist% - %title%',
  convPadTrack: true,
}

export const convBitrates = [128, 192, 256, 320]
export const convFormats = ['mp3', 'flac', 'ogg']
export const convModes = ['single', 'all', 'folder']
export const convertExt = { mp3: '.mp3', flac: '.flac', ogg: '.ogg' }
export const kixPlaceholders = ['artist', 'albumartist', 'album', 'title', 'track', 'totaltracks', 'disc', 'year', 'genre']

// Der erfundene Titel, an dem die Einstellungen ein Muster vorführen (wie FerrumKix).
export const sampleTagValues = { artist: 'Pink Floyd', albumArtist: 'Pink Floyd', album: 'The Dark Side of the Moon', title: 'Money', genre: 'Rock', year: 1973, track: 6, total: 10, disc: 1 }

// formatTrackNo setzt die Nummer wie FerrumKix: mit Auffüllen mindestens zwei Stellen, sonst so
// viele, wie die Titelzahl hat (01 bei 10 Titeln, 001 bei 100).
export function formatTrackNo(n, total = 0, pad = true) {
  n = parseInt(n, 10)
  if (!(n > 0)) return ''
  if (!pad) return String(n)
  const digits = Math.max(2, String(Math.max(total || 0, n)).length)
  return String(n).padStart(digits, '0')
}

// yearOf liest die Jahreszahl aus einem Datum ("1973-03-01" ergibt 1973, sonst 0).
export function yearOf(date) {
  const m = String(date || '').match(/\d{4}/)
  return m ? Number(m[0]) : 0
}

// fileNameOf und folderNameOf: Name einer Datei und ihres Ordners aus dem Pfad.
export const fileNameOf = (p) => String(p || '').split('/').pop()
export const folderNameOf = (p) => String(p || '').split('/').slice(-2, -1)[0] || ''
const stem = (name) => String(name || '').replace(/\.[^.]+$/, '')

// suggested: was in der Datei steht, sonst der Vorschlag (ein Feld nur aus Leerzeichen gilt
// als leer).
const suggested = (value, suggestion) => (String(value || '').trim() ? value : suggestion)

// tagEditorForm baut den Inhalt des Tag-Editors wie Fill in FerrumKix. Fehlt irgendwo die
// Tracknummer, wird nach dem Dateinamen sortiert und durchgezählt. Die Felder der ganzen Auswahl
// kommen aus dem ersten Titel; Artist und Album schlägt der Ordnername vor, den Titel der
// Dateiname. Tragen die Titel verschiedene Discnummern, bleibt das Feld leer (discMixed).
export function tagEditorForm(tracks, prefs = defaultTagPrefs) {
  const list = [...(tracks || [])]
  if (list.some((x) => !(x.track > 0))) list.sort((a, b) => fileNameOf(a.path).localeCompare(fileNameOf(b.path), undefined, { sensitivity: 'base' }))
  const first = list[0]
  if (!first) return null
  const folder = folderNameOf(first.path)
  const discMixed = new Set(list.map((x) => Math.max(0, x.disc || 0))).size > 1
  const form = {
    tracks: list,
    artist: suggested(first.artist, folder),
    albumArtist: first.albumArtist || '',
    album: suggested(first.album, folder),
    year: first.year > 0 ? String(first.year) : '',
    genre: first.genre || '',
    albumSort: first.albumSort || '',
    disc: discMixed || !(first.disc > 0) ? '' : String(first.disc),
    discMixed,
    rows: list.map((x, i) => ({
      area: x.area,
      path: x.path,
      title: suggested(x.title, stem(fileNameOf(x.path))),
      number: numberText(x.track > 0 ? x.track : i + 1, list.length, prefs),
    })),
  }
  applyFollowUps(form, prefs)
  return form
}

// numberText: die Nummer so, wie sie im Tag steht (mit den Nullen der Einstellung).
export function numberText(n, total, prefs = defaultTagPrefs) {
  return Number(n) === 0 ? '' : formatTrackNo(n, total, prefs.padTrack)
}

// applyFollowUps überträgt die Werte, die laut Einstellungen einem anderen Feld folgen: Album
// Artist bekommt den Artist, die Album-Sortierung das Jahr (nur mit Jahr; ohne bleibt sie, wie
// sie ist).
export function applyFollowUps(form, prefs) {
  if (prefs?.albumArtistFollows) form.albumArtist = form.artist
  if (prefs?.albumSortFollows) {
    const y = parseInt(form.year, 10)
    if (y > 0) form.albumSort = String(y)
  }
}

// tagApplyBody baut den Körper für "Änderungen übernehmen" wie OnSaveClick in FerrumKix.
export function tagApplyBody(form, prefs, coverToken = '') {
  const int = (v) => {
    const n = parseInt(String(v || '').trim(), 10)
    return n > 0 ? n : 0
  }
  const year = int(form.year)
  const body = {
    album: {
      artist: form.artist || '',
      albumArtist: prefs?.albumArtistFollows ? form.artist || '' : form.albumArtist || '',
      album: form.album || '',
      year,
      genre: form.genre || '',
      albumSort: prefs?.albumSortFollows && year > 0 ? String(year) : form.albumSort || '',
      disc: int(form.disc),
      keepDisc: !!form.discMixed && !String(form.disc || '').trim(),
    },
    tracks: form.rows.map((r) => ({ area: r.area, path: r.path, title: r.title || '', track: int(r.number) })),
  }
  if (coverToken) body.cover = { token: coverToken }
  return body
}

// completeGenre ergänzt das Getippte aus den Vorgaben (erste, die damit beginnt, ohne Groß/Klein);
// der getippte Teil bleibt, wie er ist. Ohne Treffer null.
export function completeGenre(typed, genres = []) {
  if (!typed) return null
  const low = typed.toLocaleLowerCase()
  const hit = genres.find((g) => g.length > typed.length && g.toLocaleLowerCase().startsWith(low))
  return hit ? typed + hit.slice(typed.length) : null
}

// genresText und parseGenres: eine Vorgabe je Zeile, ohne Leerzeilen und Doppelte.
export const genresText = (list) => (list || []).join('\n')
export function parseGenres(text) {
  const seen = new Set()
  const out = []
  for (const line of String(text || '').split(/\r?\n/)) {
    const g = line.trim()
    const k = g.toLocaleLowerCase()
    if (!g || seen.has(k)) continue
    seen.add(k)
    out.push(g)
  }
  return out
}

// kixFileName setzt einen Dateinamen (ohne Endung) aus einem Muster wie BuildFileName in
// FerrumKix (und wie der Server): Platzhalter ohne Groß/Klein, fehlende Zahlen leer, unzulässige
// Zeichen zu Leerzeichen, doppelte Leerzeichen zusammen, einmal Trenner am Rand weg. values:
// {artist, albumArtist, album, title, genre, track, total, disc, year}.
export function kixFileName(pattern, values, pad = true) {
  const v = values || {}
  const num = (n) => (parseInt(n, 10) > 0 ? String(parseInt(n, 10)) : '')
  const vals = {
    artist: v.artist || '',
    albumartist: v.albumArtist || '',
    album: v.album || '',
    title: v.title || '',
    genre: String(v.genre || '').replace(/\/\//g, ' ').replace(/\//g, ' ').trim(),
    track: formatTrackNo(v.track, v.total, pad),
    totaltracks: num(v.total),
    disc: num(v.disc),
    year: num(v.year),
  }
  let text = String(pattern || '').replace(/\$num\(\s*([^,()]*?)\s*,\s*\d{1,2}\s*\)/gi, '$1')
  for (const k of kixPlaceholders) text = text.replace(new RegExp('%' + k + '%', 'gi'), () => vals[k].trim())
  text = text.replace(/[\u0000-\u001f\u007f/\\:*?"<>|]/g, ' ')
  while (text.includes('  ')) text = text.replaceAll('  ', ' ')
  return text.trim().replace(/^[-_.]+|[-_.]+$/g, '').trim()
}

// patternPreview: "Beispiel" unter einem Muster in den Einstellungen (mit Endung).
export function patternPreview(pattern, fallback, pad, ext) {
  const p = String(pattern || '').trim() || fallback
  return kixFileName(p, sampleTagValues, pad) + ext
}

// --- Konverter ---

// formatText ist die zweite Zeile einer Titelzeile wie FormatText in FerrumKix:
// "MP3 :: 44 kHz, 320 kbps, 13,32 MB".
export function formatText(tr, lang = 'de') {
  const parts = []
  if (tr.sampleRate > 0) parts.push(Math.round(tr.sampleRate / 1000) + ' kHz')
  if (tr.bitrate > 0) parts.push(Math.round(tr.bitrate / 1000) + ' kbps')
  if (tr.size > 0) parts.push(fileSizeText(tr.size, lang))
  const ext = (fileNameOf(tr.path).match(/\.([^.]+)$/) || [])[1] || ''
  const codec = tr.codec || ext.toUpperCase()
  if (!codec) return parts.join(', ')
  if (!parts.length) return codec
  return codec + ' :: ' + parts.join(', ')
}

// fileSizeText wie FormatFileSize in FerrumKix: Megabyte mit zwei Stellen, ab 1024 MB Gigabyte.
export function fileSizeText(bytes, lang = 'de') {
  if (!(bytes > 0)) return ''
  const mb = bytes / 1048576
  const fmt = (n) => n.toLocaleString(lang, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
  return mb >= 1024 ? fmt(mb / 1024) + ' GB' : fmt(mb) + ' MB'
}

// displayTitle wie DisplayTitle in FerrumKix: "Artist - Titel", sonst Titel, sonst Dateiname.
export function displayTitle(tr) {
  const title = String(tr.title || '').trim()
  const artist = String(tr.artist || '').trim()
  if (title && artist) return artist + ' - ' + title
  return title || stem(fileNameOf(tr.path))
}

// groupTitle wie DescribeGroup in FerrumKix: "Album Artist - Album [Jahr]", ohne Album der
// Ordnername.
export function groupTitle(first, dir) {
  if (first && String(first.album || '').trim()) {
    const artist = String(first.albumArtist || '').trim() || String(first.artist || '').trim()
    let title = artist ? `${artist} - ${first.album}` : first.album
    if (first.year > 0) title += ` [${first.year}]`
    return title
  }
  return String(dir || '').split('/').pop() || dir || '/'
}

// convertGroups gruppiert die Titel für die Liste des Konverters (Reihenfolge der Auswahl; eine
// neue Überschrift nur, wenn wirklich ein anderer Ordner folgt, wie in FerrumKix). Die Nummer ist
// die Stelle in der Gruppe.
export function convertGroups(tracks) {
  const out = []
  for (const tr of tracks) {
    const dir = String(tr.path || '').split('/').slice(0, -1).join('/')
    const key = tr.area + ':' + dir
    const last = out[out.length - 1]
    if (last && last.key === key) last.items.push(tr)
    else out.push({ key, dir, items: [tr] })
  }
  for (const g of out) g.title = groupTitle(g.items[0], g.dir)
  return out
}

// sameFormatInSourceFolder wie IsSameFormatInSourceFolder in FerrumKix: ein Titel liegt schon im
// Zielordner und hat das Zielformat.
export function sameFormatInSourceFolder(tracks, area, dir, format) {
  const ext = convertExt[format]
  return tracks.some((x) => x.area === area && String(x.path).split('/').slice(0, -1).join('/') === (dir || '') && String(x.path).toLowerCase().endsWith(ext))
}

// convStatus ist der Stand einer Zeile wie in FerrumKix: Wartet, Konvertiert bzw. Wird
// zusammengeführt, Fertig.
export function convStatus(item, mode) {
  if (!item) return ''
  switch (item.status) {
    case 'queued':
      return t('conv.waiting')
    case 'running':
      return mode === 'single' ? t('conv.converting') : t('conv.merging')
    case 'done':
      return t('conv.done')
    case 'failed':
      return t('conv.failed')
    case 'canceled':
      return t('conv.canceled')
  }
  return ''
}

// --- Bilder aus dem Ziehen und Einfügen ---

// imageSource findet in einem Ziehen oder Einfügen das Bild: eine Datei (vom Rechner) oder eine
// Adresse (aus einem anderen Tab: text/uri-list, das src eines img in text/html, sonst Text).
// get(type) liest einen Typ aus dataTransfer. Rückgabe {file} oder {url} oder null; data:-Adressen
// kommen als {dataUrl}.
export function imageSource(files, get) {
  const file = [...(files || [])].find((f) => /^image\//.test(f.type) && f.type !== 'image/svg+xml')
  if (file) return { file }
  const html = get('text/html') || ''
  const img = html.match(/<img[^>]+src\s*=\s*["']([^"']+)["']/i)
  const candidates = []
  if (img) candidates.push(img[1].replace(/&amp;/g, '&'))
  for (const line of String(get('text/uri-list') || '').split(/\r?\n/)) if (line && !line.startsWith('#')) candidates.push(line.trim())
  candidates.push(String(get('text/plain') || '').trim())
  for (const c of candidates) {
    if (/^data:image\/(png|jpe?g|gif|webp|bmp);base64,/i.test(c)) return { dataUrl: c }
    if (/^https?:\/\/\S+$/i.test(c)) return { url: c }
  }
  return null
}

// dataUrlToBlob macht aus einer data:-Adresse ein Blob zum Hochladen.
export function dataUrlToBlob(dataUrl) {
  const [head, b64] = dataUrl.split(',')
  const type = (head.match(/^data:([^;]+)/) || [])[1] || 'application/octet-stream'
  const bin = atob(b64 || '')
  const bytes = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i)
  return new Blob([bytes], { type })
}

// --- Auswahl in Titellisten (wie in FerrumKix: Strg ergänzt, Umschalt bis hierher) ---

// selectClick liefert die neue Auswahl (Set von Schlüsseln) und den Anker nach einem Klick auf
// keys[i]. Ohne Taste wählt der Klick nur diesen Eintrag.
export function selectClick(sel, keys, i, { ctrl = false, shift = false } = {}, anchor = -1) {
  const k = keys[i]
  if (shift && anchor >= 0) {
    const [a, b] = anchor < i ? [anchor, i] : [i, anchor]
    const out = ctrl ? new Set(sel) : new Set()
    for (let x = a; x <= b; x++) out.add(keys[x])
    return { sel: out, anchor }
  }
  if (ctrl) {
    const out = new Set(sel)
    out.has(k) ? out.delete(k) : out.add(k)
    return { sel: out, anchor: i }
  }
  return { sel: new Set([k]), anchor: i }
}

// contextTargets: das Kontextmenü gilt der ganzen Auswahl, wenn der Eintrag dazugehört, sonst
// nur ihm (wie in FerrumKix und im Dateimanager).
export function contextTargets(sel, keys, i) {
  const k = keys[i]
  if (sel.has(k) && sel.size > 1) return keys.filter((x) => sel.has(x))
  return [k]
}
