import { describe, it, expect } from 'vitest'
import { resolveRelative, relativeLink, imagePlacement, imageAlt, parseFileUrl, isMarkdown, expandTrail, loadOpenChapters, saveOpenChapters } from './wiki.js'

describe('resolveRelative', () => {
  it('resolves against the folder of the page', () => {
    expect(resolveRelative('Server/Backup.md', 'Restore.md')).toBe('Server/Restore.md')
    expect(resolveRelative('Server/Backup.md', './assets/a%20b.png')).toBe('Server/assets/a b.png')
    expect(resolveRelative('Server/Backup.md', '../Start.md#oben')).toBe('Start.md')
    expect(resolveRelative('Start.md', 'Server/Backup.md?x=1')).toBe('Server/Backup.md')
  })

  it('refuses targets outside the area', () => {
    expect(resolveRelative('Start.md', '../geheim.md')).toBeNull()
    expect(resolveRelative('a/b.md', '../../x')).toBeNull()
  })
})

describe('relativeLink', () => {
  it('builds the shortest relative path', () => {
    expect(relativeLink('Server/Backup.md', 'Server/assets/bild.png')).toBe('assets/bild.png')
    expect(relativeLink('Server/Backup.md', 'Start.md')).toBe('../Start.md')
    expect(relativeLink('Start.md', 'Server/Backup.md')).toBe('Server/Backup.md')
    expect(relativeLink('a/b/c.md', 'a/x/y.md')).toBe('../x/y.md')
  })

  it('encodes spaces and special characters', () => {
    expect(relativeLink('Notiz.md', 'assets/mein Bild (1).png')).toBe('assets/mein%20Bild%20(1).png')
  })

  it('round-trips through resolveRelative', () => {
    const doc = 'Familie/Rezepte/Kuchen.md'
    for (const target of ['Familie/Einkauf.md', 'Familie/Rezepte/assets/ä ö.jpg', 'Start.md']) {
      expect(resolveRelative(doc, relativeLink(doc, target))).toBe(target)
    }
  })
})

describe('parseFileUrl', () => {
  it('recognises file urls of the storage', () => {
    expect(parseFileUrl('/api/m/files/file?area=3&path=a%2Fb.md')).toEqual({ area: 3, path: 'a/b.md' })
    expect(parseFileUrl('https://example.org/x')).toBeNull()
    expect(parseFileUrl('/api/m/files/file?area=x&path=a')).toBeNull()
  })

  it('knows markdown names', () => {
    expect(isMarkdown('a.MD')).toBe(true)
    expect(isMarkdown('a.txt')).toBe(false)
  })
})

import {
  wikiRoute, flattenTree, trailTo, moveName, slugPathOf, resolveWikiTarget, attachedMedia, linkContext, slugify,
} from './wiki.js'

describe('wiki view helpers', () => {
  const nodes = [
    { name: 'kap', path: 'W/kap', isDir: true, page: 'W/kap/index.md', title: 'Kapitel', children: [
      { name: 'a.md', path: 'W/kap/a.md', page: 'W/kap/a.md', title: 'A' },
    ] },
    { name: 'b.md', path: 'W/b.md', page: 'W/b.md', title: 'B' },
  ]

  it('builds routes relative to the wiki folder', () => {
    expect(wikiRoute(3)).toBe('/wiki/3')
    expect(wikiRoute(3, 'W', 'W/kap/a b.md')).toBe('/wiki/3/kap/a%20b.md')
    expect(wikiRoute(3, '', 'x.md')).toBe('/wiki/3/x.md')
  })

  it('walks the tree', () => {
    expect(flattenTree(nodes).map((n) => n.title)).toEqual(['Kapitel', 'A', 'B'])
    expect(trailTo(nodes, 'W/kap/a.md').map((n) => n.title)).toEqual(['Kapitel', 'A'])
    expect(trailTo(nodes, 'W/kap/index.md').map((n) => n.title)).toEqual(['Kapitel'])
    expect(trailTo(nodes, 'W/nichts.md')).toEqual([])
  })

  it('moves names for manual order', () => {
    expect(moveName(['a', 'b', 'c'], 'c', 'a')).toEqual(['c', 'a', 'b'])
    expect(moveName(['a', 'b', 'c'], 'a', 'c', true)).toEqual(['b', 'c', 'a'])
    expect(moveName(['a', 'b'], 'a', 'fehlt')).toEqual(['a', 'b'])
  })

  it('resolves LeafWiki targets', () => {
    const pages = ['W/index.md', 'W/docker/index.md', 'W/docker/dockhand.md']
    expect(slugPathOf('W', 'W/docker/index.md')).toBe('docker')
    expect(resolveWikiTarget('W', 'W/a.md', '/docker/dockhand', pages)).toEqual({ path: 'W/docker/dockhand.md', page: true })
    expect(resolveWikiTarget('W', 'W/a.md', '/Docker', pages)).toEqual({ path: 'W/docker/index.md', page: true })
    // LeafWiki legt assets neben root: Wiki-Ordner "LeafWiki/root", Bilder in "LeafWiki/assets".
    expect(resolveWikiTarget('LeafWiki/root', 'LeafWiki/root/a.md', '/assets/ID1/bild.png')).toEqual({ path: 'LeafWiki/assets/ID1/bild.png', page: false })
    expect(resolveWikiTarget('', 'a.md', '/assets/ID1/b.png')).toEqual({ path: 'assets/ID1/b.png', page: false })
    expect(resolveWikiTarget('W', 'W/kap/a.md', '../b.md#x')).toEqual({ path: 'W/b.md', page: true })
    expect(resolveWikiTarget('W', 'W/a.md', 'https://x.org')).toBe(null)
    expect(resolveWikiTarget('W', 'W/a.md', '/../../etc/passwd')).toBe(null)
  })

  it('collects attached media', () => {
    const md = '![Bild](bilder/x.png) [PDF](doku.pdf) [Seite](b.md) ![x](bilder/x.png) [ext](https://x)'
    expect(attachedMedia(md, 'W', 'W/a.md')).toEqual([
      { path: 'W/bilder/x.png', name: 'x.png', image: true },
      { path: 'W/doku.pdf', name: 'doku.pdf', image: false },
    ])
  })

  it('detects link contexts for suggestions', () => {
    expect(linkContext('Siehe [Doku](ka')).toEqual({ kind: 'target', query: 'ka', from: 13 })
    expect(linkContext('Siehe [Dok')).toEqual({ kind: 'text', query: 'Dok', from: 6 })
    expect(linkContext('Bild ![al')).toBe(null)
    expect(linkContext('- [x')).toBe(null)
    expect(linkContext('kein Link')).toBe(null)
  })

  it('makes file names from titles', () => {
    expect(slugify('Über Größe & Maß')).toBe('ueber-groesse-mass')
    expect(slugify('  ')).toBe('seite')
  })
})

describe('expandTrail', () => {
  const trail = [{ path: 'W/a', isDir: true }, { path: 'W/a/b', isDir: true }, { path: 'W/a/b/c.md', isDir: false }]
  it('opens every chapter on the way to the page', () => {
    expect([...expandTrail(new Set(), trail)]).toEqual(['W/a', 'W/a/b'])
  })
  it('keeps other open chapters', () => {
    expect([...expandTrail(new Set(['W/x']), trail)].sort()).toEqual(['W/a', 'W/a/b', 'W/x'])
  })
  it('returns null when nothing changes', () => {
    expect(expandTrail(new Set(['W/a', 'W/a/b']), trail)).toBeNull()
    expect(expandTrail(new Set(), [])).toBeNull()
  })
})

describe('open chapters storage', () => {
  it('round-trips and ignores garbage', () => {
    const store = {}
    globalThis.localStorage = { getItem: (k) => store[k] ?? null, setItem: (k, v) => (store[k] = String(v)) }
    try {
      saveOpenChapters('7', new Set(['W/a', 'W/b']))
      expect([...loadOpenChapters('7')]).toEqual(['W/a', 'W/b'])
      expect(loadOpenChapters('8').size).toBe(0)
      store['fnx-wiki-open-9'] = '{"x":1}'
      expect(loadOpenChapters('9').size).toBe(0)
      store['fnx-wiki-open-10'] = 'kaputt'
      expect(loadOpenChapters('10').size).toBe(0)
    } finally {
      delete globalThis.localStorage
    }
  })
})

describe('imagePlacement', () => {
  it('links images in the folder of the page or below', () => {
    expect(imagePlacement(1, 'Server/Backup.md', 1, 'Server/bild.png')).toEqual({ mode: 'link', link: 'bild.png' })
    expect(imagePlacement(1, 'Server/Backup.md', 1, 'Server/assets/a b.png')).toEqual({ mode: 'link', link: 'assets/a%20b.png' })
    expect(imagePlacement(1, 'Start.md', 1, 'Fotos/x/y.jpg')).toEqual({ mode: 'link', link: 'Fotos/x/y.jpg' })
  })

  it('copies images from elsewhere next to the page', () => {
    expect(imagePlacement(1, 'Server/Backup.md', 1, 'Fotos/bild.png')).toEqual({ mode: 'copy', dir: 'Server/assets' })
    expect(imagePlacement(1, 'Server/Backup.md', 1, 'Serverx/bild.png')).toEqual({ mode: 'copy', dir: 'Server/assets' })
    expect(imagePlacement(1, 'Server/Sub/Seite.md', 1, 'Server/bild.png')).toEqual({ mode: 'copy', dir: 'Server/Sub/assets' })
    expect(imagePlacement(1, 'Start.md', 2, 'bild.png')).toEqual({ mode: 'copy', dir: 'assets' })
    expect(imagePlacement('3', 'Start.md', 3, 'bild.png')).toEqual({ mode: 'link', link: 'bild.png' })
  })
})

describe('imageAlt', () => {
  it('uses the file name without extension', () => {
    expect(imageAlt('Fotos/Urlaub 2026.jpg')).toBe('Urlaub 2026')
    expect(imageAlt('.hidden')).toBe('.hidden')
    expect(imageAlt('a[1].png')).toBe('a 1')
  })
})
