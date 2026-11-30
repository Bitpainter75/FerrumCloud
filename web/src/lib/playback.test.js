import { describe, it, expect, vi, beforeAll, beforeEach, afterEach } from 'vitest'
import { endedEarly, onEndedAction, onErrorAction, MAX_RETRIES } from './playback.js'

describe('playback rules', () => {
  it('treats the end of a direct file at its own duration as the real end', () => {
    // Tags sagen 240 s, der Browser kennt die Datei und endet an ihrer Länge: echtes Ende.
    expect(endedEarly({ position: 200, elementDuration: 200.5, trackDuration: 240 })).toBe(false)
    expect(endedEarly({ position: 238, elementDuration: 240, trackDuration: 240 })).toBe(false)
    expect(endedEarly({ position: 100, elementDuration: 240, trackDuration: 240 })).toBe(true)
    expect(endedEarly({ position: 100, elementDuration: 240, trackDuration: 0 })).toBe(false)
  })

  it('detects a cut live stream only from the tag duration', () => {
    expect(endedEarly({ position: 100, elementDuration: 100, trackDuration: 240, live: true })).toBe(true)
    expect(endedEarly({ position: 100, elementDuration: Infinity, trackDuration: 240 })).toBe(true)
    expect(endedEarly({ position: 237, elementDuration: 237, trackDuration: 240, live: true })).toBe(false)
  })

  it('accepts an end that repeats at the same place', () => {
    const base = { position: 100, elementDuration: 100, trackDuration: 240, live: true }
    expect(onEndedAction(base)).toBe('retry')
    expect(onEndedAction({ ...base, attempts: 1, lastStop: 101 })).toBe('end')
    expect(onEndedAction({ ...base, attempts: 1, lastStop: 50 })).toBe('retry')
    expect(onEndedAction({ ...base, attempts: MAX_RETRIES })).toBe('end')
  })

  it('never skips a track that already played', () => {
    expect(onErrorAction({ code: 2, played: true })).toBe('retry')
    expect(onErrorAction({ code: 3, played: true })).toBe('retry')
    expect(onErrorAction({ code: 2, played: true, attempts: MAX_RETRIES })).toBe('stop')
    expect(onErrorAction({ code: 4, played: false })).toBe('skip')
    expect(onErrorAction({ code: 2, played: false })).toBe('retry')
    expect(onErrorAction({ code: 2, played: false, attempts: MAX_RETRIES })).toBe('stop')
    expect(onErrorAction({ code: 1, played: true })).toBe('ignore')
  })
})

// Ersatz für das Audio-Element: nur was der Player nutzt.
class FakeAudio {
  constructor() {
    this.listeners = {}
    this.attrSrc = null
    this.currentTime = 0
    this.duration = NaN
    this.paused = true
    this.ended = false
    this.error = null
    this.readyState = 0
    this.networkState = 0
    this.volume = 1
    this.muted = false
    this.playbackRate = 1
    this.loads = 0
    FakeAudio.all.push(this)
  }
  get src() {
    return this.attrSrc || ''
  }
  set src(v) {
    this.attrSrc = String(v)
    this.srcSets = (this.srcSets || 0) + 1
    this.currentTime = 0
    this.ended = false
    this.error = null
    this.readyState = 0
  }
  getAttribute(n) {
    return n === 'src' ? this.attrSrc : null
  }
  removeAttribute(n) {
    if (n === 'src') this.attrSrc = null
  }
  load() {
    this.loads++
  }
  canPlayType() {
    return 'maybe'
  }
  play() {
    this.paused = false
    this.ended = false
    this.emit('play')
    return Promise.resolve()
  }
  pause() {
    if (this.paused) return
    this.paused = true
    this.emit('pause')
  }
  addEventListener(t, fn) {
    ;(this.listeners[t] ||= []).push(fn)
  }
  removeEventListener(t, fn) {
    this.listeners[t] = (this.listeners[t] || []).filter((f) => f !== fn)
  }
  emit(t) {
    for (const fn of [...(this.listeners[t] || [])]) fn()
  }
  // Hilfen für die Tests
  playTo(sec, duration = this.duration) {
    this.duration = duration
    this.readyState = 4
    this.currentTime = sec
    this.emit('playing')
    this.emit('timeupdate')
  }
  endAt(sec) {
    this.currentTime = sec
    this.paused = true
    this.ended = true
    this.emit('ended')
  }
  fail(code) {
    this.error = { code }
    this.emit('error')
  }
}
FakeAudio.all = []

describe('player recovery', () => {
  let P
  beforeAll(async () => {
    vi.stubGlobal('Audio', FakeAudio)
    P = await import('./player.svelte.js')
  })
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  const active = () => FakeAudio.all.find((a) => a.attrSrc && !a.paused) || FakeAudio.all[0]
  const byPath = (p) => FakeAudio.all.find((a) => a.attrSrc && a.attrSrc.includes(encodeURIComponent(p)))

  function start(list) {
    const tracks = list.map((t) => ({ area: 1, name: t.path, title: t.path, artist: '', album: '', ...t }))
    P.playList(tracks, 0)
    return tracks
  }

  it('reloads a direct track at the same place after a network error', () => {
    start([
      { path: 'a.mp3', duration: 240, playable: 'direct' },
      { path: 'b.mp3', duration: 200, playable: 'direct' },
    ])
    const a = byPath('a.mp3')
    a.playTo(120, 240)
    a.fail(2)
    expect(P.player.index).toBe(0)
    vi.advanceTimersByTime(1000)
    expect(P.player.index).toBe(0)
    expect(a.attrSrc).toContain('a.mp3')
    // Sprung an die gemerkte Stelle, sobald die Angaben geladen sind
    a.emit('loadedmetadata')
    expect(a.currentTime).toBe(120)
  })

  it('skips a track that cannot be loaded at all', () => {
    start([
      { path: 'missing.mp3', duration: 240, playable: 'direct' },
      { path: 'b.mp3', duration: 200, playable: 'direct' },
    ])
    byPath('missing.mp3').fail(4)
    expect(P.player.index).toBe(1)
  })

  it('halts instead of skipping when reloading keeps failing', () => {
    start([
      { path: 'a.mp3', duration: 240, playable: 'direct' },
      { path: 'b.mp3', duration: 200, playable: 'direct' },
    ])
    const a = byPath('a.mp3')
    a.playTo(60, 240)
    for (let i = 0; i < MAX_RETRIES; i++) {
      a.fail(2)
      vi.advanceTimersByTime(20000)
      expect(P.player.index).toBe(0)
      a.currentTime = 60
    }
    a.fail(2)
    expect(P.player.index).toBe(0)
    expect(P.player.playing).toBe(false)
    expect(P.player.error).toBe('play_failed')
    expect(P.player.position).toBe(60)
  })

  it('reloads a cut live stream instead of starting the next track', () => {
    start([
      { path: 'a.wma', duration: 240, playable: 'transcode' },
      { path: 'b.wma', duration: 200, playable: 'transcode' },
    ])
    const a = byPath('a.wma')
    a.playTo(100, Infinity)
    a.endAt(100)
    expect(P.player.index).toBe(0)
    vi.advanceTimersByTime(1000)
    expect(P.player.index).toBe(0)
    expect(a.attrSrc).toContain('a.wma')
    // Endet er wieder an derselben Stelle, ist das sein Ende.
    a.play()
    a.playTo(100, 100)
    a.endAt(100.5)
    expect(P.player.index).toBe(1)
  })

  it('moves on at the real end and hands over to the preloaded element', () => {
    start([
      { path: 'a.mp3', duration: 240, playable: 'direct' },
      { path: 'b.mp3', duration: 200, playable: 'direct' },
    ])
    const a = byPath('a.mp3')
    a.playTo(230, 240)
    const b = byPath('b.mp3')
    expect(b).toBeTruthy()
    expect(b).not.toBe(a)
    b.readyState = 4
    a.endAt(240)
    expect(P.player.index).toBe(1)
    expect(b.paused).toBe(false)
    expect(a.attrSrc).toBe(null)
  })

  it('ignores errors of the preloaded element', () => {
    start([
      { path: 'a.mp3', duration: 240, playable: 'direct' },
      { path: 'b.mp3', duration: 200, playable: 'direct' },
    ])
    const a = byPath('a.mp3')
    a.playTo(230, 240)
    byPath('b.mp3').fail(2)
    vi.advanceTimersByTime(20000)
    expect(P.player.index).toBe(0)
    expect(P.player.error).toBe('')
    // Am Ende wird der nächste Titel dann frisch geladen.
    a.endAt(240)
    expect(P.player.index).toBe(1)
  })

  it('pausing while a reload is pending cancels it', () => {
    start([
      { path: 'a.mp3', duration: 240, playable: 'direct' },
      { path: 'b.mp3', duration: 200, playable: 'direct' },
    ])
    const a = byPath('a.mp3')
    a.playTo(50, 240)
    a.fail(2)
    const setsBefore = a.srcSets
    P.togglePlay()
    expect(P.player.playing).toBe(false)
    vi.advanceTimersByTime(20000)
    expect(a.srcSets).toBe(setsBefore)
    expect(P.player.index).toBe(0)
  })
})
