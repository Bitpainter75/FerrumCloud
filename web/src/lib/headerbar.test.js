import { describe, it, expect } from 'vitest'
import { headerbar, setHeaderBar, setHeaderActions, topbarContent } from './headerbar.svelte.js'
import { jobVisible } from './offlinestore.svelte.js'

describe('topbarContent', () => {
  it('zeigt ohne Leiste die eigenen Werkzeuge', () => {
    expect(topbarContent({})).toBe('toolbar')
    expect(topbarContent({ selection: true })).toBe('selection')
  })

  it('die Auswahl ersetzt die Leiste', () => {
    expect(topbarContent({ bar: true })).toBe('bar')
    expect(topbarContent({ bar: true, selection: true })).toBe('selection')
  })

  it('beim Ziehen kommt die Leiste mit den Brotkrumen zurück', () => {
    expect(topbarContent({ bar: true, selection: true, dragging: true })).toBe('bar')
    // ohne Leiste in der Kopfleiste bleibt die Auswahl
    expect(topbarContent({ selection: true, dragging: true })).toBe('selection')
  })
})

describe('setHeaderBar', () => {
  it('leeren darf nur, wer gerade gezeigt wird', () => {
    const a = {}
    const b = {}
    const sa = () => {}
    const sb = () => {}
    setHeaderBar(a, sa)
    setHeaderBar(b, sb)
    setHeaderBar(a, null)
    expect(headerbar.bar).toBe(sb)
    setHeaderBar(b, null)
    expect(headerbar.bar).toBe(null)
  })

  it('hängt nicht an den Aktionen der Auswahl', () => {
    const s = () => {}
    setHeaderActions('x', s)
    setHeaderBar({}, null)
    expect(headerbar.snippet).toBe(s)
    setHeaderActions('x', null)
    expect(headerbar.snippet).toBe(null)
  })
})

describe('jobVisible', () => {
  it('nur solange etwas lädt', () => {
    expect(jobVisible(null)).toBe(false)
    expect(jobVisible({ done: 0, total: 0 })).toBe(true)
    expect(jobVisible({ done: 3, total: 10 })).toBe(true)
    expect(jobVisible({ done: 10, total: 10 })).toBe(false)
  })
})
