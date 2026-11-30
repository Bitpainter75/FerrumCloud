// Einstellungen der Installation (nur Administratoren): Aufrufe und Hilfen für die Seite. Das
// Schema kommt vom Server (internal/settings/schema.go); die Seite baut ihre Felder daraus.
import { api, ApiError } from './api.js'

export function loadSettings() {
  return api('GET', '/admin/settings')
}

export function saveSettings(values) {
  return api('PUT', '/admin/settings', { values })
}

// Höchstgröße und Typen des eigenen Logos; der Server prüft beides noch einmal am Inhalt.
export const logoMaxBytes = 1 << 20
export const logoAccept = 'image/png,image/jpeg,image/webp,image/svg+xml,.png,.jpg,.jpeg,.webp,.svg'

// uploadLogo schickt die Datei selbst als Körper und liefert die neue Version.
export async function uploadLogo(file, fetchImpl = globalThis.fetch) {
  if (file.size > logoMaxBytes) throw new ApiError(413, 'logo_too_large')
  const res = await fetchImpl('/api/admin/settings/logo', {
    method: 'PUT',
    credentials: 'same-origin',
    headers: { 'X-FerrumNix': '1' },
    body: file,
  })
  let data = null
  try {
    data = await res.json()
  } catch {
    data = null
  }
  if (!res.ok) throw new ApiError(res.status, data && data.error)
  return data?.logo || ''
}

export async function removeLogo() {
  await api('DELETE', '/admin/settings/logo')
  return ''
}

// bySection ordnet die Einstellungen ihren Abschnitten zu, in der Reihenfolge des Servers.
export function bySection(sections, items) {
  return sections.map((id) => ({ id, items: items.filter((it) => it.section === id) })).filter((s) => s.items.length)
}

// changedValues nennt nur die Werte, die sich gegenüber dem Stand vom Server geändert haben.
// Gesperrte Einstellungen (aus der Umgebung) gehen nie mit.
export function changedValues(items, edited) {
  const out = {}
  for (const it of items) {
    if (it.locked) continue
    const v = edited[it.key]
    if (v !== undefined && String(v) !== String(it.value)) out[it.key] = String(v)
  }
  return out
}

// toggleMulti schaltet einen Wert einer Mehrfachwahl ("deu+eng") um und hält die Reihenfolge
// der Optionen. Die letzte Auswahl lässt sich nicht abwählen.
export function toggleMulti(value, option, options) {
  const picked = new Set(String(value || '').split('+').filter(Boolean))
  if (picked.has(option)) {
    if (picked.size === 1) return value
    picked.delete(option)
  } else picked.add(option)
  return options.filter((o) => picked.has(o)).join('+')
}

// shortKey ist der Teil eines Schlüssels nach "cfg." für die Texte: "cfg.files.trashDays" wird
// zu "files.trashDays".
export function shortKey(key) {
  return String(key).replace(/^cfg\./, '')
}
