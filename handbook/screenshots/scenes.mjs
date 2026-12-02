// Die einzelnen Screenshots: je Name eine Szene, die eine Seite öffnet und in einen sinnvollen
// Zustand bringt. Aufgerufen aus shots.mjs. Beschriftungen kommen aus den Sprachdateien der
// Oberfläche, Namen von Ordnern, Dateien, Alben und Seiten aus demo.mjs, damit dieselben
// Schritte in jeder Sprache greifen.
import { Client, sleep } from './lib.mjs'
import { mailReply } from './fakes.mjs'
import { demo } from './demo.mjs'

export async function defineMain(env) {
  const { shot, open, newContext, settle, save, state, lang, PHONE, BASE } = env
  const ids = state.ids || {}
  const D = demo(lang)
  const Fd = D.files
  const locale = (await import(new URL(`../../web/src/lib/locales/${lang}.js`, import.meta.url).href)).default
  const T = (key, vars = {}) => (locale[key] || key).replace(/\{(\w+)\}/g, (_, k) => vars[k] ?? '')
  const enc = (p) => p.split('/').map(encodeURIComponent).join('/')
  const filesUrl = (area, p = '', extra = '') => `/m/files/${area}${p ? '/' + enc(p) : ''}${extra}`

  // Nachschlagen über die API (eigene Sitzung von anna).
  let api
  const lookup = async (p) => {
    if (!api) {
      api = new Client()
      await api.login('anna', state.totp.anna)
    }
    return api.get(p)
  }

  const scene = (name, url, steps, opts = {}) =>
    shot(name, async () => {
      const { ctx, page } = await open(opts.user || 'anna', typeof url === 'function' ? await url() : url, opts.kind, opts.init)
      try {
        if (steps) await steps(page, ctx)
        await settle(page, opts.wait ?? 500)
        await save(page, name, opts.save)
      } finally {
        await ctx.close()
      }
    })

  // ------------------------------------------------------------------ Anmeldung
  shot('login', async () => {
    const ctx = await newContext()
    const page = await ctx.newPage()
    await page.goto(BASE + '/', { waitUntil: 'load' })
    await page.locator('input[autocomplete="username"]').waitFor()
    await page.fill('input[autocomplete="username"]', 'anna')
    await page.fill('input[autocomplete="current-password"]', 'demo-kennwort-2026')
    await settle(page)
    await save(page, 'login', { screenshot: { clip: { x: 300, y: 150, width: 1000, height: 700 } } })
    await ctx.close()
  })

  // ------------------------------------------------------------------ Übersicht
  scene('overview', '/overview')
  scene('overview-search', '/overview', async (page) => {
    // Das Suchfeld steht in der Kopfleiste der Übersicht (data-search-primary).
    const input = page.locator('header input[data-search-primary]:visible').first()
    await input.click()
    await input.pressSequentially(D.docs.searchWord, { delay: 40 })
    await sleep(1500)
  })
  // Anpassen als eigene Seite der Übersicht.
  scene('overview-customize', '/overview/customize')

  // ------------------------------------------------------------------ Konto
  // Bereich Konto (früher Dialoge im Kontomenü): links alle Seiten, hier Erscheinungsbild.
  scene('account', '/account/appearance')

  // ------------------------------------------------------------------ Ablage
  scene('files', () => filesUrl(ids.personal, Fd.shotFolder), async (page) => {
    // Erst die Detailleiste einschalten: mit Auswahl ersetzt die Aktionsleiste die Werkzeuge.
    const info = page.locator(`button[title="${T('files.details')}"]`).first()
    if (!(await info.getAttribute('class'))?.includes('on')) await info.click()
    await page.getByText(Fd.shotFile, { exact: true }).first().click()
    await sleep(800)
  })
  scene('files-dual', () => filesUrl(ids.personal, Fd.shotFolder), async (page) => {
    await page.locator(`button.dual-toggle`).click()
    await settle(page)
    // Rechte Hälfte: anderer Ordner über die linke Leiste, links zwei Dateien markiert.
    await page.keyboard.press('Tab')
    await page.locator('nav, aside').getByText(Fd.notesFolder, { exact: true }).first().click()
    await settle(page)
    await page.keyboard.press('Tab')
    await page.keyboard.press('Insert')
    await page.keyboard.press('Insert')
    await sleep(400)
  })
  // Rechte Hälfte mit einer Verbindung (Administratoren): Liste vom Server vorgetäuscht
  // (fakes.mjs), links ein Ordner der Ablage mit zwei markierten Dateien.
  scene('files-remote', () => filesUrl(ids.personal, Fd.shotFolder), async (page) => {
    await page.locator('.fpane').nth(1).getByText('index.html', { exact: true }).click()
    await page.keyboard.press('Tab')
    await page.keyboard.press('Insert')
    await page.keyboard.press('Insert')
    await sleep(400)
  }, {
    init: `localStorage.setItem('fnx-dual', ${JSON.stringify(JSON.stringify({ on: true, active: 1, details: false, panes: [null, null], remote: { ref: 'c1', path: '/var/www/html' } }))})`,
  })
  scene('files-viewer', () => filesUrl(ids.personal, Fd.shotFolder, '?open=' + encodeURIComponent(Fd.viewerFile)), async () => {
    await sleep(800)
  })
  // Bildeditor aus dem Betrachter: Zuschneiden mit festem Seitenverhältnis, Rahmen etwas kleiner
  // gezogen, damit Griffe und abgedunkelter Rand zu sehen sind.
  scene('image-editor', () => filesUrl(ids.personal, Fd.shotFolder, '?open=' + encodeURIComponent(Fd.shotFile)), async (page) => {
    await page.locator(`.viewer button[title="${T('image.edit')}"]`).click()
    await page.locator('.box canvas').waitFor()
    await sleep(800)
    await page.locator(`button[title="${T('image.crop')}"]`).click()
    await page.locator('.bar.sub select').selectOption('3:2')
    await sleep(200)
    const corner = await page.locator('.corner.tl').boundingBox()
    await page.mouse.move(corner.x + corner.width / 2, corner.y + corner.height / 2)
    await page.mouse.down()
    await page.mouse.move(corner.x + 140, corner.y + 100, { steps: 8 })
    await page.mouse.up()
    const frame = await page.locator('.frame .mover').boundingBox()
    await page.mouse.move(frame.x + frame.width / 2, frame.y + frame.height / 2)
    await page.mouse.down()
    await page.mouse.move(frame.x + frame.width / 2 - 60, frame.y + frame.height / 2 - 30, { steps: 8 })
    await page.mouse.up()
    await sleep(300)
  })
  // Office-Editor mit dem Haushaltsbuch aus seed.mjs (nur, wenn es angelegt werden konnte):
  // eine Zelle mit Formel gewählt, damit die Formelzeile etwas zeigt.
  if (ids.sheet) {
    scene('office-sheet', `/office/edit?area=${ids.sheet.area}&path=${encodeURIComponent(ids.sheet.path)}`, async (page) => {
      await page.locator('.ic-widget canvas').first().waitFor()
      await sleep(1200)
      const box = await page.locator('.ic-widget canvas').first().boundingBox()
      await page.mouse.click(box.x + 30 + 130 + 110 * 4 + 50, box.y + 25 * 3 + 12)
      await sleep(400)
    })
  }
  // Editor für Textdokumente mit der Einladung aus seed.mjs: Seite, Werkzeugleiste und der
  // Kommentar daneben.
  if (ids.doc) {
    scene('office-doc', `/office/edit?area=${ids.doc.area}&path=${encodeURIComponent(ids.doc.path)}`, async (page) => {
      await page.locator('.doc-host .superdoc').first().waitFor()
      await sleep(2500)
    })
  }
  scene('files-share', () => filesUrl(ids.personal, Fd.shareParent), async (page) => {
    await page.locator('main').getByText(Fd.shareName, { exact: true }).first().click({ button: 'right' })
    await page.getByText(T('share.action'), { exact: true }).last().click()
    await sleep(600)
  })
  // Papierkorb als Seite der Ablage, ein Eintrag ausgewählt: oben die Aktionen zur Auswahl.
  scene('files-trash', '/m/files/trash', async (page) => {
    await page.locator('.trash tbody tr').first().click().catch(() => {})
    await sleep(500)
  })
  scene('files-versions', () => filesUrl(ids.family, Fd.versionsDir, '?open=' + encodeURIComponent(Fd.versionsFile)), async (page) => {
    await page.locator(`button[title="${T('editor.edit')}"]`).first().click()
    await page.locator(`button[title="${T('editor.history')}"]`).waitFor()
    await sleep(500)
    await page.locator(`button[title="${T('editor.history')}"]`).click()
    await sleep(800)
    // Ältere Fassung wählen, damit der Vergleich erscheint.
    await page.locator('.dialog button.ver').nth(1).click().catch(() => {})
    await sleep(800)
  })

  // ------------------------------------------------------------------ Dokumente
  // Ein Dokument ausgewählt: rechts die Detailleiste mit Vorschau und Angaben.
  scene('docs', '/m/files/docs', async (page) => {
    // Erst die Detailleiste einschalten: mit Auswahl ersetzt die Aktionsleiste die Werkzeuge
    // (am Rechner stehen sie in der Kopfleiste).
    const info = page.locator('button.details-btn').first()
    if ((await info.getAttribute('aria-pressed')) !== 'true') await info.click()
    await page.locator('table.table tbody tr').first().click()
    await page.locator('aside.details img').first().waitFor({ timeout: 5000 }).catch(() => {})
    await sleep(800)
  })
  scene('docs-inbox', async () => {
    const inboxes = await lookup('/api/m/files/docs/inboxes')
    return '/m/files/docs?inbox=' + inboxes[0].id
  })
  // Seiten unter "Verwalten" in der linken Leiste der Dokumente.
  scene('docs-manage', '/m/files/docs/manage/correspondents')
  scene('docs-grants', '/m/files/docs/manage/correspondents', async (page) => {
    await page.locator(`button[title="${T('docgrants.button')}"]`).first().click()
    await sleep(800)
  })
  scene('docs-storagepaths', '/m/files/docs/manage/storagepaths', async (page) => {
    await page.locator(`button[title="${T('storage.edit')}"]`).first().click()
    await sleep(800)
  })
  scene('docs-rules', '/m/files/docs/manage/rules', async (page) => {
    await page.locator(`button[title="${T('docs.editRule')}"]`).first().click()
    await sleep(800)
  })

  // ------------------------------------------------------------------ Wiki und Veröffentlichen
  scene('wiki', () => `/wiki/${ids.wiki}/${enc(D.wiki.shotPage)}`)
  scene('wiki-edit', () => `/wiki/${ids.wiki}/${enc(D.wiki.editPage)}`, async (page) => {
    await page.keyboard.press('e')
    await sleep(1500)
  })
  // Veröffentlichen als Unterseite der Wiki-Ansicht (?tab=publish).
  scene('wiki-publish', () => `/wiki/${ids.wiki}?tab=publish`)
  shot('site', async () => {
    const ctx = await newContext()
    const page = await ctx.newPage()
    await page.goto(BASE + '/p/' + (ids.site || D.wiki.slug), { waitUntil: 'load' })
    await settle(page, 800)
    await save(page, 'site')
    await ctx.close()
  })

  // ------------------------------------------------------------------ Mail
  scene('mail', '/mail', async (page) => {
    await page.locator('.rows .row').first().click()
    await sleep(1200)
  })
  scene('mail-accounts', '/mail/accounts')
  scene('mail-compose', '/mail', async (page) => {
    await page.locator('.rows .row').first().click()
    await sleep(800)
    await page.keyboard.press('r')
    await sleep(1200)
    const editor = page.locator('[contenteditable="true"]').first()
    await editor.click()
    await page.keyboard.press('Control+Home')
    for (const [i, line] of mailReply(lang).entries()) {
      if (i) await page.keyboard.press('Enter')
      await page.keyboard.type(line, { delay: 5 })
    }
    await sleep(500)
  })

  // ------------------------------------------------------------------ Kontakte und Kalender
  scene('contacts', async () => {
    const list = await lookup('/api/m/contacts/contacts')
    const items = list.items || list
    const c = items.find((x) => x.name === D.contacts.shotName) || items[0]
    return '/contacts?id=' + c.id
  })
  scene('contacts-books', '/contacts/books')
  scene('calendar', '/calendar', null, { init: () => localStorage.setItem('fnx-calendar-mode', 'week') })

  // ------------------------------------------------------------------ Musik
  scene('music', '/music')
  const albumUrl = () => `/music?area=${ids.family}&dir=${encodeURIComponent(ids.music.album)}`
  scene('music-album', albumUrl)
  scene('music-player', albumUrl, async (page) => {
    await page.locator('button.accent', { hasText: T('music.playAll') }).first().click()
    await sleep(2500)
    await page.locator(`button[aria-label="${T('music.expand')}"]`).first().click()
    await sleep(1500)
  })
  // Der Player merkt sich die Warteschlange: danach leeren, sonst steht die Leiste auf jedem Bild.
  shot('music-player', async () => {
    await lookup('/api/me')
    await api.put('/api/m/music/state', { queue: [], index: 0, position: 0, shuffle: false, repeat: 'off', replayGain: 'auto', volume: 0.8 })
  })
  scene('music-roots', '/music?tab=roots', async (page) => {
    await page.locator('.roots').first().waitFor()
    await sleep(800)
  })
  // Kontextmenü an zwei gewählten Titeln (Strg+Klick), Tag-Editor, Tag-Einstellungen, Konverter.
  scene('music-menu', albumUrl, async (page) => {
    const rows = page.locator('.albumview .trow')
    await rows.nth(1).locator('.tname').click({ modifiers: ['Control'] })
    await rows.nth(2).locator('.tname').click({ modifiers: ['Control'] })
    const box = await rows.nth(2).boundingBox()
    await page.mouse.click(box.x + 260, box.y + box.height / 2, { button: 'right' })
    await sleep(600)
  })
  scene('music-tags', albumUrl, async (page) => {
    await page.locator('.abtns button', { hasText: T('music.menu.tags') }).first().click()
    await page.locator('.tagpage .row input').first().waitFor()
    await sleep(1500)
  }, { wait: 1000 })
  scene('music-tagprefs', '/music?tab=tagprefs', async (page) => {
    await page.locator('textarea').first().waitFor()
    await sleep(600)
  })
  scene('music-convert', albumUrl, async (page) => {
    await page.locator('.abtns button', { hasText: T('music.menu.convertAlbum') }).first().click()
    await page.locator('.conv .trow').first().waitFor()
    await sleep(800)
  })

  // ------------------------------------------------------------------ Bücher
  scene('books', '/books')
  scene('book-reader', '/books', async (page) => {
    await page.getByText(D.books.defs[0].title, { exact: true }).first().click()
    await sleep(3000)
  }, { wait: 1500 })

  // ------------------------------------------------------------------ Lesezeichen, Beobachten
  scene('bookmarks', '/m/bookmarks')
  scene('bookmarks-floccus', '/m/bookmarks/floccus')
  scene('watch', '/m/watch', async (page) => {
    await page.getByText(D.watch.app.name, { exact: true }).first().click()
    await sleep(800)
  })

  // ------------------------------------------------------------------ Verwaltung
  scene('settings', '/m/settings')
  scene('accounts', '/m/accounts')
  scene('account-sections', () => '/m/accounts/sections/' + ids.users?.clara)
  scene('areas', '/m/areas')
  // Backup: der Plan ist gewählt, die Detailleiste zeigt ihn mit dem Verlauf, die Sicherung
  // darin ist aufgeklappt (Protokoll).
  const backupPlan = async (page) => {
    if (!ids.backupPlan) return
    await page.locator('.bk-tile.bk-pick').first().click()
    const run = page.locator('.bk-panel .run-row').last()
    await run.waitFor({ timeout: 10000 })
    await run.click()
    await page.locator('.bk-panel .bk-log').waitFor({ timeout: 10000 })
    await sleep(600)
  }
  scene('backup', '/m/backup', backupPlan)
  // Unterschied der beiden Sicherungen der Demodaten: Archive auflisten, das neueste mit dem
  // vorherigen vergleichen (Knopf in der Liste der Archive), dann den Ordner files wählen.
  scene('backup-diff', () => '/m/backup/archives?repo=' + ids.backupRepo, async (page) => {
    if (!ids.backupRepo) return
    await page.getByRole('button', { name: T('backup.diff.toPrevious') }).first().click()
    await page.locator('.sums').waitFor({ timeout: 60000 })
    await page.locator('.entry').first().waitFor({ timeout: 10000 })
    // Auf die Dateien der Ablage eingrenzen (ohne die Datenbank von FerrumCloud selbst).
    await page.locator('.folder', { hasText: 'files' }).first().click()
    await page.locator('.crumb.current', { hasText: 'files' }).waitFor({ timeout: 10000 })
    await sleep(800)
  })
  // Ordnerwahl des Servers aus einem neuen Plan (Quellen); sie beginnt im Datenverzeichnis
  // des Demo-Servers (Temp-Ordner).
  scene('server-folder', '/m/backup/plans', async (page) => {
    await page.getByRole('button', { name: T('backup.plan.add') }).first().click()
    await page.getByRole('button', { name: T('fspick.button') }).first().click()
    await page.locator('.fsp .row').first().waitFor({ timeout: 10000 })
    await page.locator('.fsp .roots button', { hasText: T('fspick.root.nas') }).click()
    await page.locator('.fsp .row', { hasText: lang === 'de' ? 'Fotos' : 'Photos' }).click()
    await sleep(600)
  })
  scene('system', '/m/system')
  // Verbindungen für die Zwei-Fenster-Ansicht, Einträge vorgetäuscht (fakes.mjs).
  scene('connections', '/m/deploy/connections')

  // ------------------------------------------------------------------ Passwörter
  // Der Tresor ist nach jedem Laden gesperrt: Szenen entsperren ihn mit dem Demo-Kennwort.
  const Vd = D.vault
  const unlock = async (page) => {
    await page.locator('input[autocomplete="current-password"]').first().fill('demo-kennwort-2026')
    await page.getByRole('button', { name: T('vault.unlock'), exact: true }).click()
    await page.locator('.row[data-nav]').first().waitFor({ timeout: 30000 })
    await sleep(600)
  }
  const pickEntry = async (page, title) => {
    await page.locator('.row[data-nav]', { hasText: title }).first().click()
    await sleep(500)
  }
  scene('vault', '/m/vault', async (page) => {
    await unlock(page)
    await pickEntry(page, Vd.logins[0].title)
  })
  scene('vault-locked', '/m/vault', async (page) => {
    await page.locator('input[autocomplete="current-password"]').first().fill('demo-kennwort-2026')
  })
  // Einrichten mit Wiederherstellungsschlüssel: clara hat noch keinen Tresor.
  scene('vault-setup', '/m/vault', null, { user: 'clara' })
  scene('vault-recovery', '/m/vault', async (page) => {
    await page.locator('input[autocomplete="current-password"]').first().fill('demo-kennwort-2026')
    await page.getByRole('button', { name: T('vault.setupSubmit') }).click()
    await page.locator('[data-testid=recovery-key]').waitFor({ timeout: 30000 })
  }, { user: 'clara' })
  scene('vault-edit', '/m/vault', async (page) => {
    await unlock(page)
    await pickEntry(page, Vd.logins[0].title)
    await page.getByRole('button', { name: T('vault.edit') }).first().click()
    await page.locator('form#vault-item').waitFor()
    await page.locator('.totp').scrollIntoViewIfNeeded()
  })
  scene('vault-share', '/m/vault', async (page) => {
    await unlock(page)
    await page.locator('nav .item', { hasText: Vd.group }).first().click()
    await sleep(500)
    await page.getByRole('button', { name: T('vault.share') }).first().click()
    await page.locator('.shares').waitFor()
  })
  scene('vault-shared', '/m/vault', async (page) => {
    await unlock(page)
    await pickEntry(page, Vd.groupLogins[0].title)
  }, { user: 'ben' })
  scene('vault-generator', '/m/vault/generator')
  // Schnell kopieren: Maus über der Zeile, die Knöpfe erscheinen.
  scene('vault-quickcopy', '/m/vault', async (page) => {
    await unlock(page)
    await pickEntry(page, Vd.logins[0].title)
    await page.locator('.row-wrap', { hasText: Vd.logins[2].title }).first().hover()
    await sleep(400)
  })
  // Geräte zum Entsperren mit Fingerabdruck (Liste vorgetäuscht, fakes.mjs).
  scene('vault-passkeys', '/m/vault', async (page) => {
    await unlock(page)
    await page.locator('nav a.item[href$="/settings"]').first().click()
    await page.locator('#passkeys li').first().waitFor({ timeout: 10000 })
    await page.locator('#passkeys').scrollIntoViewIfNeeded()
    await sleep(500)
  })
  scene('account-password', '/account/password')
  scene('phone-vault', '/m/vault', async (page) => {
    await unlock(page)
  }, { kind: PHONE })

  // ------------------------------------------------------------------ Handy
  scene('phone-overview', '/overview', null, { kind: PHONE })
  scene('phone-files', () => filesUrl(ids.personal, Fd.shotFolder), null, { kind: PHONE })
  scene('phone-mail', '/mail', null, { kind: PHONE })
}
