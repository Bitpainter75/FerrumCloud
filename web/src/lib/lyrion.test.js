import { describe, it, expect, beforeEach } from 'vitest'
import {
  trackFromLyrion,
  codecOf,
  bitrateOf,
  lyrionCoverUrl,
  isLyrionCoverId,
  lyrionStreamUrl,
  repeatFromLyrion,
  repeatToLyrion,
  loadTarget,
  saveTarget,
  estimatePosition,
  getLyrionAlbums,
} from './lyrion.js'
import { trackKey, queueItemOf, streamUrl, trackCoverUrl, groupQueue, mediaArtwork } from './music.js'
import { player, clearQueue, enqueue, stateBody, infoOf, rememberTracks, currentTrack, setRemoteControl, togglePlay, next, seek, setVolume, cycleRepeat } from './player.svelte.js'

function memStorage() {
  const m = {}
  return { getItem: (k) => (k in m ? m[k] : null), setItem: (k, v) => (m[k] = String(v)), removeItem: (k) => delete m[k] }
}

describe('lyrion helpers', () => {
  it('maps tracks from the server', () => {
    const t = trackFromLyrion('2', { id: 11, title: 'Highway Star', artist: 'Deep Purple', album: 'Machine Head', albumId: '1', trackNum: 1, duration: 365.2, type: 'flc', bitrate: '1411kbps VBR', sampleRate: 44100, coverId: 'abc' })
    expect(t).toMatchObject({ source: 'lyrion', server: 2, trackId: '11', codec: 'flac', bitrate: 1411000, track: 1, coverId: 'abc' })
    expect(codecOf('MP3')).toBe('mp3')
    expect(bitrateOf(320000)).toBe(320000)
    expect(bitrateOf('')).toBe(0)
  })

  it('builds urls', () => {
    expect(lyrionStreamUrl(1, '11')).toBe('/api/m/lyrion/servers/1/stream/11')
    expect(lyrionCoverUrl(1, 'c5', 300)).toBe('/api/m/lyrion/servers/1/cover/c5?size=256')
    // Ungültige Kennungen: keine Adresse (sonst 404 vom Server).
    for (const bad of ['a b', '-', '-12345', '0', '00', ' ', null, undefined, 'x'.repeat(65), 'a/b', 'a.jpg']) expect(lyrionCoverUrl(1, bad, 256)).toBe('')
    expect(lyrionCoverUrl(0, 'c5', 256)).toBe('')
    expect(isLyrionCoverId('5f3a9c21')).toBe(true)
    expect(isLyrionCoverId('-5')).toBe(false)
    expect(lyrionCoverUrl(1, '', 300)).toBe('')
  })

  it('maps repeat modes', () => {
    expect([0, 1, 2].map(repeatFromLyrion)).toEqual(['off', 'one', 'all'])
    expect(['off', 'one', 'all'].map(repeatToLyrion)).toEqual([0, 1, 2])
  })

  it('remembers the chosen device', () => {
    const s = memStorage()
    expect(loadTarget(s)).toBe(null)
    saveTarget({ server: 2, playerId: 'aa:bb', name: 'Küche' }, s)
    expect(loadTarget(s)).toEqual({ server: 2, playerId: 'aa:bb', name: 'Küche' })
    saveTarget(null, s)
    expect(loadTarget(s)).toBe(null)
    s.setItem('fnx-lyrion-target', '{"server":0}')
    expect(loadTarget(s)).toBe(null)
  })

  it('estimates the position between polls', () => {
    expect(estimatePosition({ mode: 'play', time: 10, duration: 12 }, 1500)).toBe(11.5)
    expect(estimatePosition({ mode: 'play', time: 10, duration: 12 }, 5000)).toBe(12)
    expect(estimatePosition({ mode: 'pause', time: 10, duration: 12 }, 5000)).toBe(10)
  })

  it('passes album filters', async () => {
    let url = ''
    const orig = globalThis.fetch
    globalThis.fetch = async (u) => {
      url = u
      return { ok: true, status: 200, headers: { get: () => null }, text: async () => '{"total":0,"items":[]}' }
    }
    try {
      await getLyrionAlbums(3, { q: 'x', sort: 'year', desc: true, fav: true, artist: '7' })
    } finally {
      globalThis.fetch = orig
    }
    expect(url).toBe('/api/m/lyrion/servers/3/albums?q=x&sort=year&desc=1&fav=1&artist=7&limit=200')
  })
})

describe('mixed queue', () => {
  beforeEach(() => clearQueue())

  const lyr = (id) => trackFromLyrion(1, { id, title: 'T' + id, album: 'Alb', albumId: '9', coverId: 'c' + id })

  it('keys, streams and covers both kinds', () => {
    const a = lyr(5)
    expect(trackKey(a)).toBe('lyrion:1:5')
    expect(trackKey({ area: 1, path: 'x.mp3' })).toBe('1:x.mp3')
    expect(queueItemOf(a)).toEqual({ source: 'lyrion', server: 1, trackId: '5', enabled: true })
    expect(streamUrl(a)).toBe('/api/m/lyrion/servers/1/stream/5')
    expect(trackCoverUrl(a, 128)).toBe('/api/m/lyrion/servers/1/cover/c5?size=128')
    // Ohne gültige Kennung: kein Cover, auch nicht in der Media Session.
    const bare = { ...a, coverId: '-' }
    expect(trackCoverUrl(bare, 256)).toBe('')
    expect(mediaArtwork(bare, 'https://x')).toEqual([])
    expect(mediaArtwork({ ...a, coverId: '' }, 'https://x')).toEqual([])
    expect(mediaArtwork(a, 'https://x').map((i) => i.src)).toEqual([
      'https://x/api/m/lyrion/servers/1/cover/c5?size=128',
      'https://x/api/m/lyrion/servers/1/cover/c5?size=256',
      'https://x/api/m/lyrion/servers/1/cover/c5?size=512',
    ])
    expect(trackCoverUrl({ area: 2, path: 'A/x.mp3' }, 128)).toContain('/api/m/music/cover?area=2&dir=A')
  })

  it('keeps lyrion tracks out of the saved state', () => {
    enqueue([{ area: 1, path: 'A/1.mp3' }, lyr(5), lyr(6), { area: 1, path: 'A/2.mp3' }])
    expect(player.queue.length).toBe(4)
    expect(infoOf(player.queue[1]).title).toBe('T5')
    player.index = 2
    const body = stateBody()
    expect(body.queue).toEqual([
      { area: 1, path: 'A/1.mp3', enabled: true },
      { area: 1, path: 'A/2.mp3', enabled: true },
    ])
    expect(body.index).toBe(0)
    player.index = 3
    expect(stateBody().index).toBe(1)
  })

  it('groups lyrion tracks by album', () => {
    rememberTracks([lyr(5), lyr(6)])
    enqueue([lyr(5), lyr(6), { area: 1, path: 'A/1.mp3' }])
    const groups = groupQueue(player.queue, infoOf)
    expect(groups.length).toBe(2)
    expect(groups[0].items).toEqual([0, 1])
    expect(groups[0].cover.coverId).toBe('c5')
  })

  it('unknown lyrion items show their number', () => {
    expect(infoOf({ source: 'lyrion', server: 1, trackId: '77' }).title).toBe('#77')
  })
})

describe('remote control hook', () => {
  it('sends controls to the device while one is chosen', () => {
    const calls = []
    const ctl = {}
    for (const k of ['togglePlay', 'stop', 'next', 'previous', 'seek', 'setVolume', 'toggleMute', 'toggleShuffle', 'cycleRepeat', 'release']) ctl[k] = (...a) => calls.push([k, ...a])
    player.remote = { server: 1, playerId: 'p', name: 'Küche' }
    player.remoteTrack = { source: 'lyrion', server: 1, trackId: '3', title: 'Remote' }
    setRemoteControl(ctl)
    try {
      expect(currentTrack().title).toBe('Remote')
      togglePlay()
      next()
      seek(30)
      setVolume(0.5)
      cycleRepeat()
      expect(calls).toEqual([['togglePlay'], ['next'], ['seek', 30], ['setVolume', 0.5], ['cycleRepeat']])
    } finally {
      setRemoteControl(null)
      player.remote = null
      player.remoteTrack = null
    }
  })
})

describe('mirror notification', async () => {
  const { notificationText } = await import('./docs.js')
  const tr = (k, p) => k + (p ? JSON.stringify(p) : '')
  it('describes the result', () => {
    expect(notificationText({ kind: 'lyrion_mirror', title: 'WZ', body: '3|1|0|done' }, tr)).toEqual({
      title: 'notify.lyrionMirrorTitle{"name":"WZ"}',
      body: 'lyrion.mirrorResult{"copied":3,"removed":1,"failed":0}',
    })
    expect(notificationText({ kind: 'lyrion_mirror', title: 'WZ', body: '0|0|0|cancelled' }, tr).title).toBe('notify.lyrionMirrorCancelled{"name":"WZ"}')
    expect(notificationText({ kind: 'lyrion_mirror', title: 'WZ', body: '0|0|0|failed|lyrion_connect_failed' }, tr).title).toBe('notify.lyrionMirrorFailed{"name":"WZ"}')
  })
})
