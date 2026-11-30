import { describe, it, expect } from 'vitest'
import { editorState, applySuggestions, tagRequest, tagDirty, patternExample, validPattern, jobProgress, isTagEditable, musicActionLink } from './music.js'
import { menuKeys } from './filemenu.js'

const view = {
  area: 3,
  dir: 'Musik/Album',
  tracks: [
    { path: 'Musik/Album/01.mp3', name: '01.mp3', editable: true, title: '', artist: 'A', track: '1', album: 'X', genre: 'Rock' },
    { path: 'Musik/Album/02.mp3', name: '02.mp3', editable: true, title: 'Zwei', artist: 'A', track: '', album: 'X', genre: 'Pop' },
    { path: 'Musik/Album/03.wma', name: '03.wma', editable: false, title: 'Drei' },
  ],
  suggest: { album: { albumArtist: 'Band', album: 'Nein' }, tracks: { '01.mp3': { title: 'Eins' }, '02.mp3': { track: '2', title: 'nicht' } } },
}

describe('Tag-Editor', () => {
  it('erkennt gemeinsame und gemischte Albumfelder', () => {
    const s = editorState(view)
    expect(s.album.genre.mixed).toBe(true)
    expect(s.album.genre.value).toBe('')
    expect(s.album.album.mixed).toBe(true) // die WMA-Datei hat kein Album
    expect(s.tracks[0].fields.title.orig).toBe('')
  })

  it('übernimmt Vorschläge nur in leere Felder', () => {
    const s = editorState(view)
    s.album.album.value = 'X'
    const n = applySuggestions(s, view.suggest)
    expect(n).toBe(3)
    expect(s.album.albumArtist.value).toBe('Band')
    expect(s.album.album.value).toBe('X')
    expect(s.tracks[0].fields.title.value).toBe('Eins')
    expect(s.tracks[1].fields.title.value).toBe('Zwei')
    expect(s.tracks[1].fields.track.value).toBe('2')
  })

  it('schickt nur Geändertes und lässt leere gemischte Felder stehen', () => {
    const s = editorState(view)
    expect(tagDirty(s)).toBe(false)
    s.tracks[0].fields.title.value = ' Eins '
    s.album.albumArtist.value = 'Band'
    expect(tagDirty(s)).toBe(true)
    const body = tagRequest(3, 'Musik/Album', s, { cleanup: ['comment'], cover: { token: 'x' }, coverFile: true })
    expect(body.album).toEqual({ albumArtist: 'Band' })
    expect(body.tracks).toEqual([{ path: 'Musik/Album/01.mp3', title: 'Eins' }, { path: 'Musik/Album/02.mp3' }])
    expect(body.cleanup).toEqual(['comment'])
    expect(body.cover).toEqual({ token: 'x' })
    s.album.genre.value = 'Jazz'
    expect(tagRequest(3, '', s).album.genre).toBe('Jazz')
  })

  it('kennt die schreibbaren Formate', () => {
    expect(isTagEditable('a.FLAC')).toBe(true)
    expect(isTagEditable('a.wma')).toBe(false)
  })
})

describe('Umwandeln', () => {
  const tags = { artist: 'AC/DC', album: 'Back in Black', title: 'Hells Bells', track: 1, year: 1980, name: '01.flac' }

  it('zeigt das Beispiel wie der Server', () => {
    expect(patternExample('{track} {title}', tags, '.mp3')).toBe('01 Hells Bells.mp3')
    expect(patternExample('{artist} - {album} ({year})/{track} - {title}', tags, '.ogg')).toBe('AC-DC - Back in Black (1980)/01 - Hells Bells.ogg')
    expect(patternExample('{genre} - {title}', tags, '.opus')).toBe('Hells Bells.opus')
    expect(patternExample('{genre}', tags, '.mp3')).toBe('01.mp3')
  })

  it('prüft Muster', () => {
    expect(validPattern('{artist}/{track} {title}')).toBe(true)
    for (const bad of ['', '{x}', '../{title}', 'a//b', '{title', 'a/b/c/d/e', 'a\\b']) expect(validPattern(bad)).toBe(false)
  })

  it('rechnet den Fortschritt', () => {
    expect(jobProgress({ items: [{ status: 'done' }, { status: 'running', progress: 0.5 }, { status: 'queued' }, { status: 'failed' }] })).toBe(0.375)
    expect(jobProgress({ items: [] })).toBe(0)
  })

  it('führt aus der Ablage zur Musik', () => {
    expect(musicActionLink('tags', { area: 2, path: 'A/B', isDir: true })).toBe('/music?action=tags&area=2&dir=A%2FB')
    expect(musicActionLink('convert', { area: 2, path: 'A/x.mp3', isDir: false })).toBe('/music?action=convert&area=2&file=A%2Fx.mp3')
  })

  it('zeigt die Einträge im Kontextmenü', () => {
    const base = { canWrite: true, canManage: false }
    expect(menuKeys({ ...base, isDir: true })).toEqual(expect.arrayContaining(['musicTags', 'musicConvert']))
    expect(menuKeys({ ...base, isAudio: true, tagEditable: true })).toEqual(expect.arrayContaining(['musicTags', 'musicConvert']))
    const wma = menuKeys({ ...base, isAudio: true, tagEditable: false })
    expect(wma).toContain('musicConvert')
    expect(wma).not.toContain('musicTags')
    expect(menuKeys({ canWrite: false, isDir: true })).not.toContain('musicTags')
    expect(menuKeys({ ...base, isDir: false })).not.toContain('musicConvert')
  })
})

import { addRoot, rootLabel } from './music.js'

describe('Musikordner', () => {
  it('fügt hinzu ohne Doppelte und fasst Unterordner zusammen', () => {
    let r = addRoot([], 1, '/Musik/')
    expect(r).toEqual([{ area: 1, path: 'Musik', ok: true }])
    expect(addRoot(r, 1, 'Musik/Rock')).toBe(r)
    r = addRoot([...r, { area: 1, path: 'Andere', ok: true }], 1, '')
    expect(r).toEqual([{ area: 1, path: '', ok: true }])
    expect(addRoot(r, 2, 'X')).toHaveLength(2)
    // ein verschwundener Oberordner verhindert das Hinzufügen nicht
    expect(addRoot([{ area: 1, path: '', ok: false }], 1, 'Neu')).toEqual([{ area: 1, path: '', ok: false }, { area: 1, path: 'Neu', ok: true }])
  })

  it('zeigt Bereich und Pfad', () => {
    const areas = [{ id: 1, name: 'Meine Dateien' }]
    expect(rootLabel({ area: 1, path: 'Musik' }, areas)).toBe('Meine Dateien / Musik')
    expect(rootLabel({ area: 1, path: '' }, areas)).toBe('Meine Dateien')
    expect(rootLabel({ area: 9, path: 'x' }, areas)).toBe('#9 / x')
  })
})
