import { describe, expect, it } from 'vitest'
import { inParallel, isBusyStatus, mailFolderSize, mailFolderStatus, MAIL_PARALLEL, retryBusy, retryDelay, sleep, withTimeout, yieldToMain } from './offlinerun.js'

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

describe('retryBusy', () => {
  const res = (status, headers = {}) => ({ status, headers: { get: (k) => headers[k] ?? null } })

  it('retries 429 and 503 with growing pauses and returns the first other answer', async () => {
    const answers = [res(429), res(503), res(200)]
    const waits = []
    let calls = 0
    const out = await retryBusy(async () => answers[calls++], { delays: [10, 20, 40], wait: async (ms) => waits.push(ms) })
    expect(out.status).toBe(200)
    expect(calls).toBe(3)
    expect(waits).toEqual([10, 20])
  })

  it('gives up after the last pause and returns the busy answer', async () => {
    let calls = 0
    const waits = []
    const out = await retryBusy(async () => (calls++, res(429)), { delays: [1, 2], wait: async (ms) => waits.push(ms) })
    expect(out.status).toBe(429)
    expect(calls).toBe(3)
    expect(waits).toEqual([1, 2])
  })

  it('does not retry other errors', async () => {
    let calls = 0
    const out = await retryBusy(async () => (calls++, res(500)), { delays: [1], wait: async () => {} })
    expect(out.status).toBe(500)
    expect(calls).toBe(1)
  })

  it('honours Retry-After up to 30 s', () => {
    expect(retryDelay(0, res(429, { 'Retry-After': '5' }), [1000])).toBe(5000)
    expect(retryDelay(0, res(429, { 'Retry-After': '600' }), [1000])).toBe(30000)
    expect(retryDelay(3, res(429), [1000, 3000])).toBe(3000)
  })

  it('stops waiting when aborted', async () => {
    const ctrl = new AbortController()
    let calls = 0
    const p = retryBusy(async () => (calls++, res(429)), { signal: ctrl.signal, delays: [60000] })
    await new Promise((r) => setTimeout(r, 5))
    ctrl.abort()
    await expect(p).rejects.toMatchObject({ name: 'AbortError' })
    expect(calls).toBe(1)
  })

  it('knows which statuses are worth a retry', () => {
    expect(isBusyStatus(429)).toBe(true)
    expect(isBusyStatus(503)).toBe(true)
    expect(isBusyStatus(404)).toBe(false)
    expect(MAIL_PARALLEL).toBe(2)
  })
})

describe('sleep', () => {
  it('rejects at once for an aborted signal', async () => {
    const ctrl = new AbortController()
    ctrl.abort()
    await expect(sleep(1000, ctrl.signal)).rejects.toMatchObject({ name: 'AbortError' })
  })
})
