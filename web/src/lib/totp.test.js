import { describe, it, expect } from 'vitest'
import { totpCode, base32Encode, base32Decode, parseOtpauth, buildOtpauth, parseMigration, totpFromInput, formatCode, validTotp } from './totp.js'

const enc = new TextEncoder()
const s1 = base32Encode(enc.encode('12345678901234567890'))
const s256 = base32Encode(enc.encode('12345678901234567890123456789012'))
const s512 = base32Encode(enc.encode('1234567890123456789012345678901234567890123456789012345678901234'))

describe('totp', () => {
	it('matches the RFC 6238 test vectors', async () => {
		const cases = [
			[59, '94287082', '46119246', '90693936'],
			[1111111109, '07081804', '68084774', '25091201'],
			[1111111111, '14050471', '67062674', '99943326'],
			[1234567890, '89005924', '91819424', '93441116'],
			[2000000000, '69279037', '90698825', '38618901'],
			[20000000000, '65353130', '77737706', '47863826']
		]
		for (const [t, c1, c256, c512] of cases) {
			expect((await totpCode({ secret: s1, digits: 8 }, t * 1000)).code).toBe(c1)
			expect((await totpCode({ secret: s256, digits: 8, algorithm: 'SHA256' }, t * 1000)).code).toBe(c256)
			expect((await totpCode({ secret: s512, digits: 8, algorithm: 'SHA512' }, t * 1000)).code).toBe(c512)
		}
		const r = await totpCode({ secret: s1 }, 59 * 1000)
		expect(r.code).toBe('287082')
		expect(r.remaining).toBe(1)
	})

	it('base32 roundtrip', () => {
		expect(base32Decode('mzxw 6ytb-oi======')).toEqual(enc.encode('foobar'))
		expect(base32Decode('not base32!')).toBe(null)
	})

	it('parses otpauth uris', () => {
		const t = parseOtpauth('otpauth://totp/ACME%20Co:anna@example.com?secret=JBSWY3DPEHPK3PXP&issuer=ACME%20Co&algorithm=SHA256&digits=8&period=60')
		expect(t).toEqual({ secret: 'JBSWY3DPEHPK3PXP', algorithm: 'SHA256', digits: 8, period: 60, issuer: 'ACME Co', account: 'anna@example.com' })
		expect(parseOtpauth('otpauth://hotp/x?secret=JBSWY3DPEHPK3PXP&counter=1')).toBe(null)
		expect(parseOtpauth('otpauth://totp/x?secret=')).toBe(null)
		expect(parseOtpauth('https://example.com')).toBe(null)
		const back = parseOtpauth(buildOtpauth({ secret: 'JBSWY3DPEHPK3PXP', algorithm: 'SHA1', digits: 6, period: 30 }, 'Site', 'me'))
		expect(back).toMatchObject({ secret: 'JBSWY3DPEHPK3PXP', issuer: 'Site', account: 'me', digits: 6 })
		expect(totpFromInput('jbsw y3dp ehpk 3pxp')).toMatchObject({ secret: 'JBSWY3DPEHPK3PXP', digits: 6 })
		expect(totpFromInput('xyz!')).toBe(null)
		expect(formatCode('123456')).toBe('123 456')
		expect(validTotp({ secret: 'JBSWY3DPEHPK3PXP', digits: 9 })).toBe(false)
	})

	it('parses otpauth-migration exports', () => {
		// Nachricht von Hand gebaut: zwei Einträge, einer HOTP (wird übergangen).
		const bytes = (...xs) => xs.flat()
		const lenField = (no, arr) => [no * 8 + 2, arr.length, ...arr]
		const varField = (no, v) => [no * 8, v]
		const otp = (secret, name, issuer, alg, digits, type) =>
			bytes(lenField(1, [...secret]), lenField(2, [...enc.encode(name)]), lenField(3, [...enc.encode(issuer)]), varField(4, alg), varField(5, digits), varField(6, type))
		const msg = bytes(
			lenField(1, otp(enc.encode('Hello!'), 'Example:anna@example.com', 'Example', 2, 2, 2)),
			lenField(1, otp(enc.encode('x'), 'counter', '', 1, 1, 1)),
			varField(2, 1)
		)
		const data = btoa(String.fromCharCode(...msg))
		const list = parseMigration('otpauth-migration://offline?data=' + encodeURIComponent(data))
		expect(list).toEqual([{ secret: base32Encode(enc.encode('Hello!')), algorithm: 'SHA256', digits: 8, period: 30, issuer: 'Example', account: 'anna@example.com' }])
		expect(parseMigration('otpauth-migration://offline?data=%%%')).toBe(null)
		expect(parseMigration('otpauth://totp/x?secret=AAAA')).toBe(null)
	})
})
