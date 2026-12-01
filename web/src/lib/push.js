// Web-Push im Browser: Service Worker anmelden, beim Push-Dienst des Browsers abonnieren und das
// Abo beim Server melden. Geht nur in einem sicheren Kontext (HTTPS, oder localhost zum
// Entwickeln); über http im Heimnetz bleibt alles still.
import { api } from './api.js'

// urlBase64ToUint8Array macht aus dem öffentlichen VAPID-Schlüssel (base64url ohne Auffüllung)
// das Format, das pushManager.subscribe als applicationServerKey erwartet.
export function urlBase64ToUint8Array(s) {
  const padded = s + '='.repeat((4 - (s.length % 4)) % 4)
  const b64 = padded.replace(/-/g, '+').replace(/_/g, '/')
  const raw = atob(b64)
  const out = new Uint8Array(raw.length)
  for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i)
  return out
}

// toBase64Url macht aus einem ArrayBuffer base64url ohne Auffüllung (für p256dh und auth).
export function toBase64Url(buffer) {
  const bytes = new Uint8Array(buffer)
  let s = ''
  for (const b of bytes) s += String.fromCharCode(b)
  return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

// support beschreibt, was auf diesem Gerät geht:
//   "insecure"    kein HTTPS, Push gibt es nicht
//   "unsupported" der Browser kann kein Push (etwa iOS ohne zum Homescreen hinzugefügte App)
//   "denied"      der Mensch hat Benachrichtigungen für FerrumCloud verboten
//   "ready"       geht, ein- oder ausschaltbar
export function support(env = globalThis) {
  if (!env.isSecureContext) return 'insecure'
  if (!('serviceWorker' in (env.navigator || {})) || !('PushManager' in env) || !('Notification' in env)) return 'unsupported'
  if (env.Notification.permission === 'denied') return 'denied'
  return 'ready'
}

// registerServiceWorker meldet sw.js an (Web-Push und "Offline lesen"), sobald der Browser
// Service Worker kann und die Seite sicher geladen ist; über http im Heimnetz geht beides nicht.
export async function registerServiceWorker() {
  if (!globalThis.isSecureContext || !('serviceWorker' in (globalThis.navigator || {}))) return null
  try {
    return await navigator.serviceWorker.register('/sw.js', { scope: '/' })
  } catch {
    return null
  }
}

async function registration() {
  const reg = (await navigator.serviceWorker.getRegistration('/')) || (await registerServiceWorker())
  if (!reg) throw new Error('no service worker')
  await navigator.serviceWorker.ready
  return reg
}

// currentSubscription gibt das Abo dieses Geräts zurück (oder null) und ob der Server es kennt.
export async function currentState() {
  if (support() !== 'ready') return { subscribed: false, endpoint: null }
  const reg = await navigator.serviceWorker.getRegistration('/')
  const sub = reg ? await reg.pushManager.getSubscription() : null
  if (!sub) return { subscribed: false, endpoint: null }
  const res = await api('POST', '/push/status', { endpoint: sub.endpoint }).catch(() => ({ subscribed: false }))
  return { subscribed: !!res.subscribed, endpoint: sub.endpoint }
}

// enable fragt nach der Erlaubnis, abonniert und meldet das Abo beim Server.
export async function enable() {
  const permission = await Notification.requestPermission()
  if (permission !== 'granted') throw Object.assign(new Error('denied'), { code: 'denied' })
  const reg = await registration()
  const { key } = await api('GET', '/push/key')
  let sub = await reg.pushManager.getSubscription()
  if (!sub) {
    try {
      sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: urlBase64ToUint8Array(key) })
    } catch (err) {
      // Der Browser erreicht seinen Push-Dienst nicht (in Brave etwa, solange "Google-Dienste für
      // Push-Nachrichten" aus ist: AbortError "push service error"). Eigener Code statt "unbekannt".
      const code = err?.name === 'NotAllowedError' ? 'denied' : 'push_service'
      throw Object.assign(new Error(err?.message || code), { code })
    }
  }
  await api('POST', '/push/subscribe', {
    endpoint: sub.endpoint,
    p256dh: toBase64Url(sub.getKey('p256dh')),
    auth: toBase64Url(sub.getKey('auth')),
    lang: navigator.language || '',
  })
}

// disable meldet das Abo beim Server ab und beendet es im Browser.
export async function disable() {
  const reg = await navigator.serviceWorker.getRegistration('/')
  const sub = reg ? await reg.pushManager.getSubscription() : null
  if (!sub) return
  await api('POST', '/push/unsubscribe', { endpoint: sub.endpoint }).catch(() => {})
  await sub.unsubscribe().catch(() => {})
}

export function sendTest() {
  return api('POST', '/push/test', {})
}

// --- Angebot in der Glocke ---

const offerKey = 'fnx-push-offer'
const offerPause = 14 * 24 * 3600 * 1000

// bellOffer sagt, was die Glocke über Mitteilungen auf diesem Gerät zeigt: "offer" (Knopf zum
// Einschalten), "denied", "insecure" oder "unsupported" (kurzer Hinweis), sonst null (Abo da,
// oder "Später" gewählt).
export function bellOffer(mode, subscribed, dismissed) {
  if (dismissed) return null
  if (mode === 'ready') return subscribed ? null : 'offer'
  return mode
}

// offerDismissed: hat dieser Browser das Angebot in den letzten 14 Tagen weggeklickt?
export function offerDismissed(now = Date.now()) {
  try {
    const at = Number(localStorage.getItem(offerKey)) || 0
    return at > 0 && now - at < offerPause
  } catch {
    return false
  }
}

// restoreOffer nimmt das Wegklicken zurück, damit die Glocke das Angebot wieder zeigt.
export function restoreOffer() {
  try {
    localStorage.removeItem(offerKey)
  } catch {
    // nichts gemerkt
  }
}

export function dismissOffer(now = Date.now()) {
  try {
    localStorage.setItem(offerKey, String(now))
  } catch {
    // ohne Speicher erscheint das Angebot eben wieder
  }
}

// onWorkerMessage ruft fn für Nachrichten des Service Workers mit diesem type auf (etwa
// "fnx-notify" bei einem Push, "fnx-navigate" nach einem Klick auf eine Mitteilung). Gibt eine
// Funktion zum Abmelden zurück.
export function onWorkerMessage(type, fn) {
  const sw = globalThis.navigator?.serviceWorker
  if (!sw) return () => {}
  const handler = (e) => {
    if (e.data && e.data.type === type) fn(e.data)
  }
  sw.addEventListener('message', handler)
  return () => sw.removeEventListener('message', handler)
}
