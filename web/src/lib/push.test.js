import { describe, it, expect } from 'vitest'
import { urlBase64ToUint8Array, toBase64Url, support, bellOffer } from './push.js'

describe('push helpers', () => {
  it('converts base64url keys in both directions', () => {
    const bytes = new Uint8Array([4, 255, 0, 62, 63, 250, 251])
    const s = toBase64Url(bytes.buffer)
    expect(s).not.toMatch(/[+/=]/)
    expect(Array.from(urlBase64ToUint8Array(s))).toEqual(Array.from(bytes))
  })

  it('decodes a real VAPID key of 65 bytes', () => {
    const key = 'BP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27mlmlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A8'
    const raw = urlBase64ToUint8Array(key)
    expect(raw.length).toBe(65)
    expect(raw[0]).toBe(4)
  })

  it('tells what the device supports', () => {
    expect(support({ isSecureContext: false })).toBe('insecure')
    expect(support({ isSecureContext: true, navigator: {} })).toBe('unsupported')
    const env = (permission) => ({
      isSecureContext: true,
      navigator: { serviceWorker: {} },
      PushManager: function () {},
      Notification: { permission },
    })
    expect(support(env('denied'))).toBe('denied')
    expect(support(env('default'))).toBe('ready')
    expect(support(env('granted'))).toBe('ready')
  })
})

describe('bellOffer', () => {
  it('offers push only when possible and not yet on', () => {
    expect(bellOffer('ready', false, false)).toBe('offer')
    expect(bellOffer('ready', true, false)).toBe(null)
    expect(bellOffer('denied', false, false)).toBe('denied')
    expect(bellOffer('insecure', false, false)).toBe('insecure')
    expect(bellOffer('unsupported', false, false)).toBe('unsupported')
    expect(bellOffer('ready', false, true)).toBe(null)
    expect(bellOffer('denied', false, true)).toBe(null)
  })
})
