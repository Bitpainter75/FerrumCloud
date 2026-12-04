// Interpreten und Alben als Links: wohin ein Klick auf den Namen führt. Titel und Alben aus der
// Ablage öffnen die Musik-Seite mit dem Filter Interpret (dieselbe Adresse wie ein Klick auf eine
// Interpreten-Kachel), Lyrion-Titel und -Alben die Lyrion-Ansicht desselben Servers, gefiltert
// auf den Interpreten: mit seiner Nummer, wenn sie bekannt ist, sonst mit dem Namen (aname), den
// die Lyrion-Ansicht in der Liste der Interpreten nachschlägt.
import { albumDirOf } from './music.js'

const clean = (v) => String(v ?? '').trim()

// artistPath: Musik-Seite mit den Alben und Titeln eines Interpreten.
export function artistPath(name) {
  const n = clean(name)
  if (!n) return ''
  return '/music?' + new URLSearchParams({ tab: 'albums', artist: n })
}

// lyrionArtistPath: Lyrion-Ansicht des Servers, gefiltert auf den Interpreten.
export function lyrionArtistPath(server, { id = '', name = '' } = {}) {
  const s = Number(server) || 0
  if (!s) return ''
  const i = clean(id)
  if (i) return '/music?' + new URLSearchParams({ lyrion: String(s), artist: i })
  const n = clean(name)
  if (!n) return ''
  return '/music?' + new URLSearchParams({ lyrion: String(s), aname: n })
}

// artistNameOf: welcher Interpret zu einem Eintrag gehört. Im Titel-Kontext der Interpret des
// Titels (auf einem Sampler also der, der wirklich singt), im Album-Kontext der Albuminterpret
// (bei Samplern "Various Artists"); fehlt einer, gilt der andere.
export function artistNameOf(item, context = 'track') {
  if (!item) return ''
  const track = clean(item.artist)
  const album = clean(item.albumArtist)
  return context === 'album' ? album || track : track || album
}

// artistLink: Name und Adresse für einen Titel oder ein Album ({name, href}); href ist leer, wenn
// es keinen Namen oder kein Ziel gibt. Lyrion-Einträge tragen source 'lyrion' und server; ihre
// Nummer (artistId) gilt nur, wenn sie zum gewählten Namen gehört (artistIdOf: Name der Nummer,
// Vorgabe artist).
export function artistLink(item, context = 'track') {
  const name = artistNameOf(item, context)
  if (!name) return { name: '', href: '' }
  if (item.source === 'lyrion') {
    const idName = clean(item.artistIdOf ?? item.artist)
    return { name, href: lyrionArtistPath(item.server, { id: idName === name ? item.artistId : '', name }) }
  }
  return { name, href: artistPath(name) }
}

// findArtistByName: der Interpret aus einer Liste [{id, name}] mit genau diesem Namen; gleiche
// Schreibweise geht vor, sonst ohne Rücksicht auf Groß und Klein. Kein Treffer: null.
export function findArtistByName(list, name) {
  const n = clean(name)
  if (!n || !Array.isArray(list)) return null
  const exact = list.find((a) => clean(a?.name) === n)
  if (exact) return exact
  const low = n.toLocaleLowerCase()
  return list.find((a) => clean(a?.name).toLocaleLowerCase() === low) || null
}

// albumPathOf: Album eines Titels (Ordner der Ablage bzw. Lyrion-Album), sonst leer.
export function albumPathOf(item) {
  if (!item) return ''
  if (item.source === 'lyrion') {
    if (!item.server || !item.albumId) return ''
    return '/music?' + new URLSearchParams({ lyrion: String(item.server), lalbum: String(item.albumId) })
  }
  if (!item.path || item.area == null || item.area === '') return ''
  return '/music?' + new URLSearchParams({ area: String(item.area), dir: albumDirOf(item.path).dir })
}

// followLink: Klick auf einen Link der App. Mit Strg, Umschalt, Alt, Befehlstaste oder mittlerer
// Taste macht der Browser es selbst (neuer Reiter); sonst true, dann führt die App den Weg aus.
export function followLink(e) {
  if (!e) return true
  if (e.defaultPrevented) return false
  if (e.button != null && e.button !== 0) return false
  return !(e.ctrlKey || e.metaKey || e.shiftKey || e.altKey)
}
