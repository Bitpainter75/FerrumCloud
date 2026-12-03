import { describe, expect, it } from 'vitest'
import { affects, changesPath, idleFor, needsPolling, readChanges } from './mailchanges.js'

describe('mailchanges', () => {
  it('builds the path', () => {
    expect(changesPath(0)).toBe('/m/mail/changes')
    expect(changesPath(undefined)).toBe('/m/mail/changes')
    expect(changesPath(1764750000123.7)).toBe('/m/mail/changes?since=1764750000123')
  })

  it('first answer only sets the version', () => {
    const r = readChanges(0, { version: 100, changed: [3], idle: { 3: true, 4: false } })
    expect(r).toEqual({ version: 100, idle: { 3: true, 4: false }, changed: [], reset: false, reload: false })
  })

  it('reports changed mailboxes', () => {
    const r = readChanges(100, { version: 105, changed: ['3'], idle: {} })
    expect(r.changed).toEqual([3])
    expect(r.reload).toBe(true)
    expect(readChanges(105, { version: 105, changed: [] }).reload).toBe(false)
  })

  it('reloads everything after a reset', () => {
    expect(readChanges(200, { version: 150, changed: [] }).reset).toBe(true)
    expect(readChanges(200, { version: 250, changed: [], reset: true }).reload).toBe(true)
  })

  it('knows which mailboxes still need polling', () => {
    expect(idleFor({ 3: true }, '3')).toBe(true)
    expect(idleFor(null, 3)).toBe(false)
    expect(needsPolling({ 3: true, 4: true }, [3, 4])).toBe(false)
    expect(needsPolling({ 3: true }, [3, 4])).toBe(true)
    expect(needsPolling({}, [])).toBe(false)
  })

  it('tells whether a report affects the open mailbox', () => {
    expect(affects({ changed: [3] }, 3)).toBe(true)
    expect(affects({ changed: [4] }, 3)).toBe(false)
    expect(affects({ changed: [], reset: true }, 3)).toBe(true)
    expect(affects(null, 3)).toBe(false)
  })
})
