import { describe, it, expect, beforeEach } from 'vitest'
import { viewKeyFor, resolveViewPref, isWithin, rememberPref, cachedPrefs, resetViewPrefCache, viewFallback } from './viewprefs.js'

describe('view preferences', () => {
  beforeEach(() => resetViewPrefCache())

  it('picks the nearest ancestor', () => {
    const entries = [
      { path: '', view: 'list', sort: 'name', desc: false },
      { path: 'Fotos', view: 'grid', sort: 'mtime', desc: true },
      { path: 'Fotos/Urlaub/Strand', view: 'list', sort: 'size', desc: false },
    ]
    expect(resolveViewPref(entries, 1, 'Fotos/Urlaub')).toEqual({ view: 'grid', sort: 'mtime', desc: true })
    expect(resolveViewPref(entries, 1, 'Fotos/Urlaub/Strand/x')).toEqual({ view: 'list', sort: 'size', desc: false })
    expect(resolveViewPref(entries, 1, 'Dokumente')).toEqual({ view: 'list', sort: 'name', desc: false })
    // "Fotosammlung" liegt nicht in "Fotos".
    expect(resolveViewPref(entries.slice(1), 1, 'Fotosammlung')).toEqual(viewFallback)
  })

  it('does not inherit for views without a folder', () => {
    const entries = [{ path: 'kind:image', view: 'grid', sort: 'mtime', desc: true }]
    expect(resolveViewPref(entries, 0, 'kind:image').sort).toBe('mtime')
    expect(resolveViewPref(entries, 0, 'kind:video')).toEqual(viewFallback)
  })

  it('builds keys for each kind of page', () => {
    expect(viewKeyFor({ area: 3, path: 'a/b' }, false)).toEqual({ area: 3, path: 'a/b' })
    expect(viewKeyFor({ area: 3, path: 'a' }, true)).toEqual({ area: 0, path: 'search' })
    expect(viewKeyFor({ kind: 'image' }, false)).toEqual({ area: 0, path: 'kind:image' })
    expect(viewKeyFor({ shares: true }, false)).toEqual({ area: 0, path: 'shares' })
  })

  it('checks containment by path parts', () => {
    expect(isWithin('', 'x')).toBe(true)
    expect(isWithin('a', 'a/b')).toBe(true)
    expect(isWithin('a', 'ab')).toBe(false)
  })

  it('remembers locally right away', () => {
    rememberPref(5, 'Musik', { view: 'list', sort: 'name', desc: false })
    rememberPref(5, 'Musik', { view: 'grid', sort: 'size', desc: true })
    expect(cachedPrefs(5)).toHaveLength(1)
    expect(resolveViewPref(cachedPrefs(5), 5, 'Musik/Alben')).toEqual({ view: 'grid', sort: 'size', desc: true })
  })
})
