#!/usr/bin/env node
// Baut das Benutzerhandbuch von FerrumCloud aus handbook/src nach handbook/site.
//
// Quelle: handbook/src/<sprache>/*.md, je Kapitel eine Datei mit Kopfzeile (title, description).
// index.md ist die Startseite, die übrigen Kapitel folgen in der Reihenfolge ihrer Dateinamen.
// Beide Sprachen nutzen dieselben Dateinamen, damit der Umschalter DE/EN auf dieselbe Seite führt.
// Bilder stehen als images/<name>.png im Markdown und liegen unter handbook/site/<sprache>/images;
// fehlt eines, erscheint ein deutlicher Platzhalter mit dem Dateinamen.
//
// Aufruf: node handbook/build.mjs (oder make handbook). Keine eigenen Abhängigkeiten: marked kommt
// aus web/node_modules, das für die Oberfläche ohnehin da ist.
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const root = path.resolve(here, '..')
const srcDir = path.join(here, 'src')
const outDir = path.join(here, 'site')

const markedPath = path.join(root, 'web/node_modules/marked/lib/marked.esm.js')
if (!fs.existsSync(markedPath)) {
  console.error('marked fehlt: erst "npm ci" in web/ ausführen (oder make web).')
  process.exit(1)
}
const { Marked } = await import(pathToFileURL(markedPath).href)

const version = fs.readFileSync(path.join(root, 'VERSION'), 'utf8').trim()
const repoUrl = 'https://github.com/Bitpainter75/FerrumCloud'

// Texte des Rahmens je Sprache.
const ui = {
  de: {
    name: 'Deutsch',
    manual: 'Handbuch',
    contents: 'Inhalt',
    onPage: 'Auf dieser Seite',
    start: 'Startseite',
    chapter: 'Kapitel',
    prev: 'Zurück',
    next: 'Weiter',
    menu: 'Kapitel',
    close: 'Schließen',
    repo: 'Quelltext auf GitHub',
    app: 'Zurück zu FerrumCloud',
    footer: 'FerrumCloud ist freie Software unter AGPL-3.0.',
    missing: 'Bild folgt',
    tableChapter: 'Kapitel',
    tableAbout: 'Worum es geht',
  },
  en: {
    name: 'English',
    manual: 'Manual',
    contents: 'Contents',
    onPage: 'On this page',
    start: 'Start page',
    chapter: 'Chapter',
    prev: 'Previous',
    next: 'Next',
    menu: 'Chapters',
    close: 'Close',
    repo: 'Source code on GitHub',
    app: 'Back to FerrumCloud',
    footer: 'FerrumCloud is free software under the AGPL-3.0.',
    missing: 'Screenshot to come',
    tableChapter: 'Chapter',
    tableAbout: 'What it covers',
  },
}
const langs = Object.keys(ui)

// --- Hilfen ---

const esc = (s) =>
  String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')

// Kopfzeile zwischen zwei Zeilen "---": einfache Paare "schlüssel: wert".
function frontMatter(text) {
  const m = /^---\r?\n([\s\S]*?)\r?\n---\r?\n/.exec(text)
  if (!m) return { meta: {}, body: text }
  const meta = {}
  for (const line of m[1].split(/\r?\n/)) {
    const i = line.indexOf(':')
    if (i > 0) meta[line.slice(0, i).trim()] = line.slice(i + 1).trim()
  }
  return { meta, body: text.slice(m[0].length) }
}

// Anker aus dem Text einer Überschrift: klein, Umlaute bleiben, Satzzeichen fallen weg.
function slugify(text) {
  return text
    .replace(/<[^>]+>/g, '')
    .replace(/&[a-z]+;/g, '')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s-]/gu, '')
    .trim()
    .replace(/\s+/g, '-')
    .replace(/-+/g, '-')
}

// Breite und Höhe aus dem Kopf einer PNG-Datei (IHDR), sonst null.
function pngSize(file) {
  try {
    const fd = fs.openSync(file, 'r')
    const buf = Buffer.alloc(24)
    fs.readSync(fd, buf, 0, 24, 0)
    fs.closeSync(fd)
    if (buf.readUInt32BE(0) !== 0x89504e47 || buf.toString('ascii', 12, 16) !== 'IHDR') return null
    return { width: buf.readUInt32BE(16), height: buf.readUInt32BE(20) }
  } catch {
    return null
  }
}

// --- Kapitel einlesen ---

function readChapters(lang) {
  const dir = path.join(srcDir, lang)
  const files = fs
    .readdirSync(dir)
    .filter((f) => f.endsWith('.md'))
    .sort((a, b) => (a === 'index.md' ? -1 : b === 'index.md' ? 1 : a.localeCompare(b)))
  return files.map((f) => {
    const { meta, body } = frontMatter(fs.readFileSync(path.join(dir, f), 'utf8'))
    const slug = f.replace(/\.md$/, '')
    const num = /^(\d+)-/.exec(slug)?.[1] || ''
    if (!meta.title) throw new Error(`${lang}/${f}: Kopfzeile ohne title`)
    return { file: f, slug, html: slug + '.html', num, title: meta.title, nav: meta.nav || meta.title, description: meta.description || '', body }
  })
}

const problems = []
// Bilder, die es noch nicht gibt (Sprache/Pfad); sie entstehen getrennt, siehe screenshots/.
const missing = new Set()

// --- Markdown in HTML ---

function render(lang, chapter, chapters) {
  const toc = []
  const ids = new Set()
  const t = ui[lang]
  const marked = new Marked({ gfm: true })
  marked.use({
    renderer: {
      heading({ tokens, depth, text }) {
        const inner = this.parser.parseInline(tokens)
        let id = slugify(text)
        if (!id) id = 'abschnitt'
        let unique = id
        for (let n = 2; ids.has(unique); n++) unique = id + '-' + n
        ids.add(unique)
        if (depth === 2 || depth === 3) toc.push({ depth, id: unique, text: inner.replace(/<[^>]+>/g, '') })
        if (depth === 1) {
          const kicker = chapter.num ? `<p class="kicker chapnum">${esc(t.chapter)} ${chapter.num}</p>\n` : ''
          return `${kicker}<h1 id="${unique}">${inner}</h1>\n`
        }
        return `<h${depth} id="${unique}">${inner}</h${depth}>\n`
      },
      image({ href, text }) {
        return imageHtml(lang, chapter, href, text)
      },
      paragraph({ tokens }) {
        // Ein Bild allein im Absatz steht als eigener Block (der Platzhalter ist ein div).
        const real = tokens.filter((x) => !(x.type === 'text' && !x.raw.trim()))
        if (real.length === 1 && real[0].type === 'image') return this.parser.parseInline(tokens) + '\n'
        return `<p>${this.parser.parseInline(tokens)}</p>\n`
      },
    },
  })
  let body = chapter.body
  if (chapter.slug === 'index') {
    body = body.replace('{{chapters}}', chapterTable(lang, chapters)).replace(/\{\{version\}\}/g, version)
  }
  let html = marked.parse(body)
  html = html.replace(/<table>/g, '<div class="tbl"><table>').replace(/<\/table>/g, '</table></div>')
  return { html, toc, ids }
}

function chapterTable(lang, chapters) {
  const t = ui[lang]
  const rows = chapters
    .filter((c) => c.num)
    .map((c) => `| ${Number(c.num)} | **[${c.nav}](${c.html})** | ${c.description} |`)
  return [`| | ${t.tableChapter} | ${t.tableAbout} |`, '|---|---|---|', ...rows].join('\n')
}

function imageHtml(lang, chapter, href, alt) {
  if (/^[a-z]+:/i.test(href)) {
    problems.push(`${lang}/${chapter.file}: externes Bild ${href}`)
    return ''
  }
  const file = path.join(outDir, lang, href)
  const size = fs.existsSync(file) ? pngSize(file) : null
  if (!size) {
    missing.add(`${lang}/${href}`)
    return (
      `<div class="shot-missing" role="img" aria-label="${esc(alt)}">` +
      `<span class="kicker">${esc(ui[lang].missing)}</span><code>${esc(href)}</code><span>${esc(alt)}</span></div>\n`
    )
  }
  return `<img loading="lazy" decoding="async" width="${size.width}" height="${size.height}" src="${esc(href)}" alt="${esc(alt)}">\n`
}

// --- Seitenrahmen ---

function page(lang, chapter, chapters, rendered) {
  const t = ui[lang]
  const i = chapters.indexOf(chapter)
  const prev = chapters[i - 1]
  const next = chapters[i + 1]
  const title = chapter.slug === 'index' ? `FerrumCloud ${t.manual}` : `${chapter.nav}: FerrumCloud ${t.manual}`
  const side = chapters
    .map((c) => {
      const on = c === chapter ? ' class="on"' : ''
      const label = c.num ? `<span class="num">${c.num}</span>${esc(c.nav)}` : esc(t.start)
      return `<li><a${on} href="${c.html}">${label}</a></li>`
    })
    .join('')
  const onpage = rendered.toc
    .map((h) => `<li${h.depth === 3 ? ' class="sub"' : ''}><a href="#${h.id}">${h.text}</a></li>`)
    .join('')
  const langSwitch = langs
    .map((l) => `<a${l === lang ? ' class="on"' : ''} href="../${l}/${chapter.html}" hreflang="${l}" lang="${l}">${l.toUpperCase()}</a>`)
    .join('')
  const pager =
    (prev ? `<a class="pn prev" href="${prev.html}"><span>${esc(t.prev)}</span><b>${esc(prev.num ? prev.nav : t.start)}</b></a>` : '<span></span>') +
    (next ? `<a class="pn next" href="${next.html}"><span>${esc(t.next)}</span><b>${esc(next.nav)}</b></a>` : '')
  return `<!doctype html>
<html lang="${lang}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${esc(title)}</title>
${chapter.description ? `<meta name="description" content="${esc(chapter.description)}">\n` : ''}<meta name="color-scheme" content="dark">
<link rel="icon" href="../assets/icon.png" type="image/png">
<link rel="stylesheet" href="../assets/docs.css">
</head>
<body>
<nav class="top"><div class="bar">
  <button class="burger" type="button" aria-label="${esc(t.menu)}"><span></span><span></span><span></span></button>
  <a class="logo" href="index.html"><img src="../assets/icon.png" alt="" width="34" height="34"><span>Ferrum<b>Cloud</b></span><em class="kicker">${esc(t.manual)}</em></a>
  <div class="links"><a class="appback" href="/" hidden>${esc(t.app)}</a><a class="repo" href="${repoUrl}">${esc(t.repo)}</a></div>
  <div class="lang">${langSwitch}</div>
</div></nav>
<div class="layout">
<aside class="side"><div class="sidein">
  <a class="appback" href="/" hidden>${esc(t.app)}</a>
  <p class="kicker">${esc(t.contents)}</p>
  <ol class="chap">${side}</ol>
</div></aside>
<main class="content">
<article>
${rendered.html}</article>
<div class="pager">${pager}</div>
<footer><span>${esc(t.footer)}</span> <a href="${repoUrl}">GitHub</a></footer>
</main>
<aside class="onpage"><div class="sidein">${onpage ? `<p class="kicker">${esc(t.onPage)}</p><ul>${onpage}</ul>` : ''}</div></aside>
</div>
<div class="lightbox" role="dialog" aria-label="${esc(t.close)}"><img alt=""></div>
<script src="../assets/docs.js"></script>
</body>
</html>
`
}

// Startseite ganz oben: leitet nach der Sprache des Browsers weiter (assets/lang.js, kein
// Inline-Skript, damit die Seite auch unter der Inhaltsrichtlinie der App unter /help/ läuft).
function rootIndex() {
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>FerrumCloud Handbuch / Manual</title>
<meta name="color-scheme" content="dark">
<link rel="icon" href="assets/icon.png" type="image/png">
<link rel="stylesheet" href="assets/docs.css">
<script src="assets/lang.js"></script>
</head>
<body class="chooser">
<main>
<img src="assets/icon.png" alt="" width="72" height="72">
<h1>Ferrum<b>Cloud</b></h1>
<p><a href="de/index.html" lang="de">Handbuch auf Deutsch</a></p>
<p><a href="en/index.html" lang="en">Manual in English</a></p>
</main>
</body>
</html>
`
}

// --- Links prüfen ---

// Alle Verweise einer Seite: Kapitel der eigenen Sprache und Anker müssen existieren.
function checkLinks(lang, built) {
  const byFile = new Map(built.map((b) => [b.chapter.html, b]))
  for (const b of built) {
    const re = /<a [^>]*href="([^"]+)"/g
    let m
    while ((m = re.exec(b.rendered.html))) {
      const href = m[1].replace(/&amp;/g, '&')
      if (/^(https?:|mailto:)/.test(href)) continue
      const [file, anchor] = href.split('#')
      const target = file ? byFile.get(file) : b
      const where = `${lang}/${b.chapter.file}`
      if (!target) {
        problems.push(`${where}: Verweis auf unbekannte Seite "${href}"`)
        continue
      }
      if (anchor && !target.rendered.ids.has(decodeURIComponent(anchor))) {
        problems.push(`${where}: Anker "#${anchor}" fehlt in ${target.chapter.html}`)
      }
    }
    // Bilder, die es noch nicht gibt, nur melden (sie entstehen getrennt).
  }
}

// --- Bauen ---

fs.mkdirSync(path.join(outDir, 'assets', 'fonts'), { recursive: true })
fs.copyFileSync(path.join(here, 'src', 'docs.css'), path.join(outDir, 'assets', 'docs.css'))
fs.copyFileSync(path.join(here, 'src', 'docs.js'), path.join(outDir, 'assets', 'docs.js'))
fs.copyFileSync(path.join(here, 'src', 'lang.js'), path.join(outDir, 'assets', 'lang.js'))
fs.copyFileSync(path.join(root, 'branding', 'FerrumCloud_Icon.png'), path.join(outDir, 'assets', 'icon.png'))
const fontDir = path.join(root, 'web/node_modules/@fontsource')
for (const [pkg, weights] of [
  ['ibm-plex-sans', [400, 500, 600, 700]],
  ['ibm-plex-mono', [500, 600]],
]) {
  for (const w of weights) {
    const name = `${pkg}-latin-${w}-normal.woff2`
    const from = path.join(fontDir, pkg, 'files', name)
    if (fs.existsSync(from)) fs.copyFileSync(from, path.join(outDir, 'assets', 'fonts', name))
    else problems.push(`Schrift fehlt: ${from}`)
  }
}

// Kapitel, die bei der Neuordnung nach der Navigation (2026-12-02) eine neue Nummer bekamen:
// alter Dateiname ohne Endung zu neuem.
const movedChapters = {
  '05-wiki': '07-wiki',
  '06-mail': '05-mail',
  '07-contacts-calendar': '06-contacts-calendar',
  '08-music': '09-music',
  '09-books': '08-books',
  '11-mobile': '12-mobile',
  '12-administration': '13-administration',
  '13-shortcuts': '14-shortcuts',
  '14-passwords': '11-passwords',
}

// redirectPage ist eine kleine Seite ohne Skript, die per meta refresh weiterleitet.
function redirectPage(target) {
  return `<!doctype html><html><head><meta charset="utf-8"><meta name="robots" content="noindex"><meta http-equiv="refresh" content="0; url=${target}"><link rel="canonical" href="${target}"><title>FerrumCloud</title></head><body><a href="${target}">${target}</a></body></html>\n`
}

const counts = {}
const slugsOf = {}
for (const lang of langs) {
  const chapters = readChapters(lang)
  slugsOf[lang] = chapters.map((c) => c.html)
  fs.mkdirSync(path.join(outDir, lang), { recursive: true })
  const built = chapters.map((chapter) => ({ chapter, rendered: render(lang, chapter, chapters) }))
  checkLinks(lang, built)
  for (const b of built) {
    fs.writeFileSync(path.join(outDir, lang, b.chapter.html), page(lang, b.chapter, chapters, b.rendered))
  }
  // Frühere Adressen umbenannter Kapitel leiten weiter, damit alte Links nicht ins Leere führen.
  for (const [old, now] of Object.entries(movedChapters)) {
    if (!slugsOf[lang].includes(now + '.html')) problems.push(`${lang}: Weiterleitung ${old} auf fehlendes Kapitel ${now}`)
    fs.writeFileSync(path.join(outDir, lang, old + '.html'), redirectPage(now + '.html'))
  }
  counts[lang] = chapters.length
}
fs.writeFileSync(path.join(outDir, 'index.html'), rootIndex())

// Beide Sprachen müssen dieselben Seiten haben, sonst führt der Umschalter ins Leere.
const [first, ...rest] = langs
for (const l of rest) {
  for (const f of slugsOf[first]) if (!slugsOf[l].includes(f)) problems.push(`${l}: Seite ${f} fehlt (gibt es in ${first})`)
  for (const f of slugsOf[l]) if (!slugsOf[first].includes(f)) problems.push(`${first}: Seite ${f} fehlt (gibt es in ${l})`)
}

console.log(`Handbuch ${version}: ${langs.map((l) => `${l} ${counts[l]} Seiten`).join(', ')}, nach ${path.relative(root, outDir)}`)
if (missing.size) console.log(`Hinweis: ${missing.size} Bilder fehlen noch und stehen als Platzhalter da: ${[...missing].sort().join(', ')}`)
if (problems.length) {
  console.error(problems.map((p) => 'Fehler: ' + p).join('\n'))
  process.exit(1)
}
