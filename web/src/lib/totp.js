// Einmalcodes (TOTP nach RFC 6238) für Einträge des Passwort-Tresors: berechnet im Browser mit
// WebCrypto. Dazu Lesen von otpauth://-Adressen und von Exporten der Form
// otpauth-migration://offline?data=... (Protocol Buffers, ein Eintrag je Konto).

const B32 = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'

export const ALGORITHMS = ['SHA1', 'SHA256', 'SHA512']

// normalizeSecret entfernt Leerzeichen, Bindestriche und Auffüllzeichen und schreibt groß.
export function normalizeSecret(s) {
	return String(s || '')
		.toUpperCase()
		.replace(/[\s=-]/g, '')
}

export function base32Decode(s) {
	const t = normalizeSecret(s)
	if (!t || /[^A-Z2-7]/.test(t)) return null
	let bits = 0
	let value = 0
	const out = []
	for (const c of t) {
		value = (value << 5) | B32.indexOf(c)
		bits += 5
		if (bits >= 8) {
			out.push((value >>> (bits - 8)) & 255)
			bits -= 8
		}
	}
	return new Uint8Array(out)
}

export function base32Encode(bytes) {
	let bits = 0
	let value = 0
	let out = ''
	for (const b of bytes) {
		value = (value << 8) | b
		bits += 8
		while (bits >= 5) {
			out += B32[(value >>> (bits - 5)) & 31]
			bits -= 5
		}
	}
	if (bits > 0) out += B32[(value << (5 - bits)) & 31]
	return out
}

// validTotp prüft die Angaben eines Eintrags.
export function validTotp(t) {
	if (!t || !t.secret) return false
	const key = base32Decode(t.secret)
	return !!key && key.length >= 1 && ALGORITHMS.includes(t.algorithm || 'SHA1') &&
		[6, 7, 8].includes(Number(t.digits || 6)) && Number(t.period || 30) >= 1 && Number(t.period || 30) <= 300
}

const hashName = { SHA1: 'SHA-1', SHA256: 'SHA-256', SHA512: 'SHA-512' }

// hotp berechnet einen Code für einen Zählerstand (RFC 4226), key als Bytes.
export async function hotp(key, counter, digits = 6, algorithm = 'SHA1') {
	const k = await globalThis.crypto.subtle.importKey('raw', key, { name: 'HMAC', hash: hashName[algorithm] || 'SHA-1' }, false, ['sign'])
	const msg = new Uint8Array(8)
	let c = BigInt(counter)
	for (let i = 7; i >= 0; i--) {
		msg[i] = Number(c & 0xffn)
		c >>= 8n
	}
	const h = new Uint8Array(await globalThis.crypto.subtle.sign('HMAC', k, msg))
	const off = h[h.length - 1] & 15
	const bin = ((h[off] & 0x7f) << 24) | (h[off + 1] << 16) | (h[off + 2] << 8) | h[off + 3]
	return String(bin % 10 ** digits).padStart(digits, '0')
}

// totpCode liefert {code, remaining (Sekunden), period} für die Angaben eines Eintrags.
export async function totpCode(t, now = Date.now()) {
	const key = base32Decode(t.secret)
	if (!key) throw new Error('bad_secret')
	const period = Number(t.period || 30)
	const step = Math.floor(now / 1000 / period)
	const code = await hotp(key, step, Number(t.digits || 6), t.algorithm || 'SHA1')
	const remaining = period - Math.floor((now / 1000) % period)
	return { code, remaining, period }
}

// formatCode setzt einen Leerraum in die Mitte ("123 456").
export function formatCode(code) {
	if (!code) return ''
	const h = Math.ceil(code.length / 2)
	return code.length >= 6 ? code.slice(0, h) + ' ' + code.slice(h) : code
}

// parseOtpauth liest otpauth://totp/Issuer:account?secret=...&issuer=...; null, wenn es keine
// gültige TOTP-Adresse ist.
export function parseOtpauth(text) {
	let u
	try {
		u = new URL(String(text || '').trim())
	} catch {
		return null
	}
	if (u.protocol !== 'otpauth:') return null
	// URL legt den Typ bei unbekannten Schemata in host oder pathname ab.
	const rest = (u.host + u.pathname).replace(/^\/\//, '')
	const slash = rest.indexOf('/')
	const type = (slash >= 0 ? rest.slice(0, slash) : rest).toLowerCase()
	if (type !== 'totp') return null
	let label = ''
	try {
		label = decodeURIComponent(slash >= 0 ? rest.slice(slash + 1) : '')
	} catch {
		label = slash >= 0 ? rest.slice(slash + 1) : ''
	}
	const p = u.searchParams
	const secret = normalizeSecret(p.get('secret'))
	let issuer = p.get('issuer') || ''
	let account = label
	const colon = label.indexOf(':')
	if (colon >= 0) {
		if (!issuer) issuer = label.slice(0, colon).trim()
		account = label.slice(colon + 1).trim()
	}
	const t = {
		secret,
		algorithm: (p.get('algorithm') || 'SHA1').toUpperCase().replace('-', ''),
		digits: Number(p.get('digits') || 6),
		period: Number(p.get('period') || 30)
	}
	if (!validTotp(t)) return null
	return { ...t, issuer, account }
}

// buildOtpauth schreibt die Angaben wieder als Adresse (für Export und QR-Code).
export function buildOtpauth(t, issuer = '', account = '') {
	const label = encodeURIComponent(issuer ? `${issuer}:${account}` : account || 'FerrumCloud')
	const p = new URLSearchParams({ secret: normalizeSecret(t.secret) })
	if (issuer) p.set('issuer', issuer)
	if ((t.algorithm || 'SHA1') !== 'SHA1') p.set('algorithm', t.algorithm)
	if (Number(t.digits || 6) !== 6) p.set('digits', String(t.digits))
	if (Number(t.period || 30) !== 30) p.set('period', String(t.period))
	return `otpauth://totp/${label}?${p}`
}

// totpFromInput nimmt ein Geheimnis oder eine otpauth-Adresse; null bei Unsinn.
export function totpFromInput(text, defaults = {}) {
	const s = String(text || '').trim()
	if (!s) return null
	if (/^otpauth:/i.test(s)) return parseOtpauth(s)
	const t = { secret: normalizeSecret(s), algorithm: defaults.algorithm || 'SHA1', digits: Number(defaults.digits || 6), period: Number(defaults.period || 30) }
	return validTotp(t) ? t : null
}

// --- otpauth-migration (Export der Authenticator-App von Google) ---

function readVarint(b, pos) {
	let v = 0
	let shift = 0
	for (;;) {
		if (pos.i >= b.length) throw new Error('truncated')
		const c = b[pos.i++]
		v += (c & 0x7f) * 2 ** shift
		if (!(c & 0x80)) return v
		shift += 7
		if (shift > 49) throw new Error('varint')
	}
}

// fields liest eine Nachricht als Liste von [Feldnummer, Wert] (Wert: Zahl oder Bytes).
function fields(b) {
	const pos = { i: 0 }
	const out = []
	while (pos.i < b.length) {
		const tag = readVarint(b, pos)
		const no = Math.floor(tag / 8)
		const wire = tag & 7
		if (wire === 0) out.push([no, readVarint(b, pos)])
		else if (wire === 2) {
			const len = readVarint(b, pos)
			if (pos.i + len > b.length) throw new Error('truncated')
			out.push([no, b.subarray(pos.i, pos.i + len)])
			pos.i += len
		} else if (wire === 1) pos.i += 8
		else if (wire === 5) pos.i += 4
		else throw new Error('wire')
	}
	return out
}

const migAlg = { 1: 'SHA1', 2: 'SHA256', 3: 'SHA512' }
const migDigits = { 1: 6, 2: 8 }

// parseMigration liest otpauth-migration://offline?data=...; liefert eine Liste von
// {secret, algorithm, digits, period, issuer, account} (nur TOTP) oder null.
export function parseMigration(text) {
	let u
	try {
		u = new URL(String(text || '').trim())
	} catch {
		return null
	}
	if (u.protocol !== 'otpauth-migration:') return null
	const data = u.searchParams.get('data')
	if (!data) return null
	let bytes
	try {
		const bin = atob(data.replace(/-/g, '+').replace(/_/g, '/').replace(/\s/g, ''))
		bytes = Uint8Array.from(bin, (c) => c.charCodeAt(0))
	} catch {
		return null
	}
	const dec = new TextDecoder()
	const out = []
	try {
		for (const [no, v] of fields(bytes)) {
			if (no !== 1 || !(v instanceof Uint8Array)) continue
			const p = { secret: null, name: '', issuer: '', algorithm: 'SHA1', digits: 6, type: 2 }
			for (const [fno, fv] of fields(v)) {
				if (fno === 1 && fv instanceof Uint8Array) p.secret = base32Encode(fv)
				else if (fno === 2 && fv instanceof Uint8Array) p.name = dec.decode(fv)
				else if (fno === 3 && fv instanceof Uint8Array) p.issuer = dec.decode(fv)
				else if (fno === 4) p.algorithm = migAlg[fv] || 'SHA1'
				else if (fno === 5) p.digits = migDigits[fv] || 6
				else if (fno === 6) p.type = fv
			}
			// type 1 ist HOTP (zählerbasiert), das kann der Tresor nicht.
			if (p.type === 1 || !p.secret) continue
			let account = p.name
			let issuer = p.issuer
			const colon = account.indexOf(':')
			if (colon >= 0) {
				if (!issuer) issuer = account.slice(0, colon).trim()
				account = account.slice(colon + 1).trim()
			}
			out.push({ secret: p.secret, algorithm: p.algorithm, digits: p.digits, period: 30, issuer, account })
		}
	} catch {
		return null
	}
	return out
}
