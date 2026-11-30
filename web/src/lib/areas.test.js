import { describe, it, expect } from 'vitest'
import { accessSummary, areaHasAccess } from './areas.js'

describe('areaHasAccess', () => {
  it('allows shared areas and server folders only', () => {
    expect(areaHasAccess({ kind: 'shared' })).toBe(true)
    expect(areaHasAccess({ kind: 'mount' })).toBe(true)
    expect(areaHasAccess({ kind: 'personal' })).toBe(false)
    expect(areaHasAccess(null)).toBe(false)
  })
})

describe('accessSummary', () => {
  it('lists groups first, then accounts, skipping inherited entries', () => {
    const s = accessSummary([
      { name: 'ben', principalType: 'user', level: 1 },
      { name: 'Familie', principalType: 'group', level: 2 },
      { name: 'anna', principalType: 'user', level: 3 },
      { name: 'alt', principalType: 'user', level: 1, inherited: true },
    ])
    expect(s.count).toBe(3)
    expect(s.items.map((i) => i.name)).toEqual(['Familie', 'anna', 'ben'])
    expect(s.items[0]).toEqual({ name: 'Familie', group: true, level: 2 })
  })

  it('handles missing entries', () => {
    expect(accessSummary(undefined)).toEqual({ count: 0, items: [] })
  })
})
