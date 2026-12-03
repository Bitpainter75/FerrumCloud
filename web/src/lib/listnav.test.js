import { describe, it, expect } from 'vitest'
import { isEditable, navKeyOf, pickContainer, startIndex, rangeOf } from './listnav.js'

describe('isEditable', () => {
  it('knows fields', () => {
    expect(isEditable({ tagName: 'INPUT' })).toBe(true)
    expect(isEditable({ tagName: 'TEXTAREA' })).toBe(true)
    expect(isEditable({ tagName: 'SELECT' })).toBe(true)
    expect(isEditable({ tagName: 'DIV', isContentEditable: true })).toBe(true)
    expect(isEditable({ tagName: 'BUTTON' })).toBe(false)
    expect(isEditable(null)).toBe(false)
  })
})

describe('navKeyOf', () => {
  it('takes up, down, home and end in lists', () => {
    expect(navKeyOf({ key: 'ArrowDown' }, false)).toBe('ArrowDown')
    expect(navKeyOf({ key: 'Home' }, false)).toBe('Home')
    expect(navKeyOf({ key: 'PageDown' }, false)).toBe('PageDown')
    expect(navKeyOf({ key: 'PageUp', ctrlKey: true }, false)).toBe(null)
    expect(navKeyOf({ key: 'ArrowLeft' }, false)).toBe(null)
    expect(navKeyOf({ key: 'ArrowRight' }, false)).toBe(null)
  })
  it('takes left and right in grids', () => {
    expect(navKeyOf({ key: 'ArrowLeft' }, true)).toBe('ArrowLeft')
  })
  it('ignores alt and other keys', () => {
    expect(navKeyOf({ key: 'ArrowDown', altKey: true }, true)).toBe(null)
    expect(navKeyOf({ key: 'a' }, true)).toBe(null)
  })
})

describe('pickContainer', () => {
  const tree = { a: ['a', 'a1'], b: ['b', 'b1', 'c', 'c1'], c: ['c', 'c1'] }
  const contains = (c, el) => tree[c].includes(el)
  const all = () => true
  it('prefers the container with focus, innermost first', () => {
    expect(pickContainer(['a', 'b'], 'a1', 'b', contains, all)).toBe('a')
    expect(pickContainer(['b', 'c'], 'c1', null, contains, all)).toBe('c')
  })
  it('falls back to the last used one', () => {
    expect(pickContainer(['a', 'b'], 'x', 'b', contains, all)).toBe('b')
    expect(pickContainer(['a', 'b'], null, 'a', contains, all)).toBe('a')
  })
  it('takes the first visible one', () => {
    expect(pickContainer(['a'], null, null, contains, all)).toBe('a')
    expect(pickContainer(['a', 'b'], null, null, contains, all)).toBe('a')
    expect(pickContainer([], null, null, contains, all)).toBe(null)
    expect(pickContainer(['a', 'b'], null, null, contains, (c) => c === 'b')).toBe('b')
    expect(pickContainer(['a', 'b'], null, 'a', contains, (c) => c === 'b')).toBe('b')
  })
})

describe('startIndex', () => {
  it('prefers the focused item over the selection', () => {
    expect(startIndex(3, 1)).toBe(3)
    expect(startIndex(-1, 1)).toBe(1)
    expect(startIndex(-1, -1)).toBe(-1)
  })
})

describe('rangeOf', () => {
  it('takes everything between both ends', () => {
    const els = ['a', 'b', 'c', 'd']
    expect(rangeOf(els, 'b', 'd')).toEqual(['b', 'c', 'd'])
    expect(rangeOf(els, 'c', 'a')).toEqual(['a', 'b', 'c'])
    expect(rangeOf(els, 'x', 'a')).toEqual(['a'])
  })
})
