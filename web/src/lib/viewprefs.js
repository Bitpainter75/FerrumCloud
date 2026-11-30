// Ansicht je Ordner (Raster oder Liste, Sortierung), je Konto auf dem Server gemerkt. Ein
// Eintrag gilt für seinen Ordner und alle Unterordner ohne eigenen Eintrag: der nächste Vorfahr
// gewinnt. Die Einträge eines Bereichs werden einmal geladen und hier im Speicher gehalten,
// damit beim Wechseln des Ordners nichts flackert. Ansichten ohne Ordner (Schnellfilter, Suche,
// Freigaben) liegen unter Bereich 0 mit festem Schlüssel.
import { api, get } from './api.js'

export const viewFallback = { view: 'grid', sort: 'name', desc: false }

// viewKeyFor bestimmt, unter welchem Schlüssel die Ansicht der aktuellen Seite gilt.
export function viewKeyFor(loc, searching) {
  if (searching) return { area: 0, path: 'search' }
  if (loc?.kind) return { area: 0, path: 'kind:' + loc.kind }
  if (loc?.shares) return { area: 0, path: 'shares' }
  if (loc?.docs) return { area: 0, path: 'docs' }
  return { area: loc?.area || 0, path: loc?.path || '' }
}

// isWithin: liegt p im Ordner anc oder ist es anc selbst ("" ist die Wurzel)?
export function isWithin(anc, p) {
  if (anc === '' || anc === p) return true
  return p.startsWith(anc + '/')
}

// resolveViewPref sucht den Eintrag des Ordners oder seines nächsten Vorfahren. Ansichten ohne
// Ordner (Bereich 0) erben nicht.
export function resolveViewPref(entries, area, path, fallback = viewFallback) {
  let best = null
  for (const e of entries || []) {
    if (area === 0) {
      if (e.path === path) return pick(e)
      continue
    }
    if (isWithin(e.path, path) && (!best || e.path.length > best.path.length)) best = e
  }
  return best ? pick(best) : { ...fallback }
}

function pick(e) {
  return { view: e.view, sort: e.sort, desc: !!e.desc }
}

const cache = new Map()
const timers = new Map()

export function cachedPrefs(area) {
  return cache.get(area)
}

// loadPrefs holt die eigenen Einträge eines Bereichs; ohne Netz bleibt der bekannte Stand.
export async function loadPrefs(area) {
  try {
    const list = await get(`/m/files/viewprefs?area=${area}`)
    cache.set(area, Array.isArray(list) ? list : [])
  } catch {
    if (!cache.has(area)) cache.set(area, [])
  }
  return cache.get(area)
}

// rememberPref setzt den Eintrag sofort im Speicher und speichert ihn gedrosselt auf dem Server.
// Ohne Netz (offline nur lesen) bleibt er lokal.
export function rememberPref(area, path, pref) {
  const list = (cache.get(area) || []).filter((e) => e.path !== path)
  list.push({ area, path, view: pref.view, sort: pref.sort, desc: !!pref.desc })
  cache.set(area, list)
  const key = area + '|' + path
  clearTimeout(timers.get(key))
  timers.set(
    key,
    setTimeout(() => {
      timers.delete(key)
      api('PUT', '/m/files/viewpref', { area, path, view: pref.view, sort: pref.sort, desc: !!pref.desc }).catch(() => {})
    }, 600),
  )
}

// forgetPrefs entfernt Einträge: mode "below" nur die Unterordner ("für Unterordner
// übernehmen"), "all" den Ordner samt allem darunter ("auf Vorgabe zurücksetzen").
export async function forgetPrefs(area, path, mode) {
  const list = cache.get(area) || []
  cache.set(
    area,
    list.filter((e) => {
      if (mode === 'below') return e.path === path || !isWithin(path, e.path)
      return !isWithin(path, e.path) || (area === 0 && e.path !== path)
    }),
  )
  const q = new URLSearchParams({ area: String(area), path })
  if (mode === 'below') q.set('below', '1')
  else q.set('recursive', '1')
  try {
    await api('DELETE', `/m/files/viewpref?${q}`)
  } catch {
    // ohne Netz nur lokal
  }
}

// Für Tests.
export function resetViewPrefCache() {
  cache.clear()
}
