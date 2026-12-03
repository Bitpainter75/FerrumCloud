// Import und Export des Passwort-Tresors ohne Verschlüsselung: JSON-Export von Bitwarden bzw.
// Vaultwarden (unverschlüsselt) und CSV aus Bitwarden, Chrome, Firefox und KeePassXC. KeePass-
// Dateien (.kdbx) liest und schreibt lib/kdbx.js, hier steht nur die Erkennung.
// Ergebnis ist eine Liste von {type, entry} in der Form aus lib/vault.js.
import { normalizeEntry, normalizeTags } from './vault.js'
import { parseOtpauth, totpFromInput, buildOtpauth } from './totp.js'

// totpOf liest ein TOTP-Feld (Geheimnis oder otpauth-Adresse); ein Geheimnis, das kein Base32 ist,
// gilt als Hex oder Text und wird umgewandelt; Unbrauchbares bleibt als Feld.
function totpOf(text) {
	const s = String(text || '').trim()
	if (!s) return null
	return /^otpauth:/i.test(s) ? parseOtpauth(s) : totpFromInput(s)
}

// login baut einen Eintrag. Ein Schlüssel, der kein Base32 ist (Hex oder einfacher Text), wird
// umgewandelt; totpConverted zählt das für die Zusammenfassung des Imports.
function login(fields, extra = {}) {
	const t = totpOf(fields.totp)
	const e = normalizeEntry({ ...fields, totp: t }, 'login')
	if (fields.totp && !t) e.fields.push({ name: 'TOTP', value: String(fields.totp), hidden: true })
	const out = { type: 'login', entry: { ...e, ...extra } }
	if (t?.converted) out.totpConverted = true
	return out
}

// --- Bitwarden JSON ---

export function parseBitwardenJson(text) {
	let data
	try {
		data = JSON.parse(text)
	} catch {
		throw new Error('bad_json')
	}
	if (!data || !Array.isArray(data.items)) throw new Error('bad_format')
	if (data.encrypted) throw new Error('encrypted_export')
	const folders = new Map((data.folders || []).map((f) => [f.id, f.name]))
	const collections = new Map((data.collections || []).map((c) => [c.id, c.name]))
	const out = []
	for (const it of data.items) {
		if (!it || typeof it !== 'object') continue
		const tags = []
		if (it.folderId && folders.get(it.folderId)) tags.push(folders.get(it.folderId))
		for (const cid of it.collectionIds || []) if (collections.get(cid)) tags.push(collections.get(cid))
		const fields = (it.fields || []).map((f) => ({ name: f.name || '', value: f.value == null ? '' : String(f.value), hidden: f.type === 1 }))
		const common = { title: it.name || '', notes: it.notes || '', favorite: !!it.favorite, tags: normalizeTags(tags), fields }
		if (it.type === 1 && it.login) {
			const l = it.login
			const history = (it.passwordHistory || []).map((h) => ({ password: h.password, changedAt: Date.parse(h.lastUsedDate) || 0 }))
			out.push(
				login({ ...common, username: l.username || '', password: l.password || '', urls: (l.uris || []).map((u) => u.uri).filter(Boolean), totp: l.totp || '', history })
			)
		} else if (it.type === 2) {
			out.push({ type: 'note', entry: normalizeEntry(common, 'note') })
		} else if (it.type === 3 && it.card) {
			// Karten gibt es im Tresor nicht: als Notiz mit verborgenen Feldern.
			const c = it.card
			const cf = [
				['cardholderName', c.cardholderName, false],
				['brand', c.brand, false],
				['number', c.number, true],
				['expMonth', c.expMonth, false],
				['expYear', c.expYear, false],
				['code', c.code, true]
			]
				.filter(([, v]) => v)
				.map(([name, value, hidden]) => ({ name, value: String(value), hidden }))
			out.push({ type: 'note', entry: normalizeEntry({ ...common, fields: [...cf, ...fields] }, 'note') })
		} else if (it.type === 4 && it.identity) {
			const idf = Object.entries(it.identity)
				.filter(([, v]) => v)
				.map(([name, value]) => ({ name, value: String(value), hidden: name === 'ssn' || name === 'passportNumber' }))
			out.push({ type: 'note', entry: normalizeEntry({ ...common, fields: [...idf, ...fields] }, 'note') })
		}
	}
	return out
}

// toBitwardenJson schreibt Einträge im Format des unverschlüsselten Bitwarden-Exports;
// Schlagworte werden zu Ordnern (der erste je Eintrag).
export function toBitwardenJson(list) {
	const folderIds = new Map()
	const folders = []
	const uuid = () => globalThis.crypto.randomUUID ? globalThis.crypto.randomUUID() : Math.random().toString(36).slice(2)
	const items = list.map(({ type, entry: e }) => {
		let folderId = null
		const tag = (e.tags || [])[0]
		if (tag) {
			if (!folderIds.has(tag)) {
				const id = uuid()
				folderIds.set(tag, id)
				folders.push({ id, name: tag })
			}
			folderId = folderIds.get(tag)
		}
		const base = {
			id: uuid(),
			organizationId: null,
			folderId,
			type: type === 'note' ? 2 : 1,
			reprompt: 0,
			name: e.title || '',
			notes: e.notes || null,
			favorite: !!e.favorite,
			fields: (e.fields || []).map((f) => ({ name: f.name, value: f.value, type: f.hidden ? 1 : 0, linkedId: null })),
			collectionIds: null
		}
		if (type === 'note') return { ...base, secureNote: { type: 0 } }
		return {
			...base,
			login: {
				uris: (e.urls || []).map((u) => ({ match: null, uri: u })),
				username: e.username || null,
				password: e.password || null,
				totp: e.totp?.secret ? buildOtpauth(e.totp, e.title, e.username) : null
			},
			passwordHistory: (e.history || []).map((h) => ({ lastUsedDate: new Date(h.changedAt || 0).toISOString(), password: h.password }))
		}
	})
	return JSON.stringify({ encrypted: false, folders, items }, null, 2)
}

// --- CSV ---

// parseCsv liest CSV nach RFC 4180 (Anführungszeichen, Zeilenumbrüche in Feldern, "" als ").
// Trennzeichen Komma, wahlweise Semikolon oder Tab, wenn die Kopfzeile es nahelegt.
export function parseCsv(text) {
	const s = String(text || '').replace(/^﻿/, '')
	const firstLine = s.split(/\r?\n/, 1)[0] || ''
	const count = (c) => firstLine.split(c).length - 1
	const sep = count(';') > count(',') ? ';' : count('\t') > count(',') ? '\t' : ','
	const rows = []
	let row = []
	let field = ''
	let quoted = false
	for (let i = 0; i < s.length; i++) {
		const c = s[i]
		if (quoted) {
			if (c === '"') {
				if (s[i + 1] === '"') {
					field += '"'
					i++
				} else quoted = false
			} else field += c
		} else if (c === '"' && field === '') quoted = true
		else if (c === sep) {
			row.push(field)
			field = ''
		} else if (c === '\n' || c === '\r') {
			if (c === '\r' && s[i + 1] === '\n') i++
			row.push(field)
			field = ''
			if (row.length > 1 || row[0] !== '') rows.push(row)
			row = []
		} else field += c
	}
	if (field !== '' || row.length) {
		row.push(field)
		if (row.length > 1 || row[0] !== '') rows.push(row)
	}
	return rows
}

// csvFormat erkennt die Herkunft an der Kopfzeile.
export function csvFormat(header) {
	const h = header.map((x) => x.trim().toLowerCase())
	const has = (...k) => k.every((x) => h.includes(x))
	if (has('login_uri', 'login_username', 'login_password')) return 'bitwarden'
	if (has('title', 'username', 'password', 'url') && (h.includes('group') || h.includes('totp'))) return 'keepassxc'
	if (has('url', 'username', 'password') && (h.includes('httprealm') || h.includes('guid'))) return 'firefox'
	if (has('name', 'url', 'username', 'password')) return 'chrome'
	if (has('url', 'username', 'password')) return 'chrome'
	return ''
}

export function parseCsvImport(text) {
	const rows = parseCsv(text)
	if (rows.length < 1) throw new Error('bad_format')
	const header = rows[0]
	const format = csvFormat(header)
	if (!format) throw new Error('bad_format')
	const idx = {}
	header.forEach((k, i) => (idx[k.trim().toLowerCase()] = i))
	const get = (r, k) => (idx[k] === undefined ? '' : (r[idx[k]] ?? ''))
	const out = []
	for (const r of rows.slice(1)) {
		if (format === 'bitwarden') {
			const type = get(r, 'type') === 'note' ? 'note' : 'login'
			const fields = String(get(r, 'fields'))
				.split(/\r?\n/)
				.filter(Boolean)
				.map((line) => {
					const p = line.indexOf(': ')
					return p >= 0 ? { name: line.slice(0, p), value: line.slice(p + 2), hidden: false } : { name: line, value: '', hidden: false }
				})
			const common = { title: get(r, 'name'), notes: get(r, 'notes'), favorite: get(r, 'favorite') === '1', tags: normalizeTags(get(r, 'folder') ? [get(r, 'folder')] : []), fields }
			if (type === 'note') out.push({ type, entry: normalizeEntry(common, 'note') })
			else
				out.push(login({ ...common, username: get(r, 'login_username'), password: get(r, 'login_password'), urls: String(get(r, 'login_uri')).split(',').map((x) => x.trim()).filter(Boolean), totp: get(r, 'login_totp') }))
		} else if (format === 'keepassxc') {
			const group = String(get(r, 'group')).replace(/^Root\/?/, '')
			out.push(login({ title: get(r, 'title'), username: get(r, 'username'), password: get(r, 'password'), urls: get(r, 'url') ? [get(r, 'url')] : [], notes: get(r, 'notes'), totp: get(r, 'totp'), tags: normalizeTags(group ? [group] : []) }))
		} else if (format === 'firefox') {
			const url = get(r, 'url')
			out.push(login({ title: hostTitle(url), username: get(r, 'username'), password: get(r, 'password'), urls: url ? [url] : [] }))
		} else {
			const url = get(r, 'url')
			out.push(login({ title: get(r, 'name') || hostTitle(url), username: get(r, 'username'), password: get(r, 'password'), urls: url ? [url] : [], notes: get(r, 'note') || get(r, 'notes') }))
		}
	}
	return { format, items: out.filter((x) => x.entry.title || x.entry.username || x.entry.password || x.entry.notes) }
}

function hostTitle(url) {
	try {
		return new URL(url).hostname.replace(/^www\./, '')
	} catch {
		return url || ''
	}
}

// kdbxKind sieht an den ersten Bytes, ob eine Datei eine KeePass-Datenbank ist: 'kdbx'
// (KDBX 3.1 und 4.x, gelesen über lib/kdbx.js), 'kdb' (KeePass 1, nicht unterstützt) oder ''.
export function kdbxKind(bytes) {
	const b = bytes instanceof Uint8Array ? bytes : new Uint8Array(bytes || [])
	if (b.length < 8) return ''
	const u32 = (i) => (b[i] | (b[i + 1] << 8) | (b[i + 2] << 16) | (b[i + 3] << 24)) >>> 0
	if (u32(0) !== 0x9aa2d903) return ''
	if (u32(4) === 0xb54bfb67) return 'kdbx'
	if (u32(4) === 0xb54bfb65) return 'kdb'
	return ''
}

// parseImport erkennt JSON oder CSV am Inhalt.
export function parseImport(text) {
	const t = String(text || '').trim()
	if (t.startsWith('{')) return { format: 'bitwarden-json', items: parseBitwardenJson(t) }
	return parseCsvImport(t)
}
