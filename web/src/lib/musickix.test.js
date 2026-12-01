import { describe, it, expect } from 'vitest'
import {
  formatTrackNo,
  yearOf,
  applyFollowUps,
  completeGenre,
  parseGenres,
  kixFileName,
  patternPreview,
  tagEditorForm,
  tagApplyBody,
  numberText,
  convertGroups,
  formatText,
  fileSizeText,
  displayTitle,
  sameFormatInSourceFolder,
  imageSource,
  selectClick,
  contextTargets,
  defaultTagPrefs,
} from './musickix.js'

describe('Tags wie in FerrumKix', () => {
  it('füllt Tracknummern nach der Titelzahl auf', () => {
    expect(formatTrackNo(7, 10)).toBe('07')
    expect(formatTrackNo(7, 9)).toBe('07')
    expect(formatTrackNo(7, 100)).toBe('007')
    expect(formatTrackNo('3', 0, false)).toBe('3')
    expect(formatTrackNo('', 10)).toBe('')
    expect(yearOf('1973-03-01')).toBe(1973)
    expect(numberText(0, 10)).toBe('')
    expect(numberText(3, 10, { padTrack: false })).toBe('3')
  })

  it('belegt den Editor wie FerrumKix vor', () => {
    const tracks = [
      { area: 1, path: 'Musik/Die Band/02 Zwei.mp3', title: '', artist: '', album: '', track: 0, disc: 1, year: 0 },
      { area: 1, path: 'Musik/Die Band/01 Eins.mp3', title: 'Eins', artist: 'A', album: 'X', albumArtist: 'VA', track: 1, disc: 2, year: 2001, genre: 'Rock', albumSort: 'alt' },
    ]
    // Ohne Nummer wird nach dem Dateinamen sortiert und durchgezählt; die Felder der Auswahl
    // kommen aus dem ersten Titel, Artist und Album schlägt der Ordner vor.
    const f = tagEditorForm(tracks, { ...defaultTagPrefs, albumArtistFollows: false, albumSortFollows: false })
    expect(f.rows.map((r) => [r.title, r.number])).toEqual([
      ['Eins', '01'],
      ['02 Zwei', '02'],
    ])
    expect([f.artist, f.album, f.albumArtist, f.year, f.genre, f.albumSort]).toEqual(['A', 'X', 'VA', '2001', 'Rock', 'alt'])
    // Verschiedene Discnummern: das Feld bleibt leer, jede Datei behält ihre.
    expect(f.disc).toBe('')
    expect(f.discMixed).toBe(true)
    const g = tagEditorForm([tracks[0]])
    expect([g.artist, g.album, g.disc, g.albumArtist]).toEqual(['Die Band', 'Die Band', '1', 'Die Band'])
  })

  it('lässt Album Artist und Album-Sortierung folgen', () => {
    const form = { artist: 'Band', albumArtist: 'x', year: '2001', albumSort: 'alt' }
    applyFollowUps(form, { albumArtistFollows: true, albumSortFollows: true })
    expect(form.albumArtist).toBe('Band')
    expect(form.albumSort).toBe('2001')
    // Ohne Jahr bleibt die Sortierung (etwa die Folgennummer eines Hörspiels).
    const h = { artist: 'B', albumArtist: '', year: '', albumSort: '12' }
    applyFollowUps(h, { albumArtistFollows: false, albumSortFollows: true })
    expect(h).toEqual({ artist: 'B', albumArtist: '', year: '', albumSort: '12' })
  })

  it('baut den Körper wie OnSaveClick', () => {
    const form = { artist: 'A', albumArtist: 'B', album: 'C', year: '1999', genre: 'Pop', albumSort: 'x', disc: '', discMixed: true, rows: [{ area: 1, path: 'p.mp3', title: 'T', number: '03' }] }
    const body = tagApplyBody(form, { albumArtistFollows: true, albumSortFollows: true }, 'tok')
    expect(body.album).toEqual({ artist: 'A', albumArtist: 'A', album: 'C', year: 1999, genre: 'Pop', albumSort: '1999', disc: 0, keepDisc: true })
    expect(body.tracks).toEqual([{ area: 1, path: 'p.mp3', title: 'T', track: 3 }])
    expect(body.cover).toEqual({ token: 'tok' })
    expect(tagApplyBody({ ...form, disc: '2' }, {}).album.keepDisc).toBe(false)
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
    const v = { artist: 'AC/DC', title: 'Hells Bells', track: 1, total: 10, album: 'Back: in Black', year: 1980 }
    expect(kixFileName('%artist% - %track% - %title%', v)).toBe('AC DC - 01 - Hells Bells')
    // Wie FerrumKix wird am Rand nur einmal gekürzt.
    expect(kixFileName('%artist% - %track% - %title%', { title: 'Nur' })).toBe('- Nur')
    expect(kixFileName('$num(%track%,2) %title% %nope%', v, false)).toBe('1 Hells Bells %nope%')
    expect(patternPreview('', '%artist% - %track% - %title%', true, '.mp3')).toBe('Pink Floyd - 06 - Money.mp3')
    expect(patternPreview('%track% - %artist% - %title%', '', false, '.ogg')).toBe('6 - Pink Floyd - Money.ogg')
  })
})

describe('Konverter wie in FerrumKix', () => {
  it('gruppiert nach Ordner in der Reihenfolge der Auswahl', () => {
    const g = convertGroups([
      { area: 1, path: 'A/1.mp3', album: 'Eins', albumArtist: 'Band', year: 1999 },
      { area: 1, path: 'A/2.mp3' },
      { area: 1, path: 'B/1.mp3' },
      { area: 1, path: 'A/3.mp3' },
    ])
    expect(g.map((x) => [x.title, x.items.length])).toEqual([
      ['Band - Eins [1999]', 2],
      ['B', 1],
      ['A', 1],
    ])
  })

  it('zeigt die Zeilen wie FerrumKix', () => {
    expect(formatText({ path: 'a.mp3', sampleRate: 44100, bitrate: 320000, size: 13.32 * 1048576 }, 'de')).toBe('MP3 :: 44 kHz, 320 kbps, 13,32 MB')
    expect(formatText({ path: 'a.flac', codec: 'FLAC' })).toBe('FLAC')
    expect(fileSizeText(2048 * 1048576, 'en')).toBe('2.00 GB')
    expect(displayTitle({ artist: 'A', title: 'T', path: 'x.mp3' })).toBe('A - T')
    expect(displayTitle({ path: 'Ordner/x y.mp3' })).toBe('x y')
  })

  it('erkennt dasselbe Format im Ordner der Quelle', () => {
    const tr = [{ area: 1, path: 'A/x.MP3' }]
    expect(sameFormatInSourceFolder(tr, 1, 'A', 'mp3')).toBe(true)
    expect(sameFormatInSourceFolder(tr, 1, 'A', 'flac')).toBe(false)
    expect(sameFormatInSourceFolder(tr, 1, 'B', 'mp3')).toBe(false)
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
})
