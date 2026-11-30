import { describe, it, expect, beforeEach } from 'vitest'
import { queueWrite, readQueue, flushQueue, offlineSupported, mailOfflineFolders, setMailOfflineFolders, _setUserForTests } from './offline.js'

function memoryStorage() {
  const m = new Map()
  return {
    getItem: (k) => (m.has(k) ? m.get(k) : null),
    setItem: (k, v) => m.set(k, String(v)),
    removeItem: (k) => m.delete(k),
    get size() {
      return m.size
    },
  }
}

describe('offline support', () => {
  it('needs a secure context, caches and service workers', () => {
    expect(offlineSupported({ isSecureContext: false, caches: {}, navigator: { serviceWorker: {} } })).toBe(false)
    expect(offlineSupported({ isSecureContext: true, navigator: { serviceWorker: {} } })).toBe(false)
    expect(offlineSupported({ isSecureContext: true, caches: {}, navigator: { serviceWorker: {} } })).toBe(true)
  })
})

describe('write queue per account', () => {
  let store
  beforeEach(() => {
    store = memoryStorage()
    _setUserForTests(7)
  })

  it('appends entries and keeps them per account', () => {
    queueWrite('put', '/m/books/progress', { cfi: 'x' }, store)
    queueWrite('POST', '/m/books/marks', { text: 'a' }, store)
    expect(readQueue(store).map((e) => e.method)).toEqual(['PUT', 'POST'])
    _setUserForTests(8)
    expect(readQueue(store)).toEqual([])
  })

  it('flushes in order and keeps what still needs a retry', async () => {
    queueWrite('PUT', '/a', 1, store)
    queueWrite('PUT', '/b', 2, store)
    queueWrite('PUT', '/c', 3, store)
    const sent = []
    const r = await flushQueue(store, async (e) => {
      sent.push(e.path)
      return e.path === '/b' ? 502 : 200
    })
    expect(sent).toEqual(['/a', '/b'])
    expect(r).toEqual({ sent: 1, dropped: 0, remaining: 2 })
    expect(readQueue(store).map((e) => e.path)).toEqual(['/b', '/c'])
    const r2 = await flushQueue(store, async () => 204)
    expect(r2.sent).toBe(2)
    expect(readQueue(store)).toEqual([])
    expect(store.size).toBe(0)
  })

  it('drops entries the server rejects', async () => {
    queueWrite('PUT', '/gone', null, store)
    const r = await flushQueue(store, async () => 404)
    expect(r.dropped).toBe(1)
    expect(readQueue(store)).toEqual([])
  })
})

describe('offline mail folders per device', () => {
  it('defaults to the inbox and remembers the choice per account and mailbox', () => {
    const store = memoryStorage()
    _setUserForTests(7)
    expect(mailOfflineFolders(3, store)).toEqual(['INBOX'])
    setMailOfflineFolders(3, ['INBOX', 'Archiv', 'Archiv'], store)
    expect(mailOfflineFolders(3, store)).toEqual(['INBOX', 'Archiv'])
    expect(mailOfflineFolders(4, store)).toEqual(['INBOX'])
    setMailOfflineFolders(4, [], store)
    expect(mailOfflineFolders(4, store)).toEqual([])
    _setUserForTests(8)
    expect(mailOfflineFolders(3, store)).toEqual(['INBOX'])
  })

  it('falls back to the inbox when the stored value is broken or storage fails', () => {
    _setUserForTests(7)
    const store = memoryStorage()
    store.setItem('fnx-mail-offline-7-3', '{bad')
    expect(mailOfflineFolders(3, store)).toEqual(['INBOX'])
    const broken = { getItem: () => { throw new Error('no') }, setItem: () => { throw new Error('no') } }
    expect(mailOfflineFolders(3, broken)).toEqual(['INBOX'])
    expect(() => setMailOfflineFolders(3, ['x'], broken)).not.toThrow()
  })
})
