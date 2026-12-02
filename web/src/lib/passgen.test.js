import { describe, it, expect } from 'vitest'
import { generatePassword, generatePassphrase, randomInt, strength, entropyBits, SIMILAR, CLASSES } from './passgen.js'
import { words } from './wordlist.js'

describe('passgen', () => {
	it('builds passwords from the chosen classes', () => {
		for (let i = 0; i < 50; i++) {
			const p = generatePassword({ length: 16, lower: true, upper: true, digits: true, symbols: false, avoidSimilar: true })
			expect(p).toHaveLength(16)
			expect(p).toMatch(/[a-z]/)
			expect(p).toMatch(/[A-Z]/)
			expect(p).toMatch(/[0-9]/)
			expect([...p].some((c) => SIMILAR.includes(c))).toBe(false)
			expect([...p].some((c) => CLASSES.symbols.includes(c))).toBe(false)
		}
		expect(generatePassword({ length: 2, lower: false, upper: false, digits: true, symbols: false })).toMatch(/^[0-9]{4}$/)
	})

	it('builds passphrases from the word list', () => {
		expect(words).toHaveLength(1296)
		const p = generatePassphrase({ words: 4, separator: '.', capitalize: false, number: false })
		const parts = p.split('.')
		expect(parts).toHaveLength(4)
		for (const w of parts) expect(words).toContain(w)
		expect(generatePassphrase({ words: 3, capitalize: true, number: true })).toMatch(/[A-Z].*[0-9]/)
	})

	it('draws evenly', () => {
		const n = Array(3).fill(0)
		for (let i = 0; i < 3000; i++) n[randomInt(3)]++
		for (const c of n) expect(c).toBeGreaterThan(800)
	})

	it('estimates strength', () => {
		expect(strength('').score).toBe(0)
		expect(strength('password123').score).toBe(0)
		expect(strength('aaaaaaaa').score).toBeLessThan(2)
		expect(strength('k7#Qp9!vX2m@Lr4z').score).toBe(4)
		expect(entropyBits({ mode: 'words', words: 5 })).toBeGreaterThan(51)
	})
})
