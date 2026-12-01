import { describe, expect, it } from 'vitest'
import { archiveSeries, previousArchive, orderPair, diffPath, sizeChange, crumbs, relPath, restoreSources, barShare } from './backupdiff.js'

const fmt = (n) => n + ' B'

describe('archiveSeries', () => {
  it('drops timestamps', () => {
    expect(archiveSeries('docs-2026-11-29T03:00:00Z')).toBe('docs-#')
    expect(archiveSeries('host-2026-11-29_0300')).toBe('host-#')
    expect(archiveSeries('Fotos2019-2026-11-29')).toBe('Fotos2019-#')
    expect(archiveSeries('backup-17')).toBe('backup-#')
  })
})

describe('previousArchive', () => {
  const list = [
    { name: 'docs-2026-11-30T03:00:00Z', start: 300 },
    { name: 'fotos-2026-11-29T03:00:00Z', start: 250 },
    { name: 'docs-2026-11-29T03:00:00Z', start: 200 },
    { name: 'docs-2026-11-29T02:00:00Z.checkpoint', start: 150 },
    { name: 'docs-2026-11-28T03:00:00Z', start: 100 },
  ]
  it('takes the next older archive of the same series', () => {
    expect(previousArchive(list, list[0]).name).toBe('docs-2026-11-29T03:00:00Z')
    expect(previousArchive(list, list[2]).name).toBe('docs-2026-11-28T03:00:00Z')
  })
  it('returns null without an older one', () => {
    expect(previousArchive(list, list[4])).toBe(null)
    expect(previousArchive(list, list[1])).toBe(null)
    expect(previousArchive(list, list[3])).toBe(null)
  })
  it('works with start as text', () => {
    const l = [{ name: 'a-2', start: '2026-11-30T03:00:00' }, { name: 'a-1', start: '2026-11-29T03:00:00' }]
    expect(previousArchive(l, l[0]).name).toBe('a-1')
  })
})

describe('orderPair and diffPath', () => {
  it('orders by start', () => {
    const a = { name: 'x', start: 5 }
    const b = { name: 'y', start: 3 }
    expect(orderPair(a, b)).toEqual([b, a])
    expect(orderPair(b, a)).toEqual([b, a])
  })
  it('builds the address', () => {
    expect(diffPath(3, 'a:1', 'b 2')).toBe('/m/backup/archives/diff?repo=3&older=a%3A1&newer=b+2')
  })
})

describe('sizeChange', () => {
  it('formats the change', () => {
    expect(sizeChange({ change: 'added', sizeNew: 5 }, fmt)).toBe('+5 B')
    expect(sizeChange({ change: 'removed', sizeOld: 3 }, fmt)).toBe('-3 B')
    expect(sizeChange({ change: 'modified', added: 9, removed: 4 }, fmt)).toBe('+9 B / -4 B')
    expect(sizeChange({ change: 'mode' }, fmt)).toBe('')
    expect(sizeChange({ change: 'added', isDir: true, sizeNew: 0 }, fmt)).toBe('')
  })
})

describe('crumbs and relPath', () => {
  it('starts at the root', () => {
    expect(crumbs('home/p', 'home/p', 'Alle')).toEqual([{ name: 'Alle', path: 'home/p' }])
    expect(crumbs('home/p', 'home/p/a/b', 'Alle')).toEqual([
      { name: 'Alle', path: 'home/p' },
      { name: 'a', path: 'home/p/a' },
      { name: 'b', path: 'home/p/a/b' },
    ])
    expect(crumbs('', 'x/y', 'Alle').map((c) => c.path)).toEqual(['', 'x', 'x/y'])
  })
  it('splits paths below a folder', () => {
    expect(relPath('a/b/c.txt', 'a')).toEqual({ folder: 'b', name: 'c.txt' })
    expect(relPath('a/c.txt', 'a')).toEqual({ folder: '', name: 'c.txt' })
    expect(relPath('z/c.txt', 'a')).toEqual({ folder: 'z', name: 'c.txt' })
  })
})

describe('restoreSources and barShare', () => {
  it('knows which archive holds the file', () => {
    expect(restoreSources({ change: 'added' })).toEqual({ older: false, newer: true })
    expect(restoreSources({ change: 'removed' })).toEqual({ older: true, newer: false })
    expect(restoreSources({ change: 'modified' })).toEqual({ older: true, newer: true })
  })
  it('scales bars', () => {
    expect(barShare(0, 10)).toBe(0)
    expect(barShare(10, 10)).toBe(100)
    expect(barShare(1, 1000)).toBe(2)
  })
})
