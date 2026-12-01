// Zugriff auf die API des Go-Servers. Jede Anfrage trägt die Kopfzeile X-FerrumNix; ohne sie
// lehnt der Server alles ab, was etwas ändert (Schutz gegen CSRF).

export class ApiError extends Error {
  constructor(status, code) {
    super(code || `HTTP ${status}`)
    this.name = 'ApiError'
    this.status = status
    this.code = code || ''
  }
}

// Haken für "Offline lesen" (offlinestore.svelte.js): erfährt, ob eine Antwort aus dem
// Offline-Speicher kam, und sperrt Schreibvorgänge, solange die Oberfläche offline liest. Als
// Haken statt Import, damit api.js ohne Kreis bleibt.
let responseHook = null
let readOnly = () => false
export function setOfflineHooks(onResponse, isReadOnly) {
  responseHook = onResponse
  readOnly = isReadOnly
}

export async function api(method, path, body, fetchImpl = globalThis.fetch) {
  if (method !== 'GET' && readOnly()) throw new ApiError(0, 'offline_readonly')
  const init = {
    method,
    credentials: 'same-origin',
    headers: { 'X-FerrumNix': '1' },
  }
  if (body !== undefined) {
    init.headers['Content-Type'] = 'application/json'
    init.body = JSON.stringify(body)
  }
  let res
  try {
    res = await fetchImpl('/api' + path, init)
  } catch (err) {
    // Abbrechen bleibt Abbrechen; sonst kam keine Verbindung zustande. Ohne Netz (oder beim Lesen
    // offline) heißt das: dieser Inhalt liegt nicht offline auf dem Gerät.
    if (err?.name === 'AbortError') throw err
    const offline = readOnly() || (typeof navigator !== 'undefined' && navigator.onLine === false)
    throw new ApiError(0, offline ? 'offline_unavailable' : 'server_unreachable')
  }
  if (responseHook) responseHook(!!res.headers?.get?.('X-FerrumNix-Offline'))
  const text = await res.text()
  let data = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = null
    }
  }
  if (!res.ok) {
    // Ohne Fehlercode bei 502, 503, 504 antwortet nicht FerrumCloud, sondern ein Reverse Proxy
    // davor (etwa der des NAS, wenn der Container nicht läuft).
    const code = (data && data.error) || ([502, 503, 504].includes(res.status) ? 'server_unreachable' : '')
    const err = new ApiError(res.status, code)
    // Zusätzliche Angaben des Servers (etwa die kurze Meldung bei send_failed).
    err.data = data
    throw err
  }
  return data
}

export const get = (path, fetchImpl) => api('GET', path, undefined, fetchImpl)
export const post = (path, body, fetchImpl) => api('POST', path, body ?? {}, fetchImpl)
