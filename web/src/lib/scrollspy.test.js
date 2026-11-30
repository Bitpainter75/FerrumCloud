import { describe, it, expect } from 'vitest'
import { activeFor } from './scrollspy.js'

describe('activeFor', () => {
  it('picks the last heading above the reading edge', () => {
    // Abstände zum oberen Rand: die ersten beiden sind schon durch, die dritte noch unten.
    expect(activeFor([-400, 10, 300, 900], 80)).toBe(1)
  })

  it('keeps the first heading before anything has passed', () => {
    expect(activeFor([120, 500], 80)).toBe(0)
  })

  it('takes a heading exactly at the edge', () => {
    expect(activeFor([-50, 80, 81], 80)).toBe(1)
  })

  it('handles an empty list', () => {
    expect(activeFor([], 80)).toBe(-1)
  })
})
