// Hilfen für Markdown-Seiten in der Ablage: relative Links auflösen und bauen, Text lesen und
// speichern, Versionen. Links zwischen Seiten sind gewöhnliche relative Pfade, so wie sie
// jeder Markdown-Editor auf der Platte auch versteht.
import { api, ApiError } from './api.js'
import { joinPath, parentPath } from './files.js'

// resolveRelative löst ein relatives Ziel gegen den Ordner einer Seite auf. Ergebnis ist der
// Pfad im Bereich ohne Anker, oder null, wenn das Ziel aus dem Bereich hinauszeigt.
export function resolveRelative(docPath, target) {
  let t = target.split('#')[0].split('?')[0]
  try {
    t = decodeURIComponent(t)
  } catch {
    // unlesbare Kodierung: so lassen
  }
  const parts = []
  for (const seg of joinPath(parentPath(docPath), t).split('/')) {
    if (seg === '..') {
      if (parts.length === 0) return null
      parts.pop()
    } else if (seg && seg !== '.') parts.push(seg)
  }
  return parts.join('/')
}

// relativeLink baut den relativen Pfad von einer Seite zu einem anderen Eintrag im selben
// Bereich, mit %20 für Leerzeichen, damit Markdown den Link nicht am Leerzeichen abschneidet.
export function relativeLink(docPath, targetPath) {
  const from = parentPath(docPath).split('/').filter(Boolean)
  const to = targetPath.split('/').filter(Boolean)
  let i = 0
  while (i < from.length && i < to.length - 1 && from[i] === to[i]) i++
  const up = from.slice(i).map(() => '..')
  return [...up, ...to.slice(i)].map((s) => (s === '..' ? s : encodeURIComponent(s).replace(/%2F/g, '/'))).join('/')
}

// imagePlacement entscheidet, wie ein aus der Ablage gewähltes Bild in eine Seite kommt. Liegt
// es im selben Bereich im Ordner der Seite oder darunter, genügt ein relativer Link
// ({ mode: 'link', link }); veröffentlichte Seiten liefern nur Dateien innerhalb ihres Ordners
// aus. Sonst kommt eine Kopie in den Ordner "assets" neben der Seite ({ mode: 'copy', dir }),
// wie beim Einfügen per Ziehen.
export function imagePlacement(pageArea, pagePath, srcArea, srcPath) {
  const dir = parentPath(pagePath)
  const src = srcPath.split('/').filter(Boolean).join('/')
  const inside = Number(pageArea) === Number(srcArea) && (dir === '' || src.startsWith(dir + '/'))
  if (inside && src) return { mode: 'link', link: relativeLink(pagePath, src) }
  return { mode: 'copy', dir: joinPath(dir, 'assets') }
}

// imageAlt ist der Alternativtext eines Bildes: der Dateiname ohne Endung, ohne Zeichen, die
// den Text in eckigen Klammern beenden würden.
export function imageAlt(name) {
  const base = name.split('/').pop()
  const i = base.lastIndexOf('.')
  return (i > 0 ? base.slice(0, i) : base).replace(/[[\]\n]/g, ' ').trim()
}

// parseFileUrl erkennt eine Dateiadresse der Ablage (/api/m/files/file?area=&path=) und gibt
// Bereich und Pfad zurück, sonst null.
export function parseFileUrl(href, base = 'http://x') {
  try {
    const u = new URL(href, base)
    if (u.pathname !== '/api/m/files/file') return null
    const area = Number(u.searchParams.get('area'))
    const path = u.searchParams.get('path')
    if (!Number.isInteger(area) || area <= 0 || path === null) return null
    return { area, path }
  } catch {
    return null
  }
}

export function isMarkdown(name) {
  return /\.(md|markdown)$/i.test(name)
}

const q = (o) => new URLSearchParams(Object.fromEntries(Object.entries(o).map(([k, v]) => [k, String(v)])))

export function getText(area, path) {
  return api('GET', `/m/files/text?${q({ area, path })}`)
}

// putText speichert den Inhalt. etag ist der Stand, auf dem die Änderung beruht; passt er
// nicht mehr, meldet der Server einen Konflikt (ApiError mit code "conflict").
export async function putText(area, path, content, etag, create = false) {
  const params = { area, path, etag: etag || '' }
  if (create) params.create = 1
  const res = await fetch(`/api/m/files/text?${q(params)}`, {
    method: 'PUT',
    credentials: 'same-origin',
    headers: { 'X-FerrumNix': '1', 'Content-Type': 'text/plain; charset=utf-8' },
    body: content,
  })
  let data = null
  try {
    data = await res.json()
  } catch {
    data = null
  }
  if (!res.ok) {
    const err = new ApiError(res.status, data && data.error)
    err.etag = data && data.etag
    throw err
  }
  return data
}

export function listVersions(area, path) {
  return api('GET', `/m/files/versions?${q({ area, path })}`)
}

export function getVersion(id) {
  return api('GET', `/m/files/versions/${id}`)
}

export function restoreVersion(id, etag) {
  return api('POST', `/m/files/versions/${id}/restore`, { etag })
}

export function backlinks(area, path) {
  return api('GET', `/m/files/backlinks?${q({ area, path })}`)
}

// linkContext erkennt, ob der Cursor gerade in einem Linkziel "](..." oder einem Linktext
// "[..." steht. Ergebnis: { kind: 'target' | 'text', query, from } oder null. Bilder ("![")
// und Aufgaben ("[ ]", "[x]") zählen nicht.
export function linkContext(before) {
  let m = /\]\(([^()\s]*)$/.exec(before)
  if (m) return { kind: 'target', query: m[1], from: before.length - m[1].length }
  m = /(^|[^!\]\\])\[([^\[\]\n]{1,60})$/.exec(before)
  if (m && !/^[ xX]$/.test(m[2])) return { kind: 'text', query: m[2], from: before.length - m[2].length - 1 }
  return null
}

// --- Wiki-Ansicht: markierte Wiki-Ordner mit Seitenbaum ---

const base = '/m/files/wikis'

export const listWikis = () => api('GET', base)
export const getWiki = (id) => api('GET', `${base}/${id}`)
export const createWiki = (area, path, alias) => api('POST', base, { area, path, alias })
export const renameWiki = (id, alias) => api('PUT', `${base}/${id}`, { alias })
export const deleteWiki = (id) => api('DELETE', `${base}/${id}`)
export const wikiTree = (id) => api('GET', `${base}/${id}/tree`)
export const saveOrder = (id, dir, names) => api('PUT', `${base}/${id}/order`, { dir, names })
export const brokenLinks = (id, page = '') => api('GET', `${base}/${id}/broken${page ? '?' + q({ page }) : ''}`)
export const wikiPages = (id, query) => api('GET', `${base}/${id}/pages?${q({ q: query })}`)
export const wikiAt = (area, path) => api('GET', `/m/files/wikiat?${q({ area, path })}`)

// wikiRoute ist die Adresse einer Seite im Wiki: /wiki/<id>/<pfad relativ zum Wiki-Ordner>.
export function wikiRoute(id, wikiPath = '', page = '') {
  let rel = page
  if (wikiPath && (page === wikiPath || page.startsWith(wikiPath + '/'))) rel = page.slice(wikiPath.length + 1)
  const enc = rel.split('/').filter(Boolean).map(encodeURIComponent).join('/')
  return `/wiki/${id}` + (enc ? '/' + enc : '')
}

// flattenTree gibt alle Knoten in Lesereihenfolge zurück.
export function flattenTree(nodes, out = []) {
  for (const n of nodes || []) {
    out.push(n)
    flattenTree(n.children, out)
  }
  return out
}

// trailTo gibt die Kette der Knoten bis zur Seite page zurück (für Brotkrumen und Aufklappen),
// leer, wenn sie nicht im Baum steht.
export function trailTo(nodes, page) {
  for (const n of nodes || []) {
    if (n.page === page || n.path === page) return [n]
    const sub = trailTo(n.children, page)
    if (sub.length) return [n, ...sub]
  }
  return []
}

// expandTrail gibt die aufgeklappten Kapitel samt allen Kapiteln auf dem Weg zur Seite zurück,
// oder null, wenn schon alle offen sind.
export function expandTrail(open, trail) {
  const next = new Set(open)
  let changed = false
  for (const n of trail || []) {
    if (n.isDir && !next.has(n.path)) {
      next.add(n.path)
      changed = true
    }
  }
  return changed ? next : null
}

// Aufgeklappte Kapitel je Wiki bzw. veröffentlichter Seite, im Browser gemerkt.
export function loadOpenChapters(key) {
  try {
    const list = JSON.parse(localStorage.getItem('fnx-wiki-open-' + key) || '[]')
    return new Set(Array.isArray(list) ? list.filter((x) => typeof x === 'string') : [])
  } catch {
    return new Set()
  }
}

export function saveOpenChapters(key, open) {
  try {
    // Begrenzt, damit ein großes Wiki den Speicher nicht füllt.
    localStorage.setItem('fnx-wiki-open-' + key, JSON.stringify([...open].slice(-500)))
  } catch {
    // nicht gemerkt
  }
}

// moveName verschiebt name in der Liste names an die Stelle von target (davor oder danach).
export function moveName(names, name, target, after = false) {
  const list = names.filter((n) => n !== name)
  let i = list.indexOf(target)
  if (i < 0) return names.slice()
  if (after) i++
  list.splice(i, 0, name)
  return list
}

// slugPathOf: Pfad einer Seite ohne Endung und ohne index.md, so wie LeafWiki seine Seiten
// adressiert ("/docker/dockhand" für docker/dockhand.md, "/docker" für docker/index.md).
export function slugPathOf(wikiPath, page) {
  let rel = wikiPath && page.startsWith(wikiPath + '/') ? page.slice(wikiPath.length + 1) : page
  rel = rel.replace(/\.(md|markdown)$/i, '')
  rel = rel.replace(/(^|\/)(index|readme)$/i, '')
  return rel.toLowerCase()
}

// resolveWikiTarget löst ein Link- oder Bildziel einer Seite auf. Relative Ziele wie überall.
// Absolute Ziele kommen aus LeafWiki: "/assets/<id>/bild.png" liegt im Ordner assets neben dem
// Wiki-Ordner (LeafWiki legt root/ und assets/ nebeneinander), "/docker/dockhand" ist eine Seite
// des Wikis. Ergebnis: { path, page } im Bereich (page true für Markdown-Seiten) oder null.
export function resolveWikiTarget(wikiPath, pagePath, href, pages = []) {
  if (!href || /^[a-z][a-z0-9+.-]*:/i.test(href) || href.startsWith('#') || href.startsWith('//')) return null
  if (!href.startsWith('/')) {
    const p = resolveRelative(pagePath, href)
    return p === null ? null : { path: p, page: isMarkdown(p) }
  }
  let rest = href.split('#')[0].split('?')[0]
  try {
    rest = decodeURIComponent(rest)
  } catch {
    // unlesbare Kodierung: so lassen
  }
  rest = rest.replace(/^\/+/, '').replace(/\/+$/, '')
  if (rest.split('/').some((s) => s === '..')) return null
  if (/^assets\//i.test(rest)) {
    const dir = parentPath(wikiPath)
    return { path: joinPath(wikiPath ? dir : '', rest), page: false }
  }
  const slug = rest.toLowerCase().replace(/\.(md|markdown)$/i, '')
  const hit = pages.find((p) => slugPathOf(wikiPath, p) === slug)
  if (hit) return { path: hit, page: true }
  return { path: joinPath(wikiPath, rest), page: isMarkdown(rest) }
}

// attachedMedia sammelt Bilder und Dateien (keine Seiten), auf die eine Seite verweist, aus dem
// Markdown: { path, name, image } je Ziel, ohne Doppelte.
export function attachedMedia(markdown, wikiPath, pagePath, pages = []) {
  const out = []
  const seen = new Set()
  const re = /(!?)\[[^\]\n]*\]\(\s*<?([^)\s>]+)>?(?:\s+["'(][^)]*)?\)/g
  let m
  while ((m = re.exec(markdown || ''))) {
    const t = resolveWikiTarget(wikiPath, pagePath, m[2], pages)
    if (!t || t.page || seen.has(t.path)) continue
    seen.add(t.path)
    out.push({ path: t.path, name: t.path.split('/').pop(), image: m[1] === '!' || /\.(png|jpe?g|gif|webp|avif|svg)$/i.test(t.path) })
  }
  return out
}

// slugify macht aus einem Titel einen Dateinamen wie LeafWiki: klein, Umlaute umschrieben,
// Leerzeichen und Sonderzeichen zu "-".
export function slugify(title) {
  const map = { ä: 'ae', ö: 'oe', ü: 'ue', ß: 'ss', Ä: 'ae', Ö: 'oe', Ü: 'ue' }
  const s = String(title || '')
    .replace(/[äöüßÄÖÜ]/g, (c) => map[c])
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 80)
  return s || 'seite'
}
