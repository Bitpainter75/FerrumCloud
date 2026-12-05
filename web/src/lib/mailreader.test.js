import { describe, it, expect, vi } from 'vitest'
import { pickAfterRemoval, vanishedFromList, latestRequest, createRemovedSet, getMessage, messagePath } from './mailclient.js'
import { createMailCache, withListFlags, messageBytes, pickNewToPrefetch, prefetchAllowed, prefetchMessages } from './mailcache.js'

const key = (it) => (it.folder || 'INBOX') + ':' + it.uid
const list = [5, 4, 3, 2, 1].map((uid) => ({ uid, date: uid * 100 }))

describe('pickAfterRemoval', () => {
  it('takes the next mail below the shown one', () => {
    expect(pickAfterRemoval(list, new Set(['INBOX:4']), 'INBOX:4', key).uid).toBe(3)
  })
  it('skips mails removed together with it (multi selection)', () => {
    expect(pickAfterRemoval(list, new Set(['INBOX:4', 'INBOX:3', 'INBOX:5']), 'INBOX:4', key).uid).toBe(2)
  })
  it('falls back to the previous mail at the end of the list', () => {
    expect(pickAfterRemoval(list, new Set(['INBOX:1', 'INBOX:2']), 'INBOX:1', key).uid).toBe(3)
  })
  it('gives nothing when the list becomes empty or the mail was not listed', () => {
    expect(pickAfterRemoval(list, new Set(list.map(key)), 'INBOX:3', key)).toBe(null)
    expect(pickAfterRemoval(list, new Set(['INBOX:9']), 'INBOX:9', key)).toBe(null)
  })
})

describe('vanishedFromList', () => {
  it('detects a mail deleted elsewhere', () => {
    const now = list.filter((i) => i.uid !== 3)
    expect(vanishedFromList(list, now, 'INBOX:3', key, true)).toBe(true)
    // Unvollständige Seite, aber ältere Mails noch da: auch weg.
    expect(vanishedFromList(list, now, 'INBOX:3', key, false)).toBe(true)
  })
  it('does not treat a mail pushed off the first page as gone', () => {
    const now = [{ uid: 7, date: 700 }, { uid: 6, date: 600 }, ...list.slice(0, 3)]
    expect(vanishedFromList(list, now, 'INBOX:1', key, false)).toBe(false)
  })
  it('ignores mails still listed or never listed', () => {
    expect(vanishedFromList(list, list, 'INBOX:3', key, true)).toBe(false)
    expect(vanishedFromList(list, [], 'INBOX:9', key, true)).toBe(false)
  })
})

describe('latestRequest', () => {
  it('only the newest request counts and older ones are aborted', () => {
    const r = latestRequest()
    const a = r.begin()
    const b = r.begin()
    expect(a.signal.aborted).toBe(true)
    expect(r.current(a)).toBe(false)
    expect(r.current(b)).toBe(true)
    r.cancel()
    expect(b.signal.aborted).toBe(true)
    expect(r.current(b)).toBe(false)
  })
  it('a stale answer arriving late is dropped', async () => {
    const r = latestRequest()
    let shown = null
    const load = async (name, ms) => {
      const tok = r.begin()
      await new Promise((ok) => setTimeout(ok, ms))
      if (r.current(tok)) shown = name
    }
    await Promise.all([load('deleted', 20), load('next', 1)])
    expect(shown).toBe('next')
  })
})

describe('createRemovedSet', () => {
  it('hides removed mails from lists that arrive later, for a while', () => {
    let now = 1000
    const s = createRemovedSet(60000, () => now)
    s.add(['INBOX:3'])
    expect(s.filter(list, key).map((i) => i.uid)).toEqual([5, 4, 2, 1])
    expect(s.has('INBOX:3')).toBe(true)
    now += 61000
    expect(s.filter(list, key)).toHaveLength(5)
  })
})

describe('getMessage', () => {
  it('passes signal and priority to fetch', async () => {
    const f = vi.fn(async () => ({ ok: true, status: 200, headers: { get: () => null }, text: async () => '{"uid":1}' }))
    const orig = globalThis.fetch
    globalThis.fetch = f
    try {
      const c = new AbortController()
      await getMessage(1, 'INBOX', 1, { signal: c.signal, priority: 'low' })
      expect(f.mock.calls[0][1].signal).toBe(c.signal)
      expect(f.mock.calls[0][1].priority).toBe('low')
      expect(f.mock.calls[0][0]).not.toContain('signal')
    } finally {
      globalThis.fetch = orig
    }
  })

  it('marks background requests and keeps the offline address unchanged', () => {
    expect(messagePath(1, 'INBOX', 5)).toBe('/m/mail/accounts/1/message?folder=INBOX&uid=5')
    expect(messagePath(1, 'INBOX', 5, { prefetch: true })).toBe('/m/mail/accounts/1/message?folder=INBOX&uid=5&prefetch=1')
  })
})

describe('mail cache', () => {
  const msg = (uid, n = 10) => ({ uid, folder: 'INBOX', subject: 's', text: 'x'.repeat(n), seen: false, flagged: false })

  it('returns stored mails and evicts the least recently used', () => {
    const c = createMailCache({ maxEntries: 3 })
    c.put(1, 'INBOX', 1, 7, msg(1))
    c.put(1, 'INBOX', 2, 7, msg(2))
    c.put(1, 'INBOX', 3, 7, msg(3))
    expect(c.get(1, 'INBOX', 1, 7).uid).toBe(1)
    c.put(1, 'INBOX', 4, 7, msg(4))
    expect(c.get(1, 'INBOX', 2, 7)).toBe(null)
    expect(c.get(1, 'INBOX', 1, 7)).not.toBe(null)
    expect(c.size).toBe(3)
  })
  it('respects the byte limit', () => {
    const one = messageBytes(msg(1, 1000))
    const c = createMailCache({ maxEntries: 50, maxBytes: one * 4 + 10 })
    for (let i = 1; i <= 6; i++) c.put(1, 'INBOX', i, 7, msg(i, 1000))
    expect(c.size).toBe(4)
    expect(c.bytes).toBeLessThanOrEqual(one * 4 + 10)
    // Zu groß für den Speicher: nicht abgelegt.
    c.put(1, 'INBOX', 99, 7, msg(99, 10000))
    expect(c.get(1, 'INBOX', 99, 7)).toBe(null)
  })
  it('drops on delete, folder change, other uidvalidity, other user and logout', () => {
    const c = createMailCache()
    c.setUser(1)
    c.put(1, 'INBOX', 1, 7, msg(1))
    c.put(1, 'INBOX', 2, 7, msg(2))
    c.put(1, 'Archiv', 1, 3, msg(1))
    c.drop(1, 'INBOX', 1)
    expect(c.get(1, 'INBOX', 1, 7)).toBe(null)
    // Andere UIDVALIDITY beim Lesen oder aus der Liste.
    expect(c.get(1, 'INBOX', 2, 8)).toBe(null)
    c.put(1, 'INBOX', 2, 7, msg(2))
    c.noteValidity(1, 'INBOX', 9)
    expect(c.get(1, 'INBOX', 2, 0)).toBe(null)
    c.dropFolder(1, 'Archiv')
    expect(c.get(1, 'Archiv', 1, 3)).toBe(null)
    c.put(1, 'INBOX', 5, 7, msg(5))
    c.setUser(1)
    expect(c.size).toBe(1)
    c.setUser(2)
    expect(c.size).toBe(0)
    c.put(1, 'INBOX', 5, 7, msg(5))
    c.clear()
    expect(c.size).toBe(0)
  })
  it('never keeps too large placeholders', () => {
    const c = createMailCache()
    c.put(1, 'INBOX', 1, 7, { uid: 1, tooLarge: true })
    expect(c.size).toBe(0)
  })
  it('flags come from the list entry', () => {
    const m = { uid: 1, seen: false, flagged: true, text: 'x' }
    expect(withListFlags(m, { uid: 1, seen: true, flagged: false, answered: true })).toMatchObject({ seen: true, flagged: false, answered: true, text: 'x' })
    expect(m.seen).toBe(false)
    expect(withListFlags(m, null)).toBe(m)
  })
})

describe('pickNewToPrefetch', () => {
  const mk = (uid, extra = {}) => ({ uid, date: uid * 100, seen: false, size: 1000, ...extra })
  it('takes the newest unread mails up to the limit', () => {
    const cache = createMailCache()
    const items = [1, 2, 3, 4, 5, 6, 7].map((u) => mk(u))
    const got = pickNewToPrefetch(items, cache, { account: 10, validity: 3 })
    expect(got.map((e) => e.uid)).toEqual([7, 6, 5, 4, 3])
    expect(got[0]).toEqual({ account: 10, folder: 'INBOX', uid: 7, validity: 3 })
  })
  it('skips read, too large and already cached mails', () => {
    const cache = createMailCache()
    cache.put(10, 'INBOX', 4, 3, { text: 'x' })
    const items = [mk(1), mk(2, { seen: true }), mk(3, { size: 60 * 1024 * 1024 }), mk(4), mk(5)]
    expect(pickNewToPrefetch(items, cache, { account: 10, validity: 3 }).map((e) => e.uid)).toEqual([5, 1])
  })
  it('treats a cached mail of another uidvalidity as missing', () => {
    const cache = createMailCache()
    cache.put(10, 'INBOX', 4, 2, { text: 'x' })
    expect(pickNewToPrefetch([mk(4)], cache, { account: 10, validity: 3 }).map((e) => e.uid)).toEqual([4])
  })
  it('uses account and validity of the items (overview tile)', () => {
    const cache = createMailCache()
    const items = [mk(1, { account: 10, uidValidity: 5 }), mk(2, { account: 11, uidValidity: 6 }), mk(3)]
    const got = pickNewToPrefetch(items, cache)
    expect(got).toEqual([
      { account: 11, folder: 'INBOX', uid: 2, validity: 6 },
      { account: 10, folder: 'INBOX', uid: 1, validity: 5 },
    ])
  })
})

describe('prefetchAllowed', () => {
  it('only when visible, online and without data saver', () => {
    expect(prefetchAllowed({})).toBe(true)
    expect(prefetchAllowed({ offline: true })).toBe(false)
    expect(prefetchAllowed({ saveData: true })).toBe(false)
    expect(prefetchAllowed({ visible: false })).toBe(false)
  })
})

describe('prefetchMessages', () => {
  it('skips failures and stops when aborted', async () => {
    const cache = createMailCache()
    const list = [1, 2, 3].map((uid) => ({ account: 10, folder: 'INBOX', uid, validity: 3 }))
    const ctl = new AbortController()
    const calls = []
    const n = await prefetchMessages(list, cache, {
      signal: ctl.signal,
      fetchOne: async (e) => {
        calls.push(e.uid)
        if (e.uid === 1) throw new Error('boom')
        ctl.abort()
        return { text: 'zwei' }
      },
    })
    expect(n).toBe(0)
    expect(calls).toEqual([1, 2])
    expect(cache.size).toBe(0)
  })
  it('stores fetched mails and respects keep', async () => {
    const cache = createMailCache()
    const list = [1, 2].map((uid) => ({ account: 10, folder: 'INBOX', uid, validity: 3 }))
    const n = await prefetchMessages(list, cache, { fetchOne: async (e) => ({ text: String(e.uid) }), keep: (e) => e.uid === 2 })
    expect(n).toBe(1)
    expect(cache.has(10, 'INBOX', 2, 3)).toBe(true)
    expect(cache.has(10, 'INBOX', 1, 3)).toBe(false)
  })
  it('stops when the server reports busy instead of asking for the next at once', async () => {
    const cache = createMailCache()
    const list = [1, 2, 3, 4, 5].map((uid) => ({ account: 10, folder: 'INBOX', uid, validity: 3 }))
    const calls = []
    const n = await prefetchMessages(list, cache, {
      fetchOne: async (e) => {
        calls.push(e.uid)
        if (e.uid === 2) throw Object.assign(new Error('mail_busy'), { status: 429 })
        return { text: String(e.uid) }
      },
    })
    expect(n).toBe(1)
    expect(calls).toEqual([1, 2])
  })
})
