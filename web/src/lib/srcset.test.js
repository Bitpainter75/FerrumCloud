import { describe, it, expect } from 'vitest'
import { srcsetOf, sizesOf, edgeMax, imageEdges } from './srcset.js'
import { thumbSrcset } from './files.js'
import { coverSrcset } from './music.js'
import { bookTileSizes, bookTileWidth } from './books.js'

describe('srcsetOf', () => {
  it('lists edges with width descriptors', () => {
    expect(srcsetOf((e) => `/x?size=${e}`)).toBe('/x?size=256 282w, /x?size=512 563w, /x?size=1024 1126w')
  })
  it('honours min, max and aspect', () => {
    expect(srcsetOf((e) => `u${e}`, { min: 128, max: 512 })).toBe('u128 141w, u256 282w, u512 563w')
    expect(srcsetOf((e) => `u${e}`, { aspect: 0.71 })).toBe('u256 200w, u512 400w, u1024 800w')
    expect(srcsetOf((e) => `u${e}`, { aspect: 3 })).toBe('u256 282w, u512 563w, u1024 1126w')
  })
  it('only uses edges the server offers', () => {
    expect(imageEdges).toEqual([128, 256, 512, 1024])
    expect(srcsetOf((e) => `u${e}`, { min: 300, max: 600 })).toBe('u512 563w')
  })
})

describe('sizesOf and edgeMax', () => {
  it('puts auto first with a fallback', () => {
    expect(sizesOf('200px')).toBe('auto, 200px')
    expect(sizesOf('')).toBe('auto, 100vw')
  })
  it('caps offline at 512', () => {
    expect(edgeMax(true)).toBe(512)
    expect(edgeMax(false)).toBe(1024)
  })
})

describe('thumbSrcset and coverSrcset', () => {
  it('builds thumbnail sources with version', () => {
    const s = thumbSrcset(3, 'Ordner/a b.pdf', 42, { max: 512 })
    expect(s).toBe('/api/m/files/thumb?area=3&path=Ordner%2Fa+b.pdf&size=256&v=42 282w, /api/m/files/thumb?area=3&path=Ordner%2Fa+b.pdf&size=512&v=42 563w')
  })
  it('builds cover sources', () => {
    const s = coverSrcset(2, 'Album', { min: 128, max: 256 })
    expect(s).toBe('/api/m/music/cover?area=2&dir=Album&size=128 141w, /api/m/music/cover?area=2&dir=Album&size=256 282w')
  })
})

describe('bookTileWidth', () => {
  it('knows four sizes, medium is the former fixed width', () => {
    expect(Object.keys(bookTileSizes)).toEqual(['small', 'medium', 'large', 'xlarge'])
    expect(bookTileWidth('medium')).toBe(140)
    expect(bookTileWidth('quatsch')).toBe(140)
    expect(bookTileWidth('xlarge')).toBeGreaterThan(bookTileWidth('large'))
  })
})
