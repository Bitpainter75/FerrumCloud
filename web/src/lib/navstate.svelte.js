// Gemeinsamer Zustand der Navigation: Module des Servers, ungelesene Mails, ungesehene
// Beobachtungen. Einmal geladen und höchstens jede Minute aufgefrischt, egal wie viele Leisten
// ihn anzeigen. Fehlt ein Modul (404), bleibt sein Wert null und der Eintrag weg.
import { get } from './api.js'
import { unreadCounts } from './mailclient.js'
import { getSummary } from './watch.js'
import { refreshWikis, wikiData } from './wikistore.svelte.js'

export const nav = $state({ modules: null, mail: null, watch: null })

const REFRESH_MS = 60_000
let loadedAt = 0
let pending = null

async function loadCounts() {
  const [mail, watch] = await Promise.all([
    unreadCounts().then(
      (u) => ({ unseen: u?.total || 0, accounts: u?.accounts?.length || 0 }),
      (err) => (err?.status === 404 ? null : { unseen: 0, accounts: 0 }),
    ),
    getSummary().then(
      (s) => ({ unseen: s?.unseen || 0, errors: s?.errors || 0 }),
      (err) => (err?.status === 404 ? null : { unseen: 0, errors: 0 }),
    ),
  ])
  nav.mail = mail
  nav.watch = watch
}

// ensureNav lädt beim ersten Aufruf alles; danach nur, wenn der letzte Stand älter als eine
// Minute ist. Gleichzeitige Aufrufe teilen sich eine Anfrage.
export function ensureNav(force = false) {
  if (pending) return pending
  if (!force && loadedAt && Date.now() - loadedAt < REFRESH_MS) return Promise.resolve()
  pending = (async () => {
    try {
      if (!nav.modules) {
        const mods = await get('/modules').catch(() => null)
        nav.modules = Array.isArray(mods) ? mods.map((m) => m.id) : null
      }
      await Promise.all([loadCounts(), wikiData.loaded && !force ? null : refreshWikis()])
      loadedAt = Date.now()
    } finally {
      pending = null
    }
  })()
  return pending
}

// Auffrischen, solange die Seite sichtbar ist; einmal je Sitzung eingerichtet.
let timer = null
export function startNavRefresh() {
  if (timer || typeof window === 'undefined') return
  timer = setInterval(() => {
    if (document.visibilityState === 'visible') ensureNav()
  }, REFRESH_MS)
}
