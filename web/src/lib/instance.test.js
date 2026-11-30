import { describe, it, expect } from 'vitest'
import { instance, applyInstance, loadInstance, publicOrigin, logoUrl } from './instance.svelte.js'
import { uploadLogo } from './adminsettings.js'
import { allowedExpiry, shareLink } from './shares.js'

describe('instance', () => {
  it('takes the public address for links that are passed on', async () => {
    applyInstance({ publicUrl: '' })
    expect(publicOrigin()).toBe(typeof location === 'undefined' ? '' : location.origin)
    applyInstance({ publicUrl: 'https://nix.example.de', name: 'Zuhause' })
    expect(publicOrigin()).toBe('https://nix.example.de')
    expect(shareLink('abcdefgh1234')).toBe('https://nix.example.de/s/abcdefgh1234')
    expect(instance.name).toBe('Zuhause')
    applyInstance({ publicUrl: '', name: 'FerrumCloud' })
  })

  it('keeps defaults when the server does not answer', async () => {
    await loadInstance(async () => {
      throw new Error('offline')
    })
    expect(instance.defaultTheme).toBe('dark')
  })
})

describe('logo', () => {
  it('builds the address with the version, else the FerrumCloud logo', () => {
    applyInstance({ logo: '' })
    expect(logoUrl()).toBe('/icon.svg')
    expect(logoUrl('', '/icon-192.png')).toBe('/icon-192.png')
    applyInstance({ logo: 'abc123' })
    expect(logoUrl()).toBe('/api/instance/logo?v=abc123')
    applyInstance({ logo: '' })
  })

  it('refuses files above the limit before sending them', async () => {
    let called = false
    const fake = async () => {
      called = true
      return new Response('{}')
    }
    await expect(uploadLogo({ size: 2 << 20 }, fake)).rejects.toMatchObject({ code: 'logo_too_large' })
    expect(called).toBe(false)
  })

  it('sends the file as body with the CSRF header', async () => {
    let seen
    const fake = async (url, init) => {
      seen = { url, init }
      return new Response(JSON.stringify({ logo: 'v1' }), { status: 200 })
    }
    expect(await uploadLogo({ size: 10 }, fake)).toBe('v1')
    expect(seen.url).toBe('/api/admin/settings/logo')
    expect(seen.init.method).toBe('PUT')
    expect(seen.init.headers['X-FerrumNix']).toBe('1')
  })
})

describe('allowedExpiry', () => {
  it('limits presets to the longest validity', () => {
    expect(allowedExpiry(0)).toEqual([1, 7, 30, 0])
    expect(allowedExpiry(7)).toEqual([1, 7])
    expect(allowedExpiry(14)).toEqual([1, 7, 14])
    expect(allowedExpiry(3)).toEqual([1, 3])
  })
})
