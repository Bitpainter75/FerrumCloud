import { describe, it, expect } from 'vitest'
import {
  MAX_TABS,
  STORAGE_KEY,
  initialTabs,
  activeTab,
  addTab,
  closeTab,
  activateTab,
  updateActive,
  parseTabs,
  pruneTabs,
  loadTabs,
  saveTabs,
} from './foldertabs.js'

const locs = (s) => s.tabs.map((t) => `${t.area}:${t.path}`)

describe('foldertabs', () => {
  it('beginnt mit einem Reiter', () => {
    const s = initialTabs({ area: 1, path: 'a' })
    expect(locs(s)).toEqual(['1:a'])
    expect(activeTab(s).path).toBe('a')
  })

  it('legt neue Reiter rechts neben dem aktiven an', () => {
    let s = initialTabs({ area: 1, path: 'a' })
    s = addTab(s, { area: 1, path: 'b' })
    s = activateTab(s, s.tabs[0].id)
    s = addTab(s, { area: 2, path: '' })
    expect(locs(s)).toEqual(['1:a', '2:', '1:b'])
    expect(activeTab(s).area).toBe(2)
  })

  it('öffnet im Hintergrund, ohne den aktiven zu wechseln', () => {
    const s0 = initialTabs({ area: 1, path: 'a' })
    const s = addTab(s0, { area: 1, path: 'a/b' }, false)
    expect(s.tabs).toHaveLength(2)
    expect(s.active).toBe(s0.active)
  })

  it('hält die Grenze ein', () => {
    let s = initialTabs({ area: 1, path: '' })
    for (let i = 0; i < 20; i++) s = addTab(s, { area: 1, path: 'x' + i })
    expect(s.tabs).toHaveLength(MAX_TABS)
  })

  it('schließt Reiter, aber nie den letzten', () => {
    let s = initialTabs({ area: 1, path: 'a' })
    expect(closeTab(s, s.active)).toBe(s)
    s = addTab(s, { area: 1, path: 'b' })
    s = addTab(s, { area: 1, path: 'c' })
    const [a, b, c] = s.tabs.map((t) => t.id)
    s = activateTab(s, b)
    s = closeTab(s, b)
    expect(s.active).toBe(c)
    s = closeTab(s, c)
    expect(s.active).toBe(a)
    expect(locs(s)).toEqual(['1:a'])
  })

  it('schließt einen inaktiven Reiter ohne Wechsel', () => {
    let s = initialTabs({ area: 1, path: 'a' })
    s = addTab(s, { area: 1, path: 'b' }, false)
    const before = s.active
    s = closeTab(s, s.tabs[1].id)
    expect(s.active).toBe(before)
  })

  it('aktiviert nur vorhandene Reiter', () => {
    const s = initialTabs({ area: 1, path: 'a' })
    expect(activateTab(s, 'gibtsnicht')).toBe(s)
  })

  it('lässt den aktiven Reiter der Navigation folgen', () => {
    let s = initialTabs({ area: 1, path: 'a' })
    s = addTab(s, { area: 1, path: 'b' })
    const same = updateActive(s, { area: 1, path: 'b' })
    expect(same).toBe(s)
    s = updateActive(s, { area: 3, path: 'b/c' })
    expect(locs(s)).toEqual(['1:a', '3:b/c'])
    expect(s.tabs).toHaveLength(2)
  })

  it('liest gemerkte Reiter und bereinigt sie', () => {
    expect(parseTabs('kaputt')).toBeNull()
    expect(parseTabs(null)).toBeNull()
    expect(parseTabs('{"tabs":[]}')).toBeNull()
    const s = parseTabs(
      JSON.stringify({
        tabs: [{ id: 'a', area: 1, path: 'x' }, { id: 'a', area: 2, path: '' }, { area: 0, path: 'y' }, { id: 'c', area: 2, path: 5 }, null],
        active: 'zzz',
      }),
    )
    expect(locs(s)).toEqual(['1:x', '2:'])
    expect(new Set(s.tabs.map((t) => t.id)).size).toBe(2)
    expect(s.active).toBe('a')
    const many = { tabs: Array.from({ length: 30 }, (_, i) => ({ id: 'i' + i, area: 1, path: '' })), active: 'i3' }
    expect(parseTabs(many).tabs).toHaveLength(MAX_TABS)
  })

  it('entfernt Reiter verschwundener Bereiche', () => {
    let s = initialTabs({ area: 1, path: 'a' })
    s = addTab(s, { area: 2, path: 'b' })
    const p = pruneTabs(s, [1])
    expect(locs(p)).toEqual(['1:a'])
    expect(p.active).toBe(p.tabs[0].id)
    expect(pruneTabs(s, [1, 2])).toBe(s)
    expect(pruneTabs(s, [])).toBeNull()
  })

  it('merkt sich die Reiter und übersteht fehlenden Speicher', () => {
    const map = new Map()
    const storage = { getItem: (k) => map.get(k) ?? null, setItem: (k, v) => map.set(k, v) }
    const s = addTab(initialTabs({ area: 1, path: 'a' }), { area: 1, path: 'b' })
    saveTabs(s, storage)
    expect(map.has(STORAGE_KEY)).toBe(true)
    expect(loadTabs(storage)).toEqual(s)
    const broken = { getItem: () => { throw new Error('x') }, setItem: () => { throw new Error('x') } }
    expect(loadTabs(broken)).toBeNull()
    expect(() => saveTabs(s, broken)).not.toThrow()
  })
})
