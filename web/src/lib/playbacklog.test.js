import { describe, it, expect, afterEach } from 'vitest'
import {
  browserFamily,
  bufferedAhead,
  modeOfUrl,
  extOnly,
  buildPlaybackEvent,
  reportPlayback,
  flushPlaybackLog,
  setPlaybackSender,
  resetPlaybackLog,
} from './playbacklog.js'

const ranges = (list) => ({ length: list.length, start: (i) => list[i][0], end: (i) => list[i][1] })

describe('playback diagnostics', () => {
  afterEach(() => {
    resetPlaybackLog()
    setPlaybackSender(null)
  })

  it('recognises browser families without keeping the user agent', () => {
    expect(browserFamily('Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0')).toBe('firefox')
    expect(browserFamily('Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36 Chrome/131.0 Safari/537.36')).toBe('chrome')
    expect(browserFamily('Mozilla/5.0 AppleWebKit/537.36 Chrome/131.0 Safari/537.36 Edg/131.0')).toBe('edge')
    expect(browserFamily('Mozilla/5.0 (iPhone; CPU iPhone OS 18_0) AppleWebKit/605.1.15 Version/18.0 Mobile/15E148 Safari/604.1')).toBe('safari')
    expect(browserFamily('Mozilla/5.0 (Linux; Android 14) SamsungBrowser/26.0 Chrome/122.0 Mobile Safari/537.36')).toBe('samsung')
    expect(browserFamily('Chrome/131.0', { brave: true })).toBe('brave')
    expect(browserFamily('')).toBe('other')
  })

  it('measures the buffer ahead of the position', () => {
    expect(bufferedAhead(ranges([[0, 10], [20, 30]]), 4)).toBe(6)
    expect(bufferedAhead(ranges([[0, 10], [20, 30]]), 15)).toBe(0)
    expect(bufferedAhead([[5, 8]], 6)).toBe(2)
    expect(bufferedAhead(null, 3)).toBe(0)
  })

  it('reads only mode and extension', () => {
    expect(modeOfUrl('/api/m/music/stream?area=1&path=a.wma&format=opus')).toBe('opus')
    expect(modeOfUrl('http://x/api/m/music/stream?area=1&path=a.flac')).toBe('direct')
    expect(modeOfUrl('/api/m/music/stream?format=evil')).toBe('direct')
    expect(extOnly('Musik/Künstler/01 Lied.FLAC')).toBe('flac')
    expect(extOnly('ohne')).toBe('')
    expect(extOnly('x.verylongext')).toBe('')
  })

  it('builds events without paths, titles or addresses', () => {
    const el = {
      currentTime: 12.345,
      duration: 240.04,
      src: 'http://h/api/m/music/stream?area=3&path=Privat%2FGeheim%2Flied.wma&format=mp3',
      error: { code: 2 },
      networkState: 2,
      readyState: 1,
      buffered: ranges([[0, 13]]),
    }
    const item = { area: 3, path: 'Privat/Geheim/lied.wma', name: 'lied.wma', title: 'Geheimes Lied', artist: 'Jemand', duration: 241 }
    const ev = buildPlaybackEvent('error', { item, el, attempt: 2, reason: 'error', env: { browser: 'firefox', hidden: true, sw: true, online: true } })
    expect(ev).toEqual({
      kind: 'error',
      source: 'files',
      mode: 'mp3',
      ext: 'wma',
      pos: 12.3,
      dur: 240,
      attempt: 2,
      code: 2,
      net: 2,
      ready: 1,
      stallMs: 0,
      ahead: 0.7,
      reason: 'error',
      browser: 'firefox',
      hidden: true,
      sw: true,
      online: true,
    })
    const text = JSON.stringify(ev)
    for (const bad of ['Privat', 'Geheim', 'lied', 'Jemand', 'area', 'http']) expect(text).not.toContain(bad)
    // Lyrion: ohne Endung, immer direkt; unbekannte Werte werden ersetzt.
    const ly = buildPlaybackEvent('nope', { item: { source: 'lyrion', server: 's', trackId: '9' }, el: { currentTime: NaN, duration: Infinity }, reason: 'x', env: { browser: 'netscape' } })
    expect(ly).toMatchObject({ kind: 'error', source: 'lyrion', mode: 'direct', ext: '', pos: 0, dur: 0, reason: '', browser: 'other' })
  })

  it('batches reports, limits them per minute and never throws', () => {
    const sent = []
    setPlaybackSender((events) => sent.push(events))
    const ev = buildPlaybackEvent('stall', { stallMs: 900 })
    let ok = 0
    for (let i = 0; i < 70; i++) if (reportPlayback(ev, 1000)) ok++
    expect(ok).toBe(60)
    flushPlaybackLog()
    expect(sent.reduce((n, b) => n + b.length, 0)).toBe(60)
    expect(sent.every((b) => b.length <= 20)).toBe(true)
    // Nach einer Minute wieder frei.
    expect(reportPlayback(ev, 1000 + 61000)).toBe(true)
    setPlaybackSender(() => {
      throw new Error('kaputt')
    })
    expect(() => flushPlaybackLog()).not.toThrow()
  })
})
