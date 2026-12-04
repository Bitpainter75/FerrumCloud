import { describe, it, expect } from 'vitest'
import {
  libraryQuery,
  categoryFromQuery,
  categoryPath,
  formatLabel,
  clickSelection,
  categoryState,
  categoryChanges,
  moveId,
  applyCategoryDelta,
} from './books.js'

describe('book categories and selection', () => {
  it('builds the category query and reads it back', () => {
    expect(libraryQuery({ category: 3 })).toBe('?category=3')
    expect(libraryQuery({ category: 'none', sort: 'title' })).toBe('?category=none&sort=title')
    expect(libraryQuery({ category: '' })).toBe('')
    expect(categoryFromQuery('category=12')).toBe('12')
    expect(categoryFromQuery('category=none')).toBe('none')
    expect(categoryFromQuery('category=abc')).toBe('')
    expect(categoryFromQuery('')).toBe('')
    expect(categoryPath('4')).toBe('/books?category=4')
    expect(categoryPath('')).toBe('/books')
    expect(formatLabel('epub')).toBe('EPUB')
    expect(formatLabel('pdf')).toBe('PDF')
  })

  it('selects like the files view', () => {
    const keys = ['a', 'b', 'c', 'd']
    let r = clickSelection(new Set(), keys, 'b')
    expect([...r.selected]).toEqual(['b'])
    expect(r.open).toBe(false)
    r = clickSelection(r.selected, keys, 'd', { shift: true, anchor: r.anchor })
    expect([...r.selected].sort()).toEqual(['b', 'c', 'd'])
    r = clickSelection(r.selected, keys, 'c', { ctrl: true, anchor: r.anchor })
    expect([...r.selected].sort()).toEqual(['b', 'd'])
    r = clickSelection(r.selected, keys, 'a')
    expect([...r.selected]).toEqual(['a'])
    // Ohne Maus: ein Tipp öffnet, solange nichts gewählt ist, sonst schaltet er um.
    expect(clickSelection(new Set(), keys, 'a', { coarse: true }).open).toBe(true)
    r = clickSelection(new Set(['a']), keys, 'b', { coarse: true })
    expect([...r.selected].sort()).toEqual(['a', 'b'])
  })

  it('computes category changes for several books', () => {
    const books = [{ categories: [1, 2] }, { categories: [2] }]
    expect(categoryState(books, 2)).toBe('all')
    expect(categoryState(books, 1)).toBe('some')
    expect(categoryState(books, 3)).toBe('none')
    const before = { 1: 'some', 2: 'all', 3: 'none' }
    expect(categoryChanges(before, { 1: 'some', 2: 'none', 3: 'all' })).toEqual({ add: [3], remove: [2] })
    expect(categoryChanges(before, { 1: 'all', 2: 'all', 3: 'none' })).toEqual({ add: [1], remove: [] })
    expect(moveId([1, 2, 3, 4], 1, 3)).toEqual([2, 3, 1, 4])
    expect(moveId([1, 2, 3, 4], 4, 2)).toEqual([1, 4, 2, 3])
    expect(moveId([1, 2], 1, 9)).toEqual([1, 2])
  })

  it('updates the counts after a change of one book', () => {
    const cats = [{ id: 1, count: 2 }, { id: 2, count: 0 }]
    let r = applyCategoryDelta(cats, 5, [], [2])
    expect(r.categories.map((c) => c.count)).toEqual([2, 1])
    expect(r.uncategorized).toBe(4)
    r = applyCategoryDelta(cats, 5, [1], [])
    expect(r.categories.map((c) => c.count)).toEqual([1, 0])
    expect(r.uncategorized).toBe(6)
    r = applyCategoryDelta(cats, 5, [1], [2])
    expect(r.categories.map((c) => c.count)).toEqual([1, 1])
    expect(r.uncategorized).toBe(5)
  })
})
