import { describe, it, expect } from 'vitest'
import { isEditableImage, ratioOf, presetRect, dragCrop, cropPixels, snapCrop, opsSize, grid, scaleTo, resizePresets, resizeCheck } from './imageedit.js'

const close = (a, b) => Math.abs(a - b) < 1e-9

describe('image editor helpers', () => {
  it('knows the editable formats', () => {
    expect(isEditableImage('a.JPG')).toBe(true)
    expect(isEditableImage('a.webp')).toBe(true)
    expect(isEditableImage('a.tiff')).toBe(false)
    expect(isEditableImage('')).toBe(false)
  })

  it('fits aspect presets into the image', () => {
    expect(ratioOf('original', 400, 300)).toBeCloseTo(4 / 3)
    expect(ratioOf('free', 400, 300)).toBe(0)
    // Quadrat in 400 x 300: 300 x 300 mittig.
    const r = presetRect(1, 400, 300)
    expect(cropPixels(r, 400, 300)).toEqual({ w: 300, h: 300 })
    expect(close(r.x0, 50 / 400)).toBe(true)
    // 9:16 in 400 x 300: volle Höhe.
    const p = presetRect(9 / 16, 400, 300)
    expect(cropPixels(p, 400, 300)).toEqual({ w: 168, h: 300 })
    expect(presetRect(0, 400, 300)).toEqual({ x0: 0, y0: 0, x1: 1, y1: 1 })
  })

  it('drags edges and corners freely', () => {
    const start = { x0: 0.1, y0: 0.1, x1: 0.9, y1: 0.9 }
    expect(dragCrop(start, 'l', 0.3, 0.5)).toEqual({ x0: 0.3, y0: 0.1, x1: 0.9, y1: 0.9 })
    // Über die andere Kante hinaus bleibt eine Mindestbreite.
    const r = dragCrop(start, 'r', 0.05, 0.5)
    expect(close(r.x1, 0.12)).toBe(true)
    expect(dragCrop(start, 'br', 2, 2)).toEqual({ x0: 0.1, y0: 0.1, x1: 1, y1: 1 })
  })

  it('moves the frame inside the image', () => {
    const start = { x0: 0.2, y0: 0.2, x1: 0.6, y1: 0.6 }
    const r = dragCrop(start, 'move', 0.9, 0.5, { u0: 0.4, v0: 0.4 })
    expect(close(r.x0, 0.6) && close(r.x1, 1)).toBe(true)
    expect(close(r.y0, 0.3) && close(r.y1, 0.7)).toBe(true)
  })

  it('keeps a locked ratio in pixels', () => {
    const w = 400
    const h = 300
    const start = presetRect(1, w, h)
    for (const [handle, u, v] of [['br', 0.7, 0.95], ['tl', 0.3, 0.1], ['r', 0.8, 0.5], ['t', 0.5, 0.2], ['l', 0, 0.5]]) {
      const r = dragCrop(start, handle, u, v, { ratio: 1, w, h })
      const px = cropPixels(r, w, h)
      expect(Math.abs(px.w - px.h)).toBeLessThanOrEqual(1)
      expect(r.x0).toBeGreaterThanOrEqual(0)
      expect(r.y0).toBeGreaterThanOrEqual(-1e-9)
      expect(r.x1).toBeLessThanOrEqual(1)
      expect(r.y1).toBeLessThanOrEqual(1 + 1e-9)
    }
    // 16:9 an der rechten unteren Ecke ganz hinausgezogen: begrenzt durch das Bild.
    const r = dragCrop({ x0: 0, y0: 0, x1: 0.5, y1: 0.5 }, 'br', 1, 1, { ratio: 16 / 9, w, h })
    const px = cropPixels(r, w, h)
    expect(px.w).toBe(400)
    expect(px.h).toBe(225)
  })

  it('snaps the start of a crop to the block grid', () => {
    const r = snapCrop({ x0: 37 / 640, y0: 50 / 480, x1: 0.9, y1: 0.9 }, 640, 480, 16, 16)
    expect(Math.round(r.x0 * 640)).toBe(32)
    expect(Math.round(r.y0 * 480)).toBe(48)
    expect(r.x1).toBe(0.9)
    expect(snapCrop({ x0: 0.1, y0: 0.1, x1: 1, y1: 1 }, 640, 480, 0, 0).x0).toBe(0.1)
  })

  it('follows the size through the steps', () => {
    const ops = [{ op: 'rotate', deg: 90 }, { op: 'crop', x0: 0, y0: 0, x1: 0.5, y1: 1 }]
    expect(opsSize(400, 300, ops)).toEqual({ w: 150, h: 400, turned: true, resized: false })
    expect(opsSize(400, 300, [{ op: 'resize', w: 200, h: 150 }, { op: 'rotate', deg: 180 }])).toEqual({ w: 200, h: 150, turned: false, resized: true })
    const info = { width: 400, height: 300, lossless: true, mcu: [16, 8] }
    expect(grid(info, [])).toEqual({ x: 16, y: 8 })
    expect(grid(info, [{ op: 'rotate', deg: -90 }])).toEqual({ x: 8, y: 16 })
    expect(grid(info, [{ op: 'resize', w: 200, h: 150 }])).toBe(null)
    expect(grid({ ...info, lossless: false }, [])).toBe(null)
  })

  it('suggests only smaller sizes and checks limits', () => {
    expect(scaleTo(4000, 3000, { percent: 50 })).toEqual({ w: 2000, h: 1500 })
    expect(scaleTo(4000, 3000, { edge: 1600 })).toEqual({ w: 1600, h: 1200 })
    expect(scaleTo(3000, 4000, { edge: 1600 })).toEqual({ w: 1200, h: 1600 })
    expect(scaleTo(4000, 3000, { width: 1000 })).toEqual({ w: 1000, h: 750 })
    const list = resizePresets(1800, 1200)
    expect(list.map((p) => p.kind + p.value)).toEqual(['percent25', 'percent50', 'percent75', 'edge1024', 'edge1600'])
    expect(resizeCheck(100, 50, 200, 100)).toBe('')
    expect(resizeCheck(100, 50, 201, 100)).toBe('tooLarge')
    expect(resizeCheck(100, 50, 100, 50)).toBe('same')
    expect(resizeCheck(100, 50, 0, 50)).toBe('invalid')
  })
})
