// Kennwortgenerator des Passwort-Tresors: Zeichenketten aus gewählten Zeichenklassen oder
// Passphrasen aus einer Wortliste, Zufall aus crypto.getRandomValues ohne Verzerrung.
import { words as wordList } from './wordlist.js'

export const CLASSES = {
	lower: 'abcdefghijklmnopqrstuvwxyz',
	upper: 'ABCDEFGHIJKLMNOPQRSTUVWXYZ',
	digits: '0123456789',
	symbols: '!#$%&*+-=?@^_~.,:;'
}

// Leicht zu verwechselnde Zeichen, die "ähnliche vermeiden" weglässt.
export const SIMILAR = 'Il1O0o|5S2Z8B'

export const defaultOptions = { mode: 'chars', length: 20, lower: true, upper: true, digits: true, symbols: true, avoidSimilar: true, words: 5, separator: '-', capitalize: true, number: false }

// randomInt liefert eine gleichverteilte Zahl in [0, n).
export function randomInt(n, rng = globalThis.crypto) {
	if (n <= 0) throw new Error('range')
	const limit = Math.floor(0x100000000 / n) * n
	const buf = new Uint32Array(1)
	for (;;) {
		rng.getRandomValues(buf)
		if (buf[0] < limit) return buf[0] % n
	}
}

function pools(o) {
	const out = []
	for (const k of ['lower', 'upper', 'digits', 'symbols']) {
		if (!o[k]) continue
		let s = CLASSES[k]
		if (o.avoidSimilar) s = [...s].filter((c) => !SIMILAR.includes(c)).join('')
		if (s) out.push(s)
	}
	return out
}

// generatePassword: jede gewählte Klasse kommt mindestens einmal vor.
export function generatePassword(opts = {}, rng = globalThis.crypto) {
	const o = { ...defaultOptions, ...opts }
	const ps = pools(o)
	if (!ps.length) ps.push(CLASSES.lower)
	const length = Math.max(Math.min(Number(o.length) || 20, 128), Math.max(4, ps.length))
	const all = ps.join('')
	const chars = ps.map((p) => p[randomInt(p.length, rng)])
	while (chars.length < length) chars.push(all[randomInt(all.length, rng)])
	for (let i = chars.length - 1; i > 0; i--) {
		const j = randomInt(i + 1, rng)
		;[chars[i], chars[j]] = [chars[j], chars[i]]
	}
	return chars.join('')
}

// generatePassphrase: Wörter aus der Liste, wahlweise groß geschrieben und mit einer Ziffer.
export function generatePassphrase(opts = {}, rng = globalThis.crypto, list = wordList) {
	const o = { ...defaultOptions, ...opts }
	const n = Math.max(3, Math.min(Number(o.words) || 5, 12))
	const ws = []
	for (let i = 0; i < n; i++) {
		let w = list[randomInt(list.length, rng)]
		if (o.capitalize) w = w[0].toUpperCase() + w.slice(1)
		ws.push(w)
	}
	if (o.number) {
		const i = randomInt(ws.length, rng)
		ws[i] += String(randomInt(10, rng))
	}
	return ws.join(o.separator ?? '-')
}

// generate erzeugt nach mode.
export function generate(opts = {}, rng = globalThis.crypto) {
	return (opts.mode || defaultOptions.mode) === 'words' ? generatePassphrase(opts, rng) : generatePassword(opts, rng)
}

// entropyBits schätzt die Stärke erzeugter Kennwörter aus den Einstellungen.
export function entropyBits(opts = {}) {
	const o = { ...defaultOptions, ...opts }
	if (o.mode === 'words') {
		const n = Math.max(3, Math.min(Number(o.words) || 5, 12))
		return n * Math.log2(wordList.length) + (o.number ? Math.log2(10 * n) : 0)
	}
	const size = pools(o).join('').length || 26
	return Math.max(4, Number(o.length) || 20) * Math.log2(size)
}

const common = ['password', 'passwort', '123456', 'qwertz', 'qwerty', 'letmein', 'hallo', 'admin', 'welcome', 'iloveyou', 'dragon', 'monkey', 'abc123']

// strength schätzt ein beliebiges Kennwort grob: Bits aus Länge und Zeichenvorrat, mit Abzug
// für Wiederholungen, Folgen und bekannte schwache Kennwörter. score 0 bis 4.
export function strength(pw) {
	const s = String(pw || '')
	if (!s) return { score: 0, bits: 0 }
	let size = 0
	if (/[a-z]/.test(s)) size += 26
	if (/[A-Z]/.test(s)) size += 26
	if (/[0-9]/.test(s)) size += 10
	if (/[^A-Za-z0-9]/.test(s)) size += 20
	const unique = new Set(s).size
	let effective = Math.min(s.length, unique * 2)
	if (/(.)\1\1/.test(s)) effective -= 2
	if (/(012|123|234|345|456|567|678|789|abc|bcd|cde|xyz)/i.test(s)) effective -= 2
	let bits = Math.max(0, effective) * Math.log2(size || 1)
	const lower = s.toLowerCase()
	if (common.some((c) => lower.includes(c))) bits = Math.min(bits, 20)
	const score = bits < 28 ? 0 : bits < 40 ? 1 : bits < 60 ? 2 : bits < 80 ? 3 : 4
	return { score, bits: Math.round(bits) }
}
