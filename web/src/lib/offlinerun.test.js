import { describe, expect, it } from 'vitest'
import { inParallel, mailFolderSize, mailFolderStatus, withTimeout, yieldToMain } from './offlinerun.js'

describe('inParallel', () => {
  it('runs every task with at most n at once', async () => {
    let now = 0
    let peak = 0
    const done = []
    const tasks = Array.from({ length: 10 }, (_, i) => async () => {
      now++
      peak = Math.max(peak, now)
      await new Promise((r) => setTimeout(r, 1))
      done.push(i)
      now--
    })
    await inParallel(tasks, 4)
    expect(done.sort((a, b) => a - b)).toEqual([0, 1, 2, 3, 4, 5, 6, 7, 8, 9])
    expect(peak).toBe(4)
  })

  it('starts no new task once aborted', async () => {
    const ctl = new AbortController()
    let started = 0
    const tasks = Array.from({ length: 20 }, () => async () => {
      started++
      if (started === 3) ctl.abort('restart')
      await Promise.resolve()
    })
    await inParallel(tasks, 1, { signal: ctl.signal })
    expect(started).toBe(3)
  })

  it('yields to the main thread between blocks', async () => {
    let yields = 0
    const tasks = Array.from({ length: 17 }, () => async () => {})
    await inParallel(tasks, 1, { every: 8, yielder: async () => yields++ })
    expect(yields).toBe(2)
  })

  it('handles an empty list', async () => {
    await inParallel([], 4)
  })
})

describe('yieldToMain', () => {
  it('uses scheduler.yield when available', async () => {
    let called = false
    await yieldToMain({ scheduler: { yield: async () => (called = true) } })
    expect(called).toBe(true)
  })

  it('falls back to a timer', async () => {
    await yieldToMain({})
  })
})

describe('withTimeout', () => {
  it('passes an outer abort through', () => {
    const ctl = new AbortController()
    const s = withTimeout(60000, ctl.signal)
    expect(s.aborted).toBe(false)
    ctl.abort('remove')
    expect(s.aborted).toBe(true)
  })

  it('works without an outer signal', () => {
    expect(withTimeout(60000)?.aborted ?? false).toBe(false)
  })
})

describe('mailFolderStatus', () => {
  const entry = { mail: { folders: { INBOX: { listSize: 100, msgs: { 5: { size: 1000 }, 6: { size: 24 } } } } } }

  it('sums list, mails and attachments', () => {
    expect(mailFolderSize(entry.mail.folders.INBOX)).toBe(1124)
    expect(mailFolderSize(undefined)).toBe(0)
  })

  it('tells off, stored, loading, waiting and pending apart', () => {
    expect(mailFolderStatus('Archiv', ['INBOX'], entry, null)).toEqual({ state: 'off' })
    expect(mailFolderStatus('INBOX', ['INBOX'], entry, null)).toEqual({ state: 'stored', size: 1124 })
    expect(mailFolderStatus('Archiv', ['INBOX', 'Archiv'], entry, { folder: 'Archiv', done: 3, total: 200 })).toEqual({ state: 'loading', done: 3, total: 200 })
    expect(mailFolderStatus('Archiv', ['INBOX', 'Archiv'], entry, { folder: 'INBOX', done: 3, total: 9 })).toEqual({ state: 'waiting' })
    // Gespeicherte Ordner zeigen während des Laufs ihren Platz, bis sie selbst dran sind.
    expect(mailFolderStatus('INBOX', ['INBOX', 'Archiv'], entry, { folder: 'Archiv', done: 0, total: 0 })).toEqual({ state: 'stored', size: 1124 })
    expect(mailFolderStatus('Archiv', ['Archiv'], undefined, null)).toEqual({ state: 'pending' })
  })
})
