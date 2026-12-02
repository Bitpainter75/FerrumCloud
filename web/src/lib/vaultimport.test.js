import { describe, it, expect } from 'vitest'
import { parseBitwardenJson, toBitwardenJson, parseCsv, parseCsvImport, parseImport } from './vaultimport.js'

const bw = {
	encrypted: false,
	folders: [{ id: 'f1', name: 'Bank' }],
	items: [
		{ id: 'a', folderId: 'f1', type: 1, name: 'Sparkasse', notes: 'PIN im Safe', favorite: true,
			fields: [{ name: 'Kunde', value: '123', type: 0 }, { name: 'PIN', value: '9999', type: 1 }],
			login: { uris: [{ uri: 'https://bank.example' }], username: 'anna', password: 'geheim', totp: 'otpauth://totp/Bank:anna?secret=JBSWY3DPEHPK3PXP' },
			passwordHistory: [{ lastUsedDate: '2025-01-01T00:00:00.000Z', password: 'alt' }] },
		{ id: 'b', type: 2, name: 'WLAN', notes: 'Kennwort: x', secureNote: { type: 0 } },
		{ id: 'c', type: 1, name: 'Plain', login: { username: 'u', password: 'p', totp: 'JBSWY3DPEHPK3PXP' } }
	]
}

describe('vaultimport', () => {
	it('reads Bitwarden JSON', () => {
		const list = parseBitwardenJson(JSON.stringify(bw))
		expect(list).toHaveLength(3)
		const [a, b, c] = list
		expect(a.type).toBe('login')
		expect(a.entry).toMatchObject({ title: 'Sparkasse', username: 'anna', password: 'geheim', urls: ['https://bank.example'], tags: ['Bank'], favorite: true })
		expect(a.entry.totp.secret).toBe('JBSWY3DPEHPK3PXP')
		expect(a.entry.fields[1]).toEqual({ name: 'PIN', value: '9999', hidden: true })
		expect(a.entry.history[0].password).toBe('alt')
		expect(b).toMatchObject({ type: 'note', entry: { title: 'WLAN', notes: 'Kennwort: x' } })
		expect(c.entry.totp.secret).toBe('JBSWY3DPEHPK3PXP')
		expect(() => parseBitwardenJson('{"encrypted":true,"items":[]}')).toThrow('encrypted_export')
	})

	it('writes Bitwarden JSON that reads back', () => {
		const list = parseBitwardenJson(JSON.stringify(bw))
		const again = parseBitwardenJson(toBitwardenJson(list))
		expect(again.map((x) => x.entry.title)).toEqual(['Sparkasse', 'WLAN', 'Plain'])
		expect(again[0].entry.tags).toEqual(['Bank'])
		expect(again[0].entry.totp.secret).toBe('JBSWY3DPEHPK3PXP')
	})

	it('parses CSV with quotes and newlines', () => {
		expect(parseCsv('a,b\n"x, y","line1\nline2"\n"he said ""hi""",z')).toEqual([['a', 'b'], ['x, y', 'line1\nline2'], ['he said "hi"', 'z']])
	})

	it('reads the CSV formats', () => {
		const bwc = 'folder,favorite,type,name,notes,fields,reprompt,login_uri,login_username,login_password,login_totp\nMail,1,login,GMX,,"Frage: Hund",0,https://gmx.net,anna,pw1,JBSWY3DPEHPK3PXP\n,,note,Code,secret note,,,,,,\n'
		let r = parseCsvImport(bwc)
		expect(r.format).toBe('bitwarden')
		expect(r.items[0].entry).toMatchObject({ title: 'GMX', username: 'anna', password: 'pw1', tags: ['Mail'], favorite: true })
		expect(r.items[0].entry.fields[0]).toEqual({ name: 'Frage', value: 'Hund', hidden: false })
		expect(r.items[1].type).toBe('note')
		r = parseCsvImport('name,url,username,password,note\nexample.com,https://example.com/login,me,pw,\n')
		expect(r.format).toBe('chrome')
		expect(r.items[0].entry).toMatchObject({ title: 'example.com', urls: ['https://example.com/login'] })
		r = parseCsvImport('"url","username","password","httpRealm","formActionOrigin","guid","timeCreated","timeLastUsed","timePasswordChanged"\n"https://www.shop.example","me","pw",,"","{x}","1","1","1"\n')
		expect(r.format).toBe('firefox')
		expect(r.items[0].entry.title).toBe('shop.example')
		r = parseCsvImport('"Group","Title","Username","Password","URL","Notes","TOTP","Icon","Last Modified","Created"\n"Root/Privat","Forum","me","pw","https://f.example","n","otpauth://totp/F:me?secret=JBSWY3DPEHPK3PXP","0","",""\n')
		expect(r.format).toBe('keepassxc')
		expect(r.items[0].entry).toMatchObject({ title: 'Forum', tags: ['Privat'], notes: 'n' })
		expect(r.items[0].entry.totp.secret).toBe('JBSWY3DPEHPK3PXP')
		expect(() => parseCsvImport('foo,bar\n1,2')).toThrow()
		expect(parseImport(JSON.stringify(bw)).format).toBe('bitwarden-json')
	})
})

describe('totp keys that are not base32', () => {
	it('converts plain text and hex keys on import and marks them', () => {
		const json = JSON.stringify({ encrypted: false, items: [
			{ type: 1, name: 'A', login: { username: 'a', password: 'p', totp: 'mein geheimer schlüssel!' } },
			{ type: 1, name: 'B', login: { username: 'b', password: 'p', totp: '0x3132333435363738393031323334353637383930' } },
			{ type: 1, name: 'C', login: { username: 'c', password: 'p', totp: 'JBSWY3DPEHPK3PXP' } }
		] })
		const items = parseBitwardenJson(json)
		expect(items.map((x) => !!x.totpConverted)).toEqual([true, true, false])
		expect(items[0].entry.totp.secret).toMatch(/^[A-Z2-7]+$/)
		expect(items[0].entry.fields).toEqual([])
		const csv = 'folder,favorite,type,name,notes,fields,reprompt,login_uri,login_username,login_password,login_totp\r\n,,login,D,,,0,,d,p,mein text 1\r\n'
		const res = parseCsvImport(csv)
		expect(res.items[0].totpConverted).toBe(true)
	})
})
