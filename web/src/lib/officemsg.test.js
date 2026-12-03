import { describe, it, expect } from 'vitest'
import { officeMsg, embeddedOffice } from './officemsg.js'

describe('officeMsg', () => {
  const o = 'https://cloud.example'
  it('nimmt nur bekannte Arten gleicher Herkunft', () => {
    expect(officeMsg({ origin: o, data: { type: 'fnx-office-close' } }, o)).toBe('fnx-office-close')
    expect(officeMsg({ origin: 'https://evil.example', data: { type: 'fnx-office-close' } }, o)).toBe(null)
    expect(officeMsg({ origin: o, data: { type: 'other' } }, o)).toBe(null)
    expect(officeMsg({ origin: o, data: 'fnx-office-close' }, o)).toBe(null)
    expect(officeMsg(null, o)).toBe(null)
  })
})

describe('embeddedOffice', () => {
  it('erkennt Rahmen gleicher Herkunft', () => {
    const top = { location: { origin: 'a' } }
    expect(embeddedOffice({ parent: top, location: { origin: 'a' } })).toBe(true)
    const self = { location: { origin: 'a' } }
    self.parent = self
    expect(embeddedOffice(self)).toBe(false)
    const foreign = { get location() { throw new Error('x') } }
    expect(embeddedOffice({ parent: foreign, location: { origin: 'a' } })).toBe(false)
    expect(embeddedOffice(null)).toBe(false)
  })
})
