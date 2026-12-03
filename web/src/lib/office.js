// Office-Editor: Hilfen ohne Oberfläche. Die Editor-Seite liegt unter /office/edit?area&path
// (eigener Einstieg office.html); der Editor ist der Euro-Office-Editor (src/office/).

import { api, ApiError } from './api.js'
import { showOffice } from './officehost.svelte.js'

// Endung zu Art. Muss zu officeKinds im Server (internal/modules/files/office.go) passen; alte
// Formate speichert der Editor als neue Datei im modernen Format (officeSaveAs).
const kinds = {
  xlsx: 'sheet', docx: 'doc',
  pptx: 'slide', odt: 'odt', ods: 'ods', odp: 'odp',
  doc: 'doc97', rtf: 'rtf', xls: 'xls97', csv: 'csv', ppt: 'ppt97',
}

// officeKindOf nennt die Art einer Datei ('sheet', 'doc') oder ''.
export function officeKindOf(name) {
  const i = (name || '').lastIndexOf('.')
  if (i <= 0) return ''
  return kinds[name.slice(i + 1).toLowerCase()] || ''
}

// Endung neuer Dateien je Art.
export const officeExt = { sheet: '.xlsx', doc: '.docx', slide: '.pptx' }

// Symbol je Art (Leiste des Editors, Betrachter, Kontextmenü).
export const officeIcon = { sheet: 'table', doc: 'file-text', slide: 'presentation', odp: 'presentation', ppt97: 'presentation', ods: 'table', xls97: 'table', csv: 'table', odt: 'file-text', doc97: 'file-text', rtf: 'file-text' }

// officeSaveAs: Name der neuen Datei für ein altes Format ("Brief.doc" wird "Brief.docx"), sonst ''.
export function officeSaveAs(name, ext) {
  if (!ext) return ''
  const i = name.lastIndexOf('.')
  return (i > 0 ? name.slice(0, i) : name) + ext
}

// officePath ist die Adresse der Editor-Seite für eine Datei.
export function officePath(area, path) {
  return `/office/edit?${new URLSearchParams({ area: String(area), path })}`
}

// parseOfficeQuery liest Bereich und Pfad aus der Adresse der Editor-Seite.
export function parseOfficeQuery(search) {
  const q = new URLSearchParams(search || '')
  const area = Number(q.get('area'))
  const path = q.get('path') || ''
  if (!Number.isInteger(area) || area <= 0 || !path || path.split('/').includes('..')) return null
  return { area, path }
}

// withExt hängt die Endung an, wenn sie fehlt (ohne Rücksicht auf Groß und Klein).
export function withExt(name, ext) {
  const n = (name || '').trim()
  if (!n) return ''
  return n.toLowerCase().endsWith(ext) ? n : n + ext
}

// copyName: "Bericht.xlsx" mit Zusatz "Kopie" wird "Bericht (Kopie).xlsx".
export function copyName(name, suffix) {
  const i = name.lastIndexOf('.')
  const base = i > 0 ? name.slice(0, i) : name
  const ext = i > 0 ? name.slice(i) : ''
  return `${base} (${suffix})${ext}`
}

// editState: wie der Editor eine Datei öffnet.
//   'unavailable': der Editor fehlt auf dem Server
//   'readonly':    kein Schreibrecht (bearbeiten als Kopie, wenn im Ordner erlaubt)
//   'edit':        bearbeiten
export function editState(info) {
  if (!info?.available) return 'unavailable'
  if (!info.canWrite) return 'readonly'
  return 'edit'
}

// --- Aufrufe ---

export function officeInfo(area, path) {
  return api('GET', `/m/files/office/info?${new URLSearchParams({ area: String(area), path })}`)
}

// officeTools fragt einmal je Seitenaufruf, welche Editoren der Server anbietet ({sheet, doc}).
let toolsPromise = null
export function officeTools() {
  if (!toolsPromise) toolsPromise = api('GET', '/m/files/office/tools').catch(() => ({ sheet: false, doc: false }))
  return toolsPromise
}

// openOffice öffnet den Editor: in der App als Ebene über der Seite (der Player läuft weiter),
// sonst als eigene Seite (eigener Einstieg), also ein echter Seitenwechsel.
export function openOffice(area, path) {
  if (showOffice(officePath(area, path))) return
  location.assign(officePath(area, path))
}

// newOffice legt eine leere Datei an (Art nach der Endung); lang bestimmt bei Textdokumenten
// Sprache und Papierformat.
export function newOffice(area, dir, name, lang = '') {
  return api('POST', '/m/files/office/new', lang ? { area, dir, name, lang } : { area, dir, name })
}

async function failure(res) {
  let data = null
  try {
    data = await res.json()
  } catch {
    data = null
  }
  const code = (data && data.error) || ([502, 503, 504].includes(res.status) ? 'server_unreachable' : '')
  const err = new ApiError(res.status, code)
  err.data = data
  if (data?.etag) err.etag = data.etag
  return err
}

// loadOfficeFile holt eine Datei, die der Editor selbst liest (Textdokumente), samt etag.
export async function loadOfficeFile(area, path, fetchImpl = globalThis.fetch) {
  const q = new URLSearchParams({ area: String(area), path })
  let res
  try {
    res = await fetchImpl(`/api/m/files/office/file?${q}`, { credentials: 'same-origin' })
  } catch {
    throw new ApiError(0, 'server_unreachable')
  }
  if (!res.ok) throw await failure(res)
  const etag = (res.headers.get('ETag') || '').replace(/^"|"$/g, '')
  return { bytes: new Uint8Array(await res.arrayBuffer()), etag }
}

// saveOffice speichert: body sind die Bytes der Datei, format 'raw'. mode
// 'replace' braucht etag (sonst 409 mit err.etag), 'copy' legt name neben der Datei an.
export async function saveOffice(area, path, { body, format, etag = '', mode = 'replace', name = '' }, fetchImpl = globalThis.fetch) {
  const q = new URLSearchParams({ area: String(area), path, format, mode })
  if (mode === 'replace') q.set('etag', etag)
  if (name) q.set('name', name)
  let res
  try {
    res = await fetchImpl(`/api/m/files/office/save?${q}`, {
      method: 'PUT',
      credentials: 'same-origin',
      headers: { 'X-FerrumNix': '1', 'Content-Type': 'application/octet-stream' },
      body,
    })
  } catch {
    throw new ApiError(0, 'server_unreachable')
  }
  if (!res.ok) throw await failure(res)
  return res.json()
}
