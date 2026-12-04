// Hilfen für das Laden von "Offline lesen" im Hintergrund, ohne Oberfläche (mit Vitest geprüft):
// begrenzt parallel abarbeiten, abbrechen, dem Hauptthread zwischendurch Luft lassen, und der
// Zustand je Mail-Ordner für die Auswahl unter "Postfächer verwalten".

// yieldToMain gibt dem Browser kurz die Kontrolle zurück (Eingaben, Zeichnen), bevor es weitergeht.
export function yieldToMain(env = globalThis) {
  if (env.scheduler && typeof env.scheduler.yield === 'function') return env.scheduler.yield()
  return new Promise((resolve) => setTimeout(resolve, 0))
}

// inParallel arbeitet tasks mit höchstens n gleichzeitig ab. Ist signal abgebrochen, beginnt keine
// neue Aufgabe mehr (laufende enden selbst). Nach je every erledigten Aufgaben wird nachgegeben.
export async function inParallel(tasks, n, { signal, every = 8, yielder = yieldToMain } = {}) {
  let i = 0
  let count = 0
  async function run() {
    while (i < tasks.length) {
      if (signal && signal.aborted) return
      const t = tasks[i++]
      await t()
      if (every > 0 && ++count % every === 0) await yielder()
    }
  }
  await Promise.all(Array.from({ length: Math.min(n, tasks.length) }, run))
}

// withTimeout verbindet eine Frist mit einem Abbruch von außen (beides optional).
export function withTimeout(ms, signal) {
  const timeout = typeof AbortSignal !== 'undefined' && typeof AbortSignal.timeout === 'function' ? AbortSignal.timeout(ms) : undefined
  if (!signal) return timeout
  if (!timeout) return signal
  if (typeof AbortSignal.any === 'function') return AbortSignal.any([timeout, signal])
  return signal
}

// mailFolderSize: Platz eines gespeicherten Ordners (Liste, Mails, Anhänge) laut Verzeichnis.
export function mailFolderSize(st) {
  if (!st) return 0
  let size = Number(st.listSize) || 0
  for (const m of Object.values(st.msgs || {})) size += Number(m.size) || 0
  return size
}

// mailFolderStatus: Zustand eines Ordners in der Auswahl. load ist der laufende Abruf des
// Postfachs ({folder, done, total}) oder nichts, entry der gespeicherte Eintrag des Postfachs.
//   { state: 'off' }                           nicht gewählt
//   { state: 'loading', done, total }          wird gerade geholt (total 0: Liste kommt noch)
//   { state: 'waiting' }                       gewählt, kommt in diesem Lauf noch dran
//   { state: 'stored', size }                  gespeichert
//   { state: 'pending' }                       gewählt, aber (noch) nichts gespeichert
export function mailFolderStatus(folder, chosen, entry, load) {
  if (!chosen.includes(folder)) return { state: 'off' }
  if (load && load.folder === folder) return { state: 'loading', done: load.done || 0, total: load.total || 0 }
  const st = entry?.mail?.folders?.[folder]
  if (load && !st) return { state: 'waiting' }
  if (st) return { state: 'stored', size: mailFolderSize(st) }
  return { state: 'pending' }
}
