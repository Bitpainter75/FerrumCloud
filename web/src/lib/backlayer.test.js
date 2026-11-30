import { describe, it, expect } from 'vitest'
import { createBackLayer, layersOf } from './backlayer.js'

// fakeWindow bildet den Verlauf nach: go() verschiebt die Stelle und meldet popstate.
function fakeWindow(url = '/mail') {
  const entries = [{ state: null, url }]
  let pos = 0
  const listeners = new Set()
  const win = {
    location: { get href() { return entries[pos].url } },
    history: {
      get state() { return entries[pos].state },
      get length() { return entries.length },
      pushState(state, _t, u) {
        entries.splice(pos + 1)
        entries.push({ state, url: u })
        pos++
      },
      go(n) {
        pos = Math.max(0, Math.min(entries.length - 1, pos + n))
        for (const l of [...listeners]) l({ state: entries[pos].state })
      },
      back() { this.go(-1) },
    },
    addEventListener(_t, fn) { listeners.add(fn) },
    removeEventListener(_t, fn) { listeners.delete(fn) },
    get pos() { return pos },
    entries,
  }
  return win
}

describe('layersOf', () => {
  it('reads the chain', () => {
    expect(layersOf(null)).toEqual([])
    expect(layersOf({ fnxLayers: ['a'] })).toEqual(['a'])
    expect(layersOf({ other: 1 })).toEqual([])
  })
})

describe('createBackLayer', () => {
  it('pushes one entry with the same address and closes on back', () => {
    const win = fakeWindow('/mail?account=1')
    let closed = 0
    const l = createBackLayer(() => closed++, win)
    l.open()
    l.open() // nächste Mail: kein zweiter Eintrag
    expect(win.entries.length).toBe(2)
    expect(win.entries[1].url).toBe('/mail?account=1')
    win.history.back()
    expect(closed).toBe(1)
    expect(l.active).toBe(false)
    expect(win.pos).toBe(0)
  })

  it('own close goes back once without calling onback', () => {
    const win = fakeWindow()
    let closed = 0
    const l = createBackLayer(() => closed++, win)
    l.open()
    l.close()
    expect(closed).toBe(0)
    expect(win.pos).toBe(0)
    l.close()
    expect(win.pos).toBe(0)
  })

  it('nested layers close one at a time', () => {
    const win = fakeWindow()
    const log = []
    const msg = createBackLayer(() => log.push('msg'), win)
    const comp = createBackLayer(() => log.push('comp'), win)
    msg.open()
    comp.open()
    expect(win.entries.length).toBe(3)
    win.history.back()
    expect(log).toEqual(['comp'])
    expect(msg.active).toBe(true)
    win.history.back()
    expect(log).toEqual(['comp', 'msg'])
  })

  it('closing the inner layer by itself keeps the outer one', () => {
    const win = fakeWindow()
    const log = []
    const msg = createBackLayer(() => log.push('msg'), win)
    const comp = createBackLayer(() => log.push('comp'), win)
    msg.open()
    comp.open()
    comp.close()
    expect(log).toEqual([])
    expect(msg.active).toBe(true)
    expect(win.pos).toBe(1)
  })

  it('does not touch history when the entry is not ours', () => {
    const win = fakeWindow()
    const l = createBackLayer(() => {}, win)
    l.open()
    win.history.pushState(null, '', '/files') // Seite verlassen
    l.close()
    expect(win.pos).toBe(2)
    expect(l.active).toBe(false)
  })

  it('dispose forgets without going back', () => {
    const win = fakeWindow()
    let closed = 0
    const l = createBackLayer(() => closed++, win)
    l.open()
    l.dispose()
    win.history.back()
    expect(closed).toBe(0)
  })
})
