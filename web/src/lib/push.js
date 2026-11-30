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
    sub = await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: urlBase64ToUint8Array(key) })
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
