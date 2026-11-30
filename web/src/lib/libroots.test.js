import { describe, it, expect } from 'vitest'
import { targetBody, targetsOf, hasTargets, rootState, toggleId, hiddenIds, hasActiveRoots, assignmentAt } from './libroots.js'

describe('libroots', () => {
  it('targetBody removes duplicates and invalid ids', () => {
    expect(targetBody({ all: 1, groups: [2, 2, '3'], users: [0, -1, 5, 5] })).toEqual({ all: true, groups: [2, 3], users: [5] })
    expect(targetBody()).toEqual({ all: false, groups: [], users: [] })
  })

  it('targetsOf reads the server view', () => {
    expect(targetsOf({ all: false, groups: [{ id: 4, name: 'g' }], users: [{ id: 7, name: 'u' }] })).toEqual({
      all: false,
      groups: [4],
      users: [7],
    })
    expect(hasTargets({ all: false, groups: [], users: [] })).toBe(false)
    expect(hasTargets({ all: false, groups: [], users: [1] })).toBe(true)
    expect(hasTargets({ all: true })).toBe(true)
  })

  it('rootState orders the hints', () => {
    expect(rootState({ exists: false, all: true, missing: [{}] })).toBe('folder')
    expect(rootState({ exists: true, all: false, groups: [], users: [] })).toBe('none')
    expect(rootState({ exists: true, all: true, missing: [{ id: 1 }] })).toBe('rights')
    expect(rootState({ exists: true, all: false, groups: [{ id: 1 }], missing: [] })).toBe('ok')
    expect(rootState({ exists: true, all: false, groups: [{ id: 1 }], accounts: 0, missing: [] })).toBe('none')
  })

  it('toggleId', () => {
    expect(toggleId([1, 2], 3, true)).toEqual([1, 2, 3])
    expect(toggleId([1, 2, 3], 2, false)).toEqual([1, 3])
    expect(toggleId([1], 1, true)).toEqual([1])
  })

  it('hidden and active roots', () => {
    const assigned = [
      { id: 1, ok: true, hidden: true },
      { id: 2, ok: false, hidden: false },
    ]
    expect(hiddenIds(assigned)).toEqual([1])
    expect(hasActiveRoots([], assigned)).toBe(false)
    expect(hasActiveRoots([{ ok: true }], assigned)).toBe(true)
    expect(hasActiveRoots([], [{ id: 3, ok: true, hidden: false }])).toBe(true)
    expect(hasActiveRoots(null, null)).toBe(false)
  })

  it('assignmentAt finds the assignment of a place', () => {
    const list = [{ id: 1, area: 2, path: 'Musik' }, { id: 3, area: 4, path: '' }]
    expect(assignmentAt(list, 2, 'Musik')?.id).toBe(1)
    expect(assignmentAt(list, '4', undefined)?.id).toBe(3)
    expect(assignmentAt(list, 2, 'Andere')).toBe(null)
    expect(assignmentAt(null, 2, 'Musik')).toBe(null)
  })
})
