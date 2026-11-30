// Archive in der Ablage (ZIP, TAR, TAR mit gzip): Inhalt ansehen, entpacken, als ZIP ablegen.
import { api, get } from './api.js'

const base = '/m/files/archive'

// archiveSupported: Formate, die der Server lesen kann. Andere Archive (7z, rar) bleiben Download.
export function archiveSupported(name) {
  return /\.(zip|tar|tar\.gz|tgz)$/i.test(name || '')
}

// archiveBaseName ist der Name ohne Archiv-Endung, so heißt der Ordner beim Entpacken.
export function archiveBaseName(name) {
  const m = /^(.+?)(\.tar\.gz|\.tgz|\.tar|\.zip)$/i.exec(name || '')
  return m ? m[1] : name
}

// zipName hängt .zip an, wenn es fehlt.
export function zipName(name) {
  const n = (name || '').trim()
  return /\.zip$/i.test(n) ? n : n + '.zip'
}

const q = (o) => '?' + new URLSearchParams(o).toString()

export const listArchive = (area, path) => get(base + '/list' + q({ area: String(area), path }))

export function archiveFileUrl(area, path, entry, download = false) {
  const o = { area: String(area), path, entry }
  if (download) o.download = '1'
  return '/api' + base + '/file' + q(o)
}

export const extractArchive = (area, path, entries = []) => api('POST', base + '/extract', { area, path, entries })

export const createArchive = (area, paths, dir, name) => api('POST', base + '/create', { area, paths, dir, name: zipName(name) })

// buildArchiveTree baut aus der flachen Liste einen Baum. Ordner, die nur in Pfaden vorkommen,
// werden ergänzt; je Ebene erst Ordner, dann Dateien, nach Namen.
export function buildArchiveTree(entries) {
  const root = { name: '', path: '', isDir: true, children: [] }
  const dirs = new Map([['', root]])
  function dir(p) {
    if (dirs.has(p)) return dirs.get(p)
    const i = p.lastIndexOf('/')
    const parent = dir(i < 0 ? '' : p.slice(0, i))
    const node = { name: i < 0 ? p : p.slice(i + 1), path: p, isDir: true, size: 0, modified: 0, children: [] }
    parent.children.push(node)
    dirs.set(p, node)
    return node
  }
  for (const e of entries || []) {
    if (e.isDir) {
      const node = dir(e.path)
      node.modified = e.modified
      continue
    }
    const i = e.path.lastIndexOf('/')
    const parent = dir(i < 0 ? '' : e.path.slice(0, i))
    parent.children.push({ name: i < 0 ? e.path : e.path.slice(i + 1), path: e.path, isDir: false, size: e.size, modified: e.modified })
  }
  const sortRec = (n) => {
    n.children.sort((a, b) => (a.isDir !== b.isDir ? (a.isDir ? -1 : 1) : a.name.localeCompare(b.name)))
    for (const c of n.children) if (c.isDir) sortRec(c)
  }
  sortRec(root)
  return root
}

// minimalSelection entfernt Pfade, die schon in einem gewählten Ordner liegen.
export function minimalSelection(paths) {
  const sorted = [...new Set(paths)].sort()
  const out = []
  for (const p of sorted) if (!out.some((o) => p.startsWith(o + '/'))) out.push(p)
  return out
}
