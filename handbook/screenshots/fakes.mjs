// Vorgetäuschte Antworten für alles, was sonst einen echten Dienst im Netz bräuchte: den
// Mail-Client (kein IMAP-Server), das Wetter (kein Abruf bei Open-Meteo) und den Verlauf von
// Beobachten (kein Abruf bei GitHub oder fremden Seiten). Der Browser fragt dann den
// Wegwerf-Server gar nicht erst, also verlässt keine Anfrage den Rechner.
const MIN = 60
const HOUR = 3600
const DAY = 86400

function mailData(lang) {
  const de = lang === 'de'
  const now = Math.floor(Date.now() / 1000)
  const L = (a, b) => (de ? a : b)
  const msgs = [
    { from: ['Maria Sommer', 'maria.sommer@example.org'], subject: L('Grillabend am Samstag', 'Barbecue on Saturday'), ago: 25 * MIN, seen: false, attachment: false, flagged: true },
    { from: ['Stadtwerke Musterstadt', 'service@stadtwerke.example'], subject: L('Ihre Rechnung für November', 'Your invoice for November'), ago: 2 * HOUR, seen: false, attachment: true },
    { from: ['Lena Herbst', 'lena.herbst@example.net'], subject: L('Fotos vom Ausflug', 'Photos from the trip'), ago: 5 * HOUR, seen: false, attachment: true },
    { from: ['Grundschule Musterstadt', 'sekretariat@schule.example'], subject: L('Elternbrief: Klassenfahrt', 'Letter to parents: class trip'), ago: 9 * HOUR, seen: true },
    { from: ['Jonas Winter', 'jonas.winter@example.com'], subject: L('Termin für die Inspektion', 'Appointment for the service'), ago: DAY + 2 * HOUR, seen: true, answered: true },
    { from: ['Bibliothek Musterstadt', 'info@bibliothek.example.org'], subject: L('Erinnerung: Rückgabe in 3 Tagen', 'Reminder: return in 3 days'), ago: DAY + 6 * HOUR, seen: true },
    { from: ['Paul Frühling', 'info@schreinerei.example'], subject: L('Angebot Einbauschrank', 'Quote for a fitted wardrobe'), ago: 2 * DAY, seen: true, attachment: true },
    { from: ['Tim Tal', 'tim.tal@example.org'], subject: L('Re: Fahrrad leihen?', 'Re: Borrow your bike?'), ago: 3 * DAY, seen: true, answered: true },
    { from: ['Versicherung Beispiel AG', 'kundenservice@versicherung.example'], subject: L('Ihre Beitragsrechnung', 'Your premium statement'), ago: 4 * DAY, seen: true, attachment: true },
    { from: ['Noah Feld', 'noah.feld@example.com'], subject: L('Spieleabend nächste Woche', 'Game night next week'), ago: 5 * DAY, seen: true },
    { from: ['Gartenfreunde Musterstadt', 'vorstand@gartenfreunde.example'], subject: L('Einladung zur Jahresversammlung', 'Invitation to the annual meeting'), ago: 7 * DAY, seen: true },
    { from: ['Emma Wald', 'e.wald@schule.example'], subject: L('Danke für die Hilfe beim Fest', 'Thanks for helping at the fair'), ago: 9 * DAY, seen: true, flagged: true },
  ]
  const items = msgs.map((m, i) => ({
    uid: 200 - i, folder: 'INBOX', fromName: m.from[0], fromAddr: m.from[1], to: 'anna@example.org', subject: m.subject,
    date: now - m.ago, size: 4200 + i * 812, seen: m.seen, flagged: !!m.flagged, answered: !!m.answered, attachment: !!m.attachment,
  }))
  const html = de
    ? `<div style="font-family:Arial,sans-serif;max-width:560px">
<p>Hallo Anna,</p>
<p>am <b>Samstag ab 18 Uhr</b> grillen wir bei uns im Garten. Wir würden uns freuen, wenn ihr kommt!</p>
<table style="border-collapse:collapse;width:100%;margin:12px 0">
<tr><td style="padding:6px 10px;background:#f4f1ea;border:1px solid #ddd"><b>Wann</b></td><td style="padding:6px 10px;border:1px solid #ddd">Samstag, 18 Uhr</td></tr>
<tr><td style="padding:6px 10px;background:#f4f1ea;border:1px solid #ddd"><b>Wo</b></td><td style="padding:6px 10px;border:1px solid #ddd">Musterweg 3, Garten hinter dem Haus</td></tr>
<tr><td style="padding:6px 10px;background:#f4f1ea;border:1px solid #ddd"><b>Mitbringen</b></td><td style="padding:6px 10px;border:1px solid #ddd">Salat oder Nachtisch</td></tr>
</table>
<p>Getränke und Würstchen sind da. Sagt mir bis Donnerstag kurz Bescheid, wie viele ihr seid.</p>
<p>Viele Grüße<br>Maria</p></div>`
    : `<div style="font-family:Arial,sans-serif;max-width:560px">
<p>Hi Anna,</p>
<p>we are having a <b>barbecue on Saturday from 6 pm</b> in our garden. We would love for you to come!</p>
<table style="border-collapse:collapse;width:100%;margin:12px 0">
<tr><td style="padding:6px 10px;background:#f4f1ea;border:1px solid #ddd"><b>When</b></td><td style="padding:6px 10px;border:1px solid #ddd">Saturday, 6 pm</td></tr>
<tr><td style="padding:6px 10px;background:#f4f1ea;border:1px solid #ddd"><b>Where</b></td><td style="padding:6px 10px;border:1px solid #ddd">Musterweg 3, garden behind the house</td></tr>
<tr><td style="padding:6px 10px;background:#f4f1ea;border:1px solid #ddd"><b>Bring</b></td><td style="padding:6px 10px;border:1px solid #ddd">A salad or dessert</td></tr>
</table>
<p>Drinks and sausages are taken care of. Let me know by Thursday how many of you are coming.</p>
<p>Best wishes<br>Maria</p></div>`
  const text = html.replace(/<[^>]+>/g, '').replace(/\n+/g, '\n')
  const message = {
    uid: 200, folder: 'INBOX', subject: msgs[0].subject, from: [{ name: 'Maria Sommer', addr: 'maria.sommer@example.org' }],
    to: [{ name: 'Anna', addr: 'anna@example.org' }], cc: [], replyTo: [], date: items[0].date, messageId: 'grill-2026@example.org',
    seen: true, flagged: true, text, html, remoteImages: 0, imagesLoaded: false, trusted: false, attachments: [], events: [],
    fromContact: { id: 1, addressBookId: 1, name: 'Maria Sommer' },
  }
  const folders = [
    { path: 'INBOX', name: L('Posteingang', 'Inbox'), delim: '/', special: 'inbox', total: 128, unseen: 3 },
    { path: 'Drafts', name: L('Entwürfe', 'Drafts'), delim: '/', special: 'drafts', total: 2, unseen: 0 },
    { path: 'Sent', name: L('Gesendet', 'Sent'), delim: '/', special: 'sent', total: 342, unseen: 0 },
    { path: 'Archive', name: L('Archiv', 'Archive'), delim: '/', special: 'archive', total: 1204, unseen: 0 },
    { path: 'Junk', name: 'Spam', delim: '/', special: 'junk', total: 4, unseen: 0 },
    { path: 'Trash', name: L('Papierkorb', 'Trash'), delim: '/', special: 'trash', total: 17, unseen: 0 },
    { path: 'Familie', name: L('Familie', 'Family'), delim: '/', total: 56, unseen: 0 },
    { path: 'Verein', name: L('Verein', 'Club'), delim: '/', total: 23, unseen: 0 },
    { path: 'Consume', name: 'Consume', delim: '/', total: 0, unseen: 0 },
  ]
  const account = { id: 1, name: L('Privat', 'Personal'), address: 'anna@example.org', username: 'anna@example.org', displayName: 'Anna Beispiel', signatureText: L('Viele Grüße\nAnna', 'Best wishes\nAnna'), signatureHtml: '', canSend: true }
  const compose = {
    to: [{ name: 'Maria Sommer', addr: 'maria.sommer@example.org' }], cc: [], bcc: [], subject: 'Re: ' + msgs[0].subject,
    text: '', html: '<p>' + L('Maria Sommer schrieb:', 'Maria Sommer wrote:') + '</p><blockquote>' + html + '</blockquote>',
    attachments: [], inReplyTo: '<grill-2026@example.org>', references: ['<grill-2026@example.org>'], ref: { folder: 'INBOX', uid: 200, kind: 'reply' },
  }
  const reply = L(['Hallo Maria,', 'wir kommen gern, zu dritt. Ich bringe einen Kartoffelsalat mit.', 'Bis Samstag!'], ['Hi Maria,', 'we would love to come, three of us. I will bring a potato salad.', 'See you on Saturday!'])
  return { items, message, folders, account, compose, reply }
}

function weatherData(lang) {
  const days = []
  const codes = [3, 61, 2, 0, 80, 1]
  const base = new Date()
  for (let i = 0; i < 6; i++) {
    const d = new Date(base.getTime() + i * DAY * 1000)
    days.push({ date: d.toISOString().slice(0, 10), code: codes[i], min: 1 + i % 3, max: 6 + (i * 2) % 5, precipProb: [20, 70, 10, 0, 55, 15][i] })
  }
  const t = new Date()
  const pad = (n) => String(n).padStart(2, '0')
  return {
    place: { name: 'Musterstadt', admin: lang === 'de' ? 'Beispielland' : 'Example State', country: lang === 'de' ? 'Deutschland' : 'Germany', lat: 52.52, lon: 13.41 },
    timezone: 'Europe/Berlin',
    current: { time: `${t.getFullYear()}-${pad(t.getMonth() + 1)}-${pad(t.getDate())}T${pad(t.getHours())}:00`, temperature: 5.4, apparent: 2.1, code: 3, isDay: true, wind: 14, windDir: 250, precipitation: 0, humidity: 81 },
    days,
    fetchedAt: Math.floor(Date.now() / 1000),
  }
}

// Verlauf für die Beobachtungen aus seed.mjs.
function watchEvents(lang, watches) {
  const now = Math.floor(Date.now() / 1000)
  const de = lang === 'de'
  const byId = {}
  for (const w of watches) {
    if (w.kind === 'release') {
      const vs = w.release?.repo?.includes('notiz') ? ['2.4.0', '2.3.1', '2.3.0'] : ['1.8.0-beta.2', '1.7.3']
      byId[w.id] = vs.map((v, i) => ({
        id: w.id * 100 + i, watchId: w.id, at: now - (i * 9 + 1) * DAY - 3 * HOUR, kind: 'release', summary: '',
        release: { tag: 'v' + v, name: (de ? 'Version ' : 'Version ') + v, url: 'https://github.com/' + w.release.repo + '/releases/tag/v' + v, publishedAt: now - (i * 9 + 1) * DAY - 4 * HOUR, prerelease: v.includes('beta'),
          assets: w.release.download ? [{ name: `Notizblock-${v}-x86_64.AppImage`, size: 48_200_000 + i * 120_000, downloaded: true, path: `Downloads/Notizblock-${v}-x86_64.AppImage` }] : [] },
      }))
    } else {
      byId[w.id] = [0, 1].map((i) => ({ id: w.id * 100 + i, watchId: w.id, at: now - (i * 6 + 2) * DAY, kind: 'change', release: null, summary: i ? '+1 -1' : '+3 -2' }))
    }
  }
  return byId
}

const json = (route, body, status = 200) => route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(body) })

export const mailReply = (lang) => mailData(lang).reply

export async function installFakes(ctx, { lang }) {
  // Pfade des Temp-Ordners sähen im Bild seltsam aus und nennen den lokalen Rechner: in den
  // Antworten der Verwaltung so umschreiben, wie sie im Container aussähen.
  const tmp = process.env.FC_TMP
  if (tmp) {
    await ctx.route(/\/api\/(admin\/|m\/files\/admin\/|m\/backup\/|m\/system\/|m\/files\/areas)/, async (route) => {
      const res = await route.fetch()
      const type = res.headers()['content-type'] || ''
      if (!type.includes('json')) return route.fulfill({ response: res })
      const body = (await res.text()).split(tmp + '/data').join('/data').split(tmp + '/borg').join('/mnt/usb/borg').split(tmp).join('/tmp')
      return route.fulfill({ response: res, body })
    })
  }
  const mail = mailData(lang)
  await ctx.route(/\/api\/m\/mail\//, (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const p = url.pathname.replace('/api/m/mail', '')
    if (req.method() !== 'GET') return json(route, { ok: true })
    if (p === '/accounts') return json(route, [mail.account])
    if (p === '/unread') return json(route, { total: 3, accounts: [{ id: 1, unseen: 3 }] })
    if (p === '/latest') return json(route, { items: mail.items.slice(0, Number(url.searchParams.get('limit') || 8)).map((m) => ({ ...m, account: 1, accountName: mail.account.name })), failed: [] })
    if (p === '/accounts/1/folders') return json(route, mail.folders)
    if (p === '/accounts/1/messages') {
      const folder = url.searchParams.get('folder') || 'INBOX'
      const items = folder === 'INBOX' ? mail.items : []
      return json(route, { total: folder === 'INBOX' ? items.length : 0, cached: true, uidValidity: 1, items })
    }
    if (p === '/accounts/1/search') return json(route, { items: mail.items.slice(0, 3), total: 3 })
    if (p === '/accounts/1/message') {
      const uid = Number(url.searchParams.get('uid'))
      const h = mail.items.find((m) => m.uid === uid) || mail.items[0]
      if (uid === 200) return json(route, mail.message)
      return json(route, { ...mail.message, uid, subject: h.subject, from: [{ name: h.fromName, addr: h.fromAddr }], date: h.date, html: '', text: h.subject + '\n\n' + (lang === 'de' ? 'Viele Grüße' : 'Best wishes'), fromContact: null })
    }
    if (p === '/accounts/1/compose') return json(route, mail.compose)
    if (p === '/recipients') return json(route, [{ name: 'Maria Sommer', addr: 'maria.sommer@example.org', contact: true }, { name: 'Lena Herbst', addr: 'lena.herbst@example.net', contact: true }])
    if (p === '/trusted') return json(route, [])
    if (p === '/contact') return json(route, { found: true, contact: { id: 1, addressBookId: 1, name: 'Maria Sommer' } })
    return json(route, {})
  })
  await ctx.route(/\/api\/m\/widgets\/weather/, (route) => {
    if (new URL(route.request().url()).pathname.endsWith('/places')) return json(route, [weatherData(lang).place])
    return json(route, weatherData(lang))
  })
  // Beobachten: echte Einträge aus dem Server, Zustand und Verlauf vorgetäuscht.
  let watchCache = null
  const watches = async (route) => {
    if (watchCache) return watchCache
    const res = await route.fetch()
    const list = await res.json()
    const now = Math.floor(Date.now() / 1000)
    watchCache = list.map((w, i) => ({
      ...w, enabled: true, lastCheck: now - (12 + i * 7) * MIN, nextCheck: now + (40 + i * 11) * MIN, lastError: '', running: false,
      lastChange: now - (i + 1) * DAY, unseen: i < 2,
      current: w.kind === 'release' ? (w.release?.repo?.includes('notiz') ? 'v2.4.0' : 'v1.8.0-beta.2') : '',
    }))
    return watchCache
  }
  await ctx.route(/\/api\/m\/watch\//, async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const p = url.pathname.replace('/api/m/watch', '')
    if (req.method() !== 'GET') return json(route, { ok: true })
    if (p === '/watches') return json(route, await watches(route))
    const m = p.match(/^\/watches\/(\d+)\/events$/)
    if (m) {
      const list = watchCache || (await (await route.fetch({ url: url.origin + '/api/m/watch/watches' })).json())
      return json(route, watchEvents(lang, list)[m[1]] || [])
    }
    if (p === '/summary') {
      const list = watchCache || (await (await route.fetch({ url: url.origin + '/api/m/watch/watches' })).json())
      const ev = watchEvents(lang, list)
      const recent = list.flatMap((w) => (ev[w.id] || []).slice(0, 1).map((e) => ({ ...e, watchName: w.name }))).sort((a, b) => b.at - a.at)
      return json(route, { unseen: 2, errors: 0, recent })
    }
    if (/^\/watches\/\d+$/.test(p)) {
      const list = watchCache || []
      const w = list.find((x) => String(x.id) === p.split('/')[2])
      if (w) return json(route, w)
    }
    return route.continue()
  })
}
