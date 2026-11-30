import { describe, it, expect, vi } from 'vitest'
import { findConflicts, uploadItem, resolveConflicts, uploadParams, suggestName, validNewName, differs } from './conflicts.js'

const c = (key) => ({ key, name: key, existing: {}, incoming: {}, suggestion: key + ' (2)' })

describe('conflicts', () => {
  it('asks the server only when there is something to check', async () => {
    const post = vi.fn(async () => ({ conflicts: [c('a')] }))
    expect(await findConflicts(1, '', [], post)).toEqual([])
    expect(post).not.toHaveBeenCalled()
    expect(await findConflicts(1, 'Ziel', [{ area: 1, path: 'a' }], post)).toHaveLength(1)
    expect(post).toHaveBeenCalledWith('/m/files/conflicts', { toArea: 1, toPath: 'Ziel', items: [{ area: 1, path: 'a' }] })
  })

  it('describes browser files in seconds', () => {
    expect(uploadItem({ size: 5, lastModified: 1700000000999 }, 'x/a.txt')).toEqual({ name: 'x/a.txt', size: 5, modified: 1700000000 })
    expect(uploadItem({}, 'b')).toEqual({ name: 'b', size: 0, modified: 0 })
  })

  it('collects one answer per conflict', async () => {
    const answers = [{ action: 'skip' }, { action: 'rename', name: ' neu.txt ' }, { action: 'replace' }]
    const ask = vi.fn(async (_c, i) => answers[i])
    const res = await resolveConflicts([c('a'), c('b'), c('c')], ask)
    expect(res).toEqual({ a: { action: 'skip' }, b: { action: 'rename', name: 'neu.txt' }, c: { action: 'replace' } })
    expect(ask).toHaveBeenLastCalledWith(c('c'), 2, 3)
  })

  it('applies an answer to all further conflicts', async () => {
    const ask = vi.fn(async () => ({ action: 'replace', all: true }))
    expect(await resolveConflicts([c('a'), c('b'), c('c')], ask)).toEqual({ a: { action: 'replace' }, b: { action: 'replace' }, c: { action: 'replace' } })
    expect(ask).toHaveBeenCalledTimes(1)
  })

  it('keeps both for the rest when rename is meant for all', async () => {
    const ask = async () => ({ action: 'rename', name: 'x.txt', all: true })
    expect(await resolveConflicts([c('a'), c('b')], ask)).toEqual({ a: { action: 'rename', name: 'x.txt' }, b: { action: 'keep' } })
  })

  it('cancels the whole operation', async () => {
    const ask = vi.fn(async (_c, i) => (i === 0 ? { action: 'skip' } : null))
    expect(await resolveConflicts([c('a'), c('b'), c('c')], ask)).toBeNull()
    expect(ask).toHaveBeenCalledTimes(2)
  })

  it('turns answers into upload parameters', () => {
    expect(uploadParams(undefined)).toEqual({})
    expect(uploadParams({ action: 'keep' })).toEqual({})
    expect(uploadParams({ action: 'skip' })).toBeNull()
    expect(uploadParams({ action: 'replace' })).toEqual({ conflict: 'replace' })
    expect(uploadParams({ action: 'rename', name: 'b.txt' })).toEqual({ conflict: 'rename', newName: 'b.txt' })
  })

  it('suggests free names like the server', () => {
    const taken = new Set(['a.txt', 'a (2).txt', 'Ordner', '.env'])
    expect(suggestName('a.txt', (n) => taken.has(n))).toBe('a (3).txt')
    expect(suggestName('Ordner', (n) => taken.has(n))).toBe('Ordner (2)')
    expect(suggestName('.env', (n) => taken.has(n))).toBe('.env (2)')
    expect(suggestName('frei.txt', (n) => taken.has(n))).toBe('frei.txt')
  })

  it('checks new names', () => {
    expect(validNewName('neu.txt')).toBe(true)
    for (const bad of ['', '  ', '.', '..', 'a/b', '.FerrumNix', 'x'.repeat(256)]) expect(validNewName(bad)).toBe(false)
  })

  it('marks what differs on the incoming side', () => {
    expect(differs({ size: 1, modified: 10 }, { size: 2, modified: 20 })).toEqual({ size: true, modified: true })
    expect(differs({ size: 1, modified: 30 }, { size: 1, modified: 20 })).toEqual({ size: false, modified: false })
    expect(differs({ isDir: true, modified: 1 }, { isDir: true, modified: 1 })).toEqual({ size: false, modified: false })
  })
})
