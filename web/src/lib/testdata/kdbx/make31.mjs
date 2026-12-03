// Erzeugt kdbx31-aes.kdbx (KDBX 3.1, AES-KDF) aus kdbx4-aes.kdbx mit kdbxweb, weil pykeepass
// keine Datei im Format 3.1 neu anlegen kann. Aufruf im Ordner web: node src/lib/testdata/kdbx/make31.mjs
import { readFileSync, writeFileSync } from 'node:fs'
import * as kdbxweb from 'kdbxweb'

const dir = new URL('./', import.meta.url)
const cred = new kdbxweb.Credentials(kdbxweb.ProtectedValue.fromString('demo'))
const src = readFileSync(new URL('kdbx4-aes.kdbx', dir))
const db = await kdbxweb.Kdbx.load(new Uint8Array(src).buffer, cred)
db.setVersion(3)
db.header.keyEncryptionRounds = 1000
const out = await db.save()
writeFileSync(new URL('kdbx31-aes.kdbx', dir), new Uint8Array(out))
const check = await kdbxweb.Kdbx.load(out, cred)
console.log('KDBX', check.header.versionMajor + '.' + check.header.versionMinor)
