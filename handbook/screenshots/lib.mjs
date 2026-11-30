// Gemeinsame Hilfen für seed.mjs und shots.mjs: ein kleiner API-Client mit Sitzungs-Cookie und
// TOTP für das Administratorkonto. Spricht nur mit dem Server unter FC_BASE.
import crypto from 'node:crypto'

export const BASE = process.env.FC_BASE || 'http://127.0.0.1:8411'

// Sicherung: dieser Aufbau läuft nur gegen einen lokalen Wegwerf-Server.
if (!/^http:\/\/(127\.0\.0\.1|localhost):\d+$/.test(BASE)) {
  throw new Error('FC_BASE muss ein lokaler Server sein: ' + BASE)
}

export const PASSWORD = 'demo-kennwort-2026'

export class Client {
  constructor() {
    this.cookie = ''
  }

  async raw(method, path, body, headers = {}) {
    const r = await fetch(BASE + path, {
      method,
      headers: { 'X-FerrumNix': '1', cookie: this.cookie, ...headers },
      body,
    })
    const sc = r.headers.getSetCookie()
    if (sc.length) this.cookie = sc.map((c) => c.split(';')[0]).join('; ')
    const text = await r.text()
    let data = text
    try {
      data = text ? JSON.parse(text) : null
    } catch {}
    return { status: r.status, data }
  }

  // call wirft bei einem Fehler, außer der Status steht in ok.
  async call(method, path, body, { ok = [] } = {}) {
    const res = await this.raw(method, path, body === undefined ? undefined : JSON.stringify(body), { 'Content-Type': 'application/json' })
    if (res.status >= 400 && !ok.includes(res.status)) {
      throw new Error(`${method} ${path} -> ${res.status} ${JSON.stringify(res.data)}`)
    }
    return res.data
  }

  get(p, o) { return this.call('GET', p, undefined, o) }
  post(p, b, o) { return this.call('POST', p, b ?? {}, o) }
  put(p, b, o) { return this.call('PUT', p, b ?? {}, o) }
  del(p, o) { return this.call('DELETE', p, undefined, o) }

  async putRaw(path, buf, type = 'application/octet-stream') {
    const res = await this.raw('PUT', path, buf, { 'Content-Type': type })
    if (res.status >= 400) throw new Error(`PUT ${path} -> ${res.status} ${JSON.stringify(res.data)}`)
    return res.data
  }

  async postRaw(path, buf, type = 'application/octet-stream') {
    const res = await this.raw('POST', path, buf, { 'Content-Type': type })
    if (res.status >= 400) throw new Error(`POST ${path} -> ${res.status} ${JSON.stringify(res.data)}`)
    return res.data
  }

  async login(username, secret) {
    let r = await this.raw('POST', '/api/login', JSON.stringify({ username, password: PASSWORD }), { 'Content-Type': 'application/json' })
    if (r.status === 401 && r.data?.error === 'totp_required') {
      // Ein Code gilt nur einmal: nötigenfalls auf das nächste Zeitfenster warten. Hat ein
      // anderer Prozess (seed.mjs) den Code dieses Fensters schon verbraucht, erneut.
      for (let i = 0; i < 3; i++) {
        r = await this.raw('POST', '/api/login', JSON.stringify({ username, password: PASSWORD, code: await freshCode(secret) }), { 'Content-Type': 'application/json' })
        if (!(r.status === 401 && r.data?.error === 'invalid_code')) break
      }
    }
    if (r.status !== 200) throw new Error(`login ${username}: ${r.status} ${JSON.stringify(r.data)}`)
    return r.data
  }

  sessionValue() {
    return this.cookie
  }
}

function b32(s) {
  const a = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'
  let bits = ''
  for (const c of s.replace(/=+$/, '').toUpperCase()) bits += a.indexOf(c).toString(2).padStart(5, '0')
  const out = []
  for (let i = 0; i + 8 <= bits.length; i += 8) out.push(parseInt(bits.slice(i, i + 8), 2))
  return Buffer.from(out)
}

export function totp(secret, counter = Math.floor(Date.now() / 30000)) {
  const buf = Buffer.alloc(8)
  buf.writeBigInt64BE(BigInt(counter))
  const h = crypto.createHmac('sha1', b32(secret)).update(buf).digest()
  const o = h[19] & 15
  return String((h.readUInt32BE(o) & 0x7fffffff) % 1000000).padStart(6, '0')
}

let lastCounter = 0
export async function freshCode(secret) {
  let c = Math.floor(Date.now() / 30000)
  while (c <= lastCounter) {
    await new Promise((r) => setTimeout(r, 1000))
    c = Math.floor(Date.now() / 30000)
  }
  lastCounter = c
  return totp(secret, c)
}

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

export function q(params) {
  return '?' + new URLSearchParams(Object.entries(params).filter(([, v]) => v !== undefined && v !== null).map(([k, v]) => [k, String(v)])).toString()
}
