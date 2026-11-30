import { describe, it, expect } from 'vitest'
import { readingWidths, readingPx, reading, setReadingWidth } from './reading.svelte.js'

describe('reading width', () => {
  it('has three levels and falls back to normal', () => {
    expect(readingWidths.map((w) => w.id)).toEqual(['narrow', 'normal', 'wide'])
    expect(readingPx('narrow')).toBe(680)
    expect(readingPx('wide')).toBe(1240)
    expect(readingPx('riesig')).toBe(860)
  })

  it('switches and ignores unknown levels', () => {
    setReadingWidth('wide')
    expect(reading.width).toBe('wide')
    setReadingWidth('quatsch')
    expect(reading.width).toBe('normal')
  })
})
