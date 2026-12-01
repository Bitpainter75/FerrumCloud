// Gemeinsame Statusanzeige für lange Dateiaktionen (reine Hilfen ohne Zustand): Kopieren,
// Verschieben und Löschen in der Ablage (Stand von /m/files/ops) und Übertragungen, Löschen und
// Verschieben auf einem Server (Stand von /m/deploy/transfers). Beide werden in dieselbe Form
// gebracht, damit eine Karte sie gleich zeigt.

// Form eines Eintrags: { key, source ('files' oder 'remote'), id, kind, status ('counting',
// 'running', 'done', 'warning', 'failed', 'cancelled'), unit ('files' oder 'items'), done,
// total, bytes, totalBytes, current, message, result: { done, skipped, errors } }.

const transferKinds = { upload: 'upload', download: 'download', delete: 'remoteDelete', remoteMove: 'remoteMove' }
const transferStatus = { scanning: 'counting', running: 'running', ok: 'done', warning: 'warning', failed: 'failed', cancelled: 'cancelled' }

// endStatus bewertet ein beendetes Ergebnis der Ablage.
function endStatus(result) {
  const errors = result?.errors?.length || 0
  if (!errors) return 'done'
  return result.done > 0 ? 'warning' : 'failed'
}

// fromFileOp bringt den Stand einer Aktion der Ablage in die gemeinsame Form.
export function fromFileOp(op) {
  let status = op.status === 'counting' ? 'counting' : 'running'
  if (op.finishedAt > 0) status = op.status === 'cancelled' ? 'cancelled' : endStatus(op.result)
  return {
    key: 'f' + op.id,
    source: 'files',
    id: op.id,
    kind: op.kind,
    status,
    unit: op.unit === 'files' ? 'files' : 'items',
    done: op.done || 0,
    total: op.total || 0,
    bytes: op.bytes || 0,
    totalBytes: op.totalBytes || 0,
    current: op.current || '',
    message: '',
    result: op.result ? { done: op.result.done || 0, skipped: op.result.skipped || 0, errors: op.result.errors || [] } : null,
  }
}

// fromTransfer bringt den Stand einer Übertragung (Server) in die gemeinsame Form.
export function fromTransfer(tr) {
  const kind = transferKinds[tr.direction] || 'download'
  const finished = tr.finishedAt > 0
  return {
    key: 'r' + tr.id,
    source: 'remote',
    id: tr.id,
    kind,
    status: finished ? transferStatus[tr.status] || 'failed' : tr.status === 'scanning' ? 'counting' : 'running',
    unit: kind === 'remoteMove' ? 'items' : 'files',
    done: tr.files || 0,
    total: tr.totalFiles || 0,
    bytes: tr.bytes || 0,
    totalBytes: tr.totalBytes || 0,
    current: tr.current || '',
    message: tr.status === 'cancelled' ? '' : tr.message || '',
    result: finished ? { done: tr.files || 0, skipped: tr.skipped || 0, errors: tr.errors || [] } : null,
  }
}

export function isFinished(a) {
  return !!a && !['counting', 'running'].includes(a.status)
}

// progressShare ist der Anteil 0 bis 1 (nach Bytes, sonst nach Zahl), null solange gezählt wird
// oder nichts zu zählen ist (unbestimmter Balken).
export function progressShare(a) {
  if (!a || a.status === 'counting') return null
  if (isFinished(a)) return 1
  if (a.totalBytes > 0) return Math.min(1, a.bytes / a.totalBytes)
  if (a.total > 0) return Math.min(1, a.done / a.total)
  return null
}

export function formatCount(n, locale) {
  try {
    return new Intl.NumberFormat(locale).format(n || 0)
  } catch {
    return String(n || 0)
  }
}

// activityTitle ist die Überschrift einer Zeile, etwa "Kopieren 1.234 von 5.000 Dateien".
export function activityTitle(a, t, locale) {
  const verb = t('progress.kind.' + a.kind)
  if (a.status === 'counting') return t('progress.counting', { verb })
  if (isFinished(a)) return t('progress.finished', { verb, status: t('progress.status.' + a.status) })
  if (!a.total) return verb
  return t('progress.title', {
    verb,
    done: formatCount(Math.min(a.done, a.total), locale),
    total: formatCount(a.total, locale),
    unit: t('progress.unit.' + a.unit),
  })
}

// resultLine fasst ein beendetes Ergebnis zusammen: erledigt, übersprungen, Fehler.
export function resultLine(a, t, locale) {
  const r = a?.result
  if (!r) return ''
  // Nach Dateien gezählt (und nicht abgebrochen): die Zahl der Dateien, sonst die Einträge.
  const files = a.unit === 'files' && a.status !== 'cancelled'
  const parts = [files ? t('progress.resultFiles', { n: formatCount(a.done, locale) }) : t('progress.resultDone', { n: formatCount(r.done, locale) })]
  if (r.skipped) parts.push(t('progress.resultSkipped', { n: formatCount(r.skipped, locale) }))
  if (r.errors.length) parts.push(t('progress.resultErrors', { n: formatCount(r.errors.length, locale) }))
  return parts.join(', ')
}

// errorList nennt die ersten Fehler mit Name und übersetztem Code.
export function errorList(a, t, max = 5) {
  const errs = a?.result?.errors || []
  if (!errs.length) return ''
  const text = (code) => {
    const key = 'error.' + code
    const s = t(key)
    return s === key ? code : s
  }
  const list = errs.slice(0, max).map((e) => `${baseOf(e.path)}: ${text(e.error)}`)
  if (errs.length > max) list.push('+' + (errs.length - max))
  return list.join(', ')
}

// baseOf ist der letzte Teil eines Pfads (Ablage wie Server).
export function baseOf(p) {
  const s = String(p || '').replace(/\/+$/, '')
  const i = s.lastIndexOf('/')
  return i >= 0 ? s.slice(i + 1) : s
}

// autoClose: ohne Fehler und nicht abgebrochen verschwindet eine Zeile nach kurzer Zeit.
export function autoClose(a) {
  return a.status === 'done' && !a.message
}
