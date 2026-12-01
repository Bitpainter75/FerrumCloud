import { describe, it, expect } from 'vitest'
import { activeNav, railEntries, railActive } from './appnav.js'
import { parseRoute } from './routes.js'

describe('activeNav', () => {
  it('maps routes to entries', () => {
    expect(activeNav(parseRoute('/'))).toBe('files')
    expect(activeNav(parseRoute('/m/files/docs'))).toBe('docs')
    expect(activeNav(parseRoute('/m/files/docs?inbox=3'))).toBe('docs:inbox:3')
    expect(activeNav(parseRoute('/m/files/docs?view=5'))).toBe('docs:view:5')
    expect(activeNav(parseRoute('/m/files/docs?tag=2'))).toBe('docs')
    expect(activeNav(parseRoute('/m/files/1/Fotos'))).toBe('files')
    expect(activeNav(parseRoute('/overview'))).toBe('overview')
    expect(activeNav(parseRoute('/mail?account=1'))).toBe('mail')
    expect(activeNav(parseRoute('/calendar'))).toBe('calendar')
    expect(activeNav(parseRoute('/wiki/4/Seite'))).toBe('wiki:4')
    expect(activeNav(parseRoute('/m/bookmarks/folder/2'))).toBe('bookmarks')
    expect(activeNav(parseRoute('/m/watch/7'))).toBe('watch')
    expect(activeNav(parseRoute('/m/backup/plans'))).toBe('backup')
    expect(activeNav(parseRoute('/account/devices'))).toBe('account')
    expect(activeNav(parseRoute('/mail/accounts'))).toBe('mail')
    expect(activeNav(parseRoute('/contacts/books'))).toBe('contacts')
    expect(activeNav(null)).toBe('')
  })
})

describe('railEntries', () => {
  it('lists the sections with module checks and counts', () => {
    const r = railEntries(['mail', 'music', 'backup'], [{ id: 3, alias: 'Doku', site: null }], { docs: { inboxes: [{ count: 2 }, { count: 1 }] } })
    expect(r.map((e) => e.id)).toEqual(['overview', 'files', 'docs', 'mail', 'wiki', 'books', 'music', 'admin'])
    expect(r.find((e) => e.id === 'docs').count).toBe(3)
    expect(r.find((e) => e.id === 'wiki').menu).toHaveLength(1)
  })

  it('leaves out wikis without any and modules while unknown', () => {
    expect(railEntries(null, []).map((e) => e.id)).toEqual(['overview', 'files', 'docs'])
  })

  it('maps the active entry', () => {
    expect(railActive('docs:inbox:4')).toBe('docs')
    expect(railActive('wiki:2')).toBe('wiki')
    expect(railActive('mail')).toBe('mail')
    expect(railActive('backup')).toBe('admin')
    // Bereiche gehört seit 2026-12-01 zur Ablage, die alte Adresse ebenso.
    expect(railActive(activeNav(parseRoute('/m/areas')))).toBe('files')
    expect(railActive(activeNav(parseRoute('/m/files/areas')))).toBe('files')
    expect(railActive(activeNav(parseRoute('/m/files/trash?area=2')))).toBe('files')
    expect(railActive('accounts')).toBe('admin')
    expect(railActive(activeNav(parseRoute('/m/deploy?area=1&path=x')))).toBe('admin')
    expect(railActive('')).toBe('')
  })
})
