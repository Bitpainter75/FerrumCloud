import { describe, it, expect } from 'vitest'
import { archiveSupported, archiveBaseName, zipName, buildArchiveTree, minimalSelection, archiveFileUrl } from './archive.js'

describe('archive helpers', () => {
  it('knows the supported formats', () => {
    expect(archiveSupported('a.ZIP')).toBe(true)
    expect(archiveSupported('a.tar.gz')).toBe(true)
    expect(archiveSupported('a.tgz')).toBe(true)
    expect(archiveSupported('a.7z')).toBe(false)
    expect(archiveSupported('a.gz')).toBe(false)
  })

  it('strips the archive ending', () => {
    expect(archiveBaseName('Urlaub.tar.gz')).toBe('Urlaub')
    expect(archiveBaseName('x.zip')).toBe('x')
    expect(archiveBaseName('.zip')).toBe('.zip')
    expect(zipName(' Paket ')).toBe('Paket.zip')
    expect(zipName('a.ZIP')).toBe('a.ZIP')
  })

  it('builds a tree with implied folders', () => {
    const t = buildArchiveTree([
      { path: 'b.txt', size: 1, isDir: false },
      { path: 'docs/x/y.txt', size: 2, isDir: false },
      { path: 'docs', isDir: true, modified: 5 },
      { path: 'a.txt', size: 3, isDir: false },
    ])
    expect(t.children.map((c) => c.name)).toEqual(['docs', 'a.txt', 'b.txt'])
    expect(t.children[0].modified).toBe(5)
    expect(t.children[0].children[0].path).toBe('docs/x')
    expect(t.children[0].children[0].children[0].size).toBe(2)
  })

  it('drops paths inside selected folders', () => {
    expect(minimalSelection(['docs/a', 'docs', 'b', 'docs2'])).toEqual(['b', 'docs', 'docs2'])
  })

  it('builds file addresses', () => {
    expect(archiveFileUrl(1, 'a.zip', 'x y.txt')).toBe('/api/m/files/archive/file?area=1&path=a.zip&entry=x+y.txt')
    expect(archiveFileUrl(1, 'a.zip', 'b', true)).toContain('download=1')
  })
})
