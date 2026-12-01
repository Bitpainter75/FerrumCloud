import { describe, it, expect } from 'vitest'
import { grantKey, addGrant, grantsBody, grantKind, canGrant } from './docgrants.js'

describe('category grants', () => {
  const users = [{ id: 3, username: 'anna' }, { id: 4, username: 'ben' }]
  const groups = [{ id: 2, name: 'Familie' }]

  it('keys users and groups apart', () => {
    expect(grantKey({ userId: 3 })).toBe('u:3')
    expect(grantKey({ groupId: 3 })).toBe('g:3')
  })

  it('adds entries with names, groups first, without duplicates', () => {
    let g = addGrant([], 'u:4', 2, { users, groups })
    g = addGrant(g, 'g:2', 1, { users, groups })
    g = addGrant(g, 'u:3', 1, { users, groups })
    expect(g.map(grantKey)).toEqual(['g:2', 'u:3', 'u:4'])
    expect(g[0].name).toBe('Familie')
    expect(g[2].level).toBe(2)
    // schon da: nur die Stufe ändert sich
    g = addGrant(g, 'u:3', 2, { users, groups })
    expect(g.length).toBe(3)
    expect(g.find((x) => x.userId === 3).level).toBe(2)
    // Unsinn bleibt draußen, unbekannte Stufe heißt Lesen
    expect(addGrant(g, 'x:1', 1)).toBe(g)
    expect(addGrant([], 'u:9', 7)[0].level).toBe(1)
  })

  it('builds the request body without names', () => {
    expect(grantsBody([{ groupId: 2, name: 'F', level: 1 }, { userId: 3, name: 'a', level: 2 }])).toEqual([
      { groupId: 2, level: 1 },
      { userId: 3, level: 2 },
    ])
  })

  it('maps pages to kinds and skips private entries', () => {
    expect(grantKind('tags')).toBe('tag')
    expect(grantKind('types')).toBe('doc_type')
    expect(grantKind('storagepaths')).toBe('storage_path')
    expect(grantKind('rules')).toBe('')
    expect(canGrant({ private: true })).toBe(false)
    expect(canGrant({ id: 1 })).toBe(true)
  })
})
