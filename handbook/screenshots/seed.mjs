// Füllt einen frischen FerrumCloud-Server (FC_BASE, aus run.sh) mit Demodaten, so wie es
// Benutzer über die Oberfläche täten: nur über die HTTP-API. Alle Dateien erzeugt assets.mjs
// selbst; Namen, Firmen und Adressen sind erfunden.
//
// Ergebnis: Konten anna (Administrator, mit zweitem Faktor), ben, clara, Gruppe Familie,
// gemeinsamer Bereich Familie, dazu Inhalte für jede Seite des Handbuchs. Was die Screenshots
// brauchen (TOTP-Geheimnis, Nummern), steht danach in $FC_TMP/seed.json.
//
// Die Inhalte gibt es je Sprache (demo.mjs): node seed.mjs --lang de|en. Jede Sprache bekommt
// ihren eigenen frischen Server (run.sh).
import fs from 'node:fs'
import path from 'node:path'
import { Client, PASSWORD, freshCode, q, sleep } from './lib.mjs'
import * as A from './assets.mjs'
import { demo } from './demo.mjs'

const tmp = process.env.FC_TMP
if (!tmp || !fs.existsSync(tmp)) throw new Error('FC_TMP fehlt (Temp-Ordner aus run.sh)')
const work = path.join(tmp, 'assets')
fs.mkdirSync(work, { recursive: true })
const argv = process.argv.slice(2)
const lang = argv.includes('--lang') ? argv[argv.indexOf('--lang') + 1] : process.env.FC_LANG || 'de'
if (!['de', 'en'].includes(lang)) throw new Error('Sprache de oder en: ' + lang)
const state = { lang, totp: {}, ids: {} }
const log = (...a) => console.log(`seed ${lang}:`, ...a)

// Bezugszeit: Termine und Daten liegen um "jetzt", damit die Bilder immer aktuell wirken.
const now = new Date()
const year = now.getFullYear()
const pad = (n) => String(n).padStart(2, '0')
const daysAgo = (n) => new Date(now.getTime() - n * 86400e3)
const D = demo(lang, now)
const dmy = D.fmtDate

// ------------------------------------------------------------------------------ Konten
const anna = new Client()
async function accounts() {
  const st = await anna.get('/api/setup')
  if (!st.needed) throw new Error('Server ist nicht frisch (Ersteinrichtung schon erledigt)')
  await anna.post('/api/setup', { username: 'anna', password: PASSWORD })
  await anna.login('anna')
  // Administratoren brauchen den zweiten Faktor; das Geheimnis bleibt im Temp-Ordner.
  const setup = await anna.post('/api/me/totp/setup')
  state.totp.anna = setup.secret
  await anna.post('/api/me/totp/enable', { code: await freshCode(setup.secret) })
  await anna.post('/api/me/settings', { language: lang, theme: 'dark' })

  // Keine Abrufe ins Heimnetz; ins Internet geht die Demo ohnehin nicht (siehe README).
  await anna.put('/api/admin/settings', { values: { 'cfg.bookmarks.fetchPrivate': 'false', 'cfg.watch.fetchPrivate': 'false', 'cfg.instance.publicUrl': 'https://cloud.example.org' } })

  const users = {}
  for (const name of ['ben', 'clara']) {
    const u = await anna.post('/api/m/accounts/users', { username: name, password: PASSWORD, isAdmin: false })
    users[name] = u.id
  }
  const me = await anna.get('/api/me')
  users.anna = me.id
  const g = await anna.post('/api/m/accounts/groups', { name: D.accounts.group })
  for (const id of Object.values(users)) await anna.post(`/api/m/accounts/groups/${g.id}/members`, { userId: id, member: true })
  await anna.post('/api/m/accounts/groups', { name: D.accounts.guests })
  state.ids.users = users
  state.ids.group = g.id
  log('Konten', JSON.stringify(users))
}

const clients = {}
async function as(name) {
  if (name === 'anna') return anna
  if (!clients[name]) {
    clients[name] = new Client()
    await clients[name].login(name)
    await clients[name].post('/api/me/settings', { language: lang, theme: 'dark' })
  }
  return clients[name]
}

// ------------------------------------------------------------------------------ Ablage
const F = '/api/m/files'
let personal, family

async function mkdirs(c, area, p) {
  let cur = ''
  for (const part of p.split('/').filter(Boolean)) {
    await c.post(F + '/mkdir', { area, path: cur, name: part }, { ok: [409] })
    cur = cur ? cur + '/' + part : part
  }
}

async function upload(c, area, dir, file, name = path.basename(file)) {
  await mkdirs(c, area, dir)
  return c.putRaw(F + '/upload' + q({ area, path: dir, name }), fs.readFileSync(file))
}

async function writeText(c, area, p, text) {
  const dir = p.split('/').slice(0, -1).join('/')
  if (dir) await mkdirs(c, area, dir)
  let etag
  try {
    etag = (await c.get(F + '/text' + q({ area, path: p }))).etag
  } catch {}
  return c.putRaw(F + '/text' + q({ area, path: p, etag, create: etag ? undefined : 1 }), Buffer.from(text), 'text/plain; charset=utf-8')
}

async function areas() {
  const list = await anna.get(F + '/areas')
  personal = list.find((a) => a.kind === 'personal' && a.own).id
  const fam = await anna.post(F + '/admin/areas', { name: D.areas.family, kind: 'shared' })
  family = fam.id
  await anna.post(F + '/acl', { area: family, path: '', principalType: 'group', principalId: state.ids.group, level: 2 })
  const arch = await anna.post(F + '/admin/areas', { name: D.areas.archive, kind: 'shared' })
  await anna.post(F + '/acl', { area: arch.id, path: '', principalType: 'user', principalId: state.ids.users.ben, level: 1 })
  state.ids.personal = personal
  state.ids.family = family
  state.ids.archive = arch.id
  for (const n of ['ben', 'clara']) await (await as(n)).get(F + '/areas')
}

async function files() {
  const Fd = D.files
  const dir = path.join(work, 'fotos')
  fs.mkdirSync(dir, { recursive: true })
  for (const [folder, list] of Object.entries(Fd.photoSets)) {
    for (const [name, kind, seed] of list) {
      const f = path.join(dir, name)
      A.scene(f, kind, seed)
      await upload(anna, personal, folder, f)
    }
  }

  for (const [p, text] of Fd.notes) await writeText(anna, personal, p, text)
  const fp = path.join(dir, Fd.floorPlan.name)
  A.image(fp, { w: 1200, h: 800, colors: ['0xf1faee', '0xa8dadc', '0x457b9d'], seed: 41, text: Fd.floorPlan.text })
  await upload(anna, personal, Fd.floorPlan.dir, fp)
  A.image(path.join(dir, 'alt.jpg'), { w: 800, h: 600, colors: ['0x6c757d', '0xadb5bd'], seed: 43 })
  await upload(anna, personal, Fd.blurry.dir, path.join(dir, 'alt.jpg'), Fd.blurry.name)

  // Versionen entstehen, wenn verschiedene Konten nacheinander speichern.
  const authors = ['anna', 'ben', 'clara', 'anna']
  for (const [i, text] of Fd.plan.versions.entries()) await writeText(await as(authors[i]), family, Fd.plan.path, text)
  await writeText(anna, family, Fd.recipe[0], Fd.recipe[1])
  for (const [n, kind, seed] of Fd.familyPhotos.list) {
    A.scene(path.join(dir, n), kind, seed)
    await upload(anna, family, Fd.familyPhotos.dir, path.join(dir, n))
  }

  // Papierkorb
  await anna.post(F + '/delete', { area: personal, paths: Fd.trash })
  await writeText(anna, personal, Fd.oldList[0], Fd.oldList[1])
  await anna.post(F + '/delete', { area: personal, paths: [Fd.oldList[0]] })

  // Freigabelinks
  await anna.post(F + '/shares', { area: personal, path: Fd.shareFolder, expiresAt: Math.floor(now.getTime() / 1000) + 14 * 86400, password: '', allowDownload: true })
  await anna.post(F + '/shares', { area: personal, path: Fd.shareFile, expiresAt: 0, password: Fd.sharePassword, allowDownload: false })

  // Ansicht: Urlaubsfotos als Raster.
  await anna.put(F + '/viewpref', { area: personal, path: Fd.shareFolder, view: 'grid', sort: 'name', desc: false })
  await sheet()
  await textDoc()
  log('Ablage fertig')
}

// Tabelle für den Office-Editor: leer auf dem Server anlegen, dann mit der Engine des Editors
// (web/node_modules/@ironcalc/wasm) füllen und über denselben Weg speichern wie der Editor.
// Ohne Umwandlungsprogramm (FERRUMCLOUD_SHEETCONV) entfällt sie.
async function sheet() {
  const S = D.files.sheet
  const tools = await anna.get(F + '/office/tools')
  if (!tools.sheet) {
    log('Tabelle übersprungen: sheetconv fehlt (FERRUMCLOUD_SHEETCONV setzen)')
    return
  }
  const W = new URL('../../web/node_modules/@ironcalc/wasm/', import.meta.url)
  const wasm = await import(new URL('wasm.js', W).href)
  wasm.initSync({ module: fs.readFileSync(new URL('wasm_bg.wasm', W)) })
  const m = new wasm.Model(S.title, 'en', 'Europe/Berlin', 'en')
  const income = [3200, 3200, 3350, 3200, 3200, 3400]
  const food = [540, 495, 610, 560, 520, 585]
  const power = [92, 92, 92, 92, 92, 92]
  S.head.forEach((h, c) => m.setUserInput(0, 1, c + 1, h))
  S.months.forEach((mo, i) => {
    const r = i + 2
    m.setUserInput(0, r, 1, mo)
    m.setUserInput(0, r, 2, String(income[i]))
    m.setUserInput(0, r, 3, '1150')
    m.setUserInput(0, r, 4, String(food[i]))
    m.setUserInput(0, r, 5, String(power[i]))
    m.setUserInput(0, r, 6, `=B${r}-C${r}-D${r}-E${r}`)
  })
  const last = S.months.length + 1
  const tr = last + 1
  m.setUserInput(0, tr, 1, S.total)
  for (const col of ['B', 'C', 'D', 'E', 'F']) m.setUserInput(0, tr, col.charCodeAt(0) - 64, `=SUM(${col}2:${col}${last})`)
  const area = (row, column, width, height = 1) => ({ sheet: 0, row, column, width, height })
  m.updateRangeStyle(area(1, 1, 6), 'font.b', 'true')
  m.updateRangeStyle(area(1, 1, 6), 'fill.color', '#F3E2CC')
  m.updateRangeStyle(area(tr, 1, 6), 'font.b', 'true')
  m.updateRangeStyle(area(2, 2, 5, tr - 1), 'num_fmt', '#,##0.00 €')
  m.setColumnsWidth(0, 1, 1, 130)
  m.setColumnsWidth(0, 2, 6, 110)
  m.setFrozenRowsCount(0, 1)
  m.renameSheet(0, S.sheet)
  m.evaluate()
  const dir = path.posix.dirname(S.path)
  const res = await anna.post(F + '/office/new', { area: family, dir, name: path.posix.basename(S.path) })
  const info = await anna.get(F + '/office/info' + q({ area: family, path: res.path }))
  await anna.putRaw(F + '/office/save' + q({ area: family, path: res.path, format: 'ironcalc', etag: info.etag }), m.toBytes())
  state.ids.sheet = { area: family, path: res.path }
  log('Tabelle', res.path)
}

// Textdokument für den Office-Editor: als DOCX erzeugt (assets.mjs) und hochgeladen, so wie man
// eine Datei aus Word in die Ablage legt.
async function textDoc() {
  const S = D.files.doc
  const tools = await anna.get(F + '/office/tools')
  if (!tools.doc) return
  const file = path.join(work, 'einladung.docx')
  A.docx(file, { ...S, lang }, work)
  const dir = path.posix.dirname(S.path)
  await anna.putRaw(F + '/upload' + q({ area: family, path: dir, name: path.posix.basename(S.path) }), fs.readFileSync(file))
  state.ids.doc = { area: family, path: S.path }
  log('Textdokument', S.path)
}

// ------------------------------------------------------------------------------ Dokumente
async function docs() {
  const Dd = D.docs
  const DO = F + '/docs'
  const inboxes = await anna.get(DO + '/inboxes')
  if (Dd.inbox) {
    // Der Server legt den persönlichen Eingang mit deutschem Namen an. Ordner umbenennen (die
    // Markierung zieht mit), Markierung entfernen und unter dem neuen Namen neu setzen; sie
    // gehört dann wie vorher dem Konto.
    const own = inboxes.find((x) => x.areaId === personal && x.path === 'Eingang')
    if (own) {
      await anna.post(F + '/rename', { area: personal, path: 'Eingang', name: Dd.inboxDir })
      await anna.del(`${DO}/inboxes/${own.id}`)
      await anna.post(DO + '/inboxes', { area: personal, path: Dd.inboxDir, name: Dd.inbox })
    } else {
      log('persönlicher Eingang nicht gefunden', JSON.stringify(inboxes))
    }
  }
  const tags = {}
  for (const [key, name, color] of Dd.tags) tags[key] = (await anna.post(DO + '/tags', { name, color, private: false })).id
  tags.important = (await anna.post(DO + '/tags', { name: Dd.privateTag, color: '#f08a1a', private: true })).id
  const sp = {}
  for (const [key, [name, template]] of Object.entries(Dd.storagePaths)) sp[key] = (await anna.post(DO + '/storagepaths', { name, template, areaId: 0, private: false })).id
  const corr = {}
  for (const [key, name] of Object.entries(Dd.correspondents)) corr[key] = (await anna.post(DO + '/correspondents', { name })).id
  const corrByName = Object.fromEntries(Object.entries(Dd.correspondents).map(([k, n]) => [n, corr[k]]))
  // Dokumententypen mit Speicherpfad als Vorgabe; die Gruppe darf Rechnungen lesen (Zugriff über
  // Kategorien).
  const types = {}
  for (const [key, [name, spKey]] of Object.entries(Dd.types || {})) types[key] = (await anna.post(DO + '/types', { name, storagePathId: spKey ? sp[spKey] : 0 })).id
  if (types.invoice) {
    await anna.put(DO + '/grants' + q({ kind: 'doc_type', id: types.invoice }), { grants: [{ groupId: state.ids.group, level: 1 }] }).catch((e) => log('Zugriff', e.message))
  }
  const rule = (r) => anna.post(DO + '/rules', { enabled: true, shared: true, position: 0, match: 'any', contentMode: 'phrase', filenameMode: 'words', filenameContains: '', senderIs: '', targetAreaId: 0, targetPathTemplate: '', ...r })
  for (const r of Dd.rules) {
    const { corr: ck, tags: tk, sp: sk, type: tyk, ...rest } = r
    await rule({ ...rest, correspondentId: corr[ck], docTypeId: types[tyk] || 0, tagIds: tk.map((k) => tags[k]), storagePathId: sp[sk] })
  }
  state.ids.tags = tags
  state.ids.storagePaths = sp
  state.ids.correspondents = corr
  state.ids.types = types

  const dir = path.join(work, 'docs')
  fs.mkdirSync(dir, { recursive: true })
  for (const d of Dd.defs) {
    A.pdfDoc(path.join(dir, d.file), { ...d, date: dmy(d.date), labels: D.pdf })
    await upload(anna, personal, Dd.inboxDir, path.join(dir, d.file))
  }
  // Warten, bis der Eingangslauf alle erkannt und mit Vorschlägen versehen hat.
  let items = []
  for (let i = 0; i < 120; i++) {
    const r = await anna.get(DO + q({ status: 'inbox', limit: 100 }))
    items = r.items || []
    if (items.length >= Dd.defs.length && items.every((x) => x.ocr !== 'pending' && x.ocr !== 'running')) break
    await sleep(1000)
  }
  log('Eingang:', items.length, 'Dokumente', items.map((x) => x.ocr).join(','))
  // Einen Teil ablegen, der Rest bleibt mit Vorschlag im Eingang.
  for (const d of Dd.defs.filter((x) => !x.inbox)) {
    const it = items.find((x) => x.name === d.file)
    if (!it) continue
    const s = it.suggestion || {}
    const correspondentId = s.correspondentId || corrByName[d.sender] || 0
    const tagIds = s.tagIds?.length ? s.tagIds : d.tax ? [tags.tax] : [tags.invoice]
    const storagePathId = s.storagePathId || (d.tax ? sp.tax : sp.invoices)
    const docTypeId = s.docTypeId || (d.tax ? types.info : types.invoice) || 0
    await anna.post(DO + '/file', { area: it.areaId, path: it.path, title: d.title, correspondentId, docTypeId, date: s.date || it.date || '', tagIds, storagePathId }).catch((e) => log('ablegen', d.file, e.message))
  }
  // Gespeicherte Ansichten
  for (const [name, tag, thisYear] of Dd.views) {
    await anna.post(DO + '/views', { name, filter: thisYear ? { tags: [tags[tag]], range: 'thisYear' } : { tags: [tags[tag]] }, sort: { key: 'date', desc: true }, showInSidebar: true })
  }
  log('Dokumente fertig')
}

// ------------------------------------------------------------------------------ Wiki
async function wiki() {
  const Wd = D.wiki
  const W = Wd.dir
  for (const [p, text] of Wd.pages) {
    await writeText(anna, family, W + '/' + p, text)
    if (p === Wd.pages[4][0]) {
      // Bild für die WLAN-Seite vor ihr hochladen, damit die Vorschau es gleich findet.
      const img = path.join(work, 'router.png')
      A.scene(img, 'night', 67, { w: 1000, h: 560, text: Wd.image.text })
      await upload(anna, family, W + '/' + Wd.image.dir, img, Wd.image.name)
    }
  }
  const w = await anna.post(F + '/wikis', { area: family, path: W, alias: Wd.alias })
  state.ids.wiki = w.id
  const site = await anna.post(F + '/sites', { area: family, path: W, slug: Wd.slug, title: Wd.title, subtitle: Wd.subtitle, accent: '#f08a1a', theme: 'dark', visibility: 'public' })
  state.ids.site = site.slug
  // Ein zweites, privates Wiki im eigenen Bereich.
  for (const [p, text] of Wd.private.pages) await writeText(anna, personal, Wd.private.dir + '/' + p, text)
  await anna.post(F + '/wikis', { area: personal, path: Wd.private.dir, alias: Wd.private.alias })
  log('Wiki fertig')
}

// ------------------------------------------------------------------------------ Kontakte
async function contacts() {
  const Cd = D.contacts
  const C = '/api/m/contacts'
  const books = await anna.get(C + '/addressbooks')
  const main = books.find((b) => b.isDefault)
  const book = main.id
  // Das Hauptadressbuch legt der Server mit deutschem Namen an; umbenennen geht.
  if (Cd.defaultBook) await anna.put(`${C}/addressbooks/${book}`, { name: Cd.defaultBook, color: main.color })
  const fam = await anna.post(C + '/addressbooks', { name: Cd.familyBook, color: '#22c55e' })
  const dir = path.join(work, 'contacts')
  fs.mkdirSync(dir, { recursive: true })
  for (const [i, p] of Cd.people.entries()) {
    const b = new Date(now.getTime() + p.bday * 86400e3)
    const by = 1960 + ((i * 7) % 35)
    const fields = {
      formattedName: `${p.given} ${p.family}`, given: p.given, family: p.family, org: p.org, title: p.title,
      phones: [{ type: i % 2 ? 'cell' : 'home', value: p.phone }], emails: [{ type: 'home', value: p.email }],
      addresses: i % 3 === 0 ? [{ type: 'home', ...Cd.address(i) }] : [],
      birthday: `${by}-${pad(b.getMonth() + 1)}-${pad(b.getDate())}`, groups: p.groups, note: i === 0 ? Cd.note : '',
    }
    const c = await anna.post(C + '/contacts', { addressBookId: i === 2 || i === 5 ? fam.id : book, fields })
    if (i < 7) {
      const img = path.join(dir, `p${i}.jpg`)
      A.scene(img, 'avatar', 70 + i, { w: 256, h: 256 })
      await anna.putRaw(`${C}/contacts/${c.id}/photo`, fs.readFileSync(img), 'image/jpeg')
    }
  }
  await anna.put(`${C}/addressbooks/${fam.id}/shares`, { shares: [{ userId: state.ids.users.ben, canWrite: true }] }).catch((e) => log('teilen', e.message))
  log('Kontakte fertig')
}

// ------------------------------------------------------------------------------ Kalender
function localISO(d) {
  const off = -d.getTimezoneOffset()
  const sign = off >= 0 ? '+' : '-'
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}:00${sign}${pad(Math.floor(Math.abs(off) / 60))}:${pad(Math.abs(off) % 60)}`
}
const ymd = (d) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`

async function calendar() {
  const K = '/api/m/calendar'
  const cals = await anna.get(K + '/calendars')
  const main = cals.calendars[0].id
  const Kd = D.calendar
  const E = Kd.events
  const fam = (await anna.post(K + '/calendars', { name: Kd.family, color: '#22c55e', kind: 'both' })).id
  const work = (await anna.post(K + '/calendars', { name: Kd.work, color: '#3b82f6', kind: 'event' })).id
  await anna.put(`${K}/calendars/${fam}/shares`, { shares: [{ userId: state.ids.users.ben, level: 2 }, { userId: state.ids.users.clara, level: 1 }] }).catch((e) => log('teilen', e.message))
  // Montag dieser Woche
  const monday = new Date(now)
  monday.setHours(0, 0, 0, 0)
  monday.setDate(monday.getDate() - ((monday.getDay() + 6) % 7))
  const at = (day, h, m = 0) => {
    const d = new Date(monday)
    d.setDate(d.getDate() + day)
    d.setHours(h, m, 0, 0)
    return d
  }
  const ev = (calendarId, summary, s, e, extra = {}) => anna.post(K + '/objects', { calendarId, kind: 'event', summary, start: localISO(s), end: localISO(e), allDay: false, ...extra })
  await ev(work, E.team[0], at(0, 9), at(0, 10), { rule: { freq: 'weekly', byDay: ['MO'] }, location: E.team[1] })
  await ev(fam, E.swim[0], at(1, 16), at(1, 17), { rule: { freq: 'weekly', byDay: ['TU'] }, location: E.swim[1] })
  await ev(fam, E.parents[0], at(2, 19), at(2, 20, 30), { location: E.parents[1], description: E.parents[2] })
  await ev(main, E.dentist[0], at(3, 8, 30), at(3, 9, 15), { location: E.dentist[1], alarms: [60] })
  await ev(work, E.project, at(3, 13), at(3, 14, 30))
  await ev(fam, E.bike, at(4, 10), at(4, 11))
  await ev(fam, E.bbq[0], at(5, 18), at(5, 22), { location: E.bbq[1] })
  await ev(main, E.run, at(6, 9), at(6, 10), { rule: { freq: 'weekly', byDay: ['SU'] } })
  await ev(work, E.lunch, at(1, 12), at(1, 13))
  await anna.post(K + '/objects', { calendarId: fam, kind: 'event', summary: E.holidays, start: ymd(at(7, 0)), end: ymd(at(11, 0)), allDay: true })
  // Gleich beginnender Termin mit Erinnerung: erzeugt einen Hinweis in der Glocke.
  const soon = new Date(now.getTime() + 10 * 60e3)
  await ev(main, E.parcel, soon, new Date(soon.getTime() + 30 * 60e3), { alarms: [15] })
  for (const [summary, days, prio] of Kd.todos) {
    await anna.post(K + '/objects', { calendarId: main, kind: 'todo', summary, due: ymd(new Date(now.getTime() + days * 86400e3)), allDay: true, priority: prio })
  }
  await anna.post(K + '/objects', { calendarId: main, kind: 'todo', summary: Kd.done, completed: true })
  state.ids.calendars = { main, fam, work }
  log('Kalender fertig')
}

// ------------------------------------------------------------------------------ Musik
async function music() {
  const M = '/api/m/music'
  const dir = path.join(work, 'music')
  fs.mkdirSync(dir, { recursive: true })
  const albums = D.music.albums
  const root = D.music.dir
  const tracks = []
  for (const [ai, a] of albums.entries()) {
    const folder = `${root}/${a.artist}/${a.album}`
    const cover = path.join(dir, `cover${ai}.jpg`)
    A.scene(cover, 'cover', 90 + ai, { w: 600, h: 600, text: a.album })
    await upload(anna, family, folder, cover, 'cover.jpg')
    for (const [ti, t] of a.tracks.entries()) {
      const name = `${pad(ti + 1)} ${t}.mp3`
      const f = path.join(dir, `a${ai}t${ti}.mp3`)
      A.tone(f, { seconds: 24 + ((ti * 7) % 20), freq: a.base * (1 + ti / 8), tags: { title: t, artist: a.artist, album_artist: a.artist, album: a.album, date: String(a.year), track: `${ti + 1}/${a.tracks.length}`, genre: a.genre } })
      await upload(anna, family, folder, f, name)
      tracks.push({ area: family, path: `${folder}/${name}`, ai, ti })
    }
  }
  for (const n of ['anna', 'ben', 'clara']) await (await as(n)).put(M + '/roots', { roots: [{ area: family, path: root }] })
  await anna.post('/api/m/system/jobs/music-meta/run', {}, { ok: [409] })
  for (let i = 0; i < 90; i++) {
    const st = await anna.get(M + '/meta-status')
    if (st.total >= tracks.length && st.pending === 0) break
    await sleep(1000)
  }
  // Bewertungen, Favoriten, Wiedergaben
  const ratings = [[0, 0, 5, true], [0, 2, 4, false], [2, 0, 5, true], [2, 3, 4, false], [1, 1, 3, false], [3, 2, 5, true]]
  for (const [ai, ti, rating, favorite] of ratings) {
    const t = tracks.find((x) => x.ai === ai && x.ti === ti)
    await anna.put(M + '/rating', { area: t.area, path: t.path, rating, favorite })
  }
  await anna.put(M + '/rating', { area: family, dir: `${root}/${albums[0].artist}/${albums[0].album}`, rating: 5, favorite: true })
  await anna.put(M + '/rating', { area: family, dir: `${root}/${albums[2].artist}/${albums[2].album}`, rating: 4, favorite: false })
  let t0 = Math.floor(now.getTime() / 1000) - 86400 * 3
  for (const [k, t] of tracks.entries()) {
    const n = (k * 5) % 4
    for (let j = 0; j < n; j++) {
      t0 += 120
      await anna.post(M + '/played', { area: t.area, path: t.path, at: t0, listened: 60 })
    }
  }
  const fav = tracks.filter((t) => (t.ai + t.ti) % 3 === 0).map((t) => ({ area: t.area, path: t.path, enabled: true }))
  await anna.post(M + '/playlists', { name: D.music.playlists[0], items: fav })
  await anna.post(M + '/playlists', { name: D.music.playlists[1], items: tracks.filter((t) => t.ai === 0 || t.ai === 4).map((t) => ({ area: t.area, path: t.path, enabled: true })) })
  state.ids.music = { album: `${root}/${albums[2].artist}/${albums[2].album}` }
  log('Musik fertig')
}

// ------------------------------------------------------------------------------ Bücher
function chapterText(seed, n) {
  // Jedes Kapitel mischt die Sätze anders, damit keine Absätze doppelt erscheinen.
  let x = seed * 9301 + 49297
  const rnd = () => ((x = (x * 9301 + 49297) % 233280) / 233280)
  const order = D.books.sentences.map((s) => [rnd(), s]).sort((a, b) => a[0] - b[0]).map((p) => p[1])
  const out = []
  for (let i = 0; i < n; i++) out.push(order.slice((i * 3) % order.length, (i * 3) % order.length + 3 + (i % 2)).join(' '))
  return out
}

async function books() {
  const Bd = D.books
  const dir = path.join(work, 'books')
  fs.mkdirSync(dir, { recursive: true })
  for (const [bi, b] of Bd.defs.entries()) {
    const cover = path.join(dir, `cover${bi}.jpg`)
    A.scene(cover, b.kind, 110 + bi, { w: 600, h: 900, text: b.title })
    const chapters = Bd.chapters.map((t, i) => ({ title: t, paragraphs: chapterText(bi * 7 + i + 1, 6) }))
    A.epub(path.join(dir, b.file), { title: b.title, author: b.author, lang, series: b.series, seriesIndex: b.idx, cover, chapters }, work)
    await upload(anna, family, Bd.dir, path.join(dir, b.file))
  }
  A.pdfDoc(path.join(dir, Bd.pdf.file), { ...Bd.pdf, date: dmy(daysAgo(30)), body: chapterText(2, 6), labels: D.pdf })
  await upload(anna, family, Bd.dir, path.join(dir, Bd.pdf.file))
  for (const n of ['anna', 'ben', 'clara']) await (await as(n)).put(F + '/books/roots', { roots: [{ area: family, path: Bd.dir }] })
  await anna.get(F + '/books')
  const at = (i) => Bd.dir + '/' + Bd.defs[i].file
  await anna.put(F + '/books/progress', { area: family, path: at(0), location: 'epubcfi(/6/6!/4/2/1:0)', fraction: 0.42 })
  await anna.put(F + '/books/progress', { area: family, path: at(2), location: 'epubcfi(/6/4!/4/2/1:0)', fraction: 0.12 })
  await anna.put(F + '/books/progress', { area: family, path: at(3), location: '', fraction: 1, finished: true })
  state.ids.book = at(0)
  log('Bücher fertig')
}

// ------------------------------------------------------------------------------ Lesezeichen
async function bookmarks() {
  const dir = path.join(work, 'icons')
  fs.mkdirSync(dir, { recursive: true })
  const icon = (i, color) => {
    const f = path.join(dir, `i${i}.png`)
    A.image(f, { w: 32, h: 32, colors: [color, '0xffffff'], seed: 130 + i, type: 'radial' })
    return 'data:image/png;base64,' + fs.readFileSync(f).toString('base64')
  }
  const t = Math.floor(daysAgo(20).getTime() / 1000)
  const bm = (i, url, title, tags, desc, color) => `<DT><A HREF="${url}" ADD_DATE="${t + i * 3600}" TAGS="${tags}" ICON="${icon(i, color)}">${title}</A>\n<DD>${desc}\n`
  const list = (items) => items.map((it) => bm(...it)).join('\n')
  const folder = (f) => (f.folder ? `<DT><H3>${f.folder}</H3>\n<DL><p>\n${f.sub ? folder(f.sub) : ''}${list(f.items)}\n</DL><p>\n` : list(f.items) + '\n')
  const html = `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE><H1>Bookmarks</H1>
<DL><p>
${D.bookmarks.map(folder).join('')}</DL><p>`
  const form = new FormData()
  form.append('file', new Blob([html], { type: 'text/html' }), 'bookmarks.html')
  const r = await fetch(process.env.FC_BASE + '/api/m/bookmarks/import', { method: 'POST', headers: { 'X-FerrumNix': '1', cookie: anna.cookie }, body: form })
  if (r.status >= 400) throw new Error('import ' + r.status + ' ' + (await r.text()))
  // Der Import legt einen Sammelordner an; seinen Inhalt auf die oberste Ebene holen.
  const BM = '/api/m/bookmarks'
  const folders = await anna.get(BM + '/folders')
  const flat = Array.isArray(folders) ? folders : folders.items || folders.folders || []
  const imp = flat.find((f) => !f.parentId)
  if (imp) {
    for (const f of flat.filter((x) => x.parentId === imp.id)) await anna.put(`${BM}/folders/${f.id}`, { parentId: 0 })
    const list = await anna.get(BM + '/bookmarks?folder=' + imp.id + '&limit=500')
    const items = Array.isArray(list) ? list : list.items || []
    if (items.length) await anna.post(BM + '/bookmarks/batch', { ids: items.map((x) => x.id), action: 'move', folderId: 0 })
    await anna.del(`${BM}/folders/${imp.id}`)
  }
  log('Lesezeichen fertig')
}

// ------------------------------------------------------------------------------ Beobachten
async function watch() {
  // Ohne Netz: Beobachtungen bleiben aus, ihren Verlauf zeigt shots.mjs mit vorgetäuschten
  // Antworten.
  const Wd = D.watch
  const Wt = '/api/m/watch/watches'
  const ids = []
  await mkdirs(anna, personal, Wd.downloads)
  ids.push((await anna.post(Wt, { kind: 'release', name: Wd.app.name, enabled: false, intervalMinutes: 60, release: { repo: Wd.app.repo, prerelease: false, assetPatterns: ['*.AppImage'], download: true, area: personal, path: Wd.downloads, subfolderPerVersion: false } })).id)
  ids.push((await anna.post(Wt, { kind: 'release', name: Wd.viewer.name, enabled: false, intervalMinutes: 360, release: { repo: Wd.viewer.repo, prerelease: true, assetPatterns: [], download: false, area: 0, path: '', subfolderPerVersion: false } })).id)
  ids.push((await anna.post(Wt, { kind: 'page', name: Wd.page1.name, enabled: false, intervalMinutes: 180, page: { url: Wd.page1.url, selector: Wd.page1.selector, keyword: Wd.page1.keyword, keywordMode: 'appears' } })).id)
  ids.push((await anna.post(Wt, { kind: 'page', name: Wd.page2.name, enabled: false, intervalMinutes: 1440, page: { url: Wd.page2.url, selector: '', keyword: '', keywordMode: 'any' } })).id)
  state.ids.watches = ids
  log('Beobachten fertig')
}

// ------------------------------------------------------------------------------ Backup
async function backup() {
  try {
    const repoDir = path.join(tmp, 'borg', D.backup.dir)
    fs.mkdirSync(path.dirname(repoDir), { recursive: true })
    const B = '/api/m/backup'
    const repo = await anna.post(B + '/repositories', { name: D.backup.repo, kind: 'local', url: repoDir, passphrase: 'demo-passphrase-2026', init: true, encryption: 'repokey-blake2' })
    const src = path.join(tmp, 'data', 'files', 'shared')
    const plan = await anna.post(B + '/plans', {
      name: D.backup.plan, enabled: true, mode: 'single', repositoryId: repo.id, base: null, initMissing: false,
      selection: { mode: 'list', paths: [src], root: '', names: [], depth: 1, ferrumnix: true }, excludes: ['*.tmp'], compression: 'lz4',
      archiveTemplate: D.backup.archive, schedule: { kind: 'daily', time: '02:30', weekday: 0, check: 'monthly' },
      prune: { daily: 7, weekly: 4, monthly: 6, yearly: 1, within: 0 },
    })
    // Eine Sicherung und danach eine Prüfung, damit der Verlauf in der Detailleiste des Plans
    // zwei Arten von Läufen zeigt.
    const wait = async (runId, what) => {
      for (let i = 0; i < 120; i++) {
        const r = await anna.get(`${B}/runs/${runId}`)
        const st = r.run?.status || r.status
        if (st && !['running', 'queued', 'pending'].includes(st)) {
          log(what, st)
          return
        }
        await sleep(1000)
      }
    }
    // Ein paar Dateien, die sich bis zur zweiten Sicherung ändern (Unterschied zwischen zwei
    // Archiven): eine wird geändert, eine entfernt, ein Ordner mit Belegen kommt hinzu.
    const Dd = D.backup.diff
    const home = path.join(src, String(state.ids.archive), Dd.folder)
    fs.mkdirSync(home, { recursive: true })
    const lines = (n, word) => Array.from({ length: n }, (_, i) => `${word} ${i + 1}`).join('\n') + '\n'
    fs.writeFileSync(path.join(home, Dd.list), lines(12, '-'))
    fs.writeFileSync(path.join(home, Dd.old), lines(40, Dd.old))
    const run = await anna.post(`${B}/plans/${plan.id}/run`)
    await wait(run.runId, 'Backup-Lauf')
    const check = await anna.post(`${B}/plans/${plan.id}/check`, { full: false })
    await wait(check.runId, 'Backup-Prüfung')
    state.ids.backupPlan = plan.id
    state.ids.backupRepo = repo.id
    // Archivnamen tragen Sekunden; die zweite Sicherung braucht eine neue.
    await sleep(1500)
    fs.appendFileSync(path.join(home, Dd.list), lines(30, '+'))
    fs.rmSync(path.join(home, Dd.old))
    const receipts = path.join(home, Dd.newDir)
    fs.mkdirSync(receipts, { recursive: true })
    Dd.newFiles.forEach((n, i) => fs.writeFileSync(path.join(receipts, n), lines(200 * (i + 1), n)))
    const run2 = await anna.post(`${B}/plans/${plan.id}/run`)
    await wait(run2.runId, 'Backup-Lauf 2')
  } catch (e) {
    log('Backup übersprungen:', e.message)
  }
}

// ------------------------------------------------------------------------------ Passwörter
// Tresore wie im Browser angelegt (dieselbe Verschlüsselung aus web/src/lib/vaultcrypto.js mit
// WebCrypto von Node): anna mit Einträgen, Gruppe geteilt mit der Gruppe Familie, ben mit einem
// an anna geteilten Eintrag. clara bekommt keinen Tresor (wartet, zeigt die Einrichtung).
async function vault() {
  const VC = await import(new URL('../../web/src/lib/vaultcrypto.js', import.meta.url).href)
  const Vd = D.vault
  const ben = await as('ben')
  const A = state.ids.users.anna
  const B = state.ids.users.ben
  const V = '/api/m/vault'
  const create = async (c, uid) => {
    const v = await VC.createVault(PASSWORD, uid)
    await c.post(V + '/setup', { password: PASSWORD, ...v.payload })
    return v
  }
  const full = (e) => ({ title: '', notes: '', tags: [], favorite: false, fields: [], username: '', password: '', urls: [], totp: null, history: [], ...e })
  const add = async (c, uid, wrapping, type, entry, groupId = '') => {
    const id = VC.newId()
    const ik = VC.newRawKey()
    await c.post(V + '/items', { id, groupId, type, keyWrap: await VC.wrapItemKey(wrapping, uid, id, ik), data: await VC.encryptItem(ik, uid, id, entry) })
    return { id, ik }
  }
  const va = await create(anna, A)
  const vb = await create(ben, B)
  let first = null
  for (const e of Vd.logins) {
    const h = (e.history || []).map((x) => ({ ...x, changedAt: daysAgo(40).getTime() }))
    const it = await add(anna, A, va.vaultKey, 'login', full({ ...e, history: h }))
    first ||= it
  }
  // Ein Anhang am ersten Eintrag, verschlüsselt wie im Browser.
  for (const f of Vd.attachments || []) {
    const attId = VC.newId()
    const enc = await VC.encryptAttachment(first.ik, A, first.id, attId, new TextEncoder().encode(f.text), { name: f.name, type: 'text/plain' })
    const res = await anna.raw('POST', V + '/items/' + first.id + '/attachments', enc.body, {
      'Content-Type': 'application/octet-stream', 'X-Vault-Attachment-Id': attId, 'X-Vault-Key-Wrap': enc.keyWrap, 'X-Vault-Meta': enc.meta,
    })
    if (res.status >= 400) throw new Error('vault attachment ' + res.status)
  }
  await add(anna, A, va.vaultKey, 'note', { title: Vd.note.title, notes: Vd.note.notes, tags: Vd.note.tags, favorite: false, fields: [] })
  const gid = VC.newId()
  const gk = VC.newRawKey()
  await anna.post(V + '/groups', { id: gid, keyWrap: await VC.wrapGroupKey(va.vaultKey, A, gid, gk), name: await VC.encryptGroupName(gk, A, gid, Vd.group) })
  for (const e of Vd.groupLogins) await add(anna, A, gk, 'login', full(e), gid)
  const pk = async (c, name) => (await c.get(V + '/people')).users.find((u) => u.username === name).publicKey
  await anna.post(V + '/shares', { kind: 'group', targetId: gid, groupId: state.ids.group, keys: [{ userId: B, wrapped: await VC.shareWrap(await pk(anna, 'ben'), gk, VC.aad.shareGroup(A, gid, 1)), keyVersion: 1 }] })
  const it = await add(ben, B, vb.vaultKey, 'login', full(Vd.fromBen))
  await ben.post(V + '/shares', { kind: 'item', targetId: it.id, userId: A, keys: [{ userId: A, wrapped: await VC.shareWrap(await pk(ben, 'anna'), it.ik, VC.aad.shareItem(B, it.id)), keyVersion: 1 }] })
  state.ids.vaultGroup = gid
  log('Passwörter fertig')
}

// ------------------------------------------------------------------------------ Übersicht
async function overview() {
  await anna.put('/api/m/widgets/config', { weather: D.overview.weather, noteArea: 0, notePath: D.overview.notePath, secondZone: 'America/New_York', secondLabel: 'New York' })
  const tiles = ['search', 'inbox', 'calendar', 'mail', 'clock', 'weather', 'recent', 'books', 'watch', 'note', 'backup', 'system', 'calc']
  await anna.post('/api/me/settings', { dashboard: tiles.map((id) => ({ id, on: id !== 'calc' })), dashboardColumns: 0 })
  log('Übersicht fertig')
  // Bereiche des Kontos: clara nutzt Musik, Beobachten und Passwörter nicht (Bild account-sections).
  // Erst ganz am Ende, damit die übrigen Schritte alles anlegen können.
  await anna.put(`/api/m/accounts/users/${state.ids.users.clara}/sections`, { disabled: ['music', 'watch', 'vault'] })
}

async function resume() {
  // Für Wiederholungen einzelner Schritte: Stand aus seed.json übernehmen.
  const old = JSON.parse(fs.readFileSync(path.join(tmp, 'seed.json'), 'utf8'))
  Object.assign(state, old)
  await anna.login('anna', state.totp.anna)
  personal = state.ids.personal
  family = state.ids.family
}

const steps = { accounts, areas, files, docs, wiki, contacts, calendar, music, books, bookmarks, watch, vault, backup, overview }
const skip = (process.env.SEED_SKIP || '').split(',')
const onlySteps = (process.env.SEED_ONLY || '').split(',').filter(Boolean)
try {
  if (onlySteps.length) await resume()
  for (const [name, fn] of Object.entries(steps)) {
    if (skip.includes(name) || (onlySteps.length && !onlySteps.includes(name))) continue
    await fn()
  }
} finally {
  fs.writeFileSync(path.join(tmp, 'seed.json'), JSON.stringify(state, null, 2))
}
log('fertig')
