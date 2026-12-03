import { describe, it, expect, beforeAll } from 'vitest'
import { readFileSync } from 'node:fs'
import { argon2d, argon2id } from 'hash-wasm'
import { normalizeEntry } from './vault.js'
import { useArgon2, readKdbx, openKdbx, kdbxKind, entriesToKdbx, newKeyFile, totpOfEntry, EXPORT_KDF } from './kdbx.js'

// Testdateien aus testdata/kdbx (make.py mit pykeepass, kdbx31 mit kdbxweb, nur Demodaten).
const file = (name) => new Uint8Array(readFileSync(new URL(`./testdata/kdbx/${name}`, import.meta.url)))

// In Vitest gibt es keinen Worker und keine Inhaltsrichtlinie: Argon2 direkt über hash-wasm.
beforeAll(() => {
	useArgon2(({ password, salt, memory, iterations, length, parallelism, type }) =>
		(type === 2 ? argon2id : argon2d)({ password, salt, memorySize: memory, iterations, parallelism, hashLength: length, outputType: 'binary' })
	)
})

const byTitle = (items) => Object.fromEntries(items.map((x) => [x.entry.title, x]))

describe('kdbx', () => {
	it('recognizes KeePass files', () => {
		expect(kdbxKind(file('kdbx4-aes.kdbx'))).toBe('kdbx')
		expect(kdbxKind(new Uint8Array([3, 0xd9, 0xa2, 0x9a, 0x65, 0xfb, 0x4b, 0xb5]))).toBe('kdb')
		expect(kdbxKind(new TextEncoder().encode('{"items":[]}'))).toBe('')
	})

	it('reads KDBX 4 with Argon2id: fields, groups, TOTP, history, attachments, recycle bin', async () => {
		const res = await readKdbx(file('kdbx4-argon2id.kdbx'), { password: 'demo' })
		expect(res.version).toBe('4.0')
		expect(res.trashed).toBe(1)
		const m = byTitle(res.items)
		expect(m.Geloescht).toBeUndefined()
		expect(res.items).toHaveLength(6)

		const mail = m['Demo Mail']
		expect(mail.type).toBe('login')
		expect(mail.entry).toMatchObject({ username: 'anna@example.org', password: 'Neu!Kennwort-3', urls: ['https://mail.example.org'], notes: 'Erste Zeile\nZweite Zeile' })
		expect(mail.entry.tags).toEqual(['Internet', 'privat', 'wichtig'])
		expect(mail.entry.totp).toEqual({ secret: 'JBSWY3DPEHPK3PXP', algorithm: 'SHA1', digits: 6, period: 30 })
		expect(mail.entry.history.map((h) => h.password)).toEqual(['alt-2', 'alt-1'])
		expect(mail.entry.history[0].changedAt).toBeGreaterThan(0)
		expect(mail.entry.fields).toEqual(
			expect.arrayContaining([
				{ name: 'Kundennummer', value: '4711', hidden: false },
				{ name: 'PIN', value: '0000', hidden: true },
				{ name: 'Expires', value: '2030-01-02T03:04:05Z', hidden: false }
			])
		)
		expect(mail.entry.fields.some((f) => f.name === 'otp')).toBe(false)
		expect(mail.attachments.map((a) => [a.name, a.bytes.length])).toEqual([
			['hallo.txt', 13],
			['daten.bin', 1024]
		])
		expect(new TextDecoder().decode(mail.attachments[0].bytes)).toBe('Hallo Anhang\n')
		expect(mail.attachments[0].type).toBe('text/plain')

		const shop = m['Demo Shop']
		expect(shop.entry.tags).toEqual(['Internet/Shops'])
		expect(shop.entry.totp).toEqual({ secret: 'GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ', algorithm: 'SHA256', digits: 8, period: 60 })
		expect(shop.entry.fields).toEqual([])

		const hex = m['Hex Shop']
		expect(hex.totpConverted).toBe(true)
		expect(hex.entry.totp.secret).toBe('GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ')

		const old = m['Alter Zugang']
		expect(old.entry.totp).toEqual({ secret: 'JBSWY3DPEHPK3PXP', algorithm: 'SHA1', digits: 8, period: 30 })
		expect(old.entry.tags).toEqual([])

		const broken = m['Kaputter Code']
		expect(broken.entry.totp).toBeNull()
		expect(broken.entry.fields).toEqual([{ name: 'TimeOtp-Secret-Base32', value: '!!!', hidden: true }])

		expect(m['Nur Notiz']).toMatchObject({ type: 'note', entry: { notes: 'Tresorcode 1234' } })
	})

	it('reports a wrong password and missing keys', async () => {
		await expect(openKdbx(file('kdbx4-aes.kdbx'), { password: 'falsch' })).rejects.toThrow('kdbx_wrong_key')
		await expect(openKdbx(file('kdbx4-aes.kdbx'), {})).rejects.toThrow('kdbx_no_key')
		await expect(openKdbx(new TextEncoder().encode('kein kdbx'), { password: 'x' })).rejects.toThrow('kdbx_not_kdbx')
	})

	it('reads Argon2d with ChaCha20 and an XML key file (v2)', async () => {
		const keyFile = file('demo.keyx')
		const res = await readKdbx(file('kdbx4-argon2d-chacha.kdbx'), { password: 'demo', keyFile })
		expect(byTitle(res.items)['Demo Mail'].entry.password).toBe('Neu!Kennwort-3')
		await expect(openKdbx(file('kdbx4-argon2d-chacha.kdbx'), { password: 'demo' })).rejects.toThrow('kdbx_wrong_key')
	})

	it('reads a file protected only by an arbitrary key file', async () => {
		const res = await readKdbx(file('kdbx4-keyonly.kdbx'), { keyFile: file('demo.key.bin') })
		expect(res.items.length).toBe(6)
	})

	it('reads AES-KDF in KDBX 4 and KDBX 3.1', async () => {
		for (const [name, version] of [
			['kdbx4-aes.kdbx', '4.0'],
			['kdbx31-aes.kdbx', '3.1']
		]) {
			const res = await readKdbx(file(name), { password: 'demo' })
			expect(res.version).toBe(version)
			const m = byTitle(res.items)
			expect(m['Demo Shop'].entry.totp.digits).toBe(8)
			expect(m['Demo Mail'].entry.history).toHaveLength(2)
		}
	})

	it('counts attachments that do not fit', async () => {
		const res = await readKdbx(file('kdbx4-argon2id.kdbx'), { password: 'demo', limits: { maxFile: 100, maxPerItem: 20 } })
		expect(res.attachmentsSkipped).toBe(1)
		const res2 = await readKdbx(file('kdbx4-argon2id.kdbx'), { password: 'demo', limits: { maxFile: 1e6, maxPerItem: 1 } })
		expect(res2.attachmentsSkipped).toBe(1)
	})

	it('reads other TOTP notations', () => {
		const get = (m) => (k) => m[k] || ''
		expect(totpOfEntry(get({ otp: 'key=JBSWY3DPEHPK3PXP&step=60&size=8&otpHashMode=Sha512' })).totp).toEqual({ secret: 'JBSWY3DPEHPK3PXP', algorithm: 'SHA512', digits: 8, period: 60 })
		const b64 = totpOfEntry(get({ 'TimeOtp-Secret-Base64': 'MTIzNDU2Nzg5MDEyMzQ1Njc4OTA=' }))
		expect(b64.totp.secret).toBe('GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ')
		expect(b64.converted).toBe(true)
		expect(totpOfEntry(get({ 'TimeOtp-Secret': '12345678901234567890' })).totp.secret).toBe('GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ')
		expect(totpOfEntry(get({ 'TOTP Seed': 'JBSWY3DPEHPK3PXP', 'TOTP Settings': '30;S' })).totp).toBeNull()
	})

	it('writes KDBX 4 with Argon2id and AES and reads it back the same', async () => {
		const src = await readKdbx(file('kdbx4-argon2id.kdbx'), { password: 'demo' })
		const extra = { type: 'login', entry: { title: 'Mehrfach', username: 'u', password: 'p', urls: ['https://a.example', 'https://b.example'], tags: ['A/B/C', 'x'], favorite: true, fields: [{ name: 'Title', value: 'kein Titel' }, { name: 'n', value: '1' }, { name: 'n', value: '2', hidden: true }] } }
		const list = [...src.items, extra]
		const bytes = await entriesToKdbx(list, { password: 'export-kennwort', kdf: { ...EXPORT_KDF, memory: 1024 * 1024, iterations: 1 } })
		const db = await openKdbx(bytes, { password: 'export-kennwort' })
		expect(db.header.versionMajor).toBe(4)
		expect(Buffer.from(db.header.kdfParameters.get('$UUID')).toString('base64')).toBe('nimLGVbbR3OyPfw+xvCh5g==')
		expect(db.header.dataCipherUuid.toString()).toBe('McHy5r9xQ1C+WAUhavxa/w==')
		expect(db.header.kdfParameters.get('P')).toBe(2)
		const back = await readKdbx(bytes, { password: 'export-kennwort' })
		expect(back.items).toHaveLength(list.length)
		const a = byTitle(list)
		const b = byTitle(back.items)
		for (const t of Object.keys(a)) {
			const want = normalizeEntry(a[t].entry, a[t].type)
			const got = b[t].entry
			expect(b[t].type).toBe(a[t].type)
			expect({ ...got, history: got.history?.map((h) => h.password) }).toEqual({ ...want, history: want.history?.map((h) => h.password), fields: expect.any(Array) })
			expect(got.fields.map((f) => f.value).sort()).toEqual(want.fields.map((f) => f.value).sort())
			expect((b[t].attachments || []).map((x) => [x.name, x.bytes.length])).toEqual((a[t].attachments || []).map((x) => [x.name, x.bytes.length]))
		}
		expect(b.Mehrfach.entry.tags).toEqual(['A/B/C', 'x'])
		expect(b.Mehrfach.entry.favorite).toBe(true)
		expect(b.Mehrfach.entry.urls).toEqual(['https://a.example', 'https://b.example'])
		expect(b.Mehrfach.entry.fields.map((f) => f.name)).toEqual(['Title (2)', 'n', 'n (2)'])
		expect(b['Demo Mail'].entry.history.map((h) => h.changedAt)).toEqual(a['Demo Mail'].entry.history.map((h) => h.changedAt))
	})

	it('writes with a generated key file', async () => {
		const keyFile = await newKeyFile()
		expect(new TextDecoder().decode(keyFile)).toContain('<Version>2.0</Version>')
		const bytes = await entriesToKdbx([{ type: 'note', entry: { title: 'N', notes: 'x' } }], { password: 'pw', keyFile, kdf: { ...EXPORT_KDF, memory: 1024 * 1024, iterations: 1 } })
		await expect(openKdbx(bytes, { password: 'pw' })).rejects.toThrow('kdbx_wrong_key')
		const res = await readKdbx(bytes, { password: 'pw', keyFile })
		expect(res.items[0]).toMatchObject({ type: 'note', entry: { title: 'N', notes: 'x' } })
	})

	it('uses the export defaults', () => {
		expect(EXPORT_KDF).toEqual({ memory: 64 * 1024 * 1024, iterations: 6, parallelism: 2 })
	})
})
