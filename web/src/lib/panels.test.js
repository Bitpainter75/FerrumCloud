import { describe, it, expect, beforeEach } from 'vitest'
import { clampWidth, panelWidth, setPanelWidth, resetPanelWidth, panelDefaults, panelStyle } from './panels.svelte.js'

describe('panels', () => {
  beforeEach(() => {
    // Testumgebung node: kleiner Speicher wie im Browser.
    const data = new Map()
    globalThis.localStorage = {
      getItem: (k) => (data.has(k) ? data.get(k) : null),
      setItem: (k, v) => data.set(k, String(v)),
      removeItem: (k) => data.delete(k),
      clear: () => data.clear(),
    }
  })

  it('keeps widths within limits', () => {
    const d = panelDefaults['wiki-tree']
    expect(clampWidth('wiki-tree', 10)).toBe(d.min)
    expect(clampWidth('wiki-tree', 5000)).toBe(d.max)
    expect(clampWidth('wiki-tree', 'quatsch')).toBe(d.width)
    expect(clampWidth('wiki-tree', 333.4)).toBe(333)
  })

  it('stores and resets', () => {
    expect(setPanelWidth('wiki-toc', 300)).toBe(300)
    expect(panelWidth('wiki-toc')).toBe(300)
    expect(localStorage.getItem('fnx-panel-wiki-toc')).toBe('300')
    expect(panelStyle('wiki-toc')).toBe('--panel-wiki-toc: 300px')
    expect(resetPanelWidth('wiki-toc')).toBe(panelDefaults['wiki-toc'].width)
    expect(localStorage.getItem('fnx-panel-wiki-toc')).toBe(null)
  })

  it('unknown panels get a sane default', () => {
    expect(clampWidth('neu', 50)).toBe(160)
    expect(panelWidth('neu')).toBe(260)
  })
  it('knows the panels of the app frame, details and published sites', () => {
    for (const n of ['nav', 'details', 'watch-detail', 'site-nav', 'site-toc']) {
      const d = panelDefaults[n]
      expect(d.min).toBeLessThan(d.width)
      expect(d.width).toBeLessThan(d.max)
    }
    expect(clampWidth('nav', 1000)).toBe(440)
    expect(clampWidth('details', 10)).toBe(260)
  })
})
