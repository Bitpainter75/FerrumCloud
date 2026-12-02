// Zustand des Passwort-Tresors in der Oberfläche: entsperrt oder nicht, entschlüsselte Einträge,
// Gruppen, Freigaben. Die Schlüssel liegen nur im Speicher dieser Seite (session, außerhalb des
// Svelte-Zustands); Neuladen, Sperren, Abmelden und ein Wechsel des Kontos vergessen sie.
import { api, get, post } from './api.js'
import {
	aad,
	createVault,
	cryptoAvailable,
	decryptGroupName,
	decryptItem,
	encryptGroupName,
	encryptItem,
	importVaultKey,
	newId,
	newKeyPair,
	newRawKey,
	newRecovery,
	openPrivateKey,
	shareUnwrap,
	shareWrap,
	unwrapGroupKey,
	unwrapItemKey,
	unwrapWithPassword,
	unwrapWithRecovery,
	wrapGroupKey,
	wrapItemKey,
	wrapWithPassword
} from './vaultcrypto.js'
import { normalizeEntry, withHistory } from './vault.js'

const base = '/m/vault'

export const vault = $state({
	// idle, loading, insecure, nosetup, locked, unlocked, error
	status: 'idle',
	state: null,
	error: '',
	items: [],
	groups: [],
	shares: [],
	shared: { items: [], groups: [], owners: [], pending: [] },
	people: null,
	// Hinweise nach dem Entsperren (Hintergrundarbeit für Freigaben).
	busy: false
})

// session: Schlüssel der Sitzung. material: die verpackten Schlüssel vom Server (für neues
// Verpacken bei Kennwortwechsel und neuem Wiederherstellungsschlüssel).
let session = null

export function isUnlocked() {
	return !!session && vault.status === 'unlocked'
}

// ownPublicKey: der eigene öffentliche Schlüssel (für den Fingerabdruck in den Einstellungen).
export function ownPublicKey() {
	return session?.material?.publicKey || ''
}

export function sessionUserId() {
	return session?.uid ?? 0
}

// --- Laden und Entsperren ---

export async function loadVaultState(me) {
	if (!cryptoAvailable()) {
		vault.status = 'insecure'
		return
	}
	if (session && me && session.uid !== me.id) lockVault()
	if (vault.status === 'idle' || vault.status === 'error') vault.status = 'loading'
	try {
		const st = await get(base + '/state')
		vault.state = st
		if (session && session.uid !== st.userId) lockVault()
		if (!st.exists) {
			lockVault()
			vault.status = 'nosetup'
		} else vault.status = session ? 'unlocked' : 'locked'
		vault.error = ''
	} catch (err) {
		vault.status = 'error'
		vault.error = err?.code || 'unknown'
	}
}

export async function setupVault(password) {
	const uid = vault.state.userId
	const v = await createVault(password, uid)
	await post(base + '/setup', { password, ...v.payload })
	session = newSession(uid, v.vaultKey, v.privateKey, { ...v.payload, passwordStale: false })
	vault.state = { ...vault.state, exists: true, hasKeyPair: true, passwordStale: false }
	vault.status = 'unlocked'
	startAutolock()
	await reloadAll()
	return v.recoveryText
}

function newSession(uid, vaultKey, privateKey, material) {
	return { uid, vaultKey, privateKey, material, groupKeys: new Map(), itemKeys: new Map(), sharedGroupKeys: new Map() }
}

// Die verpackten Schlüssel bleiben kurz im Speicher, damit ein Tippfehler im Kennwort nicht
// gleich einen neuen Code des zweiten Faktors verlangt.
let cachedMaterial = null

async function fetchMaterial(code) {
	if (cachedMaterial && cachedMaterial.until > Date.now() && cachedMaterial.uid === vault.state?.userId) return cachedMaterial.m
	const m = await post(base + '/unlock', { code: code || '' })
	cachedMaterial = { m, uid: vault.state?.userId, until: Date.now() + 2 * 60000 }
	return m
}

async function openSession(raw, material) {
	const uid = vault.state.userId
	const vaultKey = await importVaultKey(raw)
	raw.fill(0)
	let privateKey = null
	if (material.privateWrap) {
		privateKey = await openPrivateKey(vaultKey, material.privateWrap, uid)
	} else {
		// Tresor aus der Zeit vor dem Teilen: Schlüsselpaar jetzt anlegen.
		const pair = await newKeyPair(vaultKey, uid)
		await api('PUT', base + '/keypair', { publicKey: pair.publicKey, privateWrap: pair.privateWrap })
		privateKey = pair.privateKey
		material = { ...material, publicKey: pair.publicKey, privateWrap: pair.privateWrap }
	}
	session = newSession(uid, vaultKey, privateKey, material)
	cachedMaterial = null
	vault.status = 'unlocked'
	vault.state = { ...vault.state, hasKeyPair: true }
	startAutolock()
	await reloadAll()
	maintenance().catch(() => {})
}

// unlockWithPassword: falsches Kennwort ergibt den Fehler wrong_password (lokal erkannt).
export async function unlockWithPassword(password, code) {
	const m = await fetchMaterial(code)
	if (m.passwordStale) {
		const e = new Error('password_stale')
		e.code = 'password_stale'
		throw e
	}
	let raw
	try {
		raw = await unwrapWithPassword(m, password, vault.state.userId)
	} catch {
		const e = new Error('wrong_password')
		e.code = 'wrong_password'
		throw e
	}
	await openSession(raw, m)
}

// unlockWithRecovery öffnet mit dem Wiederherstellungsschlüssel und verpackt danach mit dem
// aktuellen Anmeldekennwort neu (der Server prüft das Kennwort).
export async function unlockWithRecovery(text, password, code) {
	const m = await fetchMaterial(code)
	let raw
	try {
		raw = await unwrapWithRecovery(m, text, vault.state.userId)
	} catch {
		const e = new Error('wrong_recovery')
		e.code = 'wrong_recovery'
		throw e
	}
	const pw = await wrapWithPassword(raw, password, vault.state.userId)
	await post(base + '/rewrap', { password, ...pw })
	vault.state = { ...vault.state, passwordStale: false }
	await openSession(raw, { ...m, ...pw, passwordStale: false })
}

export function lockVault() {
	session = null
	cachedMaterial = null
	stopAutolock()
	vault.items = []
	vault.groups = []
	vault.shares = []
	vault.shared = { items: [], groups: [], owners: [], pending: [] }
	vault.people = null
	if (vault.status === 'unlocked') vault.status = 'locked'
}

// --- Automatisches Sperren ---

let lastActivity = Date.now()
let autolockTimer = null
const touch = () => (lastActivity = Date.now())

function startAutolock() {
	stopAutolock()
	lastActivity = Date.now()
	if (typeof window === 'undefined') return
	for (const ev of ['pointerdown', 'keydown', 'wheel', 'touchstart']) window.addEventListener(ev, touch, { passive: true })
	autolockTimer = setInterval(() => {
		const min = Number(vault.state?.autolockMinutes ?? 15)
		if (min > 0 && Date.now() - lastActivity > min * 60000) lockVault()
	}, 10000)
}

function stopAutolock() {
	if (autolockTimer) clearInterval(autolockTimer)
	autolockTimer = null
	if (typeof window === 'undefined') return
	for (const ev of ['pointerdown', 'keydown', 'wheel', 'touchstart']) window.removeEventListener(ev, touch)
}

// --- Daten laden und entschlüsseln ---

export async function reloadAll() {
	if (!session) return
	const s = session
	const [items, groups, shares, shared] = await Promise.all([
		get(base + '/items'),
		get(base + '/groups'),
		get(base + '/shares'),
		get(base + '/shared')
	])
	if (session !== s) return
	const gl = []
	for (const g of groups.groups) {
		try {
			const key = await unwrapGroupKey(s.vaultKey, s.uid, g.id, g.keyWrap)
			s.groupKeys.set(g.id, key)
			gl.push({ ...g, own: true, ownerId: s.uid, name: await decryptGroupName(key, s.uid, g.id, g.name) })
		} catch {
			gl.push({ ...g, own: true, ownerId: s.uid, name: '?', broken: true })
		}
	}
	const il = []
	for (const it of items.items) il.push(await decryptOwn(s, it))
	// Geteilte Gruppen und Einträge.
	const owners = new Map((shared.owners || []).map((o) => [o.id, o.username]))
	const sg = []
	for (const g of shared.groups) {
		try {
			const key = await shareUnwrap(s.privateKey, g.wrapped, aad.shareGroup(g.ownerId, g.id, g.keyVersion))
			s.sharedGroupKeys.set(g.id, key)
			sg.push({ ...g, own: false, ownerName: owners.get(g.ownerId) || '', name: await decryptGroupName(key, g.ownerId, g.id, g.name) })
		} catch {
			sg.push({ ...g, own: false, ownerName: owners.get(g.ownerId) || '', name: '?', broken: true })
		}
	}
	const si = []
	for (const it of shared.items) {
		const out = { id: it.id, ownerId: it.ownerId, ownerName: owners.get(it.ownerId) || '', own: false, groupId: it.groupId, type: it.type, revision: it.revision, createdAt: it.createdAt, updatedAt: it.updatedAt }
		try {
			let ik
			if (it.wrapped) ik = await shareUnwrap(s.privateKey, it.wrapped, aad.shareItem(it.ownerId, it.id))
			else ik = await unwrapItemKey(s.sharedGroupKeys.get(it.groupId), it.ownerId, it.id, it.keyWrap)
			out.entry = normalizeEntry(await decryptItem(ik, it.ownerId, it.id, it.data), it.type)
		} catch {
			out.entry = normalizeEntry({}, it.type)
			out.broken = true
		}
		// Gruppen des Besitzers, die nicht geteilt sind, zeigt der Empfänger nicht.
		if (!s.sharedGroupKeys.has(it.groupId)) out.groupId = ''
		si.push(out)
	}
	if (session !== s) return
	vault.groups = gl
	vault.items = il
	vault.shares = shares.shares
	vault.shared = { items: si, groups: sg, owners: [...owners].map(([id, username]) => ({ id, username })), pending: shared.pending || [] }
}

async function decryptOwn(s, it) {
	const out = { id: it.id, ownerId: s.uid, own: true, groupId: it.groupId, type: it.type, revision: it.revision, createdAt: it.createdAt, updatedAt: it.updatedAt }
	try {
		const wrapping = it.groupId ? s.groupKeys.get(it.groupId) : s.vaultKey
		const ik = await unwrapItemKey(wrapping, s.uid, it.id, it.keyWrap)
		s.itemKeys.set(it.id, ik)
		out.entry = normalizeEntry(await decryptItem(ik, s.uid, it.id, it.data), it.type)
	} catch {
		out.entry = normalizeEntry({}, it.type)
		out.broken = true
	}
	return out
}

function requireSession() {
	if (!session) {
		const e = new Error('vault_locked')
		e.code = 'vault_locked'
		throw e
	}
	return session
}

function wrappingFor(s, groupId) {
	if (!groupId) return s.vaultKey
	const k = s.groupKeys.get(groupId)
	if (!k) throw new Error('group_not_found')
	return k
}

// --- Einträge ---

// saveItem legt an (ohne id) oder ändert. Bei Änderungen kommt ein geändertes Kennwort in den
// Verlauf. Liefert den neuen Stand.
export async function saveItem({ id, type, groupId = '', entry }) {
	const s = requireSession()
	if (!id) {
		const nid = newId()
		const ik = newRawKey()
		const e = normalizeEntry(entry, type)
		const body = {
			id: nid,
			groupId,
			type,
			keyWrap: await wrapItemKey(wrappingFor(s, groupId), s.uid, nid, ik),
			data: await encryptItem(ik, s.uid, nid, e)
		}
		const res = await post(base + '/items', body)
		s.itemKeys.set(nid, ik)
		const item = { id: nid, ownerId: s.uid, own: true, groupId, type, revision: res.revision, createdAt: res.createdAt, updatedAt: res.updatedAt, entry: e }
		vault.items = [...vault.items, item]
		return item
	}
	const cur = vault.items.find((i) => i.id === id)
	if (!cur) throw new Error('not_found')
	const ik = s.itemKeys.get(id)
	if (!ik) throw new Error('vault_broken')
	let e = normalizeEntry(entry, cur.type)
	if (cur.type === 'login') e = withHistory(cur.entry, e)
	const res = await api('PUT', `${base}/items/${encodeURIComponent(id)}`, {
		groupId,
		type: cur.type,
		keyWrap: await wrapItemKey(wrappingFor(s, groupId), s.uid, id, ik),
		data: await encryptItem(ik, s.uid, id, e),
		revision: cur.revision
	})
	const item = { ...cur, groupId, revision: res.revision, updatedAt: res.updatedAt, entry: e }
	vault.items = vault.items.map((i) => (i.id === id ? item : i))
	return item
}

export async function deleteItem(id) {
	requireSession()
	await api('DELETE', `${base}/items/${encodeURIComponent(id)}`)
	session?.itemKeys.delete(id)
	vault.items = vault.items.filter((i) => i.id !== id)
	vault.shares = vault.shares.filter((x) => !(x.kind === 'item' && x.targetId === id))
}

// importEntries legt viele Einträge an (je Anfrage höchstens 500).
export async function importEntries(list, groupId = '', onprogress) {
	const s = requireSession()
	let done = 0
	for (let i = 0; i < list.length; i += 200) {
		const chunk = list.slice(i, i + 200)
		const body = []
		for (const x of chunk) {
			const nid = newId()
			const ik = newRawKey()
			const e = normalizeEntry(x.entry, x.type)
			body.push({ id: nid, groupId, type: x.type, keyWrap: await wrapItemKey(wrappingFor(s, groupId), s.uid, nid, ik), data: await encryptItem(ik, s.uid, nid, e) })
			s.itemKeys.set(nid, ik)
		}
		await post(base + '/items/batch', { items: body })
		done += chunk.length
		onprogress?.(done)
	}
	await reloadAll()
	return done
}

// --- Gruppen ---

export async function createGroup(name) {
	const s = requireSession()
	const id = newId()
	const key = newRawKey()
	const g = await post(base + '/groups', {
		id,
		keyWrap: await wrapGroupKey(s.vaultKey, s.uid, id, key),
		name: await encryptGroupName(key, s.uid, id, name)
	})
	s.groupKeys.set(id, key)
	const out = { ...g, own: true, ownerId: s.uid, name }
	vault.groups = [...vault.groups, out]
	return out
}

export async function renameGroup(id, name) {
	const s = requireSession()
	const g = vault.groups.find((x) => x.id === id)
	const key = s.groupKeys.get(id)
	const res = await api('PUT', `${base}/groups/${encodeURIComponent(id)}`, { name: await encryptGroupName(key, s.uid, id, name), revision: g.revision })
	vault.groups = vault.groups.map((x) => (x.id === id ? { ...x, ...res, name } : x))
}

// deleteGroup nimmt die Einträge vorher heraus (privat) und löscht dann die Gruppe.
export async function deleteGroup(id) {
	requireSession()
	for (const it of vault.items.filter((i) => i.groupId === id)) await saveItem({ id: it.id, type: it.type, groupId: '', entry: it.entry })
	await api('DELETE', `${base}/groups/${encodeURIComponent(id)}`)
	session?.groupKeys.delete(id)
	vault.groups = vault.groups.filter((g) => g.id !== id)
	vault.shares = vault.shares.filter((x) => !(x.kind === 'group' && x.targetId === id))
}

export async function moveItem(id, groupId) {
	const it = vault.items.find((i) => i.id === id)
	if (!it || (it.groupId || '') === (groupId || '')) return it
	return saveItem({ id, type: it.type, groupId: groupId || '', entry: it.entry })
}

// rotateGroup erneuert den Schlüssel einer Gruppe (nach dem Entfernen eines Empfängers): neuer
// Schlüssel, alle Eintragsschlüssel der Gruppe neu verpackt, Schlüssel für die verbliebenen
// Empfänger neu verpackt.
export async function rotateGroup(id) {
	const s = requireSession()
	const g = vault.groups.find((x) => x.id === id)
	if (!g) return
	const [items, shares, people] = await Promise.all([get(base + '/items'), get(base + '/shares'), loadPeople(true)])
	const key = newRawKey()
	const version = g.keyVersion + 1
	const body = {
		keyWrap: await wrapGroupKey(s.vaultKey, s.uid, id, key),
		name: await encryptGroupName(key, s.uid, id, g.name),
		keyVersion: version,
		items: [],
		shareKeys: []
	}
	for (const it of items.items.filter((x) => x.groupId === id)) {
		let ik = s.itemKeys.get(it.id)
		if (!ik) ik = await unwrapItemKey(s.groupKeys.get(id), s.uid, it.id, it.keyWrap)
		body.items.push({ id: it.id, keyWrap: await wrapItemKey(key, s.uid, it.id, ik) })
	}
	const pubs = new Map(people.users.filter((u) => u.publicKey).map((u) => [u.id, u.publicKey]))
	for (const sh of shares.shares.filter((x) => x.kind === 'group' && x.targetId === id)) {
		for (const m of sh.members) {
			const pk = pubs.get(m.userId)
			if (!pk) continue
			body.shareKeys.push({ shareId: sh.id, userId: m.userId, wrapped: await shareWrap(pk, key, aad.shareGroup(s.uid, id, version)) })
		}
	}
	await post(`${base}/groups/${encodeURIComponent(id)}/rotate`, body)
	s.groupKeys.set(id, key)
}

// --- Teilen ---

export async function loadPeople(fresh = false) {
	if (vault.people && !fresh) return vault.people
	const p = await get(base + '/people')
	vault.people = p
	return p
}

function rawKeyFor(s, kind, targetId) {
	return kind === 'item' ? s.itemKeys.get(targetId) : s.groupKeys.get(targetId)
}

function labelFor(s, kind, targetId) {
	if (kind === 'item') return aad.shareItem(s.uid, targetId)
	const g = vault.groups.find((x) => x.id === targetId)
	return aad.shareGroup(s.uid, targetId, g?.keyVersion || 1)
}

// shareTarget gibt einen Eintrag oder eine Gruppe einem Konto ({userId}) oder einer Gruppe von
// Konten ({groupId}) frei; Schlüssel für alle, die schon ein Schlüsselpaar haben, gleich mit.
export async function shareTarget(kind, targetId, recipient) {
	const s = requireSession()
	const people = await loadPeople(true)
	const raw = rawKeyFor(s, kind, targetId)
	if (!raw) throw new Error('not_found')
	const ids = recipient.userId ? [recipient.userId] : people.groups.find((g) => g.id === recipient.groupId)?.memberIds || []
	const keys = []
	const version = kind === 'group' ? vault.groups.find((x) => x.id === targetId)?.keyVersion || 1 : 1
	for (const uid of ids) {
		if (uid === s.uid) continue
		const u = people.users.find((x) => x.id === uid)
		if (!u?.publicKey) continue
		keys.push({ userId: uid, wrapped: await shareWrap(u.publicKey, raw, labelFor(s, kind, targetId)), keyVersion: version })
	}
	const share = await post(base + '/shares', { kind, targetId, ...(recipient.userId ? { userId: recipient.userId } : { groupId: recipient.groupId }), keys })
	vault.shares = [...vault.shares, share]
	return share
}

// revokeShare beendet eine Freigabe; bei Gruppen wird danach der Schlüssel erneuert.
export async function revokeShare(shareId) {
	requireSession()
	const sh = vault.shares.find((x) => x.id === shareId)
	const res = await api('DELETE', `${base}/shares/${shareId}`)
	vault.shares = vault.shares.filter((x) => x.id !== shareId)
	if (res?.rotate && sh) await rotateGroup(sh.targetId)
	await reloadAll()
}

// maintenance läuft nach dem Entsperren im Hintergrund: Gruppen mit zu erneuerndem Schlüssel
// erneuern, dann fehlende Schlüssel für Empfänger verpacken (neue Mitglieder, später
// eingerichtete Tresore).
export async function maintenance() {
	const s = requireSession()
	vault.busy = true
	try {
		let p = await get(base + '/pending')
		if (p.rotate.length) {
			for (const gid of p.rotate) await rotateGroup(gid)
			p = await get(base + '/pending')
		}
		const keys = []
		for (const k of p.pending) {
			const raw = rawKeyFor(s, k.kind, k.targetId)
			if (!raw) continue
			const label = k.kind === 'item' ? aad.shareItem(s.uid, k.targetId) : aad.shareGroup(s.uid, k.targetId, k.keyVersion)
			try {
				keys.push({ shareId: k.shareId, userId: k.userId, keyVersion: k.keyVersion, wrapped: await shareWrap(k.publicKey, raw, label) })
			} catch {
				// Unbrauchbarer öffentlicher Schlüssel: dieses Konto bleibt wartend.
			}
		}
		if (keys.length) await post(base + '/sharekeys', { keys })
		if (p.rotate.length) await reloadAll()
		else if (keys.length) {
			const shares = await get(base + '/shares')
			if (session === s) vault.shares = shares.shares
		}
	} finally {
		vault.busy = false
	}
}

// --- Einstellungen, Wiederherstellung, Kennwort ---

export async function saveVaultSettings(values) {
	const res = await api('PUT', base + '/settings', values)
	vault.state = { ...vault.state, ...res }
	return res
}

// renewRecovery erzeugt einen neuen Wiederherstellungsschlüssel; braucht das Anmeldekennwort.
export async function renewRecovery(password) {
	const s = requireSession()
	let raw
	try {
		raw = await unwrapWithPassword(s.material, password, s.uid)
	} catch {
		const e = new Error('wrong_password')
		e.code = 'wrong_password'
		throw e
	}
	try {
		const rec = await newRecovery(raw, s.uid)
		await api('PUT', base + '/recovery', { password, recoverySalt: rec.recoverySalt, recoveryWrap: rec.recoveryWrap })
		s.material = { ...s.material, recoverySalt: rec.recoverySalt, recoveryWrap: rec.recoveryWrap }
		return rec.text
	} finally {
		raw.fill(0)
	}
}

// passwordChangeWrap verpackt den Tresor-Schlüssel für ein neues Kennwort (Seite "Kennwort
// ändern"). Ohne Tresor oder mit ungültiger Verpackung null. Ohne offene Sitzung holt es die
// verpackten Schlüssel, wenn dafür kein Code nötig ist; sonst Fehler vault_locked.
export async function passwordChangeWrap(oldPassword, newPassword) {
	const st = await get(base + '/state')
	if (!st.exists || st.passwordStale) return null
	let material = session?.uid === st.userId ? session.material : null
	if (!material) {
		if (st.requireTotp) {
			const e = new Error('vault_locked')
			e.code = 'vault_locked'
			throw e
		}
		material = await post(base + '/unlock', { code: '' })
	}
	let raw
	try {
		raw = await unwrapWithPassword(material, oldPassword, st.userId)
	} catch {
		// Das alte Kennwort öffnet den Tresor nicht: der Server lehnt es ohnehin ab.
		const e = new Error('invalid_password')
		e.code = 'invalid_password'
		throw e
	}
	try {
		const w = await wrapWithPassword(raw, newPassword, st.userId)
		return { wrap: w, apply: () => session && session.uid === st.userId && (session.material = { ...session.material, ...w }) }
	} finally {
		raw.fill(0)
	}
}

export async function resetVault(password) {
	await post(base + '/reset', { password })
	lockVault()
	vault.state = { ...vault.state, exists: false }
	vault.status = 'nosetup'
}

// --- Zwischenablage ---

let clipToken = 0
export const CLIPBOARD_SECONDS = 30

// copySecret kopiert und leert die Zwischenablage nach 30 Sekunden, aber nur, wenn die Seite dann
// den Fokus hat (sonst ließe der Browser es nicht zu) und nichts Neueres kopiert wurde. Gelesen
// wird die Zwischenablage nie.
export async function copySecret(text, clear = true) {
	await navigator.clipboard.writeText(text)
	if (!clear) return
	const my = ++clipToken
	setTimeout(() => {
		if (my !== clipToken) return
		if (typeof document !== 'undefined' && document.hasFocus()) navigator.clipboard.writeText('').catch(() => {})
	}, CLIPBOARD_SECONDS * 1000)
}
