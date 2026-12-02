import { describe, it, expect } from 'vitest'
import { normalizeEntry, withHistory, matches, sortItems, allTags, counts, openableUrl, hostOf, normalizeTags, copyTitle, quickCopyKey } from './vault.js'

const item = (id, entry, type = 'login', extra = {}) => ({ id, type, entry: normalizeEntry(entry, type), ...extra })

describe('vault helpers', () => {
	it('normalizes entries', () => {
		const e = normalizeEntry({ title: 'x', urls: 'a.example', tags: 'a, b, A', fields: [{ name: 'n', value: 'v', hidden: 1 }, {}] })
		expect(e.urls).toEqual(['a.example'])
		expect(e.tags).toEqual(['a', 'b'])
		expect(e.fields).toEqual([{ name: 'n', value: 'v', hidden: true }])
		expect(normalizeEntry({ title: 'n', password: 'x' }, 'note').password).toBeUndefined()
		expect(normalizeTags(['x', ' ', 'X'])).toEqual(['x'])
	})

	it('keeps the last five passwords', () => {
		let e = normalizeEntry({ password: 'p0' })
		for (let i = 1; i <= 7; i++) e = withHistory(e, { ...e, password: 'p' + i }, i)
		expect(e.password).toBe('p7')
		expect(e.history.map((h) => h.password)).toEqual(['p6', 'p5', 'p4', 'p3', 'p2'])
		expect(withHistory(e, { ...e }, 9).history).toHaveLength(5)
	})

	it('filters, searches and sorts', () => {
		const list = [
			item('1', { title: 'Bank', username: 'anna', favorite: true, tags: ['Geld'], password: 'secretword' }),
			item('2', { title: 'Mail', totp: { secret: 'JBSWY3DPEHPK3PXP' }, urls: ['https://mail.example'] }),
			item('3', { title: 'Wlan' }, 'note', { groupId: 'g' })
		]
		expect(list.filter((i) => matches(i, { category: 'favorites' })).map((i) => i.id)).toEqual(['1'])
		expect(list.filter((i) => matches(i, { category: 'totp' })).map((i) => i.id)).toEqual(['2'])
		expect(list.filter((i) => matches(i, { category: 'notes' })).map((i) => i.id)).toEqual(['3'])
		expect(list.filter((i) => matches(i, { tag: 'geld' })).map((i) => i.id)).toEqual(['1'])
		expect(list.filter((i) => matches(i, { group: 'g' })).map((i) => i.id)).toEqual(['3'])
		expect(list.filter((i) => matches(i, { q: 'mail.example' })).map((i) => i.id)).toEqual(['2'])
		// Nie im Kennwort suchen.
		expect(list.filter((i) => matches(i, { q: 'secretword' }))).toHaveLength(0)
		expect(sortItems([...list].reverse()).map((i) => i.id)).toEqual(['1', '2', '3'])
		expect(allTags(list)).toEqual(['Geld'])
		expect(counts(list)).toEqual({ all: 3, favorites: 1, totp: 1, notes: 1 })
	})

	it('only opens http and https', () => {
		expect(openableUrl('example.com/x')).toBe('https://example.com/x')
		expect(openableUrl('javascript:alert(1)')).toBe('')
		expect(openableUrl('http://nas.local:5000/')).toBe('http://nas.local:5000/')
		expect(hostOf('https://www.a.example/x')).toBe('www.a.example')
	})
})

describe('copy helpers', () => {
	it('names copies and maps quick copy keys', () => {
		expect(copyTitle('Bank', '(Kopie)')).toBe('Bank (Kopie)')
		expect(copyTitle('  ', '(copy)')).toBe('(copy)')
		expect(quickCopyKey({ key: 'u' })).toBe('username')
		expect(quickCopyKey({ key: 'P' })).toBe('password')
		expect(quickCopyKey({ key: 'c' })).toBe('totp')
		expect(quickCopyKey({ key: 'c', ctrlKey: true })).toBe(null)
		expect(quickCopyKey({ key: 'x' })).toBe(null)
	})
})
