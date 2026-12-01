import { describe, it, expect, vi, beforeEach } from 'vitest'

const nav = vi.hoisted(() => [])
vi.mock('./router.svelte.js', () => ({ navigate: (p) => nav.push(p) }))

import { openConvert, openTags, musicTask } from './musicactions.svelte.js'

const lyr = { source: 'lyrion', server: 1, trackId: '5' }
const loc = { area: 2, path: 'A/1.mp3' }

beforeEach(() => {
  nav.length = 0
  musicTask.tags = null
  musicTask.convert = null
})

describe('openConvert and openTags', () => {
  it('ignore selections without tracks of the storage', () => {
    openConvert({ items: [lyr] })
    openTags({ tracks: [lyr, null] })
    openConvert({ items: [] })
    openConvert({})
    openTags({})
    expect(nav).toEqual([])
    expect(musicTask.convert).toBe(null)
    expect(musicTask.tags).toBe(null)
  })

  it('keep only local tracks of a mixed selection', () => {
    openConvert({ items: [lyr, loc] })
    openTags({ tracks: [loc, lyr] })
    expect(nav).toEqual(['/music?tab=convert', '/music?tab=tags'])
    expect(musicTask.convert.items).toEqual([loc])
    expect(musicTask.tags.items).toEqual([loc])
  })

  it('open an album of the storage by its place', () => {
    openConvert({ area: 2, dir: 'A' })
    expect(nav).toEqual(['/music?tab=convert&area=2&dir=A'])
  })
})
