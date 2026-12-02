// Hilfen des Passwort-Tresors ohne Oberfläche und ohne Verschlüsselung: Form eines Eintrags,
// Verlauf der Kennwörter, Filter, Sortierung, Schlagworte.

export const HISTORY_MAX = 5
export const TYPES = ['login', 'note']

export function emptyEntry(type = 'login') {
	const e = { title: '', notes: '', tags: [], favorite: false, fields: [] }
	if (type === 'login') Object.assign(e, { username: '', password: '', urls: [], totp: null, history: [] })
	return e
}

function str(v, max = 10000) {
	return typeof v === 'string' ? v.slice(0, max) : v == null ? '' : String(v).slice(0, max)
}

// normalizeEntry bringt einen entschlüsselten oder importierten Eintrag in die feste Form.
export function normalizeEntry(raw, type = 'login') {
	const r = raw && typeof raw === 'object' ? raw : {}
	const e = emptyEntry(type)
	e.title = str(r.title, 500)
	e.notes = str(r.notes, 30000)
	e.favorite = !!r.favorite
	e.tags = normalizeTags(r.tags)
	e.fields = Array.isArray(r.fields)
		? r.fields
				.filter((f) => f && (f.name || f.value))
				.slice(0, 50)
				.map((f) => ({ name: str(f.name, 200), value: str(f.value, 5000), hidden: !!f.hidden }))
		: []
	if (type === 'login') {
		e.username = str(r.username, 500)
		e.password = str(r.password, 2000)
		e.urls = (Array.isArray(r.urls) ? r.urls : r.urls ? [r.urls] : [])
			.map((u) => str(u, 2000).trim())
			.filter(Boolean)
			.slice(0, 20)
		e.totp = r.totp && r.totp.secret ? { secret: str(r.totp.secret, 512), algorithm: r.totp.algorithm || 'SHA1', digits: Number(r.totp.digits || 6), period: Number(r.totp.period || 30) } : null
		e.history = Array.isArray(r.history)
			? r.history
					.filter((h) => h && h.password)
					.slice(0, HISTORY_MAX)
					.map((h) => ({ password: str(h.password, 2000), changedAt: Number(h.changedAt) || 0 }))
			: []
	}
	return e
}

export function normalizeTags(tags) {
	const list = Array.isArray(tags) ? tags : typeof tags === 'string' ? tags.split(',') : []
	const out = []
	const seen = new Set()
	for (const t of list) {
		const s = str(t, 100).trim()
		if (s && !seen.has(s.toLowerCase())) {
			seen.add(s.toLowerCase())
			out.push(s)
		}
	}
	return out.slice(0, 30)
}

// withHistory: hat sich das Kennwort geändert, kommt das alte an den Anfang des Verlaufs
// (höchstens HISTORY_MAX).
export function withHistory(prev, next, now = Date.now()) {
	if (!prev || !prev.password || prev.password === next.password) return next
	const history = [{ password: prev.password, changedAt: now }, ...(prev.history || [])].slice(0, HISTORY_MAX)
	return { ...next, history }
}

export function hostOf(url) {
	try {
		return new URL(/^[a-z][a-z0-9+.-]*:/i.test(url) ? url : 'https://' + url).hostname
	} catch {
		return ''
	}
}

// openableUrl: nur http und https werden als Link angeboten; ohne Schema gilt https.
export function openableUrl(url) {
	const s = String(url || '').trim()
	if (!s) return ''
	try {
		const u = new URL(/^[a-z][a-z0-9+.-]*:/i.test(s) ? s : 'https://' + s)
		return u.protocol === 'http:' || u.protocol === 'https:' ? u.href : ''
	} catch {
		return ''
	}
}

// Kategorien der linken Leiste.
export const CATEGORIES = ['all', 'favorites', 'totp', 'notes']

// matches prüft einen Eintrag (mit .entry, .type) gegen Kategorie, Schlagwort, Gruppe und Suche.
// Gesucht wird nur in Titel, Benutzername, Adressen, Schlagworten und Namen eigener Felder,
// nie in Kennwörtern.
export function matches(item, f = {}) {
	const e = item.entry || {}
	if (f.category === 'favorites' && !e.favorite) return false
	if (f.category === 'totp' && !(e.totp && e.totp.secret)) return false
	if (f.category === 'notes' && item.type !== 'note') return false
	if (f.tag && !(e.tags || []).some((t) => t.toLowerCase() === f.tag.toLowerCase())) return false
	if (f.group !== undefined && f.group !== null && (item.groupId || '') !== f.group) return false
	if (f.owner && item.ownerId !== f.owner) return false
	const q = String(f.q || '').trim().toLowerCase()
	if (!q) return true
	const hay = [e.title, e.username, ...(e.urls || []), ...(e.tags || []), ...(e.fields || []).map((x) => x.name)]
		.filter(Boolean)
		.join('\n')
		.toLowerCase()
	return q.split(/\s+/).every((w) => hay.includes(w))
}

export function sortItems(list) {
	return [...list].sort((a, b) => {
		const ta = (a.entry?.title || '').toLowerCase()
		const tb = (b.entry?.title || '').toLowerCase()
		return ta.localeCompare(tb) || String(a.id).localeCompare(String(b.id))
	})
}

export function allTags(items) {
	const m = new Map()
	for (const it of items) for (const t of it.entry?.tags || []) if (!m.has(t.toLowerCase())) m.set(t.toLowerCase(), t)
	return [...m.values()].sort((a, b) => a.localeCompare(b))
}

export function counts(items) {
	return {
		all: items.length,
		favorites: items.filter((i) => i.entry?.favorite).length,
		totp: items.filter((i) => i.entry?.totp?.secret).length,
		notes: items.filter((i) => i.type === 'note').length
	}
}

// initial: Anfangsbuchstabe für das Symbol eines Eintrags.
export function initial(item) {
	const t = (item.entry?.title || hostOf(item.entry?.urls?.[0] || '') || '?').trim()
	return (t[0] || '?').toUpperCase()
}

// Automatisches Sperren: Auswahl in den Einstellungen (Minuten, 0 nie).
export const AUTOLOCK_CHOICES = [1, 5, 15, 30, 60, 240, 0]

// copyTitle: Titel einer Kopie, etwa "Bank (Kopie)"; suffix kommt übersetzt aus der Oberfläche.
export function copyTitle(title, suffix = '(copy)') {
	const t = String(title || '').trim()
	return t ? `${t} ${suffix}` : suffix
}

// quickCopyKey: Taste in der Liste für schnelles Kopieren (u Benutzername, p Kennwort, c Code),
// nur ohne Strg, Alt und Meta und nicht in Eingabefeldern.
export function quickCopyKey(e) {
	if (!e || e.ctrlKey || e.altKey || e.metaKey) return null
	const k = String(e.key || '').toLowerCase()
	return k === 'u' ? 'username' : k === 'p' ? 'password' : k === 'c' ? 'totp' : null
}
