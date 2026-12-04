import { describe, it, expect } from 'vitest'
import { artistPath, lyrionArtistPath, artistNameOf, artistLink, findArtistByName, albumPathOf, followLink } from './artistlink.js'

describe('artistPath', () => {
  it('builds the address of the artist filter', () => {
    expect(artistPath('AC/DC & Friends')).toBe('/music?tab=albums&artist=AC%2FDC+%26+Friends')
    expect(new URLSearchParams(artistPath(' Björk ').split('?')[1]).get('artist')).toBe('Björk')
  })
  it('is empty without a name', () => {
    expect(artistPath('')).toBe('')
    expect(artistPath('   ')).toBe('')
    expect(artistPath(null)).toBe('')
  })
})

describe('lyrionArtistPath', () => {
  it('prefers the number', () => {
    expect(lyrionArtistPath(3, { id: '42', name: 'X' })).toBe('/music?lyrion=3&artist=42')
  })
  it('falls back to the name', () => {
    expect(lyrionArtistPath('3', { name: 'A feat. B' })).toBe('/music?lyrion=3&aname=A+feat.+B')
  })
  it('needs a server and an artist', () => {
    expect(lyrionArtistPath(0, { id: '1' })).toBe('')
    expect(lyrionArtistPath(2, {})).toBe('')
  })
})

describe('artistNameOf', () => {
  const sampler = { artist: 'Nena', albumArtist: 'Various Artists' }
  it('takes the track artist for tracks', () => {
    expect(artistNameOf(sampler)).toBe('Nena')
    expect(artistNameOf({ albumArtist: 'Queen' })).toBe('Queen')
  })
  it('takes the album artist for albums', () => {
    expect(artistNameOf(sampler, 'album')).toBe('Various Artists')
    expect(artistNameOf({ artist: 'Queen' }, 'album')).toBe('Queen')
  })
  it('is empty without names', () => {
    expect(artistNameOf(null)).toBe('')
    expect(artistNameOf({ artist: ' ' })).toBe('')
  })
})

describe('artistLink', () => {
  it('links tracks from the storage to the music page', () => {
    expect(artistLink({ area: 1, path: 'a/b.mp3', artist: 'Nena', albumArtist: 'Various Artists' })).toEqual({ name: 'Nena', href: '/music?tab=albums&artist=Nena' })
    expect(artistLink({ artist: 'Various Artists' }, 'album').href).toBe('/music?tab=albums&artist=Various+Artists')
  })
  it('links Lyrion albums by number and tracks by name', () => {
    expect(artistLink({ source: 'lyrion', server: 2, artist: 'Queen', artistId: '7' }, 'album').href).toBe('/music?lyrion=2&artist=7')
    expect(artistLink({ source: 'lyrion', server: 2, trackId: '9', artist: 'Queen' }).href).toBe('/music?lyrion=2&aname=Queen')
  })
  it('does not use a number that belongs to another name', () => {
    const it2 = { source: 'lyrion', server: 2, artist: 'Freddie', albumArtist: 'Queen', artistId: '7', artistIdOf: 'Queen' }
    expect(artistLink(it2).href).toBe('/music?lyrion=2&aname=Freddie')
    expect(artistLink(it2, 'album').href).toBe('/music?lyrion=2&artist=7')
  })
  it('has no address without a name', () => {
    expect(artistLink({ area: 1, path: 'x.mp3', artist: '' })).toEqual({ name: '', href: '' })
    expect(artistLink(null)).toEqual({ name: '', href: '' })
  })
})

describe('findArtistByName', () => {
  const list = [
    { id: '1', name: 'abba' },
    { id: '2', name: 'ABBA' },
    { id: '3', name: 'Björk' },
  ]
  it('prefers the same spelling', () => {
    expect(findArtistByName(list, 'ABBA').id).toBe('2')
    expect(findArtistByName(list, 'abba').id).toBe('1')
  })
  it('ignores case otherwise', () => {
    expect(findArtistByName(list, ' BJÖRK ').id).toBe('3')
  })
  it('only takes exact names', () => {
    expect(findArtistByName(list, 'Björk feat. X')).toBeNull()
    expect(findArtistByName(list, '')).toBeNull()
    expect(findArtistByName(null, 'abba')).toBeNull()
  })
})

describe('albumPathOf', () => {
  it('opens the folder of a storage track', () => {
    expect(albumPathOf({ area: 4, path: 'Musik/Album/CD2/01.mp3' })).toBe('/music?area=4&dir=Musik%2FAlbum')
  })
  it('opens a Lyrion album', () => {
    expect(albumPathOf({ source: 'lyrion', server: 2, albumId: '15' })).toBe('/music?lyrion=2&lalbum=15')
    expect(albumPathOf({ source: 'lyrion', server: 2 })).toBe('')
  })
})

describe('followLink', () => {
  it('leaves modified and middle clicks to the browser', () => {
    expect(followLink({ button: 0 })).toBe(true)
    expect(followLink({ button: 1 })).toBe(false)
    expect(followLink({ button: 0, ctrlKey: true })).toBe(false)
    expect(followLink({ button: 0, metaKey: true })).toBe(false)
    expect(followLink({ button: 0, defaultPrevented: true })).toBe(false)
  })
})
