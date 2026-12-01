// Aktionen für Alben und Titel von überall (Musik-Seite, Warteschlange, Player): Tags bearbeiten,
// Umwandeln, Einstellungen. Die Dialoge zeigt views/music/MusicActionHost.svelte, das mit dem
// Player einmal eingebunden ist; so öffnen sie sich auch aus der Warteschlange auf jeder Seite.
import { albumDirOf as albumDirInfo } from './music.js'
import { sameAlbumDir } from './musickix.js'

const albumDirOf = (p) => albumDirInfo(p).dir

export const musicDialogs = $state({ tags: null, convert: null, prefs: null })

// openTags öffnet den Tag-Editor für ein Album (dir), eine Datei (path) oder eine Auswahl von
// Titeln (tracks: {area, path}). Titel aus verschiedenen Alben bearbeitet der Editor nicht auf
// einmal (der Server schreibt je Album); dann gilt das Album des ersten Titels. Gibt false zurück,
// wenn die Auswahl gekürzt wurde.
export function openTags({ area, dir = '', path = '', tracks = null }) {
  if (tracks && tracks.length) {
    const local = tracks.filter((t) => t.source !== 'lyrion' && t.area && t.path)
    if (!local.length) return false
    const firstDir = albumDirOf(local[0].path)
    const same = local.filter((t) => t.area === local[0].area && albumDirOf(t.path) === firstDir)
    if (same.length === 1) musicDialogs.tags = { area: same[0].area, dir: '', path: same[0].path }
    else musicDialogs.tags = { area: same[0].area, dir: firstDir, path: '', paths: same.map((t) => t.path) }
    return sameAlbumDir(local, albumDirOf)
  }
  musicDialogs.tags = { area, dir, path }
  return true
}

// openConvert öffnet Umwandeln für Titel (items) oder einen Ordner (area, dir).
export function openConvert({ area, dir = '', items = null }) {
  const list = items ? items.filter((t) => t.source !== 'lyrion' && t.path) : null
  if (list && !list.length) return
  const first = list?.[0]
  musicDialogs.convert = { area: first ? first.area : area, dir: first ? first.path.split('/').slice(0, -1).join('/') : dir, items: list }
}

// openTagPrefs öffnet die Einstellungen (Abschnitt tags oder convert).
export function openTagPrefs(section = 'tags') {
  musicDialogs.prefs = section
}

// musicChanged sagt offenen Seiten, dass sich Dateien geändert haben (nach dem Schreiben).
export function musicChanged(detail = {}) {
  if (typeof window !== 'undefined') window.dispatchEvent(new CustomEvent('fnx-music-changed', { detail }))
}
