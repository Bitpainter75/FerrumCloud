// Reaktiver Zustand für "Offline lesen": ob die Oberfläche gerade ohne Netz aus dem Speicher
// arbeitet (Hinweis "Offline, nur lesen", Schreiben gesperrt), welche Einträge gespeichert sind,
// und das Herunterladen im Hintergrund. Die eigentliche Arbeit macht offline.js.
//
// Wichtig (Svelte 5): Diese Funktionen ändern Zustand und dürfen nur aus Ereignissen, Effekten
// oder Skripten aufgerufen werden, nie beim Zeichnen eines Templates.

import { itemId } from './offlinecore.js'
import { setOfflineHooks } from './api.js'
import {
  offlineSupported,
  setOfflineUser,
  offlineItems,
  makeOffline,
  removeOffline,
  refreshOffline,
  flushQueue,
  clearOffline,
  pendingWrites,
  ensureMailOffline,
  mailOfflineFolders,
  setMailOfflineFolders,
} from './offline.js'

export const offline = $state({
  // die letzte Antwort kam aus dem Offline-Speicher bzw. der Browser meldet kein Netz
  active: false,
  supported: false,
  items: [],
  // laufendes Herunterladen: Name, erledigt, gesamt
  job: null,
  error: '',
})

const REFRESH_MS = 6 * 60 * 60 * 1000
let timer = null
let started = false

// Haken gleich beim Laden setzen, damit schon die allererste Anfrage (/api/me) erkannt wird.
setOfflineHooks(
  (fromStore) => noteResponse(fromStore),
  () => offline.active,
)

// noteResponse wird von api.js nach jeder Antwort gerufen: kam sie aus dem Speicher, sind wir
// offline; eine echte Antwort des Servers heißt wieder online.
export function noteResponse(fromStore) {
  if (offline.active !== fromStore) offline.active = fromStore
}

export async function reloadItems() {
  offline.items = await offlineItems()
}

// startOffline nach der Anmeldung (mit echtem Konto vom Server, nicht aus dem Speicher).
export async function startOffline(me, fromStore = false) {
  offline.supported = offlineSupported()
  if (fromStore) offline.active = true
  if (!offline.supported) return
  await setOfflineUser(me.id).catch(() => {})
  await reloadItems()
  if (started) return
  started = true
  globalThis.addEventListener?.('online', onOnline)
  globalThis.addEventListener?.('offline', () => (offline.active = true))
  if (globalThis.navigator && navigator.onLine === false) offline.active = true
  timer = setInterval(() => {
    if (navigator.onLine !== false && !offline.active) refreshAll()
  }, REFRESH_MS)
  if (navigator.onLine !== false) flushQueue().catch(() => {})
  // Mail-Ordner werden ohne Markieren offline gehalten (Vorgabe der Posteingang).
  if (navigator.onLine !== false && !offline.active) ensureMail()
}

async function onOnline() {
  offline.active = false
  await flushQueue().catch(() => {})
  refreshAll()
}

// ensureMail legt die Mail-Einträge an bzw. passt sie an die Auswahl dieses Geräts an.
let ensuring = false
export async function ensureMail() {
  if (ensuring || !offline.supported || offline.active) return
  ensuring = true
  try {
    await ensureMailOffline((done, total) => (offline.job = { name: '', done, total }))
    await reloadItems()
  } catch {
    // beim nächsten Aktualisieren erneut
  } finally {
    ensuring = false
    offline.job = null
  }
}

// setMailFolders speichert die Auswahl der Offline-Ordner eines Postfachs für dieses Gerät und
// zieht den Speicher sofort nach: abgewählte Ordner fallen weg, neue werden geholt.
export async function setMailFolders(accountId, name, folders) {
  setMailOfflineFolders(accountId, folders)
  const id = itemId({ kind: 'mail', accountId })
  if (!folders.length) {
    await removeOffline(id)
    await reloadItems()
    return true
  }
  return mark({ kind: 'mail', accountId, name, folders })
}

export { mailOfflineFolders }

export function isMarked(item) {
  const id = typeof item === 'string' ? item : itemId(item)
  return offline.items.some((it) => it.id === id)
}

// mark lädt einen Eintrag im Hintergrund herunter; Fortschritt in offline.job.
export async function mark(item) {
  offline.error = ''
  offline.job = { name: item.name || '', done: 0, total: 0 }
  try {
    await makeOffline(item, (done, total) => (offline.job = { name: item.name || '', done, total }))
    await reloadItems()
    return true
  } catch (err) {
    offline.error = String(err?.message || err)
    return false
  } finally {
    offline.job = null
  }
}

export async function unmark(item) {
  await removeOffline(item)
  await reloadItems()
}

export async function toggleMark(item) {
  if (isMarked(item)) {
    await unmark(item)
    return false
  }
  return mark(item)
}

let refreshing = false
export async function refreshAll(id = null) {
  if (refreshing) return
  refreshing = true
  offline.job = { name: '', done: 0, total: 0 }
  try {
    const progress = (done, total) => (offline.job = { name: '', done, total })
    if (!id) await ensureMailOffline(progress).catch(() => {})
    await refreshOffline(id, progress)
    await reloadItems()
  } finally {
    refreshing = false
    offline.job = null
  }
}

// forgetAll beim Abmelden: alles vom Gerät löschen.
export async function forgetAll() {
  if (timer) clearInterval(timer)
  timer = null
  started = false
  await clearOffline()
  offline.items = []
  offline.active = false
}

export { pendingWrites }
