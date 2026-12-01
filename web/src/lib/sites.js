// Veröffentlichte Seiten (Wikis unter einer öffentlichen Adresse): alle Aufrufe des Servers und
// die Hilfen für Adressen, Navigation und Überschriften. Vertrag: docs/veroeffentlichen-api.md.
// Das Leselayout (site/Site.svelte) und die Wiki-Ansicht nutzen dieselben Bausteine: Seitenbaum
// (WikiTreeNode), Inhaltsverzeichnis (Toc, collectToc) und Auflösung der Ziele (resolveWikiTarget).
import { api, ApiError } from './api.js'
import { resolveWikiTarget, wikiRoute } from './wiki.js'

const q = (o) => new URLSearchParams(Object.fromEntries(Object.entries(o).map(([k, v]) => [k, String(v)])))

// --- Verwaltung (angemeldet) ---

export function listSites() {
  return api('GET', '/m/files/sites')
}

export function checkSlug(slug) {
  return api('GET', `/m/files/sites/check?${q({ slug })}`)
}

export function createSite(body) {
  return api('POST', '/m/files/sites', body)
}

export function updateSite(id, body) {
  return api('PUT', `/m/files/sites/${id}`, body)
}

export function deleteSite(id) {
  return api('DELETE', `/m/files/sites/${id}`)
}

// --- Öffentlich (Leselayout) ---

function publicBase(slug) {
  return `/api/p/files/site/${encodeURIComponent(slug)}`
}

// call ruft einen öffentlichen Weg auf; Fehler tragen code und die Angaben des Servers (etwa
// den Titel bei password_required).
async function call(url, init) {
  const res = await fetch(url, {
    credentials: 'same-origin',
    ...init,
    headers: { 'X-FerrumNix': '1', ...(init?.headers || {}) },
  })
  let data = null
  try {
    data = await res.json()
  } catch {
    data = null
  }
  if (!res.ok) throw Object.assign(new ApiError(res.status, data && data.error), { data })
  return data
}

export function siteInfo(slug) {
  return call(publicBase(slug))
}

export function sitePage(slug, path) {
  return call(`${publicBase(slug)}/page?${q({ path })}`)
}

export function siteSearch(slug, text) {
  return call(`${publicBase(slug)}/search?${q({ q: text })}`)
}

export function unlockSite(slug, password) {
  return call(`${publicBase(slug)}/unlock`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ password }),
  })
}

// assetUrl ist die Adresse einer eingebundenen Datei. leaf: absolutes Ziel aus LeafWiki
// ("/assets/<id>/..."), das im Ordner assets NEBEN dem Ordner der Seite liegt.
export function assetUrl(slug, path, leaf = false) {
  return `${publicBase(slug)}/asset?${q(leaf ? { path, leaf: 1 } : { path })}`
}

// styleUrl: eigenes CSS der Seite. version ist der Wert "css" aus den Angaben (ändert sich mit
// jeder Änderung der Seite); ohne Wert hat die Seite kein eigenes CSS.
export function styleUrl(slug, version) {
  if (!version) return ''
  return `${publicBase(slug)}/style.css?v=${encodeURIComponent(String(version))}`
}

// applySiteStyle bindet das eigene CSS als letzte Stilvorlage im Kopf ein (nach den Stilen des
// Leselayouts, damit es sie überschreiben kann) bzw. entfernt sie. Kein Inline-Stil: das CSS kommt
// als eigene Datei vom Server, der es beim Speichern geprüft hat.
export function applySiteStyle(doc, href) {
  let link = doc.getElementById('site-custom-css')
  if (!href) {
    link?.remove()
    return null
  }
  if (!link) {
    link = doc.createElement('link')
    link.id = 'site-custom-css'
    link.rel = 'stylesheet'
  }
  if (link.getAttribute('href') !== href) link.setAttribute('href', href)
  doc.head.appendChild(link)
  return link
}

// --- Namen (Slug) ---

const slugPattern = /^[a-z0-9](?:[a-z0-9-]{1,62})[a-z0-9]$/

// validSlug: 3 bis 64 Zeichen aus a-z, 0-9 und Bindestrich, nicht am Anfang oder Ende.
export function validSlug(s) {
  return typeof s === 'string' && slugPattern.test(s)
}

const translit = { ä: 'ae', ö: 'oe', ü: 'ue', ß: 'ss' }

// suggestSlug macht aus einem Ordnernamen einen Vorschlag für den Namen der Seite.
export function suggestSlug(name) {
  let s = String(name || '')
    .toLowerCase()
    .replace(/[äöüß]/g, (c) => translit[c])
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 64)
    .replace(/-+$/g, '')
  while (s.length < 3) s += s ? '-x' : 'seite'
  return s.slice(0, 64)
}

// --- Adressen des Leselayouts ---

// siteLocation liest Slug und Seitenpfad aus der Adresse /p/<slug>/<pfad ohne .md>.
export function siteLocation(pathname) {
  const parts = String(pathname || '').split('/').filter(Boolean)
  if (parts[0] !== 'p' || !parts[1]) return { slug: '', page: '' }
  let page = ''
  try {
    page = parts.slice(2).map(decodeURIComponent).join('/')
  } catch {
    page = ''
  }
  return { slug: parts[1], page }
}

// stripMd nimmt die Endung .md (oder .markdown) eines Seitenpfads weg.
export function stripMd(path) {
  return String(path || '').replace(/\.(md|markdown)$/i, '')
}

// pageHref ist die Adresse einer Seite im Leselayout; "" ist die Startseite.
export function pageHref(slug, path) {
  const p = stripMd(path)
  const tail = p ? '/' + p.split('/').map(encodeURIComponent).join('/') : ''
  return `/p/${encodeURIComponent(slug)}${tail}`
}

// flattenNav gibt die Seiten des Baums in Lesereihenfolge zurück (nur Knoten mit eigener Seite).
export function flattenNav(nodes, out = []) {
  for (const n of nodes || []) {
    if (n.path !== null && n.path !== undefined) out.push(n)
    flattenNav(n.children, out)
  }
  return out
}

// findPagePath sucht zu einem Seitenpfad aus der Adresse (ohne .md) den Pfad, unter dem der
// Server die Seite kennt. Unbekannt: der Pfad mit angehängtem .md.
export function findPagePath(urlPage, known) {
  if (!urlPage) return ''
  for (const p of known) if (p && stripMd(p) === urlPage) return p
  return urlPage + '.md'
}

// --- Überschriften und Links ---

// headingId macht aus einer Überschrift eine Sprungmarke; used verhindert doppelte.
export function headingId(text, used) {
  let base = String(text || '')
    .toLowerCase()
    .replace(/[äöüß]/g, (c) => translit[c])
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  if (!base) base = 'abschnitt'
  let id = base
  for (let n = 2; used.has(id); n++) id = `${base}-${n}`
  used.add(id)
  return id
}

// --- Leselayout wie im Wiki ---

// navToTree macht aus dem Seitenbaum des Servers (NavNode) Knoten in der Form der Wiki-Ansicht,
// damit beide denselben Baustein (WikiTreeNode) nutzen: { path (Schlüssel zum Aufklappen), page
// (Adresse der Seite oder ""), isDir, title, children }. Die Startseite (Pfad "") steht nicht im
// Baum; sie zeigt das Leselayout wie die Wiki-Ansicht als eigene Zeile darüber.
export function navToTree(nav, prefix = '') {
  const out = []
  ;(nav || []).forEach((n, i) => {
    if (prefix === '' && n.path === '') return
    const key = `${prefix}/${i}`
    const children = navToTree(n.children, key)
    out.push({ path: key, page: n.path ?? '', file: n.file || '', isDir: children.length > 0, title: n.title, children })
  })
  return out
}

// homeOf nennt die Startseite des Baums (Pfad ""), sonst null.
export function homeOf(nav) {
  return (nav || []).find((n) => n.path === '') || null
}

// treeTrail gibt die Kette der Baumknoten bis zur Seite mit der Adresse page zurück (zum
// Aufklappen und für die Brotkrumen), leer, wenn sie nicht im Baum steht.
export function treeTrail(nodes, page) {
  for (const n of nodes || []) {
    if (n.page && n.page === page) return [n]
    const sub = treeTrail(n.children, page)
    if (sub.length) return [n, ...sub]
  }
  return []
}

// siteFiles nennt alle Markdown-Dateien des Baums (relativ zum Ordner der Seite).
export function siteFiles(nav, out = []) {
  for (const n of nav || []) {
    if (n.file) out.push(n.file)
    siteFiles(n.children, out)
  }
  return out
}

// pathOfFile macht aus einer Markdown-Datei die Adresse ihrer Seite, so wie der Server sie
// vergibt: ohne Endung, index.md und README.md stehen für ihren Ordner.
export function pathOfFile(file) {
  return stripMd(file).replace(/(^|\/)(index|readme)$/i, '')
}

// resolveSiteLink löst ein Link- oder Bildziel einer veröffentlichten Seite auf, genau wie die
// Wiki-Ansicht (resolveWikiTarget): relative Ziele gegen die Datei der Seite, "/kapitel/seite"
// als Seite der Site, "/assets/<id>/..." aus LeafWiki über den asset-Weg mit leaf. Seiten werden
// zu Adressen des Leselayouts, alles andere zu asset-Adressen. Fremde Ziele bleiben, wie sie sind;
// Ziele, die aus der Seite hinauszeigen, werden "#".
export function resolveSiteLink(slug, file, url, kind, files = []) {
  if (!url || /^[a-z][a-z0-9+.-]*:/i.test(url) || url.startsWith('#') || url.startsWith('//')) return url
  const target = resolveWikiTarget('', file || '', url, files)
  if (!target) return '#'
  const hash = url.includes('#') ? '#' + url.split('#')[1] : ''
  if (kind === 'link' && target.page) return pageHref(slug, pathOfFile(target.path)) + hash
  return assetUrl(slug, target.path, /^\/+assets\//i.test(url))
}

// editRoute ist die Adresse derselben Seite in der Wiki-Ansicht der App (Knopf "Bearbeiten").
// Der Ordner der Seite ist der Ordner des Wikis; file ist also schon relativ zum Wiki.
export function editRoute(wikiId, file) {
  return wikiRoute(wikiId, '', file || '')
}

// collectToc vergibt den Überschriften eines gerenderten Markdown-Bereichs Sprungmarken und gibt
// das Inhaltsverzeichnis zurück (h2 und h3; h1 bekommt nur eine Marke). Gemeinsam für Wiki-Ansicht
// und Leselayout.
export function collectToc(root) {
  const used = new Set()
  const list = []
  for (const h of root?.querySelectorAll('h1, h2, h3') || []) {
    h.id = headingId(h.textContent, used)
    if (h.tagName !== 'H1') list.push({ id: h.id, text: h.textContent, level: h.tagName === 'H3' ? 3 : 2 })
  }
  return list
}

// Vorgaben für neue Seiten.
export const siteDefaults = {
  accent: '#f08a1a',
  theme: 'auto',
  visibility: 'public',
}
