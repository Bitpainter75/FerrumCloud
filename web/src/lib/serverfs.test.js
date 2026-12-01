import { describe, it, expect } from 'vitest'
import { cleanServerInput, serverCrumbs, startPathFor, rootLabel, rootIcon, canEnter, parentOf } from './serverfs.js'

describe('server folder picker helpers', () => {
  it('cleans absolute paths and rejects relative ones', () => {
    expect(cleanServerInput(' /nas//Fotos/./2024/../2025/ ')).toBe('/nas/Fotos/2025')
    expect(cleanServerInput('/')).toBe('/')
    expect(cleanServerInput('/../..')).toBe('/')
    expect(cleanServerInput('nas/Fotos')).toBe('')
    expect(cleanServerInput('')).toBe('')
  })

  it('splits a path into crumbs starting at the root', () => {
    expect(serverCrumbs('/nas/Fotos')).toEqual([
      { name: '/', path: '/' },
      { name: 'nas', path: '/nas' },
      { name: 'Fotos', path: '/nas/Fotos' },
    ])
    expect(serverCrumbs('/')).toEqual([{ name: '/', path: '/' }])
  })

  it('starts at the first absolute line of a field', () => {
    expect(startPathFor('\n /volume1/docker \n/volume1/homes')).toBe('/volume1/docker')
    expect(startPathFor('ssh://u@h:23/./borg')).toBe('')
    expect(startPathFor('')).toBe('')
  })

  it('finds the parent folder', () => {
    expect(parentOf('/a/b/c')).toBe('/a/b')
    expect(parentOf('/a')).toBe('/')
    expect(parentOf('/')).toBe('/')
  })

  it('labels starting points and blocks symlinks and system folders', () => {
    const t = (k) => k
    expect(rootLabel({ kind: 'area', name: 'Fotos', path: '/nas/Fotos' }, t)).toBe('Fotos')
    expect(rootLabel({ kind: 'data', path: '/data' }, t)).toBe('fspick.root.data')
    expect(rootLabel({ kind: 'root', path: '/' }, t)).toBe('fspick.root.root')
    expect(rootIcon({ kind: 'nas' })).toBe('hdd')
    expect(canEnter({ name: 'a' })).toBe(true)
    expect(canEnter({ name: 'a', symlink: true })).toBe(false)
    expect(canEnter({ name: 'proc', system: true })).toBe(false)
  })
})
