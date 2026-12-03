// KeePass-Dateien (KDBX 3.1 und 4.x) lesen und schreiben, nur im Browser: Datei, Kennwort und
// Schlüsseldatei verlassen das Gerät nie. Dieses Modul zieht kdbxweb herein und wird deshalb nur
// bei Bedarf geladen (lib/kdbxload.js). Argon2 kommt von außen (useArgon2): im Browser aus einem
// eigenen Web Worker (WebAssembly ist nur dort erlaubt), in den Tests direkt über hash-wasm.
//
// Abbildung beim Lesen: Title, UserName, Password, URL, Notes; weitere Zeichenketten als Felder
// (geschützte verborgen); Gruppenpfad unter der Wurzel als erstes Schlagwort "A/B", KeePass-Tags
// dahinter; Papierkorb wird übersprungen; TOTP aus otp (otpauth oder key=...), TimeOtp-* und
// TOTP Seed/TOTP Settings; Kennwörter früherer Stände in den Verlauf; Anhänge als Bytes.
import * as kdbxweb from 'kdbxweb'
import { normalizeEntry, normalizeTags, HISTORY_MAX } from './vault.js'
import { kdbxKind } from './vaultimport.js'
import { parseOtpauth, totpFromInput, buildOtpauth, base32Encode, validTotp, normalizeSecret, ALGORITHMS } from './totp.js'

const { Kdbx, Credentials, ProtectedValue, KdbxError, Consts } = kdbxweb
const ErrorCodes = Consts.ErrorCodes

// Grenzen der Anhänge im Tresor (wie auf dem Server); der Aufrufer kann kleinere übergeben.
export const ATTACHMENT_MAX_FILE = 25 * 1024 * 1024
export const ATTACHMENT_MAX_PER_ITEM = 20

// Argon2 beim Schreiben: Argon2id mit 64 MiB, 6 Durchläufen und Parallelität 2. Auf einem
// Rechner gut eine halbe Sekunde, auf einem Handy wenige Sekunden.
export const EXPORT_KDF = { memory: 64 * 1024 * 1024, iterations: 6, parallelism: 2 }

// Größter Speicher, den eine Datei für Argon2 verlangen darf (sonst bricht der Browser ab).
const MAX_ARGON2_KIB = 1024 * 1024

// Felder, die das Programm selbst auswertet und nicht als eigene Felder übernimmt.
const STANDARD = new Set(['Title', 'UserName', 'Password', 'URL', 'Notes'])
const URL_FIELD = /^KP2A_URL(_\d+)?$/
const EXPIRES_FIELD = 'Expires'
const FAVORITE_TAGS = new Set(['favorite', 'favorites', 'favorit', 'favoriten'])

// --- Argon2 ---

let argon2Impl = null

// useArgon2 setzt die Rechenfunktion: (args) => Promise<Uint8Array>, args mit password, salt
// (Bytes), memory (KiB), iterations, length, parallelism, type (0 Argon2d, 2 Argon2id), version.
export function useArgon2(fn) {
	argon2Impl = fn
	kdbxweb.CryptoEngine.setArgon2Impl((password, salt, memory, iterations, length, parallelism, type, version) => {
		if (!argon2Impl) return Promise.reject(new KdbxError(ErrorCodes.NotImplemented, 'argon2'))
		if (memory > MAX_ARGON2_KIB) return Promise.reject(kdbxCode('kdbx_kdf_too_large'))
		if (version !== 0x13) return Promise.reject(kdbxCode('kdbx_unsupported'))
		return argon2Impl({ password: new Uint8Array(password), salt: new Uint8Array(salt), memory, iterations, length, parallelism, type, version })
	})
}

function kdbxCode(code) {
	const e = new Error(code)
	e.code = code
	return e
}

// errorCode übersetzt Fehler von kdbxweb in eigene Schlüssel für die Oberfläche.
export function errorCode(err) {
	if (err?.code && String(err.code).startsWith('kdbx_')) return err.code
	if (err instanceof KdbxError || err?.name === 'KdbxError') {
		switch (err.code) {
			case ErrorCodes.InvalidKey:
				return 'kdbx_wrong_key'
			case ErrorCodes.BadSignature:
				return 'kdbx_not_kdbx'
			case ErrorCodes.InvalidVersion:
			case ErrorCodes.Unsupported:
			case ErrorCodes.NotImplemented:
				return 'kdbx_unsupported'
			default:
				return 'kdbx_corrupt'
		}
	}
	return 'kdbx_corrupt'
}

// --- Öffnen ---

function toBuffer(bytes) {
	const b = bytes instanceof Uint8Array ? bytes : new Uint8Array(bytes)
	return b.buffer.slice(b.byteOffset, b.byteOffset + b.byteLength)
}

async function credentials(password, keyFile) {
	const pw = password ? ProtectedValue.fromString(password) : null
	const kf = keyFile && keyFile.length ? toBuffer(keyFile) : null
	if (!pw && !kf) throw kdbxCode('kdbx_no_key')
	const c = new Credentials(pw, kf)
	await c.ready
	return c
}

export { kdbxKind }

// openKdbx öffnet eine Datei mit Kennwort, Schlüsseldatei oder beidem.
export async function openKdbx(bytes, { password = '', keyFile = null } = {}) {
	const kind = kdbxKind(bytes)
	if (kind === 'kdb') throw kdbxCode('kdbx_kdb1')
	if (kind !== 'kdbx') throw kdbxCode('kdbx_not_kdbx')
	try {
		return await Kdbx.load(toBuffer(bytes), await credentials(password, keyFile))
	} catch (err) {
		throw kdbxCode(errorCode(err))
	}
}

// --- Lesen ---

function text(v) {
	if (v instanceof ProtectedValue) return v.getText()
	return v == null ? '' : String(v)
}

function sameUuid(a, b) {
	return !!a && !!b && String(a.id ?? a) === String(b.id ?? b)
}

function safeName(name) {
	return String(name || '').replace(/\//g, '-').trim()
}

function bytesOfBinary(b) {
	const v = b && typeof b === 'object' && 'value' in b && !(b instanceof ProtectedValue) ? b.value : b
	if (v instanceof ProtectedValue) return v.getBinary()
	if (v instanceof ArrayBuffer) return new Uint8Array(v)
	if (ArrayBuffer.isView(v)) return new Uint8Array(v.buffer, v.byteOffset, v.byteLength)
	return null
}

const mimeByExt = { txt: 'text/plain', pdf: 'application/pdf', png: 'image/png', jpg: 'image/jpeg', jpeg: 'image/jpeg', gif: 'image/gif', webp: 'image/webp', json: 'application/json', csv: 'text/csv' }

function mimeOf(name) {
	const m = /\.([a-z0-9]+)$/i.exec(name || '')
	return (m && mimeByExt[m[1].toLowerCase()]) || ''
}

function base64Bytes(s) {
	try {
		const bin = atob(String(s || '').replace(/\s/g, ''))
		const out = new Uint8Array(bin.length)
		for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i)
		return out
	} catch {
		return null
	}
}

function algorithmOf(s) {
	const a = String(s || 'SHA1').toUpperCase().replace(/^HMAC-?/, '').replace(/-/g, '')
	return ALGORITHMS.includes(a) ? a : ''
}

// keeOtp liest die Schreibweise key=...&step=30&size=6&otpHashMode=Sha256.
function keeOtp(s) {
	if (!/(^|&)key=/i.test(s)) return null
	const p = new URLSearchParams(s)
	const algorithm = algorithmOf(p.get('otpHashMode') || 'SHA1')
	const t = totpFromInput(p.get('key') || '', { algorithm, digits: Number(p.get('size') || 6), period: Number(p.get('step') || 30) })
	return t && validTotp(t) ? t : null
}

// totpOfEntry sucht den Einmalcode in den Feldern; used nennt die ausgewerteten Felder.
export function totpOfEntry(get) {
	const otp = get('otp').trim()
	if (otp) {
		const t = /^otpauth:/i.test(otp) ? parseOtpauth(otp) : keeOtp(otp)
		if (t) return { totp: { secret: t.secret, algorithm: t.algorithm, digits: t.digits, period: t.period }, used: ['otp'], converted: !!t.converted }
	}
	const secretField = ['TimeOtp-Secret-Base32', 'TimeOtp-Secret-Hex', 'TimeOtp-Secret-Base64', 'TimeOtp-Secret'].find((k) => get(k).trim())
	if (secretField) {
		const raw = get(secretField).trim()
		const algorithm = algorithmOf(get('TimeOtp-Algorithm'))
		const digits = Number(get('TimeOtp-Length') || 6)
		const period = Number(get('TimeOtp-Period') || 30)
		const hex = raw.replace(/\s/g, '')
		let secret = ''
		if (secretField.endsWith('Base32')) secret = normalizeSecret(raw)
		else {
			let bytes = null
			if (secretField.endsWith('Base64')) bytes = base64Bytes(raw)
			else if (secretField.endsWith('Hex')) bytes = /^([0-9a-f]{2})+$/i.test(hex) ? Uint8Array.from(hex.match(/../g), (h) => parseInt(h, 16)) : null
			else bytes = new TextEncoder().encode(raw)
			if (bytes?.length) secret = base32Encode(bytes)
		}
		const t = { secret, algorithm, digits, period }
		if (algorithm && validTotp(t)) {
			const used = ['TimeOtp-Algorithm', 'TimeOtp-Length', 'TimeOtp-Period', secretField].filter((k) => k === secretField || get(k))
			return { totp: t, used, converted: !secretField.endsWith('Base32') }
		}
	}
	const seed = get('TOTP Seed').trim()
	if (seed) {
		const [period, size] = get('TOTP Settings').split(';').map((x) => x.trim())
		if (size !== 'S') {
			const t = totpFromInput(seed, { digits: Number(size || 6), period: Number(period || 30) })
			if (t) return { totp: { secret: t.secret, algorithm: t.algorithm, digits: t.digits, period: t.period }, used: ['TOTP Seed', 'TOTP Settings'].filter((k) => get(k)), converted: !!t.converted }
		}
	}
	return { totp: null, used: [], converted: false }
}

function isoDate(d) {
	return d instanceof Date && !Number.isNaN(d.getTime()) ? d.toISOString().replace(/\.\d{3}Z$/, 'Z') : ''
}

// entryOf bildet einen KeePass-Eintrag ab: {type, entry, attachments, totpConverted,
// attachmentsSkipped} oder null, wenn nichts darin steht.
function entryOf(e, groupPath, limits) {
	const get = (k) => text(e.fields.get(k))
	const { totp, used, converted } = totpOfEntry(get)
	const usedSet = new Set(used)
	const urls = [get('URL').trim()].filter(Boolean)
	const fields = []
	for (const [name, value] of e.fields) {
		if (STANDARD.has(name) || usedSet.has(name)) continue
		const v = text(value)
		if (URL_FIELD.test(name) && v.trim()) {
			urls.push(v.trim())
			continue
		}
		const otpLike = name === 'otp' || name.startsWith('TimeOtp-') || name === 'TOTP Seed' || name === 'TOTP Settings'
		fields.push({ name, value: v, hidden: value instanceof ProtectedValue || otpLike })
	}
	if (e.times?.expires && isoDate(e.times.expiryTime)) fields.push({ name: EXPIRES_FIELD, value: isoDate(e.times.expiryTime), hidden: false })
	let favorite = false
	const kpTags = []
	for (const tag of e.tags || []) {
		if (FAVORITE_TAGS.has(String(tag).trim().toLowerCase())) favorite = true
		else kpTags.push(tag)
	}
	const tags = normalizeTags([groupPath, ...kpTags].filter(Boolean))
	const username = get('UserName')
	const password = get('Password')
	// Kennwörter früherer Stände, neueste zuerst, ohne Wiederholungen und ohne das jetzige.
	const history = []
	let last = password
	// KeePass legt frühere Stände ältester zuerst ab; bei gleicher Zeit gilt diese Reihenfolge.
	const states = [...(e.history || [])].reverse().sort((a, b) => (b.times?.lastModTime?.getTime?.() || 0) - (a.times?.lastModTime?.getTime?.() || 0))
	for (const h of states) {
		const p = text(h.fields.get('Password'))
		if (!p || p === last || history.some((x) => x.password === p)) continue
		history.push({ password: p, changedAt: h.times?.lastModTime?.getTime?.() || 0 })
		last = p
		if (history.length >= HISTORY_MAX) break
	}
	const notes = get('Notes')
	const title = get('Title')
	const attachments = []
	let attachmentsSkipped = 0
	for (const [name, b] of e.binaries || []) {
		const bytes = bytesOfBinary(b)
		if (!bytes || bytes.length > limits.maxFile || attachments.length >= limits.maxPerItem) {
			attachmentsSkipped++
			continue
		}
		attachments.push({ name, type: mimeOf(name), bytes })
	}
	const isNote = !username && !password && !totp && !urls.length
	if (isNote && !title && !notes && !fields.length && !attachments.length) return null
	const type = isNote ? 'note' : 'login'
	const raw = { title, notes, favorite, tags, fields, username, password, urls, totp, history }
	const out = { type, entry: normalizeEntry(raw, type) }
	if (attachments.length) out.attachments = attachments
	if (converted) out.totpConverted = true
	if (attachmentsSkipped) out.attachmentsSkipped = attachmentsSkipped
	return out
}

// kdbxToEntries liest alle Einträge einer geöffneten Datei. Ergebnis {items, trashed,
// attachmentsSkipped}: trashed zählt Einträge im Papierkorb.
export function kdbxToEntries(db, limits = {}) {
	const lim = { maxFile: limits.maxFile || ATTACHMENT_MAX_FILE, maxPerItem: limits.maxPerItem || ATTACHMENT_MAX_PER_ITEM }
	const items = []
	let trashed = 0
	let attachmentsSkipped = 0
	const bin = db.meta?.recycleBinUuid
	const count = (g) => g.entries.length + g.groups.reduce((n, x) => n + count(x), 0)
	const walk = (g, path) => {
		for (const sub of g.groups) {
			if (sameUuid(sub.uuid, bin)) {
				trashed += count(sub)
				continue
			}
			const name = safeName(sub.name)
			walk(sub, path ? (name ? `${path}/${name}` : path) : name)
		}
		for (const e of g.entries) {
			const x = entryOf(e, path, lim)
			if (!x) continue
			attachmentsSkipped += x.attachmentsSkipped || 0
			items.push(x)
		}
	}
	const root = db.getDefaultGroup()
	if (root) walk(root, '')
	return { items, trashed, attachmentsSkipped }
}

// readKdbx öffnet und liest in einem Schritt.
export async function readKdbx(bytes, opts = {}) {
	const db = await openKdbx(bytes, opts)
	const res = kdbxToEntries(db, opts.limits)
	return { ...res, version: `${db.header.versionMajor}.${db.header.versionMinor}` }
}

// --- Schreiben ---

function uniqueName(name, taken, fallback) {
	let base = String(name || '').trim() || fallback
	if (STANDARD.has(base) || base === 'otp') base = `${base} (2)`
	let n = base
	for (let i = 2; taken.has(n); i++) n = `${base} (${i})`
	taken.add(n)
	return n
}

function groupFor(db, root, path, cache) {
	const parts = String(path || '')
		.split('/')
		.map((p) => p.trim())
		.filter(Boolean)
	let g = root
	let key = ''
	for (const p of parts) {
		key += '/' + p
		if (!cache.has(key)) cache.set(key, db.createGroup(g, p))
		g = cache.get(key)
	}
	return g
}

function setStrings(entry, e, type) {
	const f = entry.fields
	f.set('Title', e.title || '')
	f.set('UserName', type === 'login' ? e.username || '' : '')
	f.set('Password', ProtectedValue.fromString(type === 'login' ? e.password || '' : ''))
	f.set('URL', type === 'login' ? e.urls?.[0] || '' : '')
	f.set('Notes', e.notes || '')
}

// entriesToKdbx schreibt Einträge ({type, entry, attachments: [{name, type, bytes}]}) als
// KDBX 4 mit Argon2id und AES-256. Ergebnis sind die Bytes der Datei.
export async function entriesToKdbx(list, { password = '', keyFile = null, name = 'FerrumNix', kdf = EXPORT_KDF } = {}) {
	const db = Kdbx.create(await credentials(password, keyFile), name)
	db.setVersion(4)
	db.setKdf(Consts.KdfId.Argon2id)
	const VT = kdbxweb.VarDictionary.ValueType
	db.header.kdfParameters.set('M', VT.UInt64, kdbxweb.Int64.from(kdf.memory))
	db.header.kdfParameters.set('I', VT.UInt64, kdbxweb.Int64.from(kdf.iterations))
	db.header.kdfParameters.set('P', VT.UInt32, kdf.parallelism)
	db.header.dataCipherUuid = new kdbxweb.KdbxUuid(Consts.CipherId.Aes)
	const root = db.getDefaultGroup()
	root.name = name
	const groups = new Map()
	for (const x of list) {
		const type = x.type === 'note' ? 'note' : 'login'
		const e = normalizeEntry(x.entry, type)
		const [first, ...rest] = e.tags
		const g = groupFor(db, root, first, groups)
		const entry = db.createEntry(g)
		const tags = [...rest]
		if (e.favorite) tags.push('favorite')
		entry.tags = tags
		// Verlauf: älteste Kennwörter zuerst als frühere Stände.
		const hist = type === 'login' ? [...e.history].reverse().sort((a, b) => (a.changedAt || 0) - (b.changedAt || 0)) : []
		for (const h of hist) {
			setStrings(entry, { ...e, password: h.password }, type)
			if (h.changedAt) entry.times.lastModTime = new Date(h.changedAt)
			entry.pushHistory()
		}
		setStrings(entry, e, type)
		entry.times.lastModTime = new Date()
		const taken = new Set()
		if (type === 'login') {
			e.urls.slice(1).forEach((u, i) => entry.fields.set(uniqueName(i ? `KP2A_URL_${i}` : 'KP2A_URL', taken, 'URL'), u))
			if (e.totp?.secret) entry.fields.set('otp', ProtectedValue.fromString(buildOtpauth(e.totp, e.title, e.username)))
		}
		let n = 0
		for (const f of e.fields) {
			n++
			if (f.name === EXPIRES_FIELD && !f.hidden) {
				const d = new Date(f.value)
				if (!Number.isNaN(d.getTime()) && /^\d{4}-\d{2}-\d{2}/.test(f.value)) {
					entry.times.expires = true
					entry.times.expiryTime = d
					continue
				}
			}
			const key = uniqueName(f.name, taken, `Field ${n}`)
			entry.fields.set(key, f.hidden ? ProtectedValue.fromString(f.value) : f.value)
		}
		const names = new Set()
		for (const a of x.attachments || []) {
			if (!a?.bytes) continue
			const binary = await db.createBinary(ProtectedValue.fromBinary(toBuffer(a.bytes)))
			let nm = String(a.name || 'file').replace(/[/\\]/g, '_') || 'file'
			const dot = nm.lastIndexOf('.')
			for (let i = 2; names.has(nm); i++) nm = dot > 0 ? `${a.name.slice(0, dot)} (${i})${a.name.slice(dot)}` : `${a.name} (${i})`
			names.add(nm)
			entry.binaries.set(nm, binary)
		}
	}
	return new Uint8Array(await db.save())
}

// newKeyFile erzeugt eine zufällige Schlüsseldatei im XML-Format 2.0 von KeePass.
export async function newKeyFile() {
	return new Uint8Array(await Credentials.createRandomKeyFile(2))
}
