// Konflikte bei Dateioperationen: vor Verschieben, Kopieren oder Hochladen fragt die Oberfläche
// den Server, welche Namen im Ziel belegt sind, und lässt für jeden entscheiden, was geschehen
// soll. Die Entscheidungen gehen als resolutions an /move bzw. als Parameter an /upload.
import { post } from './api.js'

export const actions = ['skip', 'replace', 'rename', 'keep']

// findConflicts fragt den Server. items: [{area, path}] für Einträge der Ablage, [{name, size,
// modified}] für Dateien aus dem Browser (modified in Unix-Sekunden).
export async function findConflicts(toArea, toPath, items, postImpl = post) {
  if (!items.length) return []
  const res = await postImpl('/m/files/conflicts', { toArea, toPath: toPath || '', items })
  return res?.conflicts || []
}

// uploadItem beschreibt eine Datei aus dem Browser für findConflicts.
export function uploadItem(file, name) {
  return { name, size: file.size || 0, modified: file.lastModified ? Math.floor(file.lastModified / 1000) : 0 }
}

// resolveConflicts geht die Konflikte der Reihe nach durch und fragt für jeden ask(conflict,
// index, total). ask liefert {action, name, all} oder null für Abbrechen. Mit all gilt die
// Entscheidung für alle weiteren; bei "rename" heißt das: die weiteren behalten beide (ein
// gemeinsamer neuer Name ginge nicht). Ergebnis: Objekt key -> {action, name?}, oder null,
// wenn abgebrochen wurde.
export async function resolveConflicts(conflicts, ask) {
  const out = {}
  let forAll = null
  for (let i = 0; i < conflicts.length; i++) {
    const c = conflicts[i]
    if (forAll) {
      out[c.key] = { action: forAll }
      continue
    }
    const answer = await ask(c, i, conflicts.length)
    if (!answer || !actions.includes(answer.action)) return null
    out[c.key] = answer.action === 'rename' ? { action: 'rename', name: (answer.name || '').trim() } : { action: answer.action }
    if (answer.all) forAll = answer.action === 'rename' ? 'keep' : answer.action
  }
  return out
}

// uploadParams macht aus einer Entscheidung die Parameter für das Hochladen einer Datei.
// skip heißt: gar nicht erst hochladen (null).
export function uploadParams(res) {
  if (!res || res.action === 'keep') return {}
  if (res.action === 'skip') return null
  if (res.action === 'rename') return { conflict: 'rename', newName: res.name }
  return { conflict: res.action }
}

// suggestName liefert zu einem Namen den nächsten freien nach dem Muster "Name (2).ext", solange
// taken(kandidat) wahr ist; wie uniqueName im Server.
export function suggestName(name, taken = () => false) {
  if (!taken(name)) return name
  const dot = name.lastIndexOf('.')
  const base = dot > 0 ? name.slice(0, dot) : name
  const ext = dot > 0 ? name.slice(dot) : ''
  for (let n = 2; ; n++) {
    const candidate = `${base} (${n})${ext}`
    if (!taken(candidate)) return candidate
  }
}

// validNewName prüft einen Namen für Umbenennen im Dialog wie der Server (validName).
export function validNewName(name) {
  const n = (name || '').trim()
  if (!n || n === '.' || n === '..' || n.length > 255 || /[/\0]/.test(n)) return false
  return n.toLowerCase() !== '.ferrumnix'
}

// differs sagt, welche Angaben der kommenden Seite von der vorhandenen abweichen, damit der
// Dialog sie hervorheben kann: size bei anderer Größe, modified wenn die kommende neuer ist.
export function differs(existing, incoming) {
  return {
    size: !existing.isDir && !incoming.isDir && existing.size !== incoming.size,
    modified: (incoming.modified || 0) > (existing.modified || 0),
  }
}

// moveErrors fasst die Fehler einer Antwort von /move für eine Meldung zusammen.
export function moveErrors(res, baseName, t) {
  if (!res?.errors?.length) return ''
  return res.errors.map((x) => `${baseName(x.path)}: ${t('error.' + x.error)}`).join(', ')
}
