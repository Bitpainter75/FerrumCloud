import { describe, it, expect } from 'vitest'
import { formatDateTime, formatBytes } from './format.js'

describe('formatDateTime', () => {
  it('returns an empty text for missing or broken values', () => {
    expect(formatDateTime('')).toBe('')
    expect(formatDateTime(null)).toBe('')
    expect(formatDateTime('kein Datum')).toBe('')
  })

  it('formats an ISO timestamp', () => {
    expect(formatDateTime('2026-11-29T10:15:00Z', 'de-DE')).toMatch(/29\.11\.26/)
  })
})

describe('formatBytes', () => {
  it('chooses a fitting unit', () => {
    expect(formatBytes(0)).toBe('0 B')
    expect(formatBytes(512)).toBe('512 B')
    expect(formatBytes(1536)).toBe('1.5 KiB')
    expect(formatBytes(5 * 1024 ** 3)).toBe('5.0 GiB')
  })

  it('rejects nonsense', () => {
    expect(formatBytes(-1)).toBe('')
    expect(formatBytes(NaN)).toBe('')
  })
})
