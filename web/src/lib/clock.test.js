import { describe, it, expect } from 'vitest'
import { isoWeek, timeZones, zoneCity, zoneOffsetMinutes, offsetText, validZone } from './clock.js'

const d = (y, m, day, h = 12) => new Date(y, m - 1, day, h)

describe('isoWeek', () => {
  it('counts weeks starting on monday', () => {
    expect(isoWeek(d(2026, 11, 30))).toEqual({ week: 49, year: 2026 })
    expect(isoWeek(d(2026, 11, 29))).toEqual({ week: 48, year: 2026 })
    expect(isoWeek(d(2024, 6, 15))).toEqual({ week: 24, year: 2024 })
  })

  it('assigns days around new year to the right year', () => {
    // 1. Januar 2021 ist ein Freitag: gehört zur Woche 53 von 2020.
    expect(isoWeek(d(2021, 1, 1))).toEqual({ week: 53, year: 2020 })
    expect(isoWeek(d(2021, 1, 3))).toEqual({ week: 53, year: 2020 })
    expect(isoWeek(d(2021, 1, 4))).toEqual({ week: 1, year: 2021 })
    // 29. Dezember 2025 ist ein Montag: schon Woche 1 von 2026.
    expect(isoWeek(d(2025, 12, 29))).toEqual({ week: 1, year: 2026 })
    expect(isoWeek(d(2026, 1, 1))).toEqual({ week: 1, year: 2026 })
    expect(isoWeek(d(2026, 12, 31))).toEqual({ week: 53, year: 2026 })
    expect(isoWeek(d(2027, 1, 3))).toEqual({ week: 53, year: 2026 })
    expect(isoWeek(d(2027, 1, 4))).toEqual({ week: 1, year: 2027 })
    expect(isoWeek(d(2018, 12, 31))).toEqual({ week: 1, year: 2019 })
  })

  it('ignores the time of day and daylight saving changes', () => {
    expect(isoWeek(d(2026, 3, 29, 0))).toEqual({ week: 13, year: 2026 })
    expect(isoWeek(d(2026, 3, 29, 23))).toEqual({ week: 13, year: 2026 })
    expect(isoWeek(d(2026, 10, 25, 2))).toEqual({ week: 43, year: 2026 })
  })

  it('agrees with a day-by-day count over several years', () => {
    // Montag, 1. Januar 2024 beginnt Woche 1 von 2024; ab dort jeden Tag weiterzählen.
    let week = 1
    let year = 2024
    const day = new Date(2024, 0, 1, 12)
    for (let i = 0; i < 365 * 4; i++) {
      if (i > 0 && day.getDay() === 1) {
        const thursday = new Date(day.getFullYear(), day.getMonth(), day.getDate() + 3)
        if (thursday.getFullYear() !== year) {
          year = thursday.getFullYear()
          week = 1
        } else week++
      }
      expect(isoWeek(day)).toEqual({ week, year })
      day.setDate(day.getDate() + 1)
    }
  })
})

describe('time zones', () => {
  it('lists zones from the browser or a fallback', () => {
    expect(timeZones()).toContain('Europe/Berlin')
    expect(timeZones({ supportedValuesOf: () => ['Europe/Paris'] })).toEqual(['UTC', 'Europe/Paris'])
    expect(timeZones({ supportedValuesOf: () => { throw new Error('x') } })).toContain('UTC')
    expect(timeZones({})).toContain('America/New_York')
  })

  it('names and checks zones', () => {
    expect(zoneCity('America/New_York')).toBe('New York')
    expect(zoneCity('America/Argentina/Buenos_Aires')).toBe('Buenos Aires')
    expect(zoneCity('UTC')).toBe('UTC')
    expect(validZone('Asia/Tokyo')).toBe(true)
    expect(validZone('Mars/Olympus')).toBe(false)
    expect(validZone('')).toBe(false)
  })

  it('computes offsets', () => {
    const at = new Date(Date.UTC(2026, 0, 15, 12, 0))
    const local = -at.getTimezoneOffset()
    expect(zoneOffsetMinutes('Asia/Tokyo', at)).toBe(540 - local)
    expect(zoneOffsetMinutes('Asia/Kolkata', at)).toBe(330 - local)
    expect(zoneOffsetMinutes('Mars/Olympus', at)).toBe(null)
    expect(offsetText(0)).toBe('')
    expect(offsetText(360)).toBe('+6 h')
    expect(offsetText(-330)).toBe('-5:30 h')
  })
})
