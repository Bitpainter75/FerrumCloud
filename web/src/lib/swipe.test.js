import { describe, it, expect } from 'vitest'
import { swipeVelocity } from '../../vendor/foliate-js/swipe.js'

describe('swipeVelocity', () => {
  const st = (sx, x, extra = {}) => ({ sx, sy: 100, x, y: 100, vx: 0, vy: 0, ...extra })

  it('turns the page after a clear swipe even if the finger stopped', () => {
    expect(swipeVelocity(st(300, 200), false, 400).vx).toBe(0.5)
    expect(swipeVelocity(st(100, 200), false, 400).vx).toBe(-0.5)
  })

  it('keeps the original behaviour for short or diagonal moves', () => {
    expect(swipeVelocity(st(300, 290, { vx: 0.1 }), false, 400).vx).toBe(0.1)
    expect(swipeVelocity({ sx: 300, sy: 100, x: 250, y: 200, vx: 0 }, false, 400).vx).toBe(0)
  })

  it('uses the vertical axis for vertical books', () => {
    expect(swipeVelocity({ sx: 100, sy: 300, x: 100, y: 200, vx: 0, vy: 0 }, true, 400).vy).toBe(0.5)
  })
})
