import { describe, it, expect } from 'vitest'
import { accountPages, accountPagesFor, accountPath, accountPage } from './account.js'
import { parseRoute } from './routes.js'

describe('account pages', () => {
  it('hides the recovery codes without a second factor', () => {
    expect(accountPagesFor({}).map((p) => p.id)).not.toContain('recovery')
    expect(accountPagesFor({ totpEnabled: true }).map((p) => p.id)).toContain('recovery')
  })

  it('builds paths that parse back', () => {
    for (const p of accountPages) expect(parseRoute(accountPath(p.id))).toEqual({ view: 'account', page: p.id })
    expect(parseRoute(accountPath())).toEqual({ view: 'account', page: '' })
  })

  it('falls back to the first page', () => {
    expect(accountPage('', {})).toBe('appearance')
    expect(accountPage('nope', {})).toBe('appearance')
    expect(accountPage('recovery', {})).toBe('appearance')
    expect(accountPage('recovery', { totpEnabled: true })).toBe('recovery')
    expect(accountPage('about', {})).toBe('about')
  })
})
