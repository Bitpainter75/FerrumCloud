// Füllt einen frischen FerrumCloud-Server (FC_BASE, aus run.sh) mit Demodaten, so wie es
// Benutzer über die Oberfläche täten: nur über die HTTP-API. Alle Dateien erzeugt assets.mjs
// selbst; Namen, Firmen und Adressen sind erfunden.
//
// Ergebnis: Konten anna (Administrator, mit zweitem Faktor), ben, clara, Gruppe Familie,
// gemeinsamer Bereich Familie, dazu Inhalte für jede Seite des Handbuchs. Was die Screenshots
// brauchen (TOTP-Geheimnis, Nummern), steht danach in $FC_TMP/seed.json.
import fs from 'node:fs'
import path from 'node:path'
import { Client, PASSWORD, freshCode, q, sleep } from './lib.mjs'
import * as A from './assets.mjs'

const tmp = process.env.FC_TMP
if (!tmp || !fs.existsSync(tmp)) throw new Error('FC_TMP fehlt (Temp-Ordner aus run.sh)')
const work = path.join(tmp, 'assets')
fs.mkdirSync(work, { recursive: true })
const state = { totp: {}, ids: {} }
const log = (...a) => console.log('seed:', ...a)

// Bezugszeit: Termine und Daten liegen um "jetzt", damit die Bilder immer aktuell wirken.
const now = new Date()
const year = now.getFullYear()
const pad = (n) => String(n).padStart(2, '0')
const dmy = (d) => `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${d.getFullYear()}`
const daysAgo = (n) => new Date(now.getTime() - n * 86400e3)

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
  await anna.post('/api/me/settings', { language: 'de', theme: 'dark' })

  // Keine Abrufe ins Heimnetz; ins Internet geht die Demo ohnehin nicht (siehe README).
  await anna.put('/api/admin/settings', { values: { 'cfg.bookmarks.fetchPrivate': 'false', 'cfg.watch.fetchPrivate': 'false', 'cfg.instance.publicUrl': 'https://cloud.example.org' } })

  const users = {}
  for (const name of ['ben', 'clara']) {
    const u = await anna.post('/api/m/accounts/users', { username: name, password: PASSWORD, isAdmin: false })
    users[name] = u.id
  }
  const me = await anna.get('/api/me')
  users.anna = me.id
  const g = await anna.post('/api/m/accounts/groups', { name: 'Familie' })
  for (const id of Object.values(users)) await anna.post(`/api/m/accounts/groups/${g.id}/members`, { userId: id, member: true })
  await anna.post('/api/m/accounts/groups', { name: 'Gäste' })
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
    await clients[name].post('/api/me/settings', { language: 'de', theme: 'dark' })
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
  const fam = await anna.post(F + '/admin/areas', { name: 'Familie', kind: 'shared' })
  family = fam.id
  await anna.post(F + '/acl', { area: family, path: '', principalType: 'group', principalId: state.ids.group, level: 2 })
  const arch = await anna.post(F + '/admin/areas', { name: 'Archiv', kind: 'shared' })
  await anna.post(F + '/acl', { area: arch.id, path: '', principalType: 'user', principalId: state.ids.users.ben, level: 1 })
  state.ids.personal = personal
  state.ids.family = family
  state.ids.archive = arch.id
  for (const n of ['ben', 'clara']) await (await as(n)).get(F + '/areas')
}

const photoSets = {
  'Fotos/Urlaub an der See': [
    ['Strand am Morgen.jpg', 'sea', 3], ['Sonnenuntergang.jpg', 'sunset', 8], ['Bucht.jpg', 'sea', 11], ['Abendrot.jpg', 'sunset', 17],
    ['Ausblick.jpg', 'sea', 23], ['Hafenstadt bei Nacht.jpg', 'city', 5], ['Sternenhimmel.jpg', 'night', 13], ['Letzter Abend.jpg', 'sunset', 29],
  ],
  'Fotos/Wandern': [['Gipfel.jpg', 'mountains', 31], ['Bergsee.jpg', 'mountains', 37], ['Talblick.jpg', 'mountains', 41]],
  'Fotos/Garten': [['Blumenwiese.jpg', 'garden', 43], ['Sommer im Garten.jpg', 'garden', 47], ['Abend im Garten.jpg', 'sunset', 53]],
}

async function files() {
  const dir = path.join(work, 'fotos')
  fs.mkdirSync(dir, { recursive: true })
  for (const [folder, list] of Object.entries(photoSets)) {
    for (const [name, kind, seed] of list) {
      const f = path.join(dir, name)
      A.scene(f, kind, seed)
      await upload(anna, personal, folder, f)
    }
  }

  await writeText(anna, personal, 'Notizen/Einkaufsliste.md', '# Einkaufsliste\n\n- Milch\n- Brot\n- Äpfel\n- Kaffee\n- Blumenerde\n')
  await writeText(anna, personal, 'Notizen/Pinnwand.md', '## Diese Woche\n\n- **Mittwoch:** Elternabend 19 Uhr\n- Paket bei Nachbarn abholen\n- Fahrrad zur Inspektion\n')
  await writeText(anna, personal, 'Notizen/Ideen für den Sommer.md', '# Ideen für den Sommer\n\n1. Radtour an den See\n2. Zelten im Garten\n3. Flohmarkt organisieren\n')
  await writeText(anna, personal, 'Notizen/Entwurf.md', 'Alter Entwurf, kann weg.\n')
  await writeText(anna, personal, 'Projekte/Umzug/Checkliste.md', '# Umzug\n\n- [x] Kartons besorgen\n- [ ] Nachsendeauftrag\n- [ ] Strom ummelden\n')
  A.image(path.join(dir, 'Grundriss.png'), { w: 1200, h: 800, colors: ['0xf1faee', '0xa8dadc', '0x457b9d'], seed: 41, text: 'Grundriss' })
  await upload(anna, personal, 'Projekte/Umzug', path.join(dir, 'Grundriss.png'))
  A.image(path.join(dir, 'alt.jpg'), { w: 800, h: 600, colors: ['0x6c757d', '0xadb5bd'], seed: 43 })
  await upload(anna, personal, 'Fotos', path.join(dir, 'alt.jpg'), 'Unscharf.jpg')

  // Versionen entstehen, wenn verschiedene Konten nacheinander speichern.
  const plan = 'Haushalt/Putzplan.md'
  await writeText(anna, family, plan, '# Putzplan\n\n| Woche | Küche | Bad |\n|---|---|---|\n| 1 | Anna | Ben |\n')
  await writeText(await as('ben'), family, plan, '# Putzplan\n\n| Woche | Küche | Bad |\n|---|---|---|\n| 1 | Anna | Ben |\n| 2 | Ben | Clara |\n')
  await writeText(await as('clara'), family, plan, '# Putzplan\n\n| Woche | Küche | Bad |\n|---|---|---|\n| 1 | Anna | Ben |\n| 2 | Ben | Clara |\n| 3 | Clara | Anna |\n')
  await writeText(anna, family, plan, '# Putzplan\n\nWer ist wann dran?\n\n| Woche | Küche | Bad | Müll |\n|---|---|---|---|\n| 1 | Anna | Ben | Clara |\n| 2 | Ben | Clara | Anna |\n| 3 | Clara | Anna | Ben |\n')
  await writeText(anna, family, 'Haushalt/Rezepte/Pfannkuchen.md', '# Pfannkuchen\n\n- 250 g Mehl\n- 3 Eier\n- 500 ml Milch\n- 1 Prise Salz\n')
  for (const [n, kind, seed] of [['Ausflug in die Stadt.jpg', 'city', 59], ['Familienfest.jpg', 'garden', 61]]) {
    A.scene(path.join(dir, n), kind, seed)
    await upload(anna, family, 'Fotos', path.join(dir, n))
  }

  // Papierkorb
  await anna.post(F + '/delete', { area: personal, paths: ['Fotos/Unscharf.jpg', 'Notizen/Entwurf.md'] })
  await writeText(anna, personal, 'Notizen/Alte Liste.txt', 'Batterien\nGlühbirnen\n')
  await anna.post(F + '/delete', { area: personal, paths: ['Notizen/Alte Liste.txt'] })

  // Freigabelinks
  await anna.post(F + '/shares', { area: personal, path: 'Fotos/Urlaub an der See', expiresAt: Math.floor(now.getTime() / 1000) + 14 * 86400, password: '', allowDownload: true })
  await anna.post(F + '/shares', { area: personal, path: 'Projekte/Umzug/Grundriss.png', expiresAt: 0, password: 'umzug', allowDownload: false })

  // Ansicht: Urlaubsfotos als Raster.
  await anna.put(F + '/viewpref', { area: personal, path: 'Fotos/Urlaub an der See', view: 'grid', sort: 'name', desc: false })
  log('Ablage fertig')
}

// ------------------------------------------------------------------------------ Dokumente
const docsDefs = [
  { file: 'Flyer Gemeindefest.pdf', sender: 'Gemeinde Musterstadt', address: 'Rathausplatz 1, 12345 Musterstadt', title: 'Einladung zum Gemeindefest', date: daysAgo(2),
    body: ['Herzliche Einladung zum Gemeindefest auf dem Rathausplatz mit Musik, Kuchen und Flohmarkt.'], lines: [], total: '', inbox: true },
  { file: 'Rechnung Strom Oktober.pdf', sender: 'Stadtwerke Musterstadt', address: 'Energieweg 1, 12345 Musterstadt', title: 'Stromrechnung Oktober', date: daysAgo(40),
    body: ['Sehr geehrte Familie Beispiel,', 'für Ihren Stromverbrauch im Abrechnungszeitraum stellen wir Ihnen folgenden Betrag in Rechnung. Kundennummer 4711-0815.'],
    lines: [['Arbeitspreis 312 kWh', '96,72 €'], ['Grundpreis', '12,50 €'], ['Mehrwertsteuer 19 %', '20,75 €']], total: '129,97 €', inbox: false },
  { file: 'Rechnung Strom November.pdf', sender: 'Stadtwerke Musterstadt', address: 'Energieweg 1, 12345 Musterstadt', title: 'Stromrechnung November', date: daysAgo(6),
    body: ['Sehr geehrte Familie Beispiel,', 'für Ihren Stromverbrauch im Abrechnungszeitraum stellen wir Ihnen folgenden Betrag in Rechnung. Kundennummer 4711-0815.'],
    lines: [['Arbeitspreis 344 kWh', '106,64 €'], ['Grundpreis', '12,50 €'], ['Mehrwertsteuer 19 %', '22,64 €']], total: '141,78 €', inbox: true },
  { file: 'Wasser Abschlag.pdf', sender: 'Stadtwerke Musterstadt', address: 'Energieweg 1, 12345 Musterstadt', title: 'Abschlagsplan Wasser', date: daysAgo(120),
    body: ['Ihr neuer Abschlagsplan für Trinkwasser und Abwasser.'], lines: [['Monatlicher Abschlag', '38,00 €']], total: '', inbox: false },
  { file: 'Beitragsrechnung Hausrat.pdf', sender: 'Versicherung Beispiel AG', address: 'Sicherheitsplatz 3, 54321 Beispielstadt', title: 'Beitragsrechnung Hausratversicherung', date: daysAgo(3),
    body: ['Sehr geehrte Frau Beispiel,', 'anbei erhalten Sie die Beitragsrechnung für Ihre Hausratversicherung, Vertragsnummer HV-2026-118.'],
    lines: [['Jahresbeitrag Hausrat', '148,20 €'], ['Versicherungsteuer', '28,16 €']], total: '176,36 €', inbox: true },
  { file: 'Kfz Versicherung.pdf', sender: 'Versicherung Beispiel AG', address: 'Sicherheitsplatz 3, 54321 Beispielstadt', title: 'Versicherungsschein Kfz', date: daysAgo(200),
    body: ['Ihr Versicherungsschein für das Fahrzeug MU-ST 2026.'], lines: [['Haftpflicht', '312,00 €'], ['Teilkasko', '96,00 €']], total: '408,00 €', inbox: false },
  { file: 'Zahnarzt Rechnung.pdf', sender: 'Zahnarztpraxis Dr. Muster', address: 'Lächelgasse 8, 12345 Musterstadt', title: 'Rechnung Prophylaxe', date: daysAgo(1),
    body: ['Für die Behandlung am ' + dmy(daysAgo(9)) + ' berechnen wir:'], lines: [['Professionelle Zahnreinigung', '95,00 €']], total: '95,00 €', inbox: true },
  { file: 'Inspektion.pdf', sender: 'Autohaus Muster', address: 'Ringstraße 21, 12345 Musterstadt', title: 'Rechnung Inspektion', date: daysAgo(75),
    body: ['Rechnung für die Inspektion Ihres Fahrzeugs MU-ST 2026.'], lines: [['Inspektion nach Herstellervorgabe', '289,00 €'], ['Ölwechsel', '79,90 €']], total: '368,90 €', inbox: false },
  { file: 'Lohnsteuerbescheinigung.pdf', sender: 'Beispiel GmbH', address: 'Industriestraße 4, 12345 Musterstadt', title: 'Lohnsteuerbescheinigung', date: daysAgo(300),
    body: ['Ausdruck der elektronischen Lohnsteuerbescheinigung für ' + (year - 1) + '.'], lines: [['Bruttoarbeitslohn', '48.200,00 €']], total: '', inbox: false },
]

async function docs() {
  const D = F + '/docs'
  await anna.get(D + '/inboxes')
  const tags = {}
  for (const [name, color] of [['Rechnung', '#e74c3c'], ['Strom', '#facc15'], ['Wasser', '#3b82f6'], ['Versicherung', '#8b5cf6'], ['Gesundheit', '#22c55e'], ['Auto', '#0891b2'], ['Steuer', '#f03b88']]) {
    tags[name] = (await anna.post(D + '/tags', { name, color, private: false })).id
  }
  tags['Wichtig'] = (await anna.post(D + '/tags', { name: 'Wichtig', color: '#f08a1a', private: true })).id
  const sp = {}
  sp.Rechnungen = (await anna.post(D + '/storagepaths', { name: 'Rechnungen', template: 'Dokumente/{{ correspondent }}/{{ created_year }}/{{ title }}', areaId: 0, private: false })).id
  sp.Versicherungen = (await anna.post(D + '/storagepaths', { name: 'Versicherungen', template: 'Dokumente/Versicherungen/{{ correspondent }}/{{ title }}', areaId: 0, private: false })).id
  sp.Steuer = (await anna.post(D + '/storagepaths', { name: 'Steuer', template: 'Dokumente/Steuer/{{ created_year }}/{{ title }}', areaId: 0, private: false })).id
  const corr = {}
  for (const name of ['Stadtwerke Musterstadt', 'Versicherung Beispiel AG', 'Zahnarztpraxis Dr. Muster', 'Autohaus Muster', 'Beispiel GmbH']) {
    corr[name] = (await anna.post(D + '/correspondents', { name })).id
  }
  const rule = (r) => anna.post(D + '/rules', { enabled: true, shared: true, position: 0, match: 'any', contentMode: 'phrase', filenameMode: 'words', filenameContains: '', senderIs: '', targetAreaId: 0, targetPathTemplate: '', ...r })
  await rule({ name: 'Stadtwerke Strom', contentContains: 'Stadtwerke Musterstadt', correspondentId: corr['Stadtwerke Musterstadt'], tagIds: [tags.Rechnung, tags.Strom], titleTemplate: 'Stromrechnung {month}-{year}', storagePathId: sp.Rechnungen })
  await rule({ name: 'Versicherung', contentContains: 'Versicherung Beispiel AG', correspondentId: corr['Versicherung Beispiel AG'], tagIds: [tags.Versicherung], titleTemplate: '', storagePathId: sp.Versicherungen })
  await rule({ name: 'Zahnarzt', contentMode: 'words', contentContains: 'Zahnarztpraxis, Prophylaxe', correspondentId: corr['Zahnarztpraxis Dr. Muster'], tagIds: [tags.Rechnung, tags.Gesundheit], titleTemplate: '', storagePathId: sp.Rechnungen })
  await rule({ name: 'Autohaus', contentContains: 'Autohaus Muster', correspondentId: corr['Autohaus Muster'], tagIds: [tags.Rechnung, tags.Auto], titleTemplate: '', storagePathId: sp.Rechnungen })
  state.ids.tags = tags
  state.ids.storagePaths = sp
  state.ids.correspondents = corr

  const dir = path.join(work, 'docs')
  fs.mkdirSync(dir, { recursive: true })
  for (const d of docsDefs) {
    A.pdfDoc(path.join(dir, d.file), { ...d, date: dmy(d.date) })
    await upload(anna, personal, 'Eingang', path.join(dir, d.file))
  }
  // Warten, bis der Eingangslauf alle erkannt und mit Vorschlägen versehen hat.
  let items = []
  for (let i = 0; i < 120; i++) {
    const r = await anna.get(D + q({ status: 'inbox', limit: 100 }))
    items = r.items || []
    if (items.length >= docsDefs.length && items.every((x) => x.ocr !== 'pending' && x.ocr !== 'running')) break
    await sleep(1000)
  }
  log('Eingang:', items.length, 'Dokumente', items.map((x) => x.ocr).join(','))
  // Einen Teil ablegen, der Rest bleibt mit Vorschlag im Eingang.
  for (const d of docsDefs.filter((x) => !x.inbox)) {
    const it = items.find((x) => x.name === d.file)
    if (!it) continue
    const s = it.suggestion || {}
    const correspondentId = s.correspondentId || corr[d.sender] || 0
    const tagIds = s.tagIds?.length ? s.tagIds : d.sender === 'Beispiel GmbH' ? [tags.Steuer] : [tags.Rechnung]
    const storagePathId = s.storagePathId || (d.sender === 'Beispiel GmbH' ? sp.Steuer : sp.Rechnungen)
    await anna.post(D + '/file', { area: it.areaId, path: it.path, title: d.title, correspondentId, date: s.date || it.date || '', tagIds, storagePathId }).catch((e) => log('ablegen', d.file, e.message))
  }
  // Gespeicherte Ansicht
  await anna.post(D + '/views', { name: 'Rechnungen ' + year, filter: { tags: [tags.Rechnung], range: 'thisYear' }, sort: { key: 'date', desc: true }, showInSidebar: true })
  await anna.post(D + '/views', { name: 'Versicherungen', filter: { tags: [tags.Versicherung] }, sort: { key: 'date', desc: true }, showInSidebar: true })
  log('Dokumente fertig')
}

// ------------------------------------------------------------------------------ Wiki
async function wiki() {
  const W = 'Wiki'
  await writeText(anna, family, W + '/index.md', `---
title: Familienwiki
---
# Willkommen im Familienwiki

Hier sammeln wir alles, was im Haushalt immer wieder gebraucht wird.

:::tip
Neue Seiten legst du im Seitenbaum links mit dem Plus an.
:::

## Schnellzugriff

- [Heizung entlüften](Haushalt/Heizung.md)
- [Mülltrennung](Haushalt/Muelltrennung.md)
- [WLAN für Gäste](Technik/WLAN.md)

## Notfallnummern

| Wer | Nummer |
|---|---|
| Hausverwaltung | 01234 567890 |
| Kinderarzt | 01234 112233 |
`)
  await writeText(anna, family, W + '/Haushalt/index.md', '# Haushalt\n\nAlles rund um Wohnung und Garten.\n')
  await writeText(anna, family, W + '/Haushalt/Heizung.md', `# Heizung entlüften

Wenn die Heizkörper gluckern oder oben kalt bleiben, ist Luft im System.

## Das brauchst du

- Entlüftungsschlüssel (liegt in der Küchenschublade)
- Lappen und kleines Gefäß

## So geht es

1. Heizung abschalten und eine halbe Stunde warten.
2. Ventil oben am Heizkörper langsam öffnen, bis Wasser kommt.
3. Ventil schließen und den Druck am Kessel prüfen (1,5 bar).

:::warning
Der Druck darf nicht unter 1 bar fallen. Sonst Wasser nachfüllen.
:::

Siehe auch [Mülltrennung](Muelltrennung.md).
`)
  await writeText(anna, family, W + '/Haushalt/Muelltrennung.md', `# Mülltrennung

| Tonne | Was hinein darf | Abholung |
|---|---|---|
| Gelb | Verpackungen | Dienstag |
| Blau | Papier, Pappe | jeden zweiten Freitag |
| Braun | Bioabfall | Donnerstag |
| Grau | Restmüll | Montag |

:::info
Glas kommt in die Container an der Schule.
:::
`)
  await writeText(anna, family, W + '/Technik/index.md', '# Technik\n\nRouter, Drucker und alles mit Kabel.\n')
  const img = path.join(work, 'router.png')
  A.scene(img, 'night', 67, { w: 1000, h: 560, text: 'Router im Flur' })
  await upload(anna, family, W + '/Technik/assets', img, 'router.png')
  await writeText(anna, family, W + '/Technik/WLAN.md', `# WLAN für Gäste

Das Gästenetz heißt **Musterhaus-Gast**. Das Kennwort steht auf der Karte am Kühlschrank.

![Router im Flur](assets/router.png)

## Wenn nichts mehr geht

1. Router aus- und nach zehn Sekunden wieder einschalten.
2. Zwei Minuten warten, bis alle Lampen grün leuchten.

\`\`\`
Name: Musterhaus-Gast
Band: 2,4 und 5 GHz
\`\`\`
`)
  await writeText(anna, family, W + '/Technik/Drucker.md', '# Drucker\n\nDer Drucker steht im Arbeitszimmer und druckt beidseitig.\n\n- Toner: Typ 12A\n- Papier: A4, 80 g\n')
  const w = await anna.post(F + '/wikis', { area: family, path: W, alias: 'Familienwiki' })
  state.ids.wiki = w.id
  const site = await anna.post(F + '/sites', { area: family, path: W, slug: 'familienwiki', title: 'Familienwiki', subtitle: 'Alles Wichtige rund um unser Zuhause', accent: '#f08a1a', theme: 'dark', visibility: 'public' })
  state.ids.site = site.slug
  // Ein zweites, privates Wiki im eigenen Bereich.
  await writeText(anna, personal, 'Rezepte/index.md', '# Rezepte\n\nUnsere Lieblingsrezepte.\n')
  await writeText(anna, personal, 'Rezepte/Kartoffelsuppe.md', '# Kartoffelsuppe\n\n- 1 kg Kartoffeln\n- 2 Möhren\n- 1 Zwiebel\n')
  await anna.post(F + '/wikis', { area: personal, path: 'Rezepte', alias: 'Rezepte' })
  log('Wiki fertig')
}

// ------------------------------------------------------------------------------ Kontakte
const people = [
  { given: 'Maria', family: 'Sommer', org: 'Gemeinde Musterstadt', title: 'Bürgerbüro', phone: '01234 556677', email: 'maria.sommer@example.org', bday: 1, colors: ['0x7b2cbf', '0xc77dff'], groups: ['Nachbarn'] },
  { given: 'Jonas', family: 'Winter', org: 'Autohaus Muster', title: 'Werkstatt', phone: '01234 998877', email: 'jonas.winter@example.com', bday: 5, colors: ['0x0077b6', '0x90e0ef'], groups: ['Handwerker'] },
  { given: 'Lena', family: 'Herbst', org: '', title: '', phone: '0170 1234567', email: 'lena.herbst@example.net', bday: 12, colors: ['0xd62828', '0xf77f00'], groups: ['Freunde'] },
  { given: 'Paul', family: 'Frühling', org: 'Schreinerei Frühling', title: 'Meister', phone: '01234 445566', email: 'info@schreinerei.example', bday: 40, colors: ['0x2d6a4f', '0x95d5b2'], groups: ['Handwerker'] },
  { given: 'Sophie', family: 'Berg', org: 'Zahnarztpraxis Dr. Muster', title: 'Praxisteam', phone: '01234 112233', email: 'praxis@zahnarzt.example', bday: 80, colors: ['0x3a0ca3', '0x4cc9f0'], groups: ['Ärzte'] },
  { given: 'Tim', family: 'Tal', org: '', title: '', phone: '0171 7654321', email: 'tim.tal@example.org', bday: 150, colors: ['0x6a040f', '0xe85d04'], groups: ['Freunde'] },
  { given: 'Emma', family: 'Wald', org: 'Grundschule Musterstadt', title: 'Klassenlehrerin', phone: '01234 887766', email: 'e.wald@schule.example', bday: 200, colors: ['0x386641', '0xa7c957'], groups: ['Schule'] },
  { given: 'Noah', family: 'Feld', org: '', title: '', phone: '0172 1112223', email: 'noah.feld@example.com', bday: 260, colors: ['0x14213d', '0xfca311'], groups: ['Freunde', 'Nachbarn'] },
  { given: 'Hanna', family: 'Bach', org: 'Kinderarztpraxis am Park', title: 'Ärztin', phone: '01234 334455', email: 'praxis@kinderarzt.example', bday: 300, colors: ['0x9d0208', '0xffba08'], groups: ['Ärzte'] },
]

async function contacts() {
  const C = '/api/m/contacts'
  const books = await anna.get(C + '/addressbooks')
  const book = books.find((b) => b.isDefault).id
  const fam = await anna.post(C + '/addressbooks', { name: 'Familie', color: '#22c55e' })
  const dir = path.join(work, 'contacts')
  fs.mkdirSync(dir, { recursive: true })
  for (const [i, p] of people.entries()) {
    const b = new Date(now.getTime() + p.bday * 86400e3)
    const by = 1960 + ((i * 7) % 35)
    const fields = {
      formattedName: `${p.given} ${p.family}`, given: p.given, family: p.family, org: p.org, title: p.title,
      phones: [{ type: i % 2 ? 'cell' : 'home', value: p.phone }], emails: [{ type: 'home', value: p.email }],
      addresses: i % 3 === 0 ? [{ type: 'home', street: `Musterweg ${i + 3}`, city: 'Musterstadt', postalCode: '12345', country: 'Deutschland' }] : [],
      birthday: `${by}-${pad(b.getMonth() + 1)}-${pad(b.getDate())}`, groups: p.groups, note: i === 0 ? 'Hat einen Zweitschlüssel für die Wohnung.' : '',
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
  const fam = (await anna.post(K + '/calendars', { name: 'Familie', color: '#22c55e', kind: 'both' })).id
  const work = (await anna.post(K + '/calendars', { name: 'Arbeit', color: '#3b82f6', kind: 'event' })).id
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
  await ev(work, 'Teambesprechung', at(0, 9), at(0, 10), { rule: { freq: 'weekly', byDay: ['MO'] }, location: 'Raum 2' })
  await ev(fam, 'Schwimmkurs Clara', at(1, 16), at(1, 17), { rule: { freq: 'weekly', byDay: ['TU'] }, location: 'Hallenbad' })
  await ev(fam, 'Elternabend', at(2, 19), at(2, 20, 30), { location: 'Grundschule Musterstadt', description: 'Thema: Klassenfahrt im Frühjahr' })
  await ev(main, 'Zahnarzt', at(3, 8, 30), at(3, 9, 15), { location: 'Lächelgasse 8', alarms: [60] })
  await ev(work, 'Projekt Abstimmung', at(3, 13), at(3, 14, 30))
  await ev(fam, 'Fahrrad zur Inspektion', at(4, 10), at(4, 11))
  await ev(fam, 'Grillabend bei Sommers', at(5, 18), at(5, 22), { location: 'Musterweg 3' })
  await ev(main, 'Laufen im Park', at(6, 9), at(6, 10), { rule: { freq: 'weekly', byDay: ['SU'] } })
  await ev(work, 'Mittagessen mit Lena', at(1, 12), at(1, 13))
  await anna.post(K + '/objects', { calendarId: fam, kind: 'event', summary: 'Ferien', start: ymd(at(7, 0)), end: ymd(at(11, 0)), allDay: true })
  // Gleich beginnender Termin mit Erinnerung: erzeugt einen Hinweis in der Glocke.
  const soon = new Date(now.getTime() + 10 * 60e3)
  await ev(main, 'Paket beim Nachbarn abholen', soon, new Date(soon.getTime() + 30 * 60e3), { alarms: [15] })
  for (const [summary, days, prio] of [['Steuererklärung abgeben', 12, 1], ['Geschenk für Lena besorgen', 3, 5], ['Winterreifen wechseln', 8, 5]]) {
    await anna.post(K + '/objects', { calendarId: main, kind: 'todo', summary, due: ymd(new Date(now.getTime() + days * 86400e3)), allDay: true, priority: prio })
  }
  await anna.post(K + '/objects', { calendarId: main, kind: 'todo', summary: 'Kartons besorgen', completed: true })
  state.ids.calendars = { main, fam, work }
  log('Kalender fertig')
}

// ------------------------------------------------------------------------------ Musik
const albums = [
  { artist: 'Nordlicht Ensemble', album: 'Polarnacht', year: 2024, genre: 'Ambient', colors: ['0x03045e', '0x0077b6', '0x48cae4'], tracks: ['Erstes Licht', 'Eisblumen', 'Polarnacht', 'Sternenstaub', 'Morgenröte'], base: 220 },
  { artist: 'Die Gartenzwerge', album: 'Unkraut vergeht nicht', year: 2021, genre: 'Pop', colors: ['0x386641', '0x6a994e', '0xf2e8cf'], tracks: ['Rasen mähen', 'Gießkanne', 'Komposthaufen', 'Sommerregen'], base: 330 },
  { artist: 'Clara Klang', album: 'Morgenrot', year: 2023, genre: 'Jazz', colors: ['0x9d0208', '0xf48c06', '0xffba08'], tracks: ['Kaffee am Fenster', 'Straßenbahn', 'Regen in der Stadt', 'Nachtschicht', 'Morgenrot'], base: 262 },
  { artist: 'Kiesel & Sand', album: 'Gezeiten', year: 2019, genre: 'Folk', colors: ['0xe9c46a', '0xf4a261', '0x264653'], tracks: ['Ebbe', 'Flut', 'Möwen', 'Strandgut'], base: 294 },
  { artist: 'Stadtrand Trio', album: 'Laternen', year: 2022, genre: 'Jazz', tracks: ['Blaue Stunde', 'Laternen', 'Letzte Bahn', 'Kopfsteinpflaster'], base: 196 },
  { artist: 'Die Gartenzwerge', album: 'Blühende Zeiten', year: 2017, genre: 'Pop', tracks: ['Tulpenfeld', 'Hummelflug', 'Zaungast'], base: 349 },
  { artist: 'Kiesel & Sand', album: 'Leise Wellen', year: 2016, genre: 'Folk', tracks: ['Dünengras', 'Leuchtfeuer', 'Fernweh', 'Heimathafen'], base: 277 },
  { artist: 'Nordlicht Ensemble', album: 'Fjordlieder', year: 2020, genre: 'Ambient', colors: ['0x14213d', '0x4361ee', '0xe5e5e5'], tracks: ['Fjord', 'Nebel', 'Heimkehr'], base: 247 },
]

async function music() {
  const M = '/api/m/music'
  const dir = path.join(work, 'music')
  fs.mkdirSync(dir, { recursive: true })
  const tracks = []
  for (const [ai, a] of albums.entries()) {
    const folder = `Musik/${a.artist}/${a.album}`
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
  for (const n of ['anna', 'ben', 'clara']) await (await as(n)).put(M + '/roots', { roots: [{ area: family, path: 'Musik' }] })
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
  await anna.put(M + '/rating', { area: family, dir: `Musik/${albums[0].artist}/${albums[0].album}`, rating: 5, favorite: true })
  await anna.put(M + '/rating', { area: family, dir: `Musik/${albums[2].artist}/${albums[2].album}`, rating: 4, favorite: false })
  let t0 = Math.floor(now.getTime() / 1000) - 86400 * 3
  for (const [k, t] of tracks.entries()) {
    const n = (k * 5) % 4
    for (let j = 0; j < n; j++) {
      t0 += 120
      await anna.post(M + '/played', { area: t.area, path: t.path, at: t0, listened: 60 })
    }
  }
  const fav = tracks.filter((t) => (t.ai + t.ti) % 3 === 0).map((t) => ({ area: t.area, path: t.path, enabled: true }))
  await anna.post(M + '/playlists', { name: 'Lieblingslieder', items: fav })
  await anna.post(M + '/playlists', { name: 'Zum Einschlafen', items: tracks.filter((t) => t.ai === 0 || t.ai === 4).map((t) => ({ area: t.area, path: t.path, enabled: true })) })
  state.ids.music = { album: `Musik/${albums[2].artist}/${albums[2].album}` }
  log('Musik fertig')
}

// ------------------------------------------------------------------------------ Bücher
const bookDefs = [
  { file: 'Die Reise zum Leuchtturm.epub', kind: 'sea', title: 'Die Reise zum Leuchtturm', author: 'Marta Kieselbach', series: 'Küstengeschichten', idx: 1, colors: ['0x0b3954', '0x087e8b', '0xbfd7ea'] },
  { file: 'Sturm über der Bucht.epub', kind: 'sunset', title: 'Sturm über der Bucht', author: 'Marta Kieselbach', series: 'Küstengeschichten', idx: 2, colors: ['0x22223b', '0x4a4e69', '0xc9ada7'] },
  { file: 'Der kleine Gärtner.epub', kind: 'garden', title: 'Der kleine Gärtner', author: 'Theo Grünwald', series: '', idx: 1, colors: ['0x283618', '0x606c38', '0xfefae0'] },
  { file: 'Nachts im Museum der Dinge.epub', kind: 'night', title: 'Nachts im Museum der Dinge', author: 'Ida Sternberg', series: '', idx: 1, colors: ['0x3c096c', '0x7b2cbf', '0xe0aaff'] },
]
const sentences = [
  'Der Wind kam vom Meer und trug den Geruch von Salz und Tang über die Dünen.',
  'Auf dem Weg zum Hafen zählte sie die Möwen, die auf den Pfählen saßen, und verlor jedes Mal den Faden.',
  'Niemand wusste genau, wann der alte Leuchtturm zuletzt geleuchtet hatte, aber alle erzählten davon.',
  'Im Laden an der Ecke gab es Brot, Briefmarken und Neuigkeiten, und das meiste davon war frisch.',
  'Sie nahm die Karte aus der Tasche, faltete sie auf und strich mit dem Finger die Küstenlinie entlang.',
  'Als die Sonne tiefer sank, färbte sich das Wasser erst golden, dann rosa und schließlich tiefblau.',
  'Ihr Großvater hatte immer gesagt, dass man das Meer nicht verstehen müsse, um es zu mögen.',
  'Am nächsten Morgen lag Nebel über dem Watt, und die Welt war so still, als hielte sie den Atem an.',
  'Der Fährmann grüßte mit zwei Fingern an der Mütze und sprach den ganzen Weg über kein Wort.',
  'Hinter dem Deich begannen die Wiesen, auf denen Schafe standen, die sich für nichts interessierten.',
  'In der Küche roch es nach Tee mit Kandis, und auf dem Fensterbrett trocknete ein Strauß Strandflieder.',
  'Sie schrieb jeden Abend drei Zeilen in ihr Heft, auch an Tagen, an denen nichts geschehen war.',
  'Der Schlüssel zum Leuchtturm hing an einem roten Band hinter der Tür des Hafenmeisters.',
  'Oben auf der Galerie pfiff der Wind so laut, dass sie ihre eigenen Gedanken kaum hörte.',
  'Von hier aus sah man die Inseln wie dunkle Perlen auf einer grauen Schnur.',
  'Es war der Tag, an dem sie beschloss, den Sommer nicht mehr zu zählen, sondern zu leben.',
  'Der Bäcker behauptete, er könne am Duft der Luft erkennen, ob am Abend ein Gewitter käme.',
  'Auf dem Rückweg sammelte sie flache Steine, die sich gut übers Wasser springen ließen.',
  'Die Glocke der kleinen Kirche schlug sechs, und irgendwo bellte ein Hund zur Antwort.',
  'Manchmal genügt ein Licht in der Ferne, um zu wissen, dass man den Weg nach Hause findet.',
]
function chapterText(seed, n) {
  // Jedes Kapitel mischt die Sätze anders, damit keine Absätze doppelt erscheinen.
  let x = seed * 9301 + 49297
  const rnd = () => ((x = (x * 9301 + 49297) % 233280) / 233280)
  const order = sentences.map((s) => [rnd(), s]).sort((a, b) => a[0] - b[0]).map((p) => p[1])
  const out = []
  for (let i = 0; i < n; i++) out.push(order.slice((i * 3) % order.length, (i * 3) % order.length + 3 + (i % 2)).join(' '))
  return out
}

async function books() {
  const dir = path.join(work, 'books')
  fs.mkdirSync(dir, { recursive: true })
  for (const [bi, b] of bookDefs.entries()) {
    const cover = path.join(dir, `cover${bi}.jpg`)
    A.scene(cover, b.kind, 110 + bi, { w: 600, h: 900, text: b.title })
    const chapters = ['Erstes Kapitel', 'Zweites Kapitel', 'Drittes Kapitel', 'Viertes Kapitel'].map((t, i) => ({ title: t, paragraphs: chapterText(bi * 7 + i + 1, 6) }))
    A.epub(path.join(dir, b.file), { title: b.title, author: b.author, series: b.series, seriesIndex: b.idx, cover, chapters }, work)
    await upload(anna, family, 'Bücher', path.join(dir, b.file))
  }
  A.pdfDoc(path.join(dir, 'Gartenhandbuch.pdf'), { sender: 'Gartenfreunde Musterstadt', address: 'Kleingartenweg 2, 12345 Musterstadt', title: 'Gartenhandbuch für Einsteiger', date: dmy(daysAgo(30)), body: chapterText(2, 6) })
  await upload(anna, family, 'Bücher', path.join(dir, 'Gartenhandbuch.pdf'))
  for (const n of ['anna', 'ben', 'clara']) await (await as(n)).put(F + '/books/roots', { roots: [{ area: family, path: 'Bücher' }] })
  await anna.get(F + '/books')
  await anna.put(F + '/books/progress', { area: family, path: 'Bücher/' + bookDefs[0].file, location: 'epubcfi(/6/6!/4/2/1:0)', fraction: 0.42 })
  await anna.put(F + '/books/progress', { area: family, path: 'Bücher/' + bookDefs[2].file, location: 'epubcfi(/6/4!/4/2/1:0)', fraction: 0.12 })
  await anna.put(F + '/books/progress', { area: family, path: 'Bücher/' + bookDefs[3].file, location: '', fraction: 1, finished: true })
  state.ids.book = 'Bücher/' + bookDefs[0].file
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
  const html = `<!DOCTYPE NETSCAPE-Bookmark-file-1>
<META HTTP-EQUIV="Content-Type" CONTENT="text/html; charset=UTF-8">
<TITLE>Bookmarks</TITLE><H1>Bookmarks</H1>
<DL><p>
<DT><H3>Nachrichten</H3>
<DL><p>
${bm(1, 'https://news.example.org/', 'Nachrichten aus Musterstadt', 'lokal,nachrichten', 'Was in der Stadt passiert.', '0xd62828')}
${bm(2, 'https://wetter.example.com/musterstadt', 'Wetter Musterstadt', 'wetter', 'Vorhersage für die nächsten Tage.', '0x0077b6')}
</DL><p>
<DT><H3>Rezepte</H3>
<DL><p>
${bm(3, 'https://rezepte.example.org/pfannkuchen', 'Pfannkuchen wie bei Oma', 'kochen,süß', 'Einfach und schnell.', '0xf77f00')}
${bm(4, 'https://rezepte.example.org/suppe', 'Kürbissuppe', 'kochen,herbst', 'Mit Ingwer und Kokosmilch.', '0xe85d04')}
${bm(5, 'https://backen.example.net/brot', 'Brot backen für Anfänger', 'backen', 'Sauerteig Schritt für Schritt.', '0x9c6644')}
</DL><p>
<DT><H3>Technik</H3>
<DL><p>
<DT><H3>Heimnetz</H3>
<DL><p>
${bm(6, 'https://router.example.com/anleitung', 'Router Anleitung', 'technik,netz', 'Handbuch des Routers.', '0x2d6a4f')}
</DL><p>
${bm(7, 'https://example.org/', 'Example Domain', 'technik', 'Beispielseite für Dokumentation.', '0x4361ee')}
${bm(8, 'https://drucker.example.net/treiber', 'Druckertreiber', 'technik', 'Treiber und Firmware.', '0x6c757d')}
</DL><p>
<DT><H3>Reisen</H3>
<DL><p>
${bm(9, 'https://bahn.example.org/', 'Zugverbindungen', 'reisen', 'Fahrpläne und Tickets.', '0xc1121f')}
${bm(10, 'https://camping.example.com/ostsee', 'Campingplätze an der Ostsee', 'reisen,sommer', 'Plätze mit Meerblick.', '0x00b4d8')}
${bm(11, 'https://museum.example.net/', 'Museum der Dinge', 'reisen,kultur', 'Öffnungszeiten und Ausstellungen.', '0x7b2cbf')}
</DL><p>
${bm(12, 'https://bibliothek.example.org/', 'Stadtbibliothek', 'lesen,lokal', 'Ausleihe verlängern.', '0x606c38')}
</DL><p>`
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
  const Wt = '/api/m/watch/watches'
  const ids = []
  ids.push((await anna.post(Wt, { kind: 'release', name: 'Notizblock', enabled: false, intervalMinutes: 60, release: { repo: 'beispiel/notizblock', prerelease: false, assetPatterns: ['*.AppImage'], download: true, area: personal, path: 'Downloads', subfolderPerVersion: false } }).catch(async () => {
    await mkdirs(anna, personal, 'Downloads')
    return anna.post(Wt, { kind: 'release', name: 'Notizblock', enabled: false, intervalMinutes: 60, release: { repo: 'beispiel/notizblock', prerelease: false, assetPatterns: ['*.AppImage'], download: true, area: personal, path: 'Downloads', subfolderPerVersion: false } })
  })).id)
  ids.push((await anna.post(Wt, { kind: 'release', name: 'Bildbetrachter', enabled: false, intervalMinutes: 360, release: { repo: 'beispiel/bildbetrachter', prerelease: true, assetPatterns: [], download: false, area: 0, path: '', subfolderPerVersion: false } })).id)
  ids.push((await anna.post(Wt, { kind: 'page', name: 'Angebote im Gartencenter', enabled: false, intervalMinutes: 180, page: { url: 'https://garten.example.com/angebote', selector: '#angebote', keyword: 'Rasenmäher', keywordMode: 'appears' } })).id)
  ids.push((await anna.post(Wt, { kind: 'page', name: 'Termine der Stadtbibliothek', enabled: false, intervalMinutes: 1440, page: { url: 'https://bibliothek.example.org/termine', selector: '', keyword: '', keywordMode: 'any' } })).id)
  state.ids.watches = ids
  log('Beobachten fertig')
}

// ------------------------------------------------------------------------------ Backup
async function backup() {
  try {
    const repoDir = path.join(tmp, 'borg', 'familie')
    fs.mkdirSync(path.dirname(repoDir), { recursive: true })
    const B = '/api/m/backup'
    const repo = await anna.post(B + '/repositories', { name: 'Externe Festplatte', kind: 'local', url: repoDir, passphrase: 'demo-passphrase-2026', init: true, encryption: 'repokey-blake2' })
    const src = path.join(tmp, 'data', 'files', 'shared')
    const plan = await anna.post(B + '/plans', {
      name: 'Familie täglich', enabled: true, mode: 'single', repositoryId: repo.id, base: null, initMissing: false,
      selection: { mode: 'list', paths: [src], root: '', names: [], depth: 1, ferrumnix: true }, excludes: ['*.tmp'], compression: 'lz4',
      archiveTemplate: 'familie-{now}', schedule: { kind: 'daily', time: '02:30', weekday: 0, check: 'monthly' },
      prune: { daily: 7, weekly: 4, monthly: 6, yearly: 1, within: 0 },
    })
    const run = await anna.post(`${B}/plans/${plan.id}/run`)
    for (let i = 0; i < 120; i++) {
      const r = await anna.get(`${B}/runs/${run.runId}`)
      const st = r.run?.status || r.status
      if (st && !['running', 'queued', 'pending'].includes(st)) {
        log('Backup-Lauf', st)
        break
      }
      await sleep(1000)
    }
    state.ids.backupPlan = plan.id
  } catch (e) {
    log('Backup übersprungen:', e.message)
  }
}

// ------------------------------------------------------------------------------ Übersicht
async function overview() {
  await anna.put('/api/m/widgets/config', { weather: { name: 'Musterstadt', admin: 'Beispielland', country: 'Deutschland', lat: 52.52, lon: 13.41 }, noteArea: 0, notePath: 'Notizen/Pinnwand.md', secondZone: 'America/New_York', secondLabel: 'New York' })
  const tiles = ['search', 'inbox', 'calendar', 'mail', 'clock', 'weather', 'recent', 'books', 'watch', 'note', 'backup', 'system', 'calc']
  await anna.post('/api/me/settings', { dashboard: tiles.map((id) => ({ id, on: id !== 'calc' })), dashboardColumns: 0 })
  log('Übersicht fertig')
}

async function resume() {
  // Für Wiederholungen einzelner Schritte: Stand aus seed.json übernehmen.
  const old = JSON.parse(fs.readFileSync(path.join(tmp, 'seed.json'), 'utf8'))
  Object.assign(state, old)
  await anna.login('anna', state.totp.anna)
  personal = state.ids.personal
  family = state.ids.family
}

const steps = { accounts, areas, files, docs, wiki, contacts, calendar, music, books, bookmarks, watch, backup, overview }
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
