// "Auf Server übertragen" (Modul deploy, nur Administratoren): Aufrufe und kleine Hilfen für die
// Oberfläche ohne Svelte (Formular, Prüfung, Texte), damit sie sich prüfen lassen. Zeiten kommen
// als Unix-Sekunden, Größen in Byte.
import { api } from './api.js'

const base = '/m/deploy'

export const listTargets = () => api('GET', `${base}/targets`)
export const createTarget = (body) => api('POST', `${base}/targets`, body)
export const updateTarget = (id, body) => api('PUT', `${base}/targets/${id}`, body)
export const deleteTarget = (id) => api('DELETE', `${base}/targets/${id}`)
export const testTarget = (body) => api('POST', `${base}/targets/test`, body)
export const previewTarget = (id) => api('POST', `${base}/targets/${id}/preview`)
export const runTarget = (id) => api('POST', `${base}/targets/${id}/run`)
export const listTargetRuns = (id, limit = 50) => api('GET', `${base}/targets/${id}/runs?limit=${limit}`)
export const getDeployRun = (id) => api('GET', `${base}/runs/${id}`)
export const cancelDeployRun = (id) => api('POST', `${base}/runs/${id}/cancel`)

// Vorgabe für die Ausschlüsse eines neuen Ziels.
export const defaultExcludes = ['.git/**', '.DS_Store']

// Wählbare Abstände in Minuten; 0 heißt nur von Hand.
export const intervals = [0, 15, 30, 60, 180, 360, 720, 1440]

// deployPath ist die Adresse der Seite; mit Ordner (Bereich und Pfad) öffnet sie das Ziel dieses
// Ordners bzw. ein neues dafür.
export function deployPath(area, path) {
  if (!area) return '/m/deploy'
  return '/m/deploy?' + new URLSearchParams({ area: String(area), path: path || '' })
}

// folderOf liest Bereich und Pfad aus dem Rest der Adresse ("?area=3&path=Web").
export function folderOf(rest) {
  const i = String(rest || '').indexOf('?')
  if (i < 0) return null
  const q = new URLSearchParams(rest.slice(i + 1))
  const area = Number(q.get('area'))
  if (!area) return null
  return { area, path: q.get('path') || '' }
}

// targetFor findet das Ziel eines Ordners.
export function targetFor(targets, area, path) {
  return (targets || []).find((t) => t.areaId === area && t.path === (path || '')) || null
}

// emptyForm ist das Formular eines neuen Ziels, wahlweise mit Ordner.
export function emptyForm(area = 0, path = '') {
  return {
    name: path ? path.split('/').pop() : '',
    areaId: area,
    path,
    host: '',
    port: 22,
    username: '',
    sshKeyId: 0,
    remotePath: '',
    deleteExtra: false,
    excludes: defaultExcludes.join('\n'),
    intervalMinutes: 0,
    hostKeyFingerprint: '',
  }
}

// formOf macht aus einem gespeicherten Ziel das Formular.
export function formOf(t) {
  return {
    name: t.name,
    areaId: t.areaId,
    path: t.path,
    host: t.host,
    port: t.port,
    username: t.username,
    sshKeyId: t.sshKeyId,
    remotePath: t.remotePath,
    deleteExtra: !!t.deleteExtra,
    excludes: (t.excludes || []).join('\n'),
    intervalMinutes: t.intervalMinutes || 0,
    hostKeyFingerprint: '',
  }
}

// bodyOf ist der Körper für Anlegen und Ändern.
export function bodyOf(f) {
  return {
    name: f.name.trim(),
    areaId: Number(f.areaId),
    path: f.path || '',
    host: f.host.trim(),
    port: Number(f.port) || 22,
    username: f.username.trim(),
    sshKeyId: Number(f.sshKeyId),
    remotePath: f.remotePath.trim(),
    deleteExtra: !!f.deleteExtra,
    excludes: String(f.excludes || '')
      .split('\n')
      .map((s) => s.trim())
      .filter(Boolean),
    intervalMinutes: Number(f.intervalMinutes) || 0,
    hostKeyFingerprint: f.hostKeyFingerprint || '',
  }
}

const hostRe = /^(?:[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?)(?:\.[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*\.?$/
const userRe = /^[A-Za-z0-9._][A-Za-z0-9._@+-]{0,99}$/

// hostValid nimmt Rechnernamen, IPv4 und IPv6 (auch in eckigen Klammern). Die genaue Prüfung
// macht der Server.
export function hostValid(h) {
  h = String(h || '').trim()
  if (!h || h.length > 253) return false
  if (h.startsWith('[') && h.endsWith(']')) h = h.slice(1, -1)
  if (h.includes(':')) return /^[0-9A-Fa-f:.]+$/.test(h)
  return hostRe.test(h)
}

// remotePathValid: absolut, nicht die Wurzel, ohne "." und ".." als Teil, ohne doppelte
// Schrägstriche und Steuerzeichen.
export function remotePathValid(p) {
  p = String(p || '').trim()
  if (p.length > 1) p = p.replace(/\/+$/, '')
  if (!p.startsWith('/') || p === '/' || p.length > 1024) return false
  if (/[\u0000-\u001f\u007f]/.test(p)) return false
  return !p
    .slice(1)
    .split('/')
    .some((s) => s === '' || s === '.' || s === '..')
}

// formErrors nennt die ungültigen Felder (für die Markierung im Formular).
export function formErrors(f) {
  const bad = []
  if (!String(f.name || '').trim()) bad.push('name')
  if (!f.areaId) bad.push('source')
  if (!hostValid(f.host)) bad.push('host')
  const port = Number(f.port)
  if (!Number.isInteger(port) || port < 1 || port > 65535) bad.push('port')
  if (!userRe.test(String(f.username || '').trim())) bad.push('username')
  if (!Number(f.sshKeyId)) bad.push('sshKeyId')
  if (!remotePathValid(f.remotePath)) bad.push('remotePath')
  return bad
}

// connectionChanged: nach einer Änderung an Rechner oder Port muss der Host-Schlüssel neu
// bestätigt werden (Verbindung testen).
export function connectionChanged(target, f) {
  if (!target) return true
  return target.host !== String(f.host || '').trim().replace(/^\[(.*)\]$/, '$1') || Number(target.port) !== (Number(f.port) || 22)
}

// stateClass ordnet dem Stand eines Ziels bzw. Laufs die Farbe zu (Klassen aus backup.css).
export function stateClass(state) {
  return { ok: 'ok', warning: 'warning', failed: 'error', running: 'running' }[state] || 'idle'
}

// Eigene Meldungen des Servers (Schlüssel); alles andere kommt von rclone und bleibt, wie es ist.
const messageKeys = ['source_missing', 'run_as_missing', 'host_key_missing', 'key_missing', 'cancelled', 'interrupted', 'timeout', 'cancelling']

// messageText übersetzt eine Meldung eines Laufs.
export function messageText(msg, t) {
  if (!msg) return ''
  return messageKeys.includes(msg) ? t('deploy.msg.' + msg) : msg
}

// intervalText beschreibt den Abstand.
export function intervalText(min, t) {
  if (!min) return t('deploy.interval.manual')
  if (min % 1440 === 0) return t('deploy.interval.days', { n: min / 1440 })
  if (min % 60 === 0) return t('deploy.interval.hours', { n: min / 60 })
  return t('deploy.interval.minutes', { n: min })
}

// serverText ist "benutzer@rechner:pfad" (Port nur, wenn nicht 22; IPv6 in Klammern).
export function serverText(tg) {
  const host = String(tg.host || '').includes(':') ? `[${tg.host}]` : tg.host
  const port = tg.port && Number(tg.port) !== 22 ? ':' + tg.port : ''
  return `${tg.username}@${host}${port}:${tg.remotePath}`
}

// sourceText ist "Bereich / Pfad" des Ordners; label macht aus einem Bereich seinen Namen
// (etwa "Meine Dateien" für den eigenen).
export function sourceText(areas, area, path, label = (a) => a.name) {
  const a = (areas || []).find((x) => x.id === area)
  const name = a ? label(a) : '?'
  return path ? `${name} / ${path}` : name
}

// changeCount zählt die Änderungen einer Vorschau.
export function changeCount(c) {
  if (!c) return 0
  return c.total ?? (c.new?.length || 0) + (c.changed?.length || 0) + (c.deleted?.length || 0)
}
