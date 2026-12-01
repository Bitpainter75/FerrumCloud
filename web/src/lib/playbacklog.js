// Diagnose der Wiedergabe: der Player meldet Aussetzer, Fehler, Neuladen und Abbrüche an den
// Server, der sie ins Log schreibt (POST /api/m/music/playback-log). Gemeldet werden nur technische
// Angaben, nie Pfade, Dateinamen, Titel, Künstler oder Adressen. Senden darf die Wiedergabe nie
// aufhalten und nie werfen; ohne Netz entfällt es.

export const PLAYBACK_KINDS = ['error', 'retry', 'giveup', 'skip', 'stall', 'stalled', 'switch']
export const PLAYBACK_REASONS = ['', 'error', 'ended_early', 'play_rejected', 'not_ready', 'preload_error']
// Aussetzer kürzer als das zählen nicht (kurzes Nachladen hört man nicht).
export const STALL_MIN_MS = 300

const MAX_SECONDS = 86400
const BATCH = 20
const LOCAL_PER_MIN = 60

// browserFamily: grobe Familie des Browsers aus User-Agent und Hinweisen (nie der User-Agent selbst).
export function browserFamily(ua = '', { brave = false } = {}) {
  const s = String(ua || '')
  if (brave) return 'brave'
  if (/SamsungBrowser\//.test(s)) return 'samsung'
  if (/\bEdg(e|A|iOS)?\//.test(s)) return 'edge'
  if (/\bOPR\/|\bOpera\b/.test(s)) return 'opera'
  if (/\bFirefox\/|\bFxiOS\//.test(s)) return 'firefox'
  if (/\bChrome\/|\bCriOS\/|\bChromium\//.test(s)) return 'chrome'
  if (/\bSafari\//.test(s) && /\bVersion\//.test(s)) return 'safari'
  return 'other'
}

// bufferedAhead: Sekunden, die ab t im Puffer liegen (TimeRanges oder Liste von [start, end]).
export function bufferedAhead(buffered, t) {
  const pos = Number(t) || 0
  try {
    if (Array.isArray(buffered)) {
      for (const [s, e] of buffered) if (pos >= s - 0.05 && pos <= e) return Math.max(0, e - pos)
      return 0
    }
    if (!buffered || typeof buffered.length !== 'number') return 0
    for (let i = 0; i < buffered.length; i++) {
      const s = buffered.start(i)
      const e = buffered.end(i)
      if (pos >= s - 0.05 && pos <= e) return Math.max(0, e - pos)
    }
  } catch {
    // ohne Puffer-Angabe
  }
  return 0
}

// modeOfUrl: wie der Titel geliefert wird: direct oder umgewandelt (opus, mp3), aus der Adresse.
export function modeOfUrl(src) {
  try {
    const f = new URL(String(src || ''), 'http://localhost').searchParams.get('format')
    return f === 'opus' || f === 'mp3' ? f : 'direct'
  } catch {
    return 'direct'
  }
}

// extOnly: nur die Endung (klein, höchstens fünf Zeichen), nie der Name.
export function extOnly(name) {
  const m = /\.([a-z0-9]{1,5})$/i.exec(String(name || ''))
  return m ? m[1].toLowerCase() : ''
}

function secs(v) {
  const n = Number(v)
  if (!Number.isFinite(n) || n < 0) return 0
  return Math.min(MAX_SECONDS, Math.round(n * 10) / 10)
}

function int(v, max) {
  const n = Math.round(Number(v))
  if (!Number.isFinite(n) || n < 0) return 0
  return Math.min(max, n)
}

// buildPlaybackEvent baut eine Meldung, wie der Server sie annimmt. item: Eintrag der
// Warteschlange bzw. Angaben des Titels (nur Quelle und Endung werden gelesen), el: Audio-Element
// (oder ein Objekt mit denselben Feldern), env: {browser, hidden, sw, online}.
export function buildPlaybackEvent(kind, { item = null, el = null, src = '', attempt = 0, stallMs = 0, ahead = null, reason = '', env = {} } = {}) {
  const lyrion = item?.source === 'lyrion'
  const pos = el ? el.currentTime : 0
  return {
    kind: PLAYBACK_KINDS.includes(kind) ? kind : 'error',
    source: lyrion ? 'lyrion' : 'files',
    mode: lyrion ? 'direct' : modeOfUrl(src || el?.src),
    ext: lyrion ? '' : extOnly(item?.name || item?.path),
    pos: secs(pos),
    dur: secs(el && Number.isFinite(el.duration) ? el.duration : item?.duration),
    attempt: int(attempt, 10),
    code: int(el?.error?.code, 4),
    net: int(el?.networkState, 3),
    ready: int(el?.readyState, 4),
    stallMs: int(stallMs, 3600000),
    ahead: secs(ahead == null ? bufferedAhead(el?.buffered, pos) : ahead),
    reason: PLAYBACK_REASONS.includes(reason) ? reason : '',
    browser: ['chrome', 'edge', 'firefox', 'safari', 'brave', 'opera', 'samsung'].includes(env.browser) ? env.browser : 'other',
    hidden: !!env.hidden,
    sw: !!env.sw,
    online: env.online !== false,
  }
}

// browserEnv: Angaben über den Browser im Augenblick der Meldung.
export function browserEnv() {
  const nav = globalThis.navigator
  return {
    browser: browserFamily(nav?.userAgent, { brave: !!nav?.brave }),
    hidden: globalThis.document?.visibilityState === 'hidden',
    sw: !!nav?.serviceWorker?.controller,
    online: nav?.onLine !== false,
  }
}

// --- Senden ---

let pending = []
let timer = null
let sentTimes = []
let sender = null // in Tests austauschbar

export function setPlaybackSender(fn) {
  sender = fn
}

function defaultSend(events) {
  if (typeof fetch === 'undefined') return
  fetch('/api/m/music/playback-log', {
    method: 'POST',
    headers: { 'X-FerrumNix': '1', 'Content-Type': 'application/json' },
    credentials: 'same-origin',
    keepalive: true,
    body: JSON.stringify({ events }),
  }).catch(() => {})
}

// flushPlaybackLog schickt, was sich gesammelt hat (auch beim Verlassen der Seite).
export function flushPlaybackLog() {
  if (timer) clearTimeout(timer)
  timer = null
  if (!pending.length) return
  const batch = pending.slice(0, BATCH)
  pending = pending.slice(BATCH)
  try {
    ;(sender || defaultSend)(batch)
  } catch {
    // nie werfen
  }
  if (pending.length) timer = setTimeout(flushPlaybackLog, 1000)
}

// reportPlayback nimmt eine Meldung auf; gesendet wird gesammelt nach kurzer Pause. Ohne Netz und
// über der Grenze je Minute entfällt sie.
export function reportPlayback(event, now = Date.now()) {
  try {
    if (!event || globalThis.navigator?.onLine === false) return false
    sentTimes = sentTimes.filter((t) => now - t < 60000)
    if (sentTimes.length >= LOCAL_PER_MIN) return false
    sentTimes.push(now)
    pending.push(event)
    if (pending.length >= BATCH) flushPlaybackLog()
    else if (!timer) timer = setTimeout(flushPlaybackLog, 2000)
    return true
  } catch {
    return false
  }
}

// resetPlaybackLog: für Tests.
export function resetPlaybackLog() {
  if (timer) clearTimeout(timer)
  timer = null
  pending = []
  sentTimes = []
}

if (typeof globalThis.addEventListener === 'function') {
  globalThis.addEventListener('pagehide', () => flushPlaybackLog())
}
