import { describe, it, expect } from 'vitest'
import { navStep, rangeKeys } from './gridnav.js'

// Raster mit drei Spalten zu 100 Punkten, Zeilen 50 Punkte hoch, sieben Einträge.
const grid = Array.from({ length: 7 }, (_, k) => {
  const left = (k % 3) * 110
  const top = Math.floor(k / 3) * 60
  return { left, top, right: left + 100, bottom: top + 50, width: 100 }
})

describe('navStep', () => {
  it('moves left and right in order', () => {
    expect(navStep(grid, 1, 'ArrowRight')).toBe(2)
    expect(navStep(grid, 2, 'ArrowRight')).toBe(3)
    expect(navStep(grid, 0, 'ArrowLeft')).toBe(0)
    expect(navStep(grid, 6, 'ArrowRight')).toBe(6)
  })
  it('moves up and down by row', () => {
    expect(navStep(grid, 1, 'ArrowDown')).toBe(4)
    expect(navStep(grid, 4, 'ArrowDown')).toBe(6)
    expect(navStep(grid, 5, 'ArrowDown')).toBe(6)
    expect(navStep(grid, 4, 'ArrowUp')).toBe(1)
    expect(navStep(grid, 0, 'ArrowUp')).toBe(0)
  })
  it('starts at the first or last item', () => {
    expect(navStep(grid, -1, 'ArrowDown')).toBe(0)
    expect(navStep(grid, -1, 'ArrowUp')).toBe(6)
    expect(navStep(grid, 3, 'Home')).toBe(0)
    expect(navStep(grid, 3, 'End')).toBe(6)
    expect(navStep([], -1, 'ArrowDown')).toBe(-1)
  })
})

describe('rangeKeys', () => {
  it('returns the range in either direction', () => {
    expect(rangeKeys(['a', 'b', 'c', 'd'], 'c', 'a')).toEqual(['a', 'b', 'c'])
    expect(rangeKeys(['a', 'b'], 'x', 'b')).toEqual(['b'])
  })
})
