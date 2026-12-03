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

// Liste mit 30 Zeilen zu 30 Punkten; Raster mit vier Spalten und 20 Reihen zu 100 Punkten.
const rows = Array.from({ length: 30 }, (_, k) => ({ left: 0, top: k * 30, right: 300, bottom: k * 30 + 30, width: 300 }))
const tiles = Array.from({ length: 78 }, (_, k) => {
  const left = (k % 4) * 110
  const top = Math.floor(k / 4) * 100
  return { left, top, right: left + 100, bottom: top + 95, width: 100 }
})

describe('navStep with PageDown and PageUp', () => {
  it('moves a list by the visible rows', () => {
    // 10,5 Zeilen sichtbar: zehn Zeilen weiter.
    expect(navStep(rows, 0, 'PageDown', 315)).toBe(10)
    expect(navStep(rows, 10, 'PageDown', 315)).toBe(20)
    expect(navStep(rows, 25, 'PageDown', 315)).toBe(29)
    expect(navStep(rows, 29, 'PageDown', 315)).toBe(29)
    expect(navStep(rows, 20, 'PageUp', 315)).toBe(10)
    expect(navStep(rows, 4, 'PageUp', 315)).toBe(0)
  })
  it('moves a grid by visible rows and keeps the column', () => {
    // Drei Reihen sichtbar.
    expect(navStep(tiles, 1, 'PageDown', 320)).toBe(13)
    expect(navStep(tiles, 13, 'PageUp', 320)).toBe(1)
    // Letzte Reihe hat nur zwei Kacheln: die nächste zur Spalte.
    expect(navStep(tiles, 67, 'PageDown', 320)).toBe(77)
  })
  it('moves at least one row when the page is smaller than a row', () => {
    expect(navStep(rows, 3, 'PageDown', 10)).toBe(4)
    expect(navStep(rows, 3, 'PageUp', 10)).toBe(2)
  })
  it('acts like the arrows without a page and starts at the ends', () => {
    expect(navStep(rows, 3, 'PageDown')).toBe(4)
    expect(navStep(rows, -1, 'PageDown', 300)).toBe(0)
    expect(navStep(rows, -1, 'PageUp', 300)).toBe(29)
  })
})

describe('rangeKeys', () => {
  it('returns the range in either direction', () => {
    expect(rangeKeys(['a', 'b', 'c', 'd'], 'c', 'a')).toEqual(['a', 'b', 'c'])
    expect(rangeKeys(['a', 'b'], 'x', 'b')).toEqual(['b'])
  })
})
