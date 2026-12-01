import { describe, it, expect } from 'vitest'
import { mailDocsPath, parseAttachDocs, normalizeIds, sendAccount, maxMailDocs } from './docmail.js'

describe('docmail', () => {
  it('builds and parses the mail address with documents', () => {
    expect(mailDocsPath([3, 1, 3])).toBe('/mail?attachDocs=3,1')
    expect(mailDocsPath([])).toBe('/mail')
    expect(parseAttachDocs('?attachDocs=3,1')).toEqual([3, 1])
    expect(parseAttachDocs('attachDocs=3%2C1')).toEqual([3, 1])
    expect(parseAttachDocs('account=2')).toEqual([])
    expect(parseAttachDocs('')).toEqual([])
  })

  it('keeps only positive integers without duplicates', () => {
    expect(normalizeIds(['1', ' 2', 'x', '-3', '0', '2.5', '2'])).toEqual([1, 2])
    expect(normalizeIds(null)).toEqual([])
    const many = Array.from({ length: 80 }, (_, i) => i + 1)
    expect(normalizeIds(many)).toHaveLength(maxMailDocs)
  })

  it('picks a mailbox that can send', () => {
    const acc = [{ id: 1, canSend: false }, { id: 2, canSend: true }, { id: 3, canSend: true }]
    expect(sendAccount(acc, 3)).toBe(3)
    expect(sendAccount(acc, 1)).toBe(2)
    expect(sendAccount([{ id: 1 }], 1)).toBe(0)
    expect(sendAccount(null, 0)).toBe(0)
  })
})
