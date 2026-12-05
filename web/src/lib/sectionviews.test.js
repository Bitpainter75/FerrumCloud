import { describe, it, expect, beforeEach, vi } from 'vitest'
import { readFileSync } from 'node:fs'

const server = { list: [], puts: [] }
vi.mock('./api.js', () => ({
  get: vi.fn(async () => server.list),
  api: vi.fn(async (method, url, body) => {
    server.puts.push({ method, url, body })
    return body
  }),
}))

const { sectionViewKeys, sectionPrefOf, sectionPrefFrom, useSectionViewPref } = await import('./sectionviews.js')
const { resetViewPrefCache, cachedPrefs } = await import('./viewprefs.js')

// Die Schlüssel stehen im Server in internal/modules/files/viewkeys.go; beide müssen gleich sein.
function goKeys() {
  const src = readFileSync(new URL('../../../internal/modules/files/viewkeys.go', import.meta.url), 'utf8')
  const out = {}
  const strings = (s) => [...s.matchAll(/"([^"]*)"/g)].map((m) => m[1])
  for (const m of src.matchAll(/^\s*"([^"]+)":\s*\{Views: \[\]string\{([^}]*)\}, Sorts: \[\]string\{([^}]*)\}\}/gm)) {
    out[m[1]] = { views: strings(m[2]), sorts: strings(m[3]) }
  }
  return out
}

const flush = () => new Promise((r) => setTimeout(r, 0))

describe('section view keys', () => {
  beforeEach(() => {
    resetViewPrefCache()
    server.list = []
    server.puts = []
  })

  it('match the server', () => {
    const go = goKeys()
    expect(Object.keys(go).length).toBeGreaterThan(10)
    expect(sectionViewKeys).toEqual(go)
  })

  it('falls back to the defaults for unknown values', () => {
    const def = { view: 'grid', sort: 'added', desc: true }
    expect(sectionPrefOf('music:albums', null, def)).toEqual(def)
    expect(sectionPrefOf('music:albums', { view: 'grid', sort: 'year', desc: false }, def)).toEqual({ view: 'grid', sort: 'year', desc: false })
    // Feld gibt es nicht mehr: Sortierung und Richtung der Vorgabe.
    expect(sectionPrefOf('music:albums', { view: 'grid', sort: 'name', desc: false }, def)).toEqual(def)
    // Ansicht ungültig, Sortierung bleibt.
    expect(sectionPrefOf('bookmarks', { view: 'kacheln', sort: 'title', desc: true }, { view: 'list', sort: 'created', desc: true })).toEqual({ view: 'list', sort: 'title', desc: true })
    // Ohne Vorgabe der erste erlaubte Wert.
    expect(sectionPrefOf('watch', null)).toEqual({ view: 'list', sort: 'changed', desc: false })
    expect(sectionPrefFrom([{ path: 'books', view: 'grid', sort: 'author', desc: false }], 'books', { sort: 'title' }).sort).toBe('author')
    expect(sectionPrefFrom([{ path: 'docs', view: 'grid', sort: 'author' }], 'books', { sort: 'title' }).sort).toBe('title')
  })

  it('applies the stored value and saves changes throttled', async () => {
    vi.useFakeTimers()
    try {
      server.list = [{ area: 0, path: 'watch', view: 'list', sort: 'name', desc: false }]
      const seen = []
      const pref = useSectionViewPref('watch', { sort: 'changed', desc: true }, (p) => seen.push(p))
      expect(seen[0]).toEqual({ view: 'list', sort: 'changed', desc: true })
      await vi.advanceTimersByTimeAsync(0)
      expect(seen[1]).toEqual({ view: 'list', sort: 'name', desc: false })
      pref.save({ sort: 'kind' })
      pref.save({ desc: true })
      expect(pref.current).toEqual({ view: 'list', sort: 'kind', desc: true })
      expect(cachedPrefs(0).find((e) => e.path === 'watch').sort).toBe('kind')
      await vi.advanceTimersByTimeAsync(1000)
      expect(server.puts).toEqual([{ method: 'PUT', url: '/m/files/viewpref', body: { area: 0, path: 'watch', view: 'list', sort: 'kind', desc: true } }])
      // Ein ungültiger Wert wird nicht gespeichert, sondern fällt auf die Vorgabe.
      pref.save({ sort: 'mtime' })
      expect(pref.current.sort).toBe('changed')
    } finally {
      vi.useRealTimers()
    }
  })

  it('keeps a change made before the server answers', async () => {
    server.list = [{ area: 0, path: 'books', view: 'grid', sort: 'author', desc: false }]
    const seen = []
    const pref = useSectionViewPref('books', { sort: 'title' }, (p) => seen.push(p))
    pref.save({ sort: 'read' })
    await flush()
    expect(seen).toHaveLength(1)
    expect(pref.current.sort).toBe('read')
  })

  it('rejects unknown keys', () => {
    expect(() => useSectionViewPref('music:genres', {}, () => {})).toThrow()
  })
})
