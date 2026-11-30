// Reiter für offene Ordner in der einfachen Ansicht der Ablage (Gestaltung "Werkbank"). Reine
// Funktionen ohne Svelte: jeder Zustand ist { tabs: [{ id, area, path }], active: id } und wird
// nie verändert, sondern neu geliefert. Gemerkt je Browser in localStorage (fnx-tabs).

export const MAX_TABS = 12
export const STORAGE_KEY = 'fnx-tabs'

let seq = 0

// Eindeutige Kennung eines Reiters (nur innerhalb dieses Browsers wichtig).
export function newTabId() {
  seq++
  return Date.now().toString(36) + '-' + seq.toString(36) + '-' + Math.random().toString(36).slice(2, 6)
}

function cleanLoc(loc) {
  return { area: Number(loc?.area) || 0, path: typeof loc?.path === 'string' ? loc.path : '' }
}

// Zustand mit genau einem Reiter für den Ort loc.
export function initialTabs(loc) {
  const id = newTabId()
  return { tabs: [{ id, ...cleanLoc(loc) }], active: id }
}

export function activeTab(state) {
  return state?.tabs.find((t) => t.id === state.active) ?? state?.tabs[0] ?? null
}

// addTab legt einen Reiter für loc rechts neben dem aktiven an. activate: der neue wird aktiv
// (Knopf "+", Kontextmenü), sonst bleibt der bisherige aktiv (Mittelklick, Strg+Klick wie im
// Browser). Bei MAX_TABS Reitern bleibt alles, wie es ist.
export function addTab(state, loc, activate = true) {
  if (!state) return initialTabs(loc)
  if (state.tabs.length >= MAX_TABS) return state
  const tab = { id: newTabId(), ...cleanLoc(loc) }
  const i = state.tabs.findIndex((t) => t.id === state.active)
  const tabs = [...state.tabs]
  tabs.splice(i < 0 ? tabs.length : i + 1, 0, tab)
  return { tabs, active: activate ? tab.id : state.active }
}

// closeTab schließt einen Reiter; der letzte bleibt. War er aktiv, wird der rechte Nachbar
// aktiv, am Ende der linke.
export function closeTab(state, id) {
  if (!state || state.tabs.length <= 1) return state
  const i = state.tabs.findIndex((t) => t.id === id)
  if (i < 0) return state
  const tabs = state.tabs.filter((t) => t.id !== id)
  const active = state.active === id ? tabs[Math.min(i, tabs.length - 1)].id : state.active
  return { tabs, active }
}

export function activateTab(state, id) {
  if (!state || state.active === id || !state.tabs.some((t) => t.id === id)) return state
  return { ...state, active: id }
}

// updateActive: der aktive Reiter folgt der Navigation (anderer Ordner im selben Reiter).
export function updateActive(state, loc) {
  if (!state) return initialTabs(loc)
  const l = cleanLoc(loc)
  const cur = activeTab(state)
  if (!cur || (cur.area === l.area && cur.path === l.path)) return state
  return { tabs: state.tabs.map((t) => (t.id === cur.id ? { ...t, ...l } : t)), active: cur.id }
}

// parseTabs liest einen gemerkten Zustand (JSON) und bereinigt ihn: nur gültige Einträge,
// doppelte Kennungen verworfen, höchstens MAX_TABS, aktiver Reiter vorhanden. Kaputt oder leer
// heißt null.
export function parseTabs(raw) {
  let v
  try {
    v = typeof raw === 'string' ? JSON.parse(raw) : raw
  } catch {
    return null
  }
  if (!v || !Array.isArray(v.tabs)) return null
  const seen = new Set()
  const tabs = []
  for (const t of v.tabs) {
    if (!t || typeof t !== 'object') continue
    const area = Number(t.area)
    if (!Number.isInteger(area) || area <= 0 || typeof t.path !== 'string') continue
    const id = typeof t.id === 'string' && t.id && !seen.has(t.id) ? t.id : newTabId()
    seen.add(id)
    tabs.push({ id, area, path: t.path })
    if (tabs.length >= MAX_TABS) break
  }
  if (!tabs.length) return null
  const active = tabs.some((t) => t.id === v.active) ? v.active : tabs[0].id
  return { tabs, active }
}

// pruneTabs entfernt Reiter, deren Bereich es nicht (mehr) gibt. Bleibt keiner, null.
export function pruneTabs(state, areaIds) {
  if (!state) return null
  const ok = new Set(areaIds)
  const tabs = state.tabs.filter((t) => ok.has(t.area))
  if (tabs.length === state.tabs.length) return state
  if (!tabs.length) return null
  const active = tabs.some((t) => t.id === state.active) ? state.active : tabs[0].id
  return { tabs, active }
}

export function loadTabs(storage = globalThis.localStorage) {
  try {
    return parseTabs(storage?.getItem(STORAGE_KEY) ?? null)
  } catch {
    return null
  }
}

export function saveTabs(state, storage = globalThis.localStorage) {
  try {
    if (state) storage?.setItem(STORAGE_KEY, JSON.stringify(state))
  } catch {
    // Ohne Speicher gelten die Reiter nur bis zum Neuladen.
  }
}
