// Kontextmenüs für Alben und Titel der Musik (Rechtsklick, langes Drücken), mit den Aktionen von
// FerrumKix (Abspielen, Konvertieren, Tags bearbeiten, Auf- oder zuklappen, Aus Liste entfernen)
// und denen, die es in FerrumCloud schon gab (Warteschlange, Wiedergabeliste, Ordner, Cover).
// Die Einträge sind Objekte für files/ContextMenu.svelte.
import { t } from './i18n.js'
import { playList, enqueue } from './player.svelte.js'
import { openTags, openConvert } from './musicactions.svelte.js'
import { navigate } from './router.svelte.js'
import { routeFor, parentPath } from './files.js'
import { isTagEditable } from './music.js'
import { coverOriginalUrl } from './musickix.js'

const isLocal = (x) => x && x.source !== 'lyrion' && x.path

// trackMenuItems: Menü für einen Titel oder eine Auswahl. extra: play (statt alles abspielen),
// inQueue (kein "Zur Warteschlange"), addToList, remove (mit removeLabel), album (Album öffnen).
export function trackMenuItems(list, extra = {}) {
  const local = list.filter(isLocal)
  const editable = local.filter((x) => isTagEditable(x.path || x.name))
  const many = list.length > 1
  const items = [
    {
      icon: 'play',
      label: many ? t('music.menu.playSelection', { n: list.length }) : t('music.play'),
      action: extra.play || (() => playList(list.map((x) => ({ ...x, enabled: true })), 0)),
    },
  ]
  if (!extra.inQueue) items.push({ icon: 'queue-music', label: t('music.addQueue'), action: () => enqueue(list) })
  if (extra.addToList && local.length) items.push({ icon: 'plus', label: t('music.addList'), action: () => extra.addToList(local) })
  if (local.length || extra.album) items.push({ divider: true })
  if (local.length) items.push({ icon: 'convert', label: t('music.menu.convert'), action: () => openConvert({ items: local }) })
  if (editable.length) items.push({ icon: 'tag', label: t('music.menu.tags'), action: () => openTags({ tracks: editable }) })
  if (extra.album) items.push({ icon: 'disc', label: t('music.menu.openAlbum'), action: extra.album })
  if (local.length === 1) items.push({ icon: 'folder', label: t('files.showInFolder'), action: () => navigate(routeFor(local[0].area, parentPath(local[0].path))) })
  if (extra.remove) items.push({ divider: true }, { icon: 'close', label: extra.removeLabel || t('music.remove'), danger: true, action: extra.remove })
  return items
}

// albumMenuItems: Menü für ein Album {area, dir, title}. tracks() liefert die Titel (bei Kacheln
// erst beim Klick geladen). extra: addToList, toggle (Gruppe auf- oder zuklappen), remove
// (Album aus der Warteschlange), open (Album öffnen), queued (Album steht in der Warteschlange,
// dann kein "Zur Warteschlange").
export function albumMenuItems(album, tracks, extra = {}) {
  const local = album.source !== 'lyrion' && album.area
  const run = (fn) => async () => fn(await tracks())
  const items = [
    { icon: 'play', label: t('music.menu.playAlbum'), action: extra.play || run((l) => playList(l.map((x) => ({ ...x, enabled: x.enabled !== false })), 0)) },
    { icon: 'shuffle', label: t('music.shufflePlay'), action: run((l) => playList(l.map((x) => ({ ...x, enabled: x.enabled !== false })), 0, { shuffle: true })) },
  ]
  if (!extra.queued) items.push({ icon: 'queue-music', label: t('music.addQueue'), action: run((l) => enqueue(l)) })
  if (extra.addToList && local) items.push({ icon: 'plus', label: t('music.addList'), action: run((l) => extra.addToList(l)) })
  if (extra.open) items.push({ icon: 'disc', label: t('music.menu.openAlbum'), action: extra.open })
  if (extra.toggle) items.push({ icon: 'chevron-down', label: t('music.menu.toggle'), action: extra.toggle })
  if (local) {
    items.push(
      { divider: true },
      { icon: 'convert', label: t('music.menu.convertAlbum'), action: run((l) => openConvert({ area: album.area, dir: album.dir, items: l.filter(isLocal) })) },
      { icon: 'tag', label: t('music.menu.tags'), action: () => openTags({ area: album.area, dir: album.dir }) },
      { icon: 'folder', label: t('files.showInFolder'), action: () => navigate(routeFor(album.area, album.dir)) },
      { icon: 'download', label: t('tags.coverSaveAs'), href: coverOriginalUrl(album.area, album.dir) },
    )
  }
  if (extra.remove) items.push({ divider: true }, { icon: 'close', label: t('music.menu.removeAlbum'), danger: true, action: extra.remove })
  return items
}
