import { describe, it, expect } from 'vitest'
import {
	createVault, unwrapWithPassword, unwrapWithRecovery, importVaultKey, wrapWithPassword, parseRecoveryKey,
	formatRecoveryKey, newRawKey, encryptItem, decryptItem, wrapItemKey, unwrapItemKey, wrapGroupKey, unwrapGroupKey,
	encryptGroupName, decryptGroupName, openPrivateKey, shareWrap, shareUnwrap, aad, fingerprint, encryptExport,
	decryptExport, newId, b64u, fromB64u, seal, open
} from './vaultcrypto.js'

const IT = 1000

describe('vaultcrypto', () => {
	it('base64url roundtrip and ids', () => {
		const b = new Uint8Array([0, 255, 62, 63, 1, 2, 3])
		expect([...fromB64u(b64u(b))]).toEqual([...b])
		expect(newId()).toMatch(/^[A-Za-z0-9_-]{22}$/)
	})

	it('creates a vault that opens with the password and the recovery key only', async () => {
		const v = await createVault('secret password', 7, IT)
		const mat = v.payload
		expect(mat.passwordWrap.startsWith('v1:')).toBe(true)
		const raw = await unwrapWithPassword(mat, 'secret password', 7)
		expect(raw.length).toBe(32)
		await expect(unwrapWithPassword(mat, 'wrong', 7)).rejects.toThrow()
		// Andere Kontonummer: die Angaben passen nicht.
		await expect(unwrapWithPassword(mat, 'secret password', 8)).rejects.toThrow()
		const viaRecovery = await unwrapWithRecovery(mat, v.recoveryText.toLowerCase().replace(/-/g, ' '), 7)
		expect([...viaRecovery]).toEqual([...raw])
		await expect(unwrapWithRecovery(mat, 'AAAA-'.repeat(8).slice(0, 39), 7)).rejects.toThrow()
		// Der Schlüssel der Sitzung ist nicht exportierbar.
		expect(v.vaultKey.extractable).toBe(false)
		// Neu verpacken mit neuem Kennwort.
		const re = await wrapWithPassword(raw, 'new password', 7, IT)
		const again = await unwrapWithPassword({ ...mat, ...re }, 'new password', 7)
		expect([...again]).toEqual([...raw])
		// Privater Schlüssel öffnet sich mit dem Tresor-Schlüssel.
		const key = await importVaultKey(raw)
		const priv = await openPrivateKey(key, mat.privateWrap, 7)
		expect(priv.type).toBe('private')
	}, 30000)

	it('formats and parses recovery keys', () => {
		const bytes = new Uint8Array(20).map((_, i) => i * 13)
		const text = formatRecoveryKey(bytes)
		expect(text).toMatch(/^([A-Z2-7]{4}-){7}[A-Z2-7]{4}$/)
		expect([...parseRecoveryKey(text)]).toEqual([...bytes])
		expect(parseRecoveryKey('too short')).toBe(null)
		// 0 statt O und 1 statt I werden verziehen.
		expect([...parseRecoveryKey(text.replace(/O/g, '0').replace(/I/g, '1'))]).toEqual([...bytes])
	})

	it('binds items to owner and id', async () => {
		const v = await createVault('pw', 1, IT)
		const ik = newRawKey()
		const data = await encryptItem(ik, 1, 'item-a', { title: 'Bank', password: 'p' })
		expect(await decryptItem(ik, 1, 'item-a', data)).toEqual({ title: 'Bank', password: 'p' })
		await expect(decryptItem(ik, 1, 'item-b', data)).rejects.toThrow()
		const wrap = await wrapItemKey(v.vaultKey, 1, 'item-a', ik)
		expect([...(await unwrapItemKey(v.vaultKey, 1, 'item-a', wrap))]).toEqual([...ik])
		await expect(unwrapItemKey(v.vaultKey, 2, 'item-a', wrap)).rejects.toThrow()
		// Veränderter Geheimtext fällt auf.
		const parts = data.split(':')
		parts[2] = parts[2].slice(0, -2) + (parts[2].endsWith('AA') ? 'BA' : 'AA')
		await expect(decryptItem(ik, 1, 'item-a', parts.join(':'))).rejects.toThrow()
	}, 30000)

	it('shares a group key from owner to recipient', async () => {
		const owner = await createVault('owner pw', 1, IT)
		const rec = await createVault('recipient pw', 2, IT)
		// Gruppe des Besitzers mit einem Eintrag.
		const gk = newRawKey()
		const gWrap = await wrapGroupKey(owner.vaultKey, 1, 'grp', gk)
		const gName = await encryptGroupName(gk, 1, 'grp', 'Familie')
		const ik = newRawKey()
		const ikWrap = await wrapItemKey(gk, 1, 'it', ik)
		const data = await encryptItem(ik, 1, 'it', { title: 'Netflix' })
		// Besitzer verpackt den Gruppenschlüssel für den Empfänger.
		const ownGk = await unwrapGroupKey(owner.vaultKey, 1, 'grp', gWrap)
		const wrapped = await shareWrap(rec.payload.publicKey, ownGk, aad.shareGroup(1, 'grp', 1))
		// Empfänger öffnet mit seinem privaten Schlüssel.
		const recPriv = await openPrivateKey(rec.vaultKey, rec.payload.privateWrap, 2)
		const gotGk = await shareUnwrap(recPriv, wrapped, aad.shareGroup(1, 'grp', 1))
		expect(await decryptGroupName(gotGk, 1, 'grp', gName)).toBe('Familie')
		const gotIk = await unwrapItemKey(gotGk, 1, 'it', ikWrap)
		expect((await decryptItem(gotIk, 1, 'it', data)).title).toBe('Netflix')
		// Andere Version bzw. andere Gruppe: Label passt nicht.
		await expect(shareUnwrap(recPriv, wrapped, aad.shareGroup(1, 'grp', 2))).rejects.toThrow()
		// Einzelner Eintrag direkt.
		const w2 = await shareWrap(rec.payload.publicKey, ik, aad.shareItem(1, 'it'))
		expect([...(await shareUnwrap(recPriv, w2, aad.shareItem(1, 'it')))]).toEqual([...ik])
		const fp = await fingerprint(rec.payload.publicKey)
		expect(fp).toMatch(/^([0-9A-F]{4} ){7}[0-9A-F]{4}$/)
	}, 60000)

	it('encrypts exports with their own password', async () => {
		const file = await encryptExport('export pw', { items: [{ type: 'login', entry: { title: 'x' } }] }, IT)
		expect(file.format).toBe('ferrumnix-vault-export')
		expect(JSON.stringify(file)).not.toContain('"title"')
		expect((await decryptExport('export pw', file)).items[0].entry.title).toBe('x')
		await expect(decryptExport('nope', file)).rejects.toThrow()
		// Exporte aus der Zeit vor 0.8.0 tragen den früheren Namen und bleiben lesbar.
		const old = { ...file, format: 'ferrumcloud-vault-export' }
		expect((await decryptExport('export pw', old)).items[0].entry.title).toBe('x')
		await expect(decryptExport('export pw', { ...file, format: 'other' })).rejects.toThrow()
	})

	it('seal and open with raw keys', async () => {
		const k = newRawKey()
		const b = await seal(k, new TextEncoder().encode('hi'), 'a')
		expect(new TextDecoder().decode(await open(k, b, 'a'))).toBe('hi')
		await expect(open(k, b, 'b')).rejects.toThrow()
	})
})

describe('vault passkeys and attachments', () => {
	it('wraps the vault key with a PRF output and opens it only with the same output and binding', async () => {
		const { wrapWithPasskey, unwrapWithPasskey } = await import('./vaultcrypto.js')
		const raw = newRawKey()
		const prf = new Uint8Array(32).fill(9)
		const w = await wrapWithPasskey(raw, prf, 7, 'cred-1')
		expect(w.wrap.startsWith('v1:')).toBe(true)
		expect([...(await unwrapWithPasskey(prf, w.prfSalt, w.wrap, 7, 'cred-1'))]).toEqual([...raw])
		await expect(unwrapWithPasskey(new Uint8Array(32).fill(8), w.prfSalt, w.wrap, 7, 'cred-1')).rejects.toThrow()
		await expect(unwrapWithPasskey(prf, w.prfSalt, w.wrap, 7, 'cred-2')).rejects.toThrow()
		await expect(unwrapWithPasskey(prf, w.prfSalt, w.wrap, 8, 'cred-1')).rejects.toThrow()
		// Jede Verpackung bekommt ein eigenes Salz.
		const w2 = await wrapWithPasskey(raw, prf, 7, 'cred-1')
		expect(w2.prfSalt).not.toBe(w.prfSalt)
	})

	it('encrypts attachments with their own key that survives a group key rotation', async () => {
		const { encryptAttachment, attachmentKey, decryptAttachmentMeta, decryptAttachment } = await import('./vaultcrypto.js')
		const groupKey = newRawKey()
		const itemKey = newRawKey()
		const itemWrap = await wrapItemKey(groupKey, 3, 'item1', itemKey)
		const data = new TextEncoder().encode('Scan des Ausweises')
		const enc = await encryptAttachment(itemKey, 3, 'item1', 'att1', data, { name: 'ausweis.pdf', type: 'application/pdf' })
		expect(enc.body.length).toBe(data.length + 28)
		// Gruppenschlüssel erneuert: nur der Eintragsschlüssel wird neu verpackt.
		const newGroup = newRawKey()
		const ik = await unwrapItemKey(groupKey, 3, 'item1', itemWrap)
		const rewrapped = await wrapItemKey(newGroup, 3, 'item1', ik)
		const ik2 = await unwrapItemKey(newGroup, 3, 'item1', rewrapped)
		const key = await attachmentKey(ik2, 3, 'item1', 'att1', enc.keyWrap)
		expect(await decryptAttachmentMeta(key, 3, 'att1', enc.meta)).toEqual({ name: 'ausweis.pdf', type: 'application/pdf', size: data.length })
		expect(new TextDecoder().decode(await decryptAttachment(key, 3, 'att1', enc.body))).toBe('Scan des Ausweises')
		// Andere Nummer oder anderer Eintrag: passt nicht.
		await expect(decryptAttachment(key, 3, 'att2', enc.body)).rejects.toThrow()
		await expect(attachmentKey(ik2, 3, 'item2', 'att1', enc.keyWrap)).rejects.toThrow()
	})

	it('copies an entry with new keys (duplicate roundtrip)', async () => {
		const { encryptAttachment, attachmentKey, decryptAttachment } = await import('./vaultcrypto.js')
		const vaultKey = newRawKey()
		const entry = { title: 'Bank', username: 'anna', password: 'pw', totp: { secret: 'JBSWY3DPEHPK3PXP' }, tags: ['geld'], fields: [{ name: 'PIN', value: '1234', hidden: true }], history: [{ password: 'old' }] }
		const ik = newRawKey()
		const data = await encryptItem(ik, 1, 'orig', entry)
		const att = await encryptAttachment(ik, 1, 'orig', 'a1', new Uint8Array([1, 2, 3]), { name: 'x.bin' })
		// Kopie: entschlüsseln, mit neuem Schlüssel und neuer Nummer neu verschlüsseln.
		const plain = await decryptItem(ik, 1, 'orig', data)
		const copy = { ...plain, title: plain.title + ' (Kopie)', history: [] }
		const ik2 = newRawKey()
		const wrap2 = await wrapItemKey(vaultKey, 2, 'copy', ik2)
		const data2 = await encryptItem(ik2, 2, 'copy', copy)
		const bytes = await decryptAttachment(await attachmentKey(ik, 1, 'orig', 'a1', att.keyWrap), 1, 'a1', att.body)
		const att2 = await encryptAttachment(ik2, 2, 'copy', 'a2', bytes, { name: 'x.bin' })
		const back = await decryptItem(await unwrapItemKey(vaultKey, 2, 'copy', wrap2), 2, 'copy', data2)
		expect(back.title).toBe('Bank (Kopie)')
		expect(back.history).toEqual([])
		expect(back.totp.secret).toBe('JBSWY3DPEHPK3PXP')
		expect(back.fields[0].value).toBe('1234')
		expect([...(await decryptAttachment(await attachmentKey(ik2, 2, 'copy', 'a2', att2.keyWrap), 2, 'a2', att2.body))]).toEqual([1, 2, 3])
		// Die Kopie hängt nicht am alten Schlüssel.
		await expect(decryptItem(ik, 2, 'copy', data2)).rejects.toThrow()
	})
})
