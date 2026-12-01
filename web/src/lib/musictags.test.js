import { describe, it, expect } from 'vitest'
import { isTagEditable, musicActionLink, jobOutputs } from './music.js'
import { menuKeys } from './filemenu.js'

describe('Tag-Editor', () => {
  it('kennt die schreibbaren Formate', () => {
    expect(isTagEditable('a.FLAC')).toBe(true)
    expect(isTagEditable('a.wma')).toBe(false)
    expect(isTagEditable('Hörbuch.m4b')).toBe(true)
  })
})

describe('Konvertieren', () => {
  it('nennt fertige Dateien eines Auftrags einmal', () => {
    expect(jobOutputs({ items: [{ status: 'done', output: 'a.mp3' }, { status: 'done', output: 'a.mp3' }, { status: 'failed' }] })).toEqual(['a.mp3'])
    expect(jobOutputs(null)).toEqual([])
  })

  it('führt aus der Ablage zur Musik', () => {
    expect(musicActionLink('tags', { area: 2, path: 'A/B', isDir: true })).toBe('/music?tab=tags&area=2&dir=A%2FB')
    expect(musicActionLink('convert', { area: 2, path: 'A/x.mp3', isDir: false })).toBe('/music?tab=convert&area=2&file=A%2Fx.mp3')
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
