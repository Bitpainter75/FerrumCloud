import { describe, it, expect } from 'vitest'
import {
  formatTrackNo,
  sameNumber,
  yearOf,
  applyFollowUps,
  completeGenre,
  parseGenres,
  kixFileName,
  convFileExample,
  validKixPattern,
  convQuality,
  convertGroups,
  imageSource,
  selectClick,
  contextTargets,
  sameAlbumDir,
} from './musickix.js'
import { editorState } from './music.js'

describe('Tags wie in FerrumKix', () => {
  it('füllt Tracknummern nach der Titelzahl auf', () => {
    expect(formatTrackNo(7, 10)).toBe('07')
    expect(formatTrackNo(7, 9)).toBe('07')
    expect(formatTrackNo(7, 100)).toBe('007')
    expect(formatTrackNo('3', 0, false)).toBe('3')
    expect(formatTrackNo('', 10)).toBe('')
    expect(sameNumber('07', '7')).toBe(true)
    expect(sameNumber('', '')).toBe(true)
    expect(yearOf('1973-03-01')).toBe(1973)
  })

  it('lässt Album Artist und Album-Sortierung folgen', () => {
    const s = editorState({ tracks: [{ path: 'a/1.mp3', editable: true, artist: 'Band', albumArtist: '', date: '2001', albumSort: 'x' }] }, { pad: true })
    expect(applyFollowUps(s, { albumArtistFollows: true, albumSortFollows: true })).toBe(2)
    expect(s.album.albumArtist.value).toBe('Band')
    expect(s.album.albumSort.value).toBe('2001')
    // Ohne Jahr bleibt die Sortierung, bei gemischtem Artist der Album Artist.
    const m = editorState({ tracks: [{ path: 'a/1.mp3', artist: 'A', albumArtist: 'VA', albumSort: '12' }, { path: 'a/2.mp3', artist: 'B', albumArtist: 'VA', albumSort: '12' }] })
    expect(applyFollowUps(m, { albumArtistFollows: true, albumSortFollows: true })).toBe(0)
    expect(m.album.albumArtist.value).toBe('VA')
    expect(m.album.albumSort.value).toBe('12')
  })

  it('zeigt Nummern im Editor gleich aufgefüllt', () => {
    const tracks = Array.from({ length: 12 }, (_, i) => ({ path: `a/${i}.mp3`, editable: true, track: String(i + 1) }))
    const s = editorState({ tracks }, { pad: true })
    expect(s.tracks[2].fields.track.value).toBe('03')
    expect(s.tracks[2].fields.track.orig).toBe('03')
  })

  it('vervollständigt Genres aus den Vorgaben', () => {
    const g = ['Hörspiel', 'Hard Rock', 'Rock']
    expect(completeGenre('hö', g)).toBe('hörspiel')
    expect(completeGenre('Ha', g)).toBe('Hard Rock')
    expect(completeGenre('Rock', g)).toBe(null)
    expect(completeGenre('', g)).toBe(null)
    expect(parseGenres(' Rock \n\nrock\nJazz\r\n')).toEqual(['Rock', 'Jazz'])
  })

  it('setzt Dateinamen wie der Server', () => {
    const tags = { artist: 'AC/DC', title: 'Hells Bells', track: 1, album: 'Back: in Black', date: '1980' }
    expect(kixFileName('%artist% - %track% - %title%', tags, { total: 10 })).toBe('AC DC - 01 - Hells Bells')
    expect(kixFileName('%artist% - %track% - %title%', { title: 'Nur' })).toBe('Nur')
    expect(kixFileName('$num(%track%,2) %title%', tags, { pad: false })).toBe('1 Hells Bells')
    expect(convFileExample('%track% - %artist% - %title%', tags, '.mp3', { total: 10 })).toBe('01 - AC-DC - Hells Bells.mp3')
    expect(convFileExample('%albumartist%/%year% - %album%/%track% %title%', tags, '.ogg', { total: 100 })).toBe('AC-DC/1980 - Back: in Black/001 Hells Bells.ogg')
    expect(convFileExample('%track% - %artist% - %title%', { title: 'X', track: 2 }, '.mp3', { pad: false })).toBe('2 - X.mp3')
    expect(validKixPattern('%track% - %title%')).toBe(true)
    expect(validKixPattern('{nope}')).toBe(false)
    expect(validKixPattern('../%title%')).toBe(false)
  })
})

describe('Umwandeln wie in FerrumKix', () => {
  it('übersetzt Bitrate und VBR in Stufen', () => {
    expect(convQuality('mp3', 192, false)).toBe('cbr192')
    expect(convQuality('mp3', 320, true)).toBe('v0')
    expect(convQuality('mp3', 192, true)).toBe('v2')
    expect(convQuality('mp3', 128, true)).toBe('v4')
    expect(convQuality('flac', 128, false)).toBe('8')
    expect(convQuality('ogg', 256)).toBe('7')
    expect(convQuality('ogg', 192)).toBe('5')
    expect(convQuality('ogg', 128)).toBe('3')
    expect(convQuality('opus', 320)).toBe('256')
  })

  it('gruppiert nach Ordner in der Reihenfolge der Auswahl', () => {
    const g = convertGroups([
      { area: 1, path: 'A/1.mp3', album: 'Eins' },
      { area: 1, path: 'A/2.mp3' },
      { area: 1, path: 'B/1.mp3' },
      { area: 1, path: 'A/3.mp3' },
    ])
    expect(g.map((x) => [x.title, x.items.length])).toEqual([
      ['Eins', 2],
      ['B', 1],
      ['A', 1],
    ])
  })
})

describe('Cover ziehen und einfügen', () => {
  const dt = (map) => (type) => map[type] || ''
  it('nimmt Dateien, Bilder aus Seiten, Adressen und data:-Bilder', () => {
    const file = { type: 'image/png', name: 'a.png' }
    expect(imageSource([file], dt({}))).toEqual({ file })
    expect(imageSource([{ type: 'image/svg+xml' }], dt({}))).toBe(null)
    expect(imageSource([], dt({ 'text/html': '<img alt="x" src="https://cdn.example/c.jpg?a=1&amp;b=2">' }))).toEqual({ url: 'https://cdn.example/c.jpg?a=1&b=2' })
    expect(imageSource([], dt({ 'text/uri-list': '# kommentar\nhttps://x.example/y.png' }))).toEqual({ url: 'https://x.example/y.png' })
    expect(imageSource([], dt({ 'text/plain': 'data:image/png;base64,AAAA' }))).toEqual({ dataUrl: 'data:image/png;base64,AAAA' })
    expect(imageSource([], dt({ 'text/plain': 'javascript:alert(1)' }))).toBe(null)
    expect(imageSource([], dt({ 'text/plain': 'data:image/svg+xml;base64,AAAA' }))).toBe(null)
  })
})

describe('Auswahl in Titellisten', () => {
  const keys = ['a', 'b', 'c', 'd']
  it('wählt mit Strg und Umschalt', () => {
    let r = selectClick(new Set(), keys, 1)
    expect([...r.sel]).toEqual(['b'])
    r = selectClick(r.sel, keys, 3, { ctrl: true }, r.anchor)
    expect([...r.sel].sort()).toEqual(['b', 'd'])
    r = selectClick(r.sel, keys, 0, { shift: true }, 3)
    expect([...r.sel].sort()).toEqual(['a', 'b', 'c', 'd'])
    r = selectClick(r.sel, keys, 3, { ctrl: true }, 0)
    expect(r.sel.has('d')).toBe(false)
  })

  it('das Kontextmenü gilt der Auswahl, wenn der Eintrag dazugehört', () => {
    const sel = new Set(['a', 'c'])
    expect(contextTargets(sel, keys, 2)).toEqual(['a', 'c'])
    expect(contextTargets(sel, keys, 1)).toEqual(['b'])
    expect(contextTargets(new Set(['a']), keys, 0)).toEqual(['a'])
  })

  it('erkennt Titel eines Albums', () => {
    const dirOf = (p) => p.split('/').slice(0, -1).join('/')
    expect(sameAlbumDir([{ area: 1, path: 'A/1' }, { area: 1, path: 'A/2' }], dirOf)).toBe(true)
    expect(sameAlbumDir([{ area: 1, path: 'A/1' }, { area: 2, path: 'A/2' }], dirOf)).toBe(false)
  })
})
