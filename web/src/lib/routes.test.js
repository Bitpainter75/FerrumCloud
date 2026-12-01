import { describe, it, expect } from 'vitest'
import { parseRoute, modulePath, legacyPath } from './routes.js'

describe('parseRoute', () => {
  it('recognises the home page', () => {
    expect(parseRoute('/')).toEqual({ view: 'home' })
    expect(parseRoute('')).toEqual({ view: 'home' })
  })

  it('recognises module pages with and without a rest', () => {
    expect(parseRoute('/m/system')).toEqual({ view: 'module', id: 'system', rest: '' })
    expect(parseRoute('/m/files/a/b/')).toEqual({ view: 'module', id: 'files', rest: 'a/b' })
  })

  it('keeps a query at the end of rest', () => {
    expect(parseRoute('/m/files/docs?inbox=3')).toEqual({ view: 'module', id: 'files', rest: 'docs?inbox=3' })
    expect(parseRoute('/m/system?x=1')).toEqual({ view: 'module', id: 'system', rest: '?x=1' })
  })

  it('recognises the calendar page with its query', () => {
    expect(parseRoute('/calendar')).toEqual({ view: 'calendar', query: '' })
    expect(parseRoute('/calendar?event=5&at=2026-12-01')).toEqual({ view: 'calendar', query: 'event=5&at=2026-12-01' })
  })

  it('recognises the mail page', () => {
    expect(parseRoute('/mail')).toEqual({ view: 'mail', query: '' })
    expect(parseRoute('/mail?account=3&mid=a%40b')).toEqual({ view: 'mail', query: 'account=3&mid=a%40b' })
  })

  it('recognises the contacts page', () => {
    expect(parseRoute('/contacts')).toEqual({ view: 'contacts' })
  })

  it('recognises the overview', () => {
    expect(parseRoute('/overview')).toEqual({ view: 'overview' })
    expect(parseRoute('/overview/')).toEqual({ view: 'overview' })
    expect(parseRoute('/overview/x')).toEqual({ view: 'notfound' })
  })

  it('rejects everything else', () => {
    expect(parseRoute('/m')).toEqual({ view: 'notfound' })
    expect(parseRoute('/m/Bad_Id')).toEqual({ view: 'notfound' })
    expect(parseRoute('/settings')).toEqual({ view: 'notfound' })
  })

  it('builds module paths that parse back', () => {
    expect(parseRoute(modulePath('containers'))).toMatchObject({ view: 'module', id: 'containers' })
  })

  it('recognises wiki pages', () => {
    expect(parseRoute('/wiki/4')).toEqual({ view: 'wiki', id: 4, page: '' })
    expect(parseRoute('/wiki/4/kap/a%20b.md')).toEqual({ view: 'wiki', id: 4, page: 'kap/a b.md' })
    expect(parseRoute('/wiki/x')).toEqual({ view: 'notfound' })
  })
})

describe('legacy addresses', () => {
  it('maps the old areas page to the files page', () => {
    expect(parseRoute('/m/areas')).toEqual({ view: 'module', id: 'files', rest: 'areas' })
    expect(parseRoute('/m/files/areas')).toEqual({ view: 'module', id: 'files', rest: 'areas' })
    expect(legacyPath('/m/areas')).toBe('/m/files/areas')
    expect(legacyPath('/m/areas/')).toBe('/m/files/areas')
    expect(legacyPath('/m/files/areas')).toBe('')
    expect(legacyPath('/m/settings')).toBe('')
  })
})
