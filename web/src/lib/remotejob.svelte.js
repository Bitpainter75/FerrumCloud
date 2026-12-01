// Abläufe der rechten Hälfte, wenn sie eine Verbindung zeigt (Files.svelte ruft sie auf):
// Herunterladen in die Ablage und Hochladen auf den Server mit Konfliktdialog, dazu Umbenennen,
// neuer Ordner, Löschen und Verschieben auf dem Server. Eine Übertragung läuft im Hintergrund auf
// dem Server; ihr Stand (remoteJob.current) wird hier abgefragt, bis sie endet.
import { findConflicts, resolveConflicts } from './conflicts.js'
import { askConflict } from './conflicts.svelte.js'
import { askConfirm, askText } from './ask.svelte.js'
import { t } from './i18n.js'
import {
  startTransfer,
  getTransfer,
  cancelTransfer,
  finished,
  remoteConflicts,
  remoteMkdir,
  remoteRename,
  remoteDelete,
  remoteMove,
  conflictItemsDownload,
  conflictItemsUpload,
  downloadResolutions,
  withIncoming,
  transferErrors,
  remoteErrorText,
  codeText,
  validRemoteName,
  remoteBase,
} from './remote.js'

let job = $state(null)
let timer = null
let onDone = null

export const remoteJob = {
  get current() {
    return job
  },
}

function poll() {
  clearTimeout(timer)
  timer = setTimeout(async () => {
    if (!job) return
    try {
      job = await getTransfer(job.id)
    } catch {
      // nächster Versuch
    }
    if (finished(job)) onDone?.(job)
    else poll()
  }, 700)
}

// run startet eine Übertragung; done(job) läuft nach dem Ende (Listen neu laden, Meldung).
async function run(ref, body, done) {
  if (job && !finished(job)) throw Object.assign(new Error('busy'), { code: 'busy' })
  const res = await startTransfer(ref, body)
  onDone = done
  job = { id: res.id, direction: body.direction, status: 'scanning', files: 0, totalFiles: 0, bytes: 0, totalBytes: 0, errors: [] }
  poll()
}

export async function cancelRemoteJob() {
  if (job && !finished(job)) await cancelTransfer(job.id).catch(() => {})
}

export function closeRemoteJob() {
  if (job && finished(job)) job = null
}

// resultText fasst das Ende einer Übertragung für die Fehlerzeile der Seite zusammen ('' wenn
// alles klappte).
export function resultText(j) {
  if (!j || j.status === 'ok' || j.status === 'cancelled') return ''
  const errs = transferErrors(j, t)
  if (j.message) return codeText(j.message, t) + (errs ? ': ' + errs : '')
  return errs
}

// download holt Einträge des Servers in den Ordner dir des Bereichs area. Belegte Namen klärt
// der Konfliktdialog (Prüfung über die Ablage, also mit deren Rechten).
export async function download(ref, items, area, dir, move, done) {
  const conflicts = await findConflicts(area, dir, conflictItemsDownload(items))
  let resolutions = {}
  if (conflicts.length) {
    const res = await resolveConflicts(conflicts, (c, i, n) => askConflict(c, i, n))
    if (!res) return false
    resolutions = downloadResolutions(res, items)
  }
  await run(ref, { direction: 'download', move, paths: items.map((i) => i.path), area, localDir: dir, resolutions }, done)
  return true
}

// upload schreibt Einträge der Ablage in den Ordner remoteDir des Servers; belegte Namen prüft
// der Server vorher.
export async function upload(ref, area, items, remoteDir, move, done) {
  const found = await remoteConflicts(ref, remoteDir, conflictItemsUpload(items))
  const conflicts = withIncoming(found?.conflicts || [], area)
  let resolutions = {}
  if (conflicts.length) {
    const res = await resolveConflicts(conflicts, (c, i, n) => askConflict(c, i, n))
    if (!res) return false
    resolutions = res
  }
  await run(ref, { direction: 'upload', move, paths: items.map((i) => i.path), area, remoteDir, resolutions }, done)
  return true
}

// rename fragt nach dem neuen Namen; true, wenn umbenannt wurde.
export async function rename(ref, it) {
  const name = await askText(t('files.rename'), it.name)
  if (!name?.trim() || name.trim() === it.name) return false
  if (!validRemoteName(name.trim())) throw Object.assign(new Error('invalid_name'), { code: 'invalid_name' })
  await remoteRename(ref, it.path, name.trim())
  return true
}

export async function mkdir(ref, dir) {
  const name = await askText(t('files.newFolder'), '')
  if (!name?.trim()) return false
  if (!validRemoteName(name.trim())) throw Object.assign(new Error('invalid_name'), { code: 'invalid_name' })
  await remoteMkdir(ref, dir, name.trim())
  return true
}

// remove löscht nach Rückfrage; auf dem Server gibt es keinen Papierkorb. Ergebnis: Text der
// Fehler oder '' (null bei Abbruch).
export async function remove(ref, items) {
  const msg = items.length === 1 ? t('remote.deleteOne', { name: items[0].name }) : t('remote.deleteMany', { n: items.length })
  if (!(await askConfirm(msg, { danger: true, okLabel: t('files.delete') }))) return null
  const res = await remoteDelete(
    ref,
    items.map((i) => i.path),
  )
  return errorsText(res)
}

// moveWithin verschiebt Einträge in einen Ordner desselben Servers (Ziehen in der Hälfte).
export async function moveWithin(ref, paths, to) {
  return errorsText(await remoteMove(ref, paths, to))
}

function errorsText(res) {
  if (!res?.errors?.length) return ''
  return res.errors.map((e) => `${remoteBase(e.path)}: ${codeText(e.error, t)}`).join(', ')
}

export { remoteErrorText }
