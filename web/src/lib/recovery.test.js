import { describe, it, expect } from 'vitest'
import { normalizeRecoveryCode, isRecoveryCode, formatRecoveryCode, recoveryHint, recoveryFileText, recoveryFileName } from './recovery.js'

describe('recovery codes', () => {
  it('recognizes codes regardless of case, dashes and spaces', () => {
    expect(normalizeRecoveryCode('abcde-fghjk')).toBe('abcdefghjk')
    expect(normalizeRecoveryCode(' ABCDE FGHJK ')).toBe('abcdefghjk')
    expect(normalizeRecoveryCode('abcdefghjk')).toBe('abcdefghjk')
  })

  it('rejects TOTP codes and wrong characters', () => {
    expect(isRecoveryCode('123456')).toBe(false)
    expect(isRecoveryCode('abcde-fghj')).toBe(false)
    expect(isRecoveryCode('abcde-fghj1')).toBe(false)
    expect(isRecoveryCode('abcde-fghjo')).toBe(false)
    expect(isRecoveryCode('')).toBe(false)
    expect(isRecoveryCode(null)).toBe(false)
  })

  it('formats as two groups of five', () => {
    expect(formatRecoveryCode('ABCDEFGHJK')).toBe('abcde-fghjk')
    expect(formatRecoveryCode('kaputt')).toBe('kaputt')
  })

  it('hints only when the second factor is on', () => {
    expect(recoveryHint(null)).toBe(null)
    expect(recoveryHint({ totpEnabled: false, recoveryLeft: 0, recoveryTotal: 0 })).toBe(null)
    expect(recoveryHint({ totpEnabled: true, recoveryLeft: 0, recoveryTotal: 0 })).toBe('none')
    expect(recoveryHint({ totpEnabled: true, recoveryLeft: 0, recoveryTotal: 10 })).toBe('empty')
    expect(recoveryHint({ totpEnabled: true, recoveryLeft: 2, recoveryTotal: 10 })).toBe('low')
    expect(recoveryHint({ totpEnabled: true, recoveryLeft: 3, recoveryTotal: 10 })).toBe(null)
  })

  it('builds the text file', () => {
    const date = new Date('2026-11-29T12:00:00Z')
    const text = recoveryFileText(['abcde-fghjk', 'mnpqr-stuvw'], { username: 'patrick', instance: 'Heim', date, heading: 'Codes', note: 'Gut aufbewahren.' })
    expect(text).toBe('Codes\nHeim / patrick / 2026-11-29\n\nabcde-fghjk\nmnpqr-stuvw\n\nGut aufbewahren.\n')
    expect(recoveryFileName('pa trick', date)).toBe('ferrumcloud-recovery-codes-pa_trick-2026-11-29.txt')
  })
})
