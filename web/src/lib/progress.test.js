import { describe, it, expect } from 'vitest'
import { fromFileOp, fromTransfer, isFinished, progressShare, activityTitle, resultLine, errorList, baseOf, autoClose, formatCount } from './progress.js'

// t wie in der Oberfläche, mit deutschen Sätzen für die Prüfung.
const texts = {
  'progress.title': '{verb} {done} von {total} {unit}',
  'progress.counting': '{verb}: zählen',
  'progress.finished': '{verb}: {status}',
  'progress.unit.files': 'Dateien',
  'progress.unit.items': 'Einträgen',
  'progress.kind.copy': 'Kopieren',
  'progress.kind.remoteDelete': 'Löschen',
  'progress.status.warning': 'mit Fehlern',
  'progress.resultDone': '{n} erledigt',
  'progress.resultFiles': '{n} Dateien',
  'progress.resultSkipped': '{n} übersprungen',
  'progress.resultErrors': '{n} Fehler',
  'error.not_found': 'Nicht gefunden',
}
const t = (k, p = {}) => (texts[k] ?? k).replace(/\{(\w+)\}/g, (_, n) => p[n] ?? '')

describe('progress', () => {
  it('normalizes a running file op', () => {
    const a = fromFileOp({ id: 3, kind: 'copy', status: 'running', unit: 'files', done: 1234, total: 5000, bytes: 10, totalBytes: 40, current: 'a/b.jpg' })
    expect(a).toMatchObject({ key: 'f3', source: 'files', status: 'running', unit: 'files', done: 1234, total: 5000 })
    expect(isFinished(a)).toBe(false)
    expect(progressShare(a)).toBe(0.25)
    expect(activityTitle(a, t, 'de')).toBe('Kopieren 1.234 von 5.000 Dateien')
  })

  it('rates finished file ops by their result', () => {
    const base = { id: 1, kind: 'move', unit: 'items', finishedAt: 5 }
    expect(fromFileOp({ ...base, status: 'done', result: { done: 2, skipped: 0, errors: [] } }).status).toBe('done')
    expect(fromFileOp({ ...base, status: 'done', result: { done: 1, errors: [{ path: 'x', error: 'exists' }] } }).status).toBe('warning')
    expect(fromFileOp({ ...base, status: 'done', result: { done: 0, errors: [{ path: 'x', error: 'exists' }] } }).status).toBe('failed')
    expect(fromFileOp({ ...base, status: 'cancelled', result: { done: 1, errors: [] } }).status).toBe('cancelled')
  })

  it('counting has no share and its own title', () => {
    const a = fromFileOp({ id: 1, kind: 'copy', status: 'counting', unit: 'files' })
    expect(progressShare(a)).toBe(null)
    expect(activityTitle(a, t, 'de')).toBe('Kopieren: zählen')
  })

  it('normalizes transfers', () => {
    const a = fromTransfer({ id: 9, direction: 'delete', status: 'running', files: 2, totalFiles: 8 })
    expect(a).toMatchObject({ key: 'r9', kind: 'remoteDelete', unit: 'files', status: 'running' })
    expect(progressShare(a)).toBe(0.25)
    const m = fromTransfer({ id: 2, direction: 'remoteMove', status: 'scanning' })
    expect(m.unit).toBe('items')
    expect(m.status).toBe('counting')
    const done = fromTransfer({ id: 4, direction: 'upload', status: 'warning', files: 3, skipped: 1, finishedAt: 7, errors: [{ path: '/srv/a.txt', error: 'not_found' }] })
    expect(done.status).toBe('warning')
    expect(done.result).toEqual({ done: 3, skipped: 1, errors: [{ path: '/srv/a.txt', error: 'not_found' }] })
    expect(fromTransfer({ id: 5, direction: 'download', status: 'cancelled', message: 'cancelled', finishedAt: 1 }).message).toBe('')
  })

  it('summarizes results and errors', () => {
    const a = fromTransfer({ id: 4, direction: 'delete', status: 'warning', files: 1200, skipped: 2, finishedAt: 7, errors: [{ path: '/srv/a.txt', error: 'not_found' }, { path: '/srv/b', error: 'odd_code' }] })
    expect(activityTitle(a, t, 'de')).toBe('Löschen: mit Fehlern')
    expect(resultLine(a, t, 'de')).toBe('1.200 Dateien, 2 übersprungen, 2 Fehler')
    const moved = fromFileOp({ id: 1, kind: 'move', unit: 'items', status: 'done', done: 3, finishedAt: 2, result: { done: 3, errors: [] } })
    expect(resultLine(moved, t, 'de')).toBe('3 erledigt')
    const cut = fromFileOp({ id: 1, kind: 'copy', unit: 'files', status: 'cancelled', done: 50, finishedAt: 2, result: { done: 1, errors: [] } })
    expect(resultLine(cut, t, 'de')).toBe('1 erledigt')
    expect(errorList(a, t)).toBe('a.txt: Nicht gefunden, b: odd_code')
    const many = { result: { errors: Array.from({ length: 7 }, (_, i) => ({ path: 'p' + i, error: 'x' })) } }
    expect(errorList(many, t, 5).endsWith('+2')).toBe(true)
    expect(autoClose(a)).toBe(false)
    expect(autoClose({ status: 'done', message: '' })).toBe(true)
  })

  it('helpers', () => {
    expect(baseOf('a/b/c.txt')).toBe('c.txt')
    expect(baseOf('/srv/dir/')).toBe('dir')
    expect(baseOf('')).toBe('')
    expect(formatCount(1234567, 'en')).toBe('1,234,567')
    expect(progressShare({ status: 'running', done: 7, total: 5 })).toBe(1)
  })
})
