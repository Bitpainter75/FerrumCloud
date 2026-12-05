import { describe, expect, it, vi } from 'vitest'
import { appBadgeCount, appBadgeSupported, applyAppBadge, clearAppBadge } from './appbadge.js'

describe('appBadgeCount', () => {
  it('counts unread mails', () => {
    expect(appBadgeCount({ enabled: true, mailOn: true, mail: { unseen: 5 } })).toBe(5)
  })
  it('is zero when switched off, without mail or unknown', () => {
    expect(appBadgeCount({ enabled: false, mailOn: true, mail: { unseen: 5 } })).toBe(0)
    expect(appBadgeCount({ enabled: true, mailOn: false, mail: { unseen: 5 } })).toBe(0)
    expect(appBadgeCount({ enabled: true, mailOn: true, mail: null })).toBe(0)
    expect(appBadgeCount({ enabled: true, mailOn: true, mail: { unseen: -2 } })).toBe(0)
    expect(appBadgeCount({ enabled: true, mailOn: true, mail: {} })).toBe(0)
  })
})

describe('applyAppBadge', () => {
  it('does nothing without support', () => {
    expect(appBadgeSupported({})).toBe(false)
    expect(() => applyAppBadge(3, {})).not.toThrow()
    expect(() => applyAppBadge(3, null)).not.toThrow()
  })
  it('sets and clears', () => {
    const nav = { setAppBadge: vi.fn(() => Promise.resolve()), clearAppBadge: vi.fn(() => Promise.resolve()) }
    clearAppBadge(nav)
    expect(nav.clearAppBadge).toHaveBeenCalledTimes(1)
    applyAppBadge(3, nav)
    expect(nav.setAppBadge).toHaveBeenCalledTimes(1)
    expect(nav.setAppBadge).toHaveBeenCalledWith(3)
    applyAppBadge(0, nav)
    expect(nav.clearAppBadge).toHaveBeenCalledTimes(2)
  })
  it('never throws when the browser refuses', () => {
    const nav = {
      setAppBadge: vi.fn(() => {
        throw new Error('denied')
      }),
    }
    clearAppBadge(nav)
    expect(() => applyAppBadge(7, nav)).not.toThrow()
    const rejecting = { setAppBadge: vi.fn(() => Promise.reject(new Error('denied'))) }
    clearAppBadge(rejecting)
    expect(() => applyAppBadge(8, rejecting)).not.toThrow()
  })
})
