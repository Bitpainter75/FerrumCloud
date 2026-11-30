import { describe, it, expect } from 'vitest'
import { api, get, post, ApiError } from './api.js'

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
    const err = await api('GET', '/x', undefined, fakeFetch(503, 'frontend not built')).catch((e) => e)
    expect(err.status).toBe(503)
    expect(err.code).toBe('')
  })
})
