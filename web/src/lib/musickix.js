// Tags und Umwandeln mit den Einstellungen und dem Verhalten von FerrumKix (Patricks
// Desktop-Player): Einstellungen je Konto, Tracknummern mit Nullen, Album Artist und
// Album-Sortierung folgen anderen Feldern, Genre-Vorgaben mit Vervollständigung, Dateinamen nach
// Muster, Cover aus gezogenen oder eingefügten Bildern, Auswahl in Titellisten.
import { get, api } from './api.js'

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
  renameFiles: true,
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
export const kixPlaceholders = ['artist', 'albumartist', 'album', 'title', 'track', 'totaltracks', 'disc', 'year', 'genre']

// formatTrackNo setzt die Nummer wie FerrumKix: mit Auffüllen mindestens zwei Stellen, sonst so
// viele, wie die Titelzahl hat (01 bei 10 Titeln, 001 bei 100).
export function formatTrackNo(n, total = 0, pad = true) {
  n = parseInt(n, 10)
  if (!(n > 0)) return ''
  if (!pad) return String(n)
  const digits = Math.max(2, String(Math.max(total || 0, n)).length)
  return String(n).padStart(digits, '0')
}

// sameNumber vergleicht Nummern ohne führende Nullen ("07" und "7" sind gleich).
export function sameNumber(a, b) {
  const x = parseInt(a, 10)
  const y = parseInt(b, 10)
  if (Number.isNaN(x) && Number.isNaN(y)) return String(a || '').trim() === String(b || '').trim()
  return x === y
}

// yearOf liest die Jahreszahl aus einem Datum ("1973-03-01" ergibt 1973, sonst 0).
export function yearOf(date) {
  const m = String(date || '').match(/\d{4}/)
  return m ? Number(m[0]) : 0
}

// applyFollowUps überträgt die Werte, die laut Einstellungen einem anderen Feld folgen: Album
// Artist bekommt den Artist (nur, wenn der Artist für alle Titel gleich ist; bei Samplern bleibt
// der Album Artist), die Album-Sortierung das Jahr (nur mit Jahr, sonst bleibt sie, wie sie ist).
// Gibt die Zahl der geänderten Felder zurück.
export function applyFollowUps(state, prefs) {
  let n = 0
  const a = state.album
  if (prefs?.albumArtistFollows && a.artist && a.albumArtist) {
    const v = a.artist.value.trim()
    if (v && a.albumArtist.value !== a.artist.value) {
      a.albumArtist.value = a.artist.value
      n++
    }
  }
  if (prefs?.albumSortFollows && a.albumSort && a.date) {
    const y = yearOf(a.date.value)
    if (y > 0 && a.albumSort.value !== String(y)) {
      a.albumSort.value = String(y)
      n++
    }
  }
  return n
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

// kixFileName setzt einen Dateinamen (ohne Endung) aus einem Muster mit %artist% usw. wie der
// Server (für das Beispiel in den Einstellungen).
export function kixFileName(pattern, tags, { total = 0, pad = true } = {}) {
  const vals = {
    artist: tags.artist || '',
    albumartist: tags.albumArtist || '',
    album: tags.album || '',
    title: tags.title || '',
    track: formatTrackNo(tags.track, total, pad),
    totaltracks: total > 0 ? String(total) : '',
    disc: tags.disc ? String(parseInt(tags.disc, 10) || '') : '',
    year: yearOf(tags.date || tags.year) ? String(yearOf(tags.date || tags.year)) : '',
    genre: String(tags.genre || '').replace(/\/\//g, ' ').replace(/\//g, ' ').trim(),
  }
  let text = String(pattern || '').replace(/\$num\(\s*([^,()]*?)\s*,\s*\d{1,2}\s*\)/gi, '$1')
  for (const k of kixPlaceholders) text = text.replace(new RegExp('%' + k + '%', 'gi'), vals[k].trim())
  text = text.replace(/[\u0000-\u001f/\\:*?"<>|]/g, ' ').split(/\s+/).filter(Boolean).join(' ')
  for (;;) {
    const t = text.trim().replace(/^[-_.]+|[-_.]+$/g, '').trim()
    if (t === text) break
    text = t
  }
  return text
}

// convFileExample zeigt den Dateinamen einer Umwandlung nach einem Muster mit %name%: wie der
// Server, aber ohne Ordnerteile zu prüfen. Trenner leerer Platzhalter ("- -") fallen weg.
export function convFileExample(pattern, tags, ext, { total = 0, pad = true } = {}) {
  const year = yearOf(tags.date || tags.year)
  const vals = {
    artist: tags.artist || tags.albumArtist || '',
    albumartist: tags.albumArtist || tags.artist || '',
    album: tags.album || '',
    title: tags.title || '',
    track: formatTrackNo(tags.track, total, pad),
    totaltracks: total > 0 ? String(total) : '',
    disc: tags.disc ? String(tags.disc) : '',
    year: year ? String(year) : '',
    genre: tags.genre || '',
    name: String(tags.name || '').replace(/\.[^.]+$/, ''),
  }
  let p = String(pattern || '').replace(/\$num\(\s*([^,()]*?)\s*,\s*\d{1,2}\s*\)/gi, '$1')
  for (const k of kixPlaceholders) p = p.replace(new RegExp('%' + k + '%', 'gi'), '{' + k + '}')
  const segs = p.trim().split('/')
  return segs
    .map((seg, i) => {
      let v = seg.replace(/\{(\w+)\}/g, (m, k) => (k in vals ? vals[k].replace(/\//g, '-') : m))
      v = v.split(/\s+/).filter(Boolean).join(' ')
      for (;;) {
        const n = v.replaceAll('- -', '-').replaceAll('()', '').replaceAll('[]', '').split(/\s+/).filter(Boolean).join(' ')
        if (n === v) break
        v = n
      }
      v = v.replace(/^[\s\-_.]+|[\s\-_.]+$/g, '') || (i === segs.length - 1 ? vals.name || '_' : '_')
      return i === segs.length - 1 ? v + ext : v
    })
    .join('/')
}

// validKixPattern: bekannte Platzhalter in {} (die %name%-Form ist immer erlaubt), höchstens
// vier Teile, keine leeren Teile, kein "." oder "..".
export function validKixPattern(p) {
  p = String(p || '').trim()
  if (!p || p.length > 300 || /[\\\0]/.test(p)) return false
  const known = [...kixPlaceholders, 'name']
  const stripped = p.replace(/\{(\w*)\}/g, (m, k) => (known.includes(k) ? '' : '\u0001'))
  if (stripped.includes('\u0001') || /[{}]/.test(stripped)) return false
  const parts = p.split('/')
  return parts.length <= 4 && parts.every((x) => x.trim() && x.trim() !== '.' && x.trim() !== '..')
}

// convQuality übersetzt die Wahl wie in FerrumKix (Format, Bitrate, VBR) in eine Stufe des
// Servers: MP3 CBR mit der Bitrate oder VBR V0 (ab 256), V2 (ab 192), sonst V4; FLAC Stufe 8;
// Ogg Vorbis q7 (ab 256), q5 (ab 192), sonst q3; Opus die Bitrate (320 wird 256).
export function convQuality(format, bitrate, vbr) {
  const b = Number(bitrate) || 192
  if (format === 'mp3') return vbr ? (b >= 256 ? 'v0' : b >= 192 ? 'v2' : 'v4') : 'cbr' + b
  if (format === 'flac') return '8'
  if (format === 'ogg') return b >= 256 ? '7' : b >= 192 ? '5' : '3'
  if (format === 'opus') return String(Math.min(b, 256))
  return ''
}

// convertGroups gruppiert Titel für die Liste im Dialog nach Ordner (Reihenfolge bleibt; eine
// neue Überschrift nur, wenn wirklich ein anderer Ordner folgt, wie in FerrumKix).
export function convertGroups(tracks) {
  const out = []
  for (const tr of tracks) {
    const dir = String(tr.path || '').split('/').slice(0, -1).join('/')
    const key = tr.area + ':' + dir
    const last = out[out.length - 1]
    if (last && last.key === key) last.items.push(tr)
    else out.push({ key, dir, title: tr.album || dir.split('/').pop() || '/', items: [tr] })
  }
  return out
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

// sameAlbumDir sagt, ob alle Titel im selben Albumordner liegen (CD-Ordner zählen zum Album);
// albumDirOf kommt aus lib/music.js.
export function sameAlbumDir(tracks, albumDirOf) {
  if (!tracks.length) return false
  const k = (t) => t.area + ':' + albumDirOf(t.path)
  return tracks.every((t) => k(t) === k(tracks[0]))
}
