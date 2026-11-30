// Screenshots für das Handbuch. Läuft gegen den Wegwerf-Server aus run.sh (FC_BASE), meldet
// sich mit den Demo-Konten aus seed.mjs an und schreibt PNGs nach
// handbook/site/<sprache>/images/<name>.png.
//
//   node shots.mjs --phase setup --lang de   # Ersteinrichtung, vor seed.mjs
//   node shots.mjs --phase main --lang en    # alles andere
//   ONLY=files,docs node shots.mjs --phase main --lang de
import fs from 'node:fs'
import path from 'node:path'
import { execFileSync } from 'node:child_process'
import { chromium } from 'playwright-core'
import { BASE, Client, sleep } from './lib.mjs'
import { installFakes } from './fakes.mjs'

const args = Object.fromEntries(process.argv.slice(2).reduce((acc, a, i, all) => (a.startsWith('--') ? [...acc, [a.slice(2), all[i + 1]]] : acc), []))
const phase = args.phase || 'main'
const lang = args.lang || 'de'
const only = (process.env.ONLY || '').split(',').filter(Boolean)
const here = path.dirname(new URL(import.meta.url).pathname)
const outDir = path.resolve(here, '../site', lang, 'images')
fs.mkdirSync(outDir, { recursive: true })
const tmp = process.env.FC_TMP || ''
const state = tmp && fs.existsSync(path.join(tmp, 'seed.json')) ? JSON.parse(fs.readFileSync(path.join(tmp, 'seed.json'), 'utf8')) : {}

function browserPath() {
  if (process.env.FC_BROWSER) return process.env.FC_BROWSER
  for (const p of ['/usr/bin/brave-origin', '/usr/bin/brave', '/usr/bin/brave-browser', '/usr/bin/chromium', '/usr/bin/chromium-browser', '/usr/bin/google-chrome']) {
    if (fs.existsSync(p)) return p
  }
  throw new Error('Kein Browser gefunden, FC_BROWSER setzen')
}

const DESKTOP = { viewport: { width: 1600, height: 1000 }, deviceScaleFactor: 1 }
const PHONE = { viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, hasTouch: true, isMobile: true }
const LOADING = /Wird geladen|Loading|wird gelesen|is being read|werden geladen/

// Sprache auch für den Browser selbst: Datumsfelder und andere eingebaute Bedienelemente
// richten sich unter Linux nach LANG, nicht nach dem locale des Kontexts.
const sysLocale = lang === 'de' ? 'de_DE.UTF-8' : 'en_US.UTF-8'
const browser = await chromium.launch({
  executablePath: browserPath(),
  args: ['--no-sandbox', '--disable-features=Translate', '--hide-scrollbars', '--autoplay-policy=no-user-gesture-required', '--mute-audio', `--lang=${lang === 'de' ? 'de-DE' : 'en-US'}`],
  env: { ...process.env, LANG: sysLocale, LC_ALL: sysLocale, LANGUAGE: lang === 'de' ? 'de_DE' : 'en_US' },
})
const pngquant = (() => {
  try {
    execFileSync('sh', ['-c', 'command -v pngquant'], { stdio: 'ignore' })
    return true
  } catch {
    return false
  }
})()

async function newContext(kind = DESKTOP, cookie = '') {
  const ctx = await browser.newContext({
    ...kind,
    locale: lang === 'de' ? 'de-DE' : 'en-US',
    timezoneId: process.env.TZ || 'Europe/Berlin',
    colorScheme: 'dark',
    serviceWorkers: 'block',
  })
  if (cookie) {
    for (const part of cookie.split('; ')) {
      const i = part.indexOf('=')
      await ctx.addCookies([{ name: part.slice(0, i), value: part.slice(i + 1), url: BASE }])
    }
  }
  await installFakes(ctx, { lang, state })
  return ctx
}

// settle wartet, bis das Netz ruht, keine Ladehinweise mehr stehen und alle Bilder da sind.
async function settle(page, extra = 400) {
  await page.waitForLoadState('networkidle', { timeout: 15000 }).catch(() => {})
  for (let i = 0; i < 40; i++) {
    const busy = await page.evaluate((re) => {
      const r = new RegExp(re)
      const vis = (e) => e.getBoundingClientRect().height > 0
      const texts = [...document.querySelectorAll('body *')].filter((e) => e.children.length === 0 && r.test(e.textContent || '') && vis(e))
      const imgs = [...document.images].filter((i) => vis(i) && !i.complete)
      return texts.length + imgs.length
    }, LOADING.source).catch(() => 0)
    if (!busy) break
    await sleep(250)
  }
  await page.waitForLoadState('networkidle', { timeout: 8000 }).catch(() => {})
  await sleep(extra)
}

async function save(page, name, opts = {}) {
  const file = path.join(outDir, name + '.png')
  await page.mouse.move(opts.mouseX ?? 1, opts.mouseY ?? 1).catch(() => {})
  await page.screenshot({ path: file, ...opts.screenshot })
  if (pngquant) {
    try {
      execFileSync('pngquant', ['--force', '--skip-if-larger', '--quality=70-95', '--strip', '--output', file, file], { stdio: 'ignore' })
    } catch {}
  }
  const kb = Math.round(fs.statSync(file).size / 1024)
  console.log(`  ${lang}/${name}.png ${kb} KB`)
}

const shots = []
function shot(name, fn) {
  shots.push({ name, fn })
}

// Anmeldung über die API, damit der zweite Faktor des Administratorkontos im Skript bleibt.
const sessions = {}
async function session(user) {
  if (sessions[user]) return sessions[user]
  const c = new Client()
  await c.login(user, state.totp?.[user])
  await c.post('/api/me/settings', { language: lang, theme: 'dark', accent: '', accentStrength: 100 })
  sessions[user] = c.sessionValue()
  return sessions[user]
}

async function open(user, url, kind = DESKTOP, init) {
  const ctx = await newContext(kind, await session(user))
  if (init) await ctx.addInitScript(init)
  const page = await ctx.newPage()
  page.setDefaultTimeout(10000)
  page.on('pageerror', (e) => console.log('    [pageerror]', e.message))
  await page.goto(BASE + url, { waitUntil: 'load' })
  await settle(page)
  return { ctx, page }
}

// ---------------------------------------------------------------- Ersteinrichtung und Anmeldung
if (phase === 'setup') {
  shot('setup', async () => {
    const ctx = await newContext()
    const page = await ctx.newPage()
    await page.goto(BASE + '/', { waitUntil: 'load' })
    await page.locator('input[autocomplete="username"]').waitFor()
    await page.fill('input[autocomplete="username"]', 'anna')
    await page.fill('input[autocomplete="new-password"] >> nth=0', 'demo-kennwort-2026')
    await page.fill('input[autocomplete="new-password"] >> nth=1', 'demo-kennwort-2026')
    await settle(page)
    await save(page, 'setup', { screenshot: { clip: { x: 300, y: 150, width: 1000, height: 700 } } })
    await ctx.close()
  })
} else {
  const { defineMain } = await import('./scenes.mjs')
  await defineMain({ shot, open, newContext, settle, save, state, lang, DESKTOP, PHONE, BASE })
}

let failed = 0
for (const s of shots) {
  if (only.length && !only.includes(s.name)) continue
  try {
    await s.fn()
  } catch (e) {
    failed++
    console.log(`  FEHLER ${lang}/${s.name}: ${e.message.split('\n')[0]}`)
  }
}
await browser.close()
if (failed) {
  console.log(`${failed} Screenshot(s) fehlgeschlagen`)
  process.exit(1)
}
