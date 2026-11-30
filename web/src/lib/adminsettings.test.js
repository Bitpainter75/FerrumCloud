import { describe, it, expect } from 'vitest'
import { bySection, changedValues, toggleMulti, shortKey } from './adminsettings.js'

const items = [
  { key: 'cfg.instance.name', section: 'general', value: 'FerrumCloud', locked: false },
  { key: 'cfg.instance.publicUrl', section: 'general', value: 'https://a', locked: true },
  { key: 'cfg.files.trashDays', section: 'limits', value: '30', locked: false },
]

describe('admin settings', () => {
  it('groups items by section and drops empty sections', () => {
    const s = bySection(['general', 'documents', 'limits'], items)
    expect(s.map((x) => x.id)).toEqual(['general', 'limits'])
    expect(s[0].items).toHaveLength(2)
  })

  it('sends only changed, unlocked values', () => {
    const edited = { 'cfg.instance.name': 'Zuhause', 'cfg.instance.publicUrl': 'https://b', 'cfg.files.trashDays': 30 }
    expect(changedValues(items, edited)).toEqual({ 'cfg.instance.name': 'Zuhause' })
  })

  it('toggles multi values in option order and keeps the last one', () => {
    const opts = ['deu', 'eng', 'fra']
    expect(toggleMulti('eng', 'deu', opts)).toBe('deu+eng')
    expect(toggleMulti('deu+eng', 'deu', opts)).toBe('eng')
    expect(toggleMulti('eng', 'eng', opts)).toBe('eng')
  })

  it('shortens keys for texts', () => {
    expect(shortKey('cfg.files.trashDays')).toBe('files.trashDays')
  })
})
