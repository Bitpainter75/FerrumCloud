import { describe, it, expect } from 'vitest'
import { rangeFill } from './range.js'

describe('rangeFill', () => {
  it('rechnet den Füllstand und begrenzt ihn', () => {
    expect(rangeFill(0, 0, 1)).toBe(0)
    expect(rangeFill(0.5, 0, 1)).toBe(0.5)
    expect(rangeFill(360, 100, 360)).toBe(1)
    expect(rangeFill(400, 100, 360)).toBe(1)
    expect(rangeFill(5, 0, 0)).toBe(0)
    expect(rangeFill('x', 0, 1)).toBe(0)
  })
})
