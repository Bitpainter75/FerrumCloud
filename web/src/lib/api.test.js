import { describe, it, expect } from 'vitest'
import { api, get, post, ApiError, endsSession, setSessionEndedHook } from './api.js'

// fakeFetch merkt sich den Aufruf und antwortet mit dem vorgegebenen Status und Körper.
function fakeFetch(status, body) {
  const calls = []
  const fn = async (url, init) => {
    calls.push({ url, init })
    return {
      ok: status >= 200 && status < 300,
      status,
      text: async () => (body === undefined ? '' : typeof body === 'string' ? body : JSON.stringify(body)),
    }
  }
  fn.calls = calls
  return fn
}

describe('api', () => {
  it('sends the CSRF header and the /api prefix', async () => {
    const f = fakeFetch(200, { ok: true })
    const data = await get('/me', f)
    expect(data).toEqual({ ok: true })
    expect(f.calls[0].url).toBe('/api/me')
    expect(f.calls[0].init.method).toBe('GET')
    expect(f.calls[0].init.headers['X-FerrumNix']).toBe('1')
    expect(f.calls[0].init.body).toBeUndefined()
  })

  it('posts JSON', async () => {
    const f = fakeFetch(201, { ok: true })
    await post('/setup', { username: 'admin' }, f)
    const init = f.calls[0].init
    expect(init.method).toBe('POST')
    expect(init.headers['Content-Type']).toBe('application/json')
    expect(JSON.parse(init.body)).toEqual({ username: 'admin' })
  })

  it('posts an empty object when no body is given', async () => {
    const f = fakeFetch(200, {})
    await post('/logout', undefined, f)
    expect(f.calls[0].init.body).toBe('{}')
  })

  it('throws ApiError with the server error code', async () => {
    const f = fakeFetch(401, { error: 'totp_required' })
    const err = await get('/me', f).catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err.status).toBe(401)
    expect(err.code).toBe('totp_required')
  })

  it('copes with empty and non-JSON bodies', async () => {
    expect(await api('GET', '/x', undefined, fakeFetch(200))).toBeNull()
    const err = await api('GET', '/x', undefined, fakeFetch(500, 'frontend not built')).catch((e) => e)
    expect(err.status).toBe(500)
    expect(err.code).toBe('')
  })
})

describe('api without connection', () => {
  const failing = async () => {
    throw new TypeError('Failed to fetch')
  }
  it('reports a missing connection instead of an unknown error', async () => {
    const online = Object.getOwnPropertyDescriptor(globalThis.navigator ?? {}, 'onLine')
    await expect(get('/me', failing)).rejects.toMatchObject({ code: expect.stringMatching(/^(server_unreachable|offline_unavailable)$/) })
    if (online === undefined && globalThis.navigator) {
      Object.defineProperty(globalThis.navigator, 'onLine', { value: false, configurable: true })
      await expect(get('/me', failing)).rejects.toMatchObject({ code: 'offline_unavailable' })
      delete globalThis.navigator.onLine
    }
  })
  it('keeps an abort as abort', async () => {
    const abort = async () => {
      throw new DOMException('aborted', 'AbortError')
    }
    await expect(get('/me', abort)).rejects.toMatchObject({ name: 'AbortError' })
  })
})

describe('api behind a reverse proxy', () => {
  it('treats 502 without an error code as server unreachable', async () => {
    const f = fakeFetch(502, '<html>Bad Gateway</html>')
    await expect(get('/me', f)).rejects.toMatchObject({ status: 502, code: 'server_unreachable' })
  })
  it('keeps the code of FerrumNix itself', async () => {
    const f = fakeFetch(503, { error: 'repository_busy' })
    await expect(get('/me', f)).rejects.toMatchObject({ code: 'repository_busy' })
  })
})

describe('session ended', () => {
  it('only treats 401 unauthorized on session routes as a lost session', () => {
    expect(endsSession(401, 'unauthorized', '/m/accounts/users')).toBe(true)
    expect(endsSession(401, 'unauthorized', '/me/settings')).toBe(true)
    expect(endsSession(401, 'unauthorized', '/m/files/list?area=1')).toBe(true)
    // App.svelte prüft Anmeldung, Einrichtung und /me selbst.
    expect(endsSession(401, 'unauthorized', '/me')).toBe(false)
    expect(endsSession(401, 'unauthorized', '/login')).toBe(false)
    expect(endsSession(401, 'unauthorized', '/setup')).toBe(false)
    // Öffentliche Wege und andere Bedeutungen von 401.
    expect(endsSession(401, 'login_required', '/p/files/site/x')).toBe(false)
    expect(endsSession(401, 'unauthorized', '/p/files/s/abc')).toBe(false)
    expect(endsSession(401, 'invalid_confirmation', '/me/recovery-codes')).toBe(false)
    expect(endsSession(401, 'invalid_password', '/m/vault/setup')).toBe(false)
    expect(endsSession(401, 'totp_required', '/m/vault/unlock')).toBe(false)
    expect(endsSession(401, 'invalid_credentials', '/login')).toBe(false)
    expect(endsSession(403, 'unauthorized', '/m/files/list')).toBe(false)
  })

  it('calls the hook and still throws', async () => {
    const reasons = []
    setSessionEndedHook((r) => reasons.push(r))
    try {
      await expect(get('/m/accounts/users', fakeFetch(401, { error: 'unauthorized' }))).rejects.toMatchObject({ status: 401, code: 'unauthorized' })
      await expect(post('/m/vault/setup', {}, fakeFetch(401, { error: 'invalid_password' }))).rejects.toMatchObject({ code: 'invalid_password' })
      await expect(get('/me', fakeFetch(401, { error: 'unauthorized' }))).rejects.toMatchObject({ status: 401 })
      expect(reasons).toEqual([''])
    } finally {
      setSessionEndedHook(null)
    }
  })
})
