import { describe, it, expect } from 'vitest'
import { dropPlacement } from './floating.js'

const view = { width: 1000, height: 800, top: 0, bottom: 800 }

describe('dropPlacement', () => {
  it('sitzt unter dem Feld, wenn Platz ist', () => {
    const p = dropPlacement({ left: 100, top: 100, bottom: 140, width: 300 }, 200, view)
    expect(p).toEqual({ left: 100, width: 300, top: 144, maxHeight: 260 })
  })

  it('geht nach oben, wenn unten zu wenig Platz ist', () => {
    const p = dropPlacement({ left: 100, top: 700, bottom: 740, width: 300 }, 200, view)
    expect(p.top).toBeUndefined()
    expect(p.bottom).toBe(104)
    expect(p.maxHeight).toBe(260)
  })

  it('bleibt im Fenster und hat eine Mindestbreite', () => {
    const p = dropPlacement({ left: 950, top: 100, bottom: 140, width: 40 }, 100, view)
    expect(p.width).toBe(200)
    expect(p.left).toBe(1000 - 200 - 8)
  })

  it('begrenzt die Höhe auf den Platz unten, wenn oben nicht mehr ist', () => {
    const p = dropPlacement({ left: 0, top: 100, bottom: 140, width: 300 }, 600, { ...view, height: 300, bottom: 300 })
    expect(p.top).toBe(144)
    expect(p.maxHeight).toBe(148)
  })

  it('richtet sich nach der sichtbaren Fläche bei offener Tastatur', () => {
    const p = dropPlacement({ left: 0, top: 300, bottom: 340, width: 300 }, 200, { width: 400, height: 800, top: 0, bottom: 420 })
    expect(p.bottom).toBe(504)
  })
})
