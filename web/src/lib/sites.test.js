import { describe, it, expect } from 'vitest'
import {
  validSlug,
  suggestSlug,
  siteLocation,
  stripMd,
  pageHref,
  flattenNav,
  findPagePath,
  headingId,
  navToTree,
  homeOf,
  treeTrail,
  siteFiles,
  pathOfFile,
  resolveSiteLink,
  editRoute,
  collectToc,
  assetUrl,
  styleUrl,
  applySiteStyle,
} from './sites.js'

describe('slugs', () => {
  it('validates names', () => {
    expect(validSlug('reisetagebuch')).toBe(true)
    expect(validSlug('a-b')).toBe(true)
    expect(validSlug('ab')).toBe(false)
    expect(validSlug('-ab')).toBe(false)
    expect(validSlug('ab-')).toBe(false)
    expect(validSlug('Ab1')).toBe(false)
    expect(validSlug('x'.repeat(65))).toBe(false)
  })

  it('suggests names from folder names', () => {
    expect(suggestSlug('Reise Tagebuch 2026')).toBe('reise-tagebuch-2026')
    expect(suggestSlug('Übersicht & Größe')).toBe('uebersicht-groesse')
    expect(suggestSlug('Café')).toBe('cafe')
    expect(validSlug(suggestSlug('!'))).toBe(true)
    expect(validSlug(suggestSlug('a'))).toBe(true)
    expect(suggestSlug('x'.repeat(100)).length).toBe(64)
  })
})

describe('addresses', () => {
  it('reads slug and page from the address', () => {
    expect(siteLocation('/p/doku')).toEqual({ slug: 'doku', page: '' })
    expect(siteLocation('/p/doku/Kapitel%201/Seite')).toEqual({ slug: 'doku', page: 'Kapitel 1/Seite' })
    expect(siteLocation('/m/files')).toEqual({ slug: '', page: '' })
  })

  it('builds page addresses without .md', () => {
    expect(stripMd('a/b.md')).toBe('a/b')
    expect(pageHref('doku', 'Kapitel 1/Seite.md')).toBe('/p/doku/Kapitel%201/Seite')
    expect(pageHref('doku', '')).toBe('/p/doku')
    expect(siteLocation(pageHref('doku', 'Ä/ö.md')).page).toBe('Ä/ö')
  })

  it('finds the server path of a page', () => {
    expect(findPagePath('a/b', ['x.md', 'a/b.md'])).toBe('a/b.md')
    expect(findPagePath('neu', [])).toBe('neu.md')
    expect(findPagePath('', ['a.md'])).toBe('')
  })
})

describe('navigation', () => {
  const nav = [
    { title: 'Start', path: 'index.md', children: [] },
    {
      title: 'Kapitel',
      path: null,
      children: [
        { title: 'Eins', path: 'kap/eins.md', children: [] },
        { title: 'Zwei', path: 'kap/zwei.md', children: [{ title: 'Tief', path: 'kap/zwei/tief.md', children: [] }] },
      ],
    },
  ]

  it('flattens the tree in reading order', () => {
    expect(flattenNav(nav).map((n) => n.title)).toEqual(['Start', 'Eins', 'Zwei', 'Tief'])
  })
})

describe('headings and links', () => {
  it('makes unique heading ids', () => {
    const used = new Set()
    expect(headingId('Erste Schritte', used)).toBe('erste-schritte')
    expect(headingId('Erste Schritte', used)).toBe('erste-schritte-2')
    expect(headingId('Größe', used)).toBe('groesse')
    expect(headingId('!!!', used)).toBe('abschnitt')
  })

})

describe('reading layout like the wiki', () => {
  // So liefert der Server den Baum: Startseite vorn mit Pfad "", Kapitel ohne eigene Seite mit
  // Pfad null.
  const nav = [
    { title: 'Start', path: '', file: 'index.md', children: [] },
    {
      title: 'Kapitel',
      path: 'kap',
      file: 'kap/index.md',
      children: [
        { title: 'Eins', path: 'kap/eins', file: 'kap/eins.md', children: [] },
        { title: 'Ordner', path: null, children: [{ title: 'Tief', path: 'kap/ordner/tief', file: 'kap/ordner/tief.md', children: [] }] },
      ],
    },
    { title: 'Ende', path: 'ende', file: 'ende.md', children: [] },
  ]

  it('turns the server tree into wiki tree nodes without the start page', () => {
    const tree = navToTree(nav)
    expect(tree.map((n) => [n.title, n.page, n.isDir])).toEqual([
      ['Kapitel', 'kap', true],
      ['Ende', 'ende', false],
    ])
    const ordner = tree[0].children[1]
    expect(ordner).toMatchObject({ title: 'Ordner', page: '', isDir: true })
    // Schlüssel sind eindeutig, auch für Ordner ohne Seite.
    const keys = [tree[0].path, tree[1].path, ...tree[0].children.map((c) => c.path), ordner.children[0].path]
    expect(new Set(keys).size).toBe(keys.length)
    expect(homeOf(nav).title).toBe('Start')
    expect(homeOf(nav.slice(1))).toBeNull()
  })

  it('finds the trail to a page by its address', () => {
    const tree = navToTree(nav)
    expect(treeTrail(tree, 'kap/ordner/tief').map((n) => n.title)).toEqual(['Kapitel', 'Ordner', 'Tief'])
    expect(treeTrail(tree, 'fehlt')).toEqual([])
    expect(treeTrail(tree, '')).toEqual([])
  })

  it('lists files and maps them to page addresses', () => {
    expect(siteFiles(nav)).toEqual(['index.md', 'kap/index.md', 'kap/eins.md', 'kap/ordner/tief.md', 'ende.md'])
    expect(pathOfFile('kap/index.md')).toBe('kap')
    expect(pathOfFile('README.md')).toBe('')
    expect(pathOfFile('kap/eins.markdown')).toBe('kap/eins')
  })

  it('resolves targets like the wiki view', () => {
    const files = siteFiles(nav)
    const link = (file, url, kind = 'link') => resolveSiteLink('doku', file, url, kind, files)
    // Relativ gegen die Datei der Seite; index.md ist die Seite ihres Ordners.
    expect(link('kap/index.md', 'eins.md#x')).toBe('/p/doku/kap/eins#x')
    expect(link('kap/eins.md', '../ende.md')).toBe('/p/doku/ende')
    expect(link('kap/eins.md', 'index.md')).toBe('/p/doku/kap')
    expect(link('kap/eins.md', 'bild%201.png', 'image')).toBe(assetUrl('doku', 'kap/bild 1.png'))
    expect(link('index.md', '../draussen.md')).toBe('#')
    // Absolute Ziele aus LeafWiki: Seiten über ihren Pfad, Anhänge neben dem Ordner.
    expect(link('index.md', '/kap/ordner/tief')).toBe('/p/doku/kap/ordner/tief')
    expect(link('index.md', '/Kap')).toBe('/p/doku/kap')
    expect(link('index.md', '/assets/abc/bild.png', 'image')).toBe('/api/p/files/site/doku/asset?path=assets%2Fabc%2Fbild.png&leaf=1')
    // Fremde Ziele bleiben.
    expect(link('index.md', 'https://example.org/x')).toBe('https://example.org/x')
    expect(link('index.md', '#abschnitt')).toBe('#abschnitt')
  })

  it('builds the edit address in the wiki view', () => {
    expect(editRoute(7, 'kap/eins.md')).toBe('/wiki/7/kap/eins.md')
    expect(editRoute(7, '')).toBe('/wiki/7')
  })

  it('collects the table of contents from rendered headings', () => {
    const h = (tagName, textContent) => ({ tagName, textContent, id: '' })
    const els = [h('H1', 'Titel'), h('H2', 'Erste Schritte'), h('H3', 'Größe'), h('H2', 'Erste Schritte')]
    const toc = collectToc({ querySelectorAll: () => els })
    expect(toc).toEqual([
      { id: 'erste-schritte', text: 'Erste Schritte', level: 2 },
      { id: 'groesse', text: 'Größe', level: 3 },
      { id: 'erste-schritte-2', text: 'Erste Schritte', level: 2 },
    ])
    expect(els[0].id).toBe('titel')
    expect(collectToc(null)).toEqual([])
  })
})

describe('custom css', () => {
  it('builds the style url only with a version', () => {
    expect(styleUrl('doku', 0)).toBe('')
    expect(styleUrl('doku', undefined)).toBe('')
    expect(styleUrl('doku', 1700000000)).toBe('/api/p/files/site/doku/style.css?v=1700000000')
  })

  // Kleines Ersatz-Dokument: nur was applySiteStyle braucht.
  function fakeDoc() {
    const byId = {}
    const head = {
      children: [],
      appendChild(el) {
        this.children = this.children.filter((c) => c !== el).concat(el)
        byId[el.id] = el
        el.parent = this
      },
    }
    return {
      head,
      getElementById: (id) => byId[id] || null,
      createElement: () => {
        const attrs = {}
        return {
          setAttribute: (k, v) => (attrs[k] = v),
          getAttribute: (k) => attrs[k] ?? null,
          remove() {
            head.children = head.children.filter((c) => c !== this)
            delete byId[this.id]
          },
        }
      },
    }
  }

  it('adds the link last in head, updates and removes it', () => {
    const doc = fakeDoc()
    doc.head.appendChild({ id: 'app-css' })
    const link = applySiteStyle(doc, '/a.css?v=1')
    expect(link.rel).toBe('stylesheet')
    expect(doc.head.children.at(-1)).toBe(link)
    doc.head.appendChild({ id: 'later' })
    applySiteStyle(doc, '/a.css?v=2')
    expect(doc.head.children.at(-1)).toBe(link)
    expect(link.getAttribute('href')).toBe('/a.css?v=2')
    expect(applySiteStyle(doc, '')).toBe(null)
    expect(doc.head.children.includes(link)).toBe(false)
  })
})
