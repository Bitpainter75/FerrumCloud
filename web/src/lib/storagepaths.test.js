import { describe, it, expect } from 'vitest'
import { insertAt, placeholderToken, layoutOf, docsPrefKey, tileWidth, storagePathName, placeholders } from './storagepaths.js'

describe('storage paths', () => {
  it('inserts a placeholder at the selection', () => {
    expect(insertAt('Patrick/', 8, 8, placeholderToken('correspondent'))).toEqual({ text: 'Patrick/{{ correspondent }}', caret: 27 })
    expect(insertAt('a/XX/b', 2, 4, '{{ title }}').text).toBe('a/{{ title }}/b')
    expect(insertAt('abc', undefined, undefined, 'x').text).toBe('abcx')
  })

  it('knows the paperless placeholders', () => {
    expect(placeholders).toContain('created_year')
    expect(placeholders).toContain('tag_list')
  })

  it('picks the layout from the view, then the preference', () => {
    expect(layoutOf({ filter: { layout: 'tiles' } }, { view: 'list' })).toBe('tiles')
    expect(layoutOf(null, { view: 'grid' })).toBe('tiles')
    expect(layoutOf(null, null)).toBe('table')
    expect(layoutOf({ filter: {} }, { view: 'list' })).toBe('table')
  })

  it('has tile sizes and names', () => {
    expect(tileWidth('large')).toBeGreaterThan(tileWidth('small'))
    expect(tileWidth('quatsch')).toBe(tileWidth('medium'))
    expect(storagePathName([{ id: 2, name: 'Rechnungen' }], 2)).toBe('Rechnungen')
    expect(storagePathName([], 2)).toBe('')
  })
})

describe('docsPrefKey', () => {
  it('trennt Eingänge von Alle Dokumente', () => {
    expect(docsPrefKey(null)).toBe('docs')
    expect(docsPrefKey(3)).toBe('docs:inbox')
  })
})
