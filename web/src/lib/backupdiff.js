// Unterschied zwischen zwei Archiven eines Repositorys: Aufrufe des Moduls backup und kleine
// Hilfen ohne Oberfläche (vorheriges Archiv, Adresse der Seite, Text der Größenänderung,
// Brotkrumen). Vertrag: docs/backup-api.md, Abschnitt "Vergleich zweier Archive".
import { api } from './api.js'

const base = '/m/backup'

export const startDiff = (repoId, older, newer) => api('POST', `${base}/repositories/${repoId}/diff`, { older, newer })
export const getDiff = (id) => api('GET', `${base}/diffs/${id}`)
export const cancelDiff = (id) => api('POST', `${base}/diffs/${id}/cancel`)

// params: change (Liste), q, dir, sort, desc, offset, limit bzw. für den Baum dir, change, q, auto.
function query(params) {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params || {})) {
    if (v === undefined || v === null || v === '' || v === false) continue
    if (Array.isArray(v)) {
      if (v.length) q.set(k, v.join(','))
    } else q.set(k, v === true ? '1' : String(v))
  }
  const s = q.toString()
  return s ? '?' + s : ''
}

export const diffEntries = (id, params) => api('GET', `${base}/diffs/${id}/entries${query(params)}`)
export const diffTree = (id, params) => api('GET', `${base}/diffs/${id}/tree${query(params)}`)

// Arten einer Änderung in der Reihenfolge des Servers.
export const changeKinds = ['added', 'removed', 'modified', 'mode', 'owner', 'time', 'other']

// archiveSeries ist der Name ohne Zeitstempel: Archive derselben Reihe (Plan bzw. Ordner) haben
// dieselbe. Erst Datumsangaben wie 2026-11-29T03:00:00Z, gibt es keine, alle Ziffern.
export function archiveSeries(name) {
  const s = String(name || '')
  const date = /\d{4}-\d{2}-\d{2}(?:[T _-]?\d{2}[:.-]?\d{2}(?:[:.-]?\d{2}(?:\.\d+)?)?)?(?:Z|[+-]\d{2}:?\d{2})?/g
  if (date.test(s)) return s.replace(date, '#')
  return s.replace(/\d+/g, '#')
}

const isCheckpoint = (name) => /\.checkpoint(\.\d+)?$/.test(String(name || ''))

// startOf: Beginn eines Archivs als Zahl zum Vergleichen (Sekunden oder Text der Zeit).
function startOf(a) {
  if (typeof a.start === 'number') return a.start
  const t = Date.parse(a.start || '')
  return Number.isFinite(t) ? t / 1000 : 0
}

// previousArchive: das nächstältere Archiv derselben Reihe, sonst null. Checkpoints zählen nie.
export function previousArchive(archives, archive) {
  if (!archive || isCheckpoint(archive.name)) return null
  const series = archiveSeries(archive.name)
  const start = startOf(archive)
  let best = null
  for (const a of archives || []) {
    if (a.name === archive.name || isCheckpoint(a.name) || archiveSeries(a.name) !== series) continue
    const s = startOf(a)
    if (s > start || (s === start && a.name >= archive.name)) continue
    if (!best || s > startOf(best) || (s === startOf(best) && a.name > best.name)) best = a
  }
  return best
}

// orderPair: zwei Archive als [älteres, neueres] nach Beginn.
export function orderPair(a, b) {
  const sa = startOf(a)
  const sb = startOf(b)
  return sa < sb || (sa === sb && a.name < b.name) ? [a, b] : [b, a]
}

// diffPath ist die Adresse der Seite des Vergleichs.
export function diffPath(repoId, older, newer) {
  const q = new URLSearchParams({ repo: String(repoId), older, newer })
  return '/m/backup/archives/diff?' + q
}

// sizeChange: Text der Größenänderung eines Eintrags, etwa "+4.9 KiB", "-3 B" oder
// "+9 B / -4 B"; leer, wenn Borg keine Größe nennt.
export function sizeChange(e, formatBytes) {
  if (!e) return ''
  if (e.change === 'added' && e.sizeNew != null) return e.isDir ? '' : '+' + formatBytes(e.sizeNew)
  if (e.change === 'removed' && e.sizeOld != null) return e.isDir ? '' : '-' + formatBytes(e.sizeOld)
  const parts = []
  if (e.added) parts.push('+' + formatBytes(e.added))
  if (e.removed) parts.push('-' + formatBytes(e.removed))
  return parts.join(' / ')
}

// crumbs: Brotkrumen von der Wurzel des Vergleichs (root, die Ordner oberhalb der Quellen
// entfallen) bis dir. Jede Krume {name, path}; die erste ist die Wurzel mit Namen rootName.
export function crumbs(root, dir, rootName) {
  const out = [{ name: rootName, path: root }]
  if (!dir || dir === root || (root && !dir.startsWith(root + '/'))) return out
  const rest = root ? dir.slice(root.length + 1) : dir
  let path = root
  for (const part of rest.split('/')) {
    path = path ? path + '/' + part : part
    out.push({ name: part, path })
  }
  return out
}

// relPath: Pfad eines Eintrags unterhalb von dir, in Ordner und Name zerlegt.
export function relPath(path, dir) {
  const rel = dir && path.startsWith(dir + '/') ? path.slice(dir.length + 1) : path
  const i = rel.lastIndexOf('/')
  return { folder: i >= 0 ? rel.slice(0, i) : '', name: i >= 0 ? rel.slice(i + 1) : rel }
}

// restoreSources: aus welchem Archiv sich ein Eintrag wiederherstellen lässt. Entfernte und
// geänderte Einträge aus dem älteren, hinzugefügte und geänderte aus dem neueren.
export function restoreSources(e) {
  if (!e) return { older: false, newer: false }
  const older = e.change !== 'added'
  const newer = e.change !== 'removed'
  return { older, newer }
}

// barShare: Anteil eines Ordners an den Änderungen des Baums in Prozent (für den Balken).
export function barShare(count, max) {
  if (!max || !count) return 0
  return Math.max(2, Math.round((count / max) * 100))
}
