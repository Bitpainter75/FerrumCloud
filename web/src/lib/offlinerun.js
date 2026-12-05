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

// Mail-Abrufe je Postfach höchstens zwei gleichzeitig: der Server hat je Konto und Postfach nur
// zwei Verbindungen zum IMAP-Server, mehr Abrufe warten dort ohnehin nur.
export const MAIL_PARALLEL = 2

// Pausen vor den Wiederholungen eines Abrufs, den der Server mit 429 (belegt) oder 503 ablehnt.
export const BUSY_RETRY_DELAYS = [1000, 3000, 8000]
const RETRY_AFTER_MAX_MS = 30 * 1000

// isBusyStatus: lohnt es, den Abruf etwas später zu wiederholen?
export function isBusyStatus(status) {
  return status === 429 || status === 503
}

// sleep wartet ms Millisekunden; ein Abbruch über signal beendet das Warten sofort mit AbortError.
export function sleep(ms, signal) {
  return new Promise((resolve, reject) => {
    const abortError = () => {
      const err = new Error('aborted')
      err.name = 'AbortError'
      return err
    }
    if (signal?.aborted) return reject(abortError())
    const t = setTimeout(() => {
      signal?.removeEventListener?.('abort', onAbort)
      resolve()
    }, ms)
    function onAbort() {
      clearTimeout(t)
      reject(abortError())
    }
    signal?.addEventListener?.('abort', onAbort, { once: true })
  })
}

// retryDelay: Pause vor Versuch n+1 (n ab 0); eine Angabe Retry-After in Sekunden gilt, wenn sie
// länger ist (höchstens 30 s).
export function retryDelay(n, res, delays = BUSY_RETRY_DELAYS) {
  let ms = delays[Math.min(n, delays.length - 1)]
  const after = Number(res?.headers?.get?.('Retry-After'))
  if (Number.isFinite(after) && after > 0) ms = Math.max(ms, Math.min(after * 1000, RETRY_AFTER_MAX_MS))
  return ms
}

// retryBusy führt run() aus (liefert eine Response) und wiederholt es nach 429 oder 503 mit
// wachsender Pause, höchstens delays.length Mal. Die letzte Antwort geht unverändert zurück; ein
// Abbruch über signal beendet auch das Warten (AbortError).
export async function retryBusy(run, { signal, delays = BUSY_RETRY_DELAYS, wait = sleep } = {}) {
  for (let n = 0; ; n++) {
    const res = await run()
    if (!isBusyStatus(res.status) || n >= delays.length) return res
    // Den Körper der Ablehnung nicht offen lassen.
    try {
      res.body?.cancel?.()
    } catch {
      // egal
    }
    await wait(retryDelay(n, res, delays), signal)
  }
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
