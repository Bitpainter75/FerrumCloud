// Abschnitt "Backup": alle Aufrufe des Moduls backup und kleine Hilfen für die Oberfläche
// (Zustand eines Plans, Zeitplan als Text, relative Zeiten, Prüfung der Formulare). Vertrag:
// docs/backup-api.md. Zeiten kommen als Unix-Sekunden, Größen in Byte.
import { api } from './api.js'
import { formatDateTime } from './format.js'

const base = '/m/backup'
const enc = encodeURIComponent

// Übersicht
export const getOverview = () => api('GET', `${base}/overview`)

// SSH-Schlüssel
export const listKeys = () => api('GET', `${base}/keys`)
export const createKey = (name) => api('POST', `${base}/keys`, { name })
export const sourcePath = (area, path) => api('GET', `${base}/source-path?${new URLSearchParams({ area: String(area), path })}`)
export const importKey = (name, privateKey) => api('POST', `${base}/keys/import`, { name, privateKey })
export const deleteKey = (id) => api('DELETE', `${base}/keys/${id}`)

// Repositorys
export const listRepositories = () => api('GET', `${base}/repositories`)
export const createRepository = (body) => api('POST', `${base}/repositories`, body)
export const updateRepository = (id, body) => api('PUT', `${base}/repositories/${id}`, body)
export const deleteRepository = (id) => api('DELETE', `${base}/repositories/${id}`)
export const checkRepository = (id) => api('POST', `${base}/repositories/${id}/check`)
// verifyRepository startet borg check als Lauf; full prüft zusätzlich alle Daten.
export const verifyRepository = (id, full = false) => api('POST', `${base}/repositories/${id}/verify`, { full })
export const testRepository = (body) => api('POST', `${base}/repositories/test`, body)
export const keyExportUrl = (id) => `/api${base}/repositories/${id}/keyexport`
// Archivliste und Inhalt eines Archivs kommen aus dem Zwischenspeicher des Servers
// ({archives|entries, cachedAt, cached, busy}); fresh holt neu bei Borg.
export const listArchives = (id, fresh = false) =>
  api('GET', `${base}/repositories/${id}/archives${fresh ? '?fresh=1' : ''}`)
export const listArchive = (id, name, path = '', fresh = false) =>
  api('GET', `${base}/repositories/${id}/archives/${enc(name)}/list?path=${enc(path)}${fresh ? '&fresh=1' : ''}`)

// archiveMemo hält Archivlisten und Ebenen der Archive im Speicher der Seite, damit Zurück aus
// einem Vergleich oder einem Archiv die Liste sofort zeigt. Schlüssel mit memoKey.
export const archiveMemo = new Map()
const memoMax = 200

export function memoKey(repoId, archive = '', path = '') {
  return [repoId, archive, path].join('\u0000')
}

export function remember(key, value) {
  archiveMemo.delete(key)
  archiveMemo.set(key, value)
  while (archiveMemo.size > memoMax) archiveMemo.delete(archiveMemo.keys().next().value)
}

// forgetRepo vergisst alles eines Repositorys (nach Löschen eines Archivs oder einem Lauf).
export function forgetRepo(repoId) {
  const prefix = repoId + '\u0000'
  for (const k of [...archiveMemo.keys()]) if (k.startsWith(prefix)) archiveMemo.delete(k)
}
export const deleteArchive = (id, name) => api('DELETE', `${base}/repositories/${id}/archives/${enc(name)}`)
export const restoreArchive = (id, name, paths, area, path) =>
  api('POST', `${base}/repositories/${id}/archives/${enc(name)}/restore`, { paths, area, path })

// Pläne und Läufe
export const listPlans = () => api('GET', `${base}/plans`)
export const createPlan = (body) => api('POST', `${base}/plans`, body)
export const updatePlan = (id, body) => api('PUT', `${base}/plans/${id}`, body)
export const deletePlan = (id) => api('DELETE', `${base}/plans/${id}`)
export const previewPlan = (plan) => api('POST', `${base}/plans/preview`, plan)
export const runPlan = (id) => api('POST', `${base}/plans/${id}/run`)
export const checkPlan = (id, full = false) => api('POST', `${base}/plans/${id}/check`, { full })
export const testRestorePlan = (id) => api('POST', `${base}/plans/${id}/testrestore`)
export const cancelRun = (id) => api('POST', `${base}/runs/${id}/cancel`)
export const getRun = (id) => api('GET', `${base}/runs/${id}`)
export function listRuns(planId = 0, limit = 50) {
  const q = new URLSearchParams()
  if (planId) q.set('planId', String(planId))
  q.set('limit', String(limit))
  return api('GET', `${base}/runs?${q}`)
}

// Unterseiten des Abschnitts, in dieser Reihenfolge in der Leiste. id '' ist die Übersicht.
export const backupPages = [
  { id: '', icon: 'grid', label: 'backup.nav.overview' },
  { id: 'plans', icon: 'backup', label: 'backup.nav.plans' },
  { id: 'repositories', icon: 'archive', label: 'backup.nav.repositories' },
  { id: 'archives', icon: 'clock', label: 'backup.nav.archives' },
  { id: 'keys', icon: 'key', label: 'backup.nav.keys' },
  { id: 'guide', icon: 'info', label: 'backup.nav.guide' },
]

// pageOf zerlegt den Rest der Adresse ("archives/diff?repo=3") in Unterseite, Teil darunter
// (sub, etwa der Vergleich zweier Archive) und Abfrage.
export function pageOf(rest) {
  const [path, query] = String(rest || '').split('?')
  const parts = path.split('/').filter(Boolean)
  const id = parts[0] || ''
  const page = backupPages.some((p) => p.id === id) ? id : ''
  return { page, sub: page ? parts[1] || '' : '', query: new URLSearchParams(query || '') }
}

export const backupPath = (page, query) => '/m/backup' + (page ? '/' + page : '') + (query ? '?' + query : '')

// when zeigt Unix-Sekunden als Datum und Uhrzeit; 0 oder leer ergibt einen leeren Text.
export function when(sec, locale) {
  if (!sec) return ''
  return formatDateTime(new Date(sec * 1000).toISOString(), locale)
}

// relativeTime zeigt den Abstand zu jetzt kurz in der Sprache der Oberfläche ("in 3 Std.",
// "vor 2 Tagen"). nowMs ist für Tests einstellbar.
export function relativeTime(sec, lang, nowMs = Date.now()) {
  if (!sec) return ''
  const diff = sec - nowMs / 1000
  const abs = Math.abs(diff)
  const fmt = new Intl.RelativeTimeFormat(lang, { numeric: 'auto', style: 'short' })
  const steps = [
    [60, 1, 'second'],
    [3600, 60, 'minute'],
    [86400, 3600, 'hour'],
    [86400 * 30, 86400, 'day'],
    [86400 * 365, 86400 * 30, 'month'],
    [Infinity, 86400 * 365, 'year'],
  ]
  for (const [limit, unit, name] of steps) {
    if (abs < limit) {
      if (name === 'second') return fmt.format(0, 'minute')
      return fmt.format(Math.round(diff / unit), name)
    }
  }
  return ''
}

// fmtDuration zeigt Sekunden als "m:ss" bzw. "h:mm:ss".
export function fmtDuration(s) {
  const v = Math.max(0, Math.floor(Number(s) || 0))
  const h = Math.floor(v / 3600)
  const m = Math.floor((v % 3600) / 60)
  const sec = v % 60
  return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(sec).padStart(2, '0')
}

// stepRows macht aus den Schritten eines Laufs (steps: {step, repository, start, end} in
// Millisekunden, end 0 heißt läuft) Zeilen mit Dauer in Sekunden; ein laufender Schritt zählt
// bis jetzt, bei einem beendeten Lauf bis zu dessen Ende. withRepo: mehr als ein Repository.
export function stepRows(run, nowMs = Date.now()) {
  const steps = Array.isArray(run?.steps) ? run.steps : []
  const endOfRun = run?.finishedAt ? run.finishedAt * 1000 : nowMs
  const repos = new Set(steps.map((s) => s.repository || ''))
  return steps.map((s) => ({
    step: s.step,
    repository: s.repository || '',
    running: !s.end && !run?.finishedAt,
    seconds: Math.max(0, ((s.end || endOfRun) - s.start) / 1000),
    withRepo: repos.size > 1,
  }))
}

// stepDuration: Dauer eines Schritts als Text, unter einer Sekunde "< 0:01".
export function stepDuration(seconds) {
  return seconds > 0 && seconds < 1 ? '< 0:01' : fmtDuration(seconds)
}

// runDuration ist die Dauer eines Laufs in Sekunden; ein laufender zählt bis jetzt.
export function runDuration(run, nowMs = Date.now()) {
  if (!run?.startedAt) return 0
  return Math.max(0, (run.finishedAt || nowMs / 1000) - run.startedAt)
}

// planIdsOfQuery liest "plan" und "run" aus der Abfrage der Übersicht bzw. der Pläne (Ziel eines
// Hinweises: Plan in der Detailleiste, Lauf darin aufgeklappt).
export function planIdsOfQuery(query) {
  const q = query instanceof URLSearchParams ? query : new URLSearchParams(String(query || ''))
  const num = (k) => {
    const n = Number(q.get(k))
    return Number.isInteger(n) && n > 0 ? n : 0
  }
  return { plan: num('plan'), run: num('run') }
}

// weekdayName nennt den Wochentag 0..6 (0 = Sonntag, wie in Go) in der Sprache der Oberfläche.
export function weekdayName(day, lang) {
  // Der 1. Januar 2023 war ein Sonntag.
  const d = new Date(Date.UTC(2023, 0, 1 + (Number(day) % 7)))
  return d.toLocaleDateString(lang, { weekday: 'long', timeZone: 'UTC' })
}

// scheduleText beschreibt einen Zeitplan in einem kurzen Satz. t ist die Übersetzungsfunktion.
export function scheduleText(s, t, lang) {
  if (!s || s.kind === 'manual') return t('backup.schedule.manualShort')
  if (s.kind === 'weekly') return t('backup.schedule.weeklyAt', { day: weekdayName(s.weekday, lang), time: s.time })
  if (s.kind === 'hourly') {
    const n = Number(s.everyHours) || 1
    if (s.from && s.to) return t('backup.schedule.hourlyWindow', { n, from: s.from, to: s.to })
    return t('backup.schedule.hourlyAll', { n })
  }
  return t('backup.schedule.dailyAt', { time: s.time })
}

// Rangfolge der Zustände für die Zusammenfassung: der schlechteste gewinnt.
// Ein Plan, der noch nie lief (etwa gerade angelegt), ist kein Problem: er färbt den Punkt nur,
// wenn kein anderer Plan etwas zu sagen hat (sonst blieb der Punkt grau, sobald ein neuer Plan
// dazukam, Patrick 2026-12-01).
const rank = { never: -1, ok: 0, running: 0, off: 0, warning: 2, error: 3 }

// latestRun sucht den neuesten abgeschlossenen Lauf einer Art (Vorgabe: Sicherung) eines Plans.
// Prüfungen und Probe-Wiederherstellungen zählen für den Zustand der Sicherung nicht mit.
export function latestRun(planId, runs, kind = 'backup') {
  let best = null
  for (const r of runs || []) {
    if (r.planId !== planId || r.status === 'running' || (r.kind || 'backup') !== kind) continue
    if (!best || r.startedAt > best.startedAt) best = r
  }
  return best
}

// planState fasst einen Plan zusammen: "running", "off" (ausgeschaltet), "never" (noch nie
// gelaufen), "error", "warning" (Borg meldete Warnungen oder die letzte erfolgreiche Sicherung ist
// für den Zeitplan zu alt) oder "ok". runs sind die letzten Läufe aus der Übersicht.
export function planState(plan, runs = [], nowMs = Date.now()) {
  if (plan.running) return 'running'
  if (!plan.enabled) return 'off'
  if (!plan.lastRun) return 'never'
  const last = latestRun(plan.id, runs)
  if (last && last.status === 'failed') return 'error'
  if (plan.lastError && (!plan.lastOk || plan.lastOk < plan.lastRun)) return 'error'
  if (last && last.status === 'warning') return 'warning'
  const kind = plan.schedule?.kind
  // Stündlich wie täglich: ein enges Zeitfenster kann fast einen Tag zwischen zwei Läufen lassen.
  const allowed = kind === 'daily' || kind === 'hourly' ? 2 * 86400 : kind === 'weekly' ? 8 * 86400 : 0
  if (allowed && plan.lastOk && nowMs / 1000 - plan.lastOk > allowed) return 'warning'
  return 'ok'
}

// worstState liefert den schlechtesten Zustand aller Pläne für den Punkt in der Leiste, oder ""
// wenn es keine Pläne gibt. Ausgeschaltete Pläne zählen nicht.
export function worstState(plans, runs = [], nowMs = Date.now()) {
  let worst = ''
  for (const p of plans || []) {
    const s = planState(p, runs, nowMs)
    if (s === 'off') continue
    if (!worst || rank[s] > rank[worst]) worst = s
  }
  return worst
}

// dotClass ordnet einem Zustand die Farbe des Punktes zu: ok grün, warning gelb, error rot,
// running Akzent, alles andere grau.
export function dotClass(state) {
  return { ok: 'ok', warning: 'warning', error: 'error', running: 'running' }[state] || 'idle'
}

// runClass ordnet dem Status eines Laufs die Farbe zu.
export function runClass(status) {
  return { ok: 'ok', warning: 'warning', failed: 'error', running: 'running' }[status] || 'idle'
}

// urlError prüft die Adresse eines Repositorys. ssh: ssh://user@host[:port]/pfad (für die
// Storage Box ./pfad); local: absoluter Pfad. Rückgabe "" oder ein Schlüssel für die Meldung.
export function urlError(kind, url) {
  const u = String(url || '').trim()
  if (!u) return 'empty'
  if (kind === 'local') {
    if (!u.startsWith('/') || u.split('/').includes('..')) return 'local'
    return ''
  }
  const m = /^ssh:\/\/([^@\s/:]+)@([^:\s/@]+)(?::(\d{1,5}))?\/(\S+)$/.exec(u)
  if (!m) return 'ssh'
  if (m[3] !== undefined && (Number(m[3]) < 1 || Number(m[3]) > 65535)) return 'ssh'
  if (m[4].split('/').includes('..')) return 'ssh'
  return ''
}

// joinRepoUrl bildet wie borg-hetzner die Adresse eines Repositorys je Ordner.
export function joinRepoUrl(base, folder) {
  return String(base || '').replace(/\/+$/, '') + '/' + folder
}

const pruneKeys = ['daily', 'weekly', 'monthly', 'yearly']

// optionalPrune: freiwillige Werte mit Obergrenze; leer heißt 0. hourly kam später dazu, damit
// ältere Pläne gültig bleiben.
const optionalPrune = { hourly: 10000, within: 3650 }

// pruneErrors prüft die Werte zum Ausdünnen: die vier Zeiträume sind Pflicht, ganze Zahlen ab 0,
// und mindestens ein Wert größer 0 (sonst bliebe nach dem Ausdünnen kein Archiv übrig). hourly
// (stündlich behalten) und within (alle Archive der letzten n Tage) sind freiwillig.
export function pruneErrors(p) {
  const bad = []
  let any = false
  for (const k of pruneKeys) {
    const raw = p?.[k]
    const n = Number(raw)
    if (raw === '' || raw === null || raw === undefined || !Number.isInteger(n) || n < 0 || n > 10000) bad.push(k)
    else if (n > 0) any = true
  }
  for (const [k, max] of Object.entries(optionalPrune)) {
    const w = p?.[k]
    if (w === '' || w === null || w === undefined) continue
    const n = Number(w)
    if (!Number.isInteger(n) || n < 0 || n > max) bad.push(k)
    else if (n > 0) any = true
  }
  if (!bad.length && !any) bad.push('all')
  return bad
}

// checkIntervals: Abstände für borg check nach einer geplanten Sicherung.
export const checkIntervals = ['monthly', 'weekly', 'always', 'off']

export const timeValid = (s) => /^([01]\d|2[0-3]):[0-5]\d$/.test(String(s || ''))

// hourlySteps: Abstände für "Stündlich" (alle n Stunden).
export const hourlySteps = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]

// hourlyPruneHint: stündlicher Zeitplan ohne "stündlich behalten" behält nach dem Ausdünnen nur
// ein Archiv je Tag; dann zeigt der Dialog einen Hinweis.
export function hourlyPruneHint(f) {
  return f?.schedule?.kind === 'hourly' && !f.schedule.skipPrune && !(Number(f.prune?.hourly) > 0)
}

// lines macht aus einem Textfeld eine Liste ohne leere Zeilen; joinLines umgekehrt.
export const lines = (text) =>
  String(text || '')
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
export const joinLines = (list) => (list || []).join('\n')

// absolute verlangt einen sauberen absoluten Pfad wie der Server (filepath.Clean, nicht "/").
const absolute = (p) =>
  p.startsWith('/') && p !== '/' && !p.endsWith('/') && !p.includes('//') && !p.split('/').some((x) => x === '.' || x === '..')

// emptyPlan ist das Formular für einen neuen Plan. Ausdünnen bewusst ohne Vorgabe.
export function emptyPlan() {
  return {
    name: '',
    enabled: true,
    mode: 'single',
    repositoryId: 0,
    base: { kind: 'ssh', url: '', sshKeyId: 0, passphrase: '' },
    selection: { mode: 'list', paths: '', root: '', names: '', depth: 2 },
    excludes: defaultExcludes.join('\n'),
    compression: 'zlib',
    archiveTemplate: '{folder}-{now}',
    schedule: {
      kind: 'daily',
      time: '03:00',
      weekday: 1,
      everyHours: 1,
      from: '',
      to: '',
      check: 'monthly',
      catchUp: false,
      skipPrune: false,
      skipCompact: false,
      testRestore: false,
    },
    prune: { hourly: '', daily: '', weekly: '', monthly: '', yearly: '', within: '' },
    initMissing: false,
    ferrumnix: false,
  }
}

// planForm macht aus einem Plan des Servers ein Formular (Listen als Text, ohne Passphrase).
export function planForm(p) {
  const f = emptyPlan()
  f.name = p.name ?? ''
  f.enabled = p.enabled ?? true
  f.mode = p.mode || 'single'
  f.repositoryId = p.repositoryId || 0
  if (p.base) f.base = { kind: p.base.kind || 'ssh', url: p.base.url || '', sshKeyId: p.base.sshKeyId || 0, passphrase: '' }
  const s = p.selection || {}
  f.selection = {
    mode: s.mode || 'list',
    paths: joinLines(s.paths),
    root: s.root || '',
    names: joinLines(s.names),
    depth: s.depth || 2,
  }
  f.excludes = joinLines(p.excludes)
  f.compression = p.compression || 'zlib'
  f.archiveTemplate = p.archiveTemplate || '{folder}-{now}'
  f.schedule = { ...f.schedule, ...(p.schedule || {}) }
  if (!f.schedule.check) f.schedule.check = 'monthly'
  if (!f.schedule.everyHours) f.schedule.everyHours = 1
  f.schedule.from = f.schedule.from || ''
  f.schedule.to = f.schedule.to || ''
  if (!f.schedule.time) f.schedule.time = '03:00'
  f.prune = { ...f.prune, ...(p.prune || {}) }
  if (!f.prune.within) f.prune.within = ''
  if (!f.prune.hourly) f.prune.hourly = ''
  f.initMissing = !!p.initMissing
  f.ferrumnix = !!s.ferrumnix
  return f
}

// planBody macht aus dem Formular den Körper für POST oder PUT. Eine leere Passphrase wird
// nicht gesendet, damit die gespeicherte bleibt.
export function planBody(f) {
  const body = {
    name: f.name.trim(),
    enabled: !!f.enabled,
    mode: f.mode,
    selection: {
      mode: f.selection.mode,
      paths: f.selection.mode === 'list' ? lines(f.selection.paths) : [],
      root: f.selection.mode === 'list' ? '' : f.selection.root.trim(),
      names: f.selection.mode === 'whitelist' || f.selection.mode === 'blacklist' ? lines(f.selection.names) : [],
      depth: Number(f.selection.depth) === 1 ? 1 : 2,
      ferrumnix: !!f.ferrumnix,
    },
    excludes: lines(f.excludes),
    compression: f.compression,
    archiveTemplate: f.archiveTemplate.trim(),
    schedule: {
      kind: f.schedule.kind,
      time: f.schedule.time,
      weekday: Number(f.schedule.weekday) || 0,
      ...(f.schedule.kind === 'hourly'
        ? { everyHours: Number(f.schedule.everyHours) || 1, from: f.schedule.from || '', to: f.schedule.to || '' }
        : {}),
      check: f.schedule.check || 'monthly',
      catchUp: !!f.schedule.catchUp,
      skipPrune: !!f.schedule.skipPrune,
      skipCompact: !!f.schedule.skipCompact,
      testRestore: !!f.schedule.testRestore,
    },
    prune: {
      hourly: Number(f.prune.hourly) || 0,
      ...Object.fromEntries(pruneKeys.map((k) => [k, Number(f.prune[k])])),
      within: Number(f.prune.within) || 0,
    },
    initMissing: !!f.initMissing,
  }
  if (f.mode === 'single') body.repositoryId = Number(f.repositoryId)
  else {
    body.base = { kind: f.base.kind, url: f.base.url.trim(), sshKeyId: f.base.kind === 'ssh' ? Number(f.base.sshKeyId) : 0 }
    if (f.base.passphrase) body.base.passphrase = f.base.passphrase
  }
  return body
}

// planErrors prüft das Formular; Rückgabe sind Schlüssel der fehlerhaften Felder. isNew: beim
// Anlegen eines Plans je Ordner ist die Passphrase Pflicht.
export function planErrors(f, isNew) {
  const bad = []
  if (!f.name.trim()) bad.push('name')
  if (f.mode === 'single') {
    if (!Number(f.repositoryId)) bad.push('repositoryId')
  } else {
    if (urlError(f.base.kind, f.base.url)) bad.push('baseUrl')
    if (f.base.kind === 'ssh' && !Number(f.base.sshKeyId)) bad.push('sshKeyId')
    if (isNew && !f.base.passphrase) bad.push('passphrase')
  }
  const s = f.selection
  if (s.mode === 'list') {
    // Ohne eigene Pfade geht es nur, wenn FerrumCloud selbst gesichert wird.
    const ps = lines(s.paths)
    if ((!ps.length && !f.ferrumnix) || !ps.every(absolute)) bad.push('paths')
  } else {
    if (!absolute(s.root.trim())) bad.push('root')
    if (s.mode === 'whitelist' && !lines(s.names).length) bad.push('names')
  }
  if (!f.archiveTemplate.trim()) bad.push('archiveTemplate')
  const sk = f.schedule.kind
  if ((sk === 'daily' || sk === 'weekly') && !timeValid(f.schedule.time)) bad.push('time')
  if (sk === 'hourly') {
    const n = Number(f.schedule.everyHours)
    if (!Number.isInteger(n) || n < 1 || n > 12) bad.push('everyHours')
    // Zeitfenster: beide leer (rund um die Uhr) oder beide gültig.
    const from = f.schedule.from || ''
    const to = f.schedule.to || ''
    if (from || to) {
      if (!timeValid(from)) bad.push('from')
      if (!timeValid(to)) bad.push('to')
    }
  }
  // Ohne Ausdünnen dürfen die Werte leer bleiben.
  if (!f.schedule.skipPrune) for (const k of pruneErrors(f.prune)) bad.push('prune.' + k)
  return bad
}

// repoErrors prüft das Formular für ein Repository. isNew: Passphrase Pflicht, außer bei
// Verschlüsselung "none" beim Anlegen.
export function repoErrors(f, isNew) {
  const bad = []
  if (!String(f.name || '').trim()) bad.push('name')
  if (urlError(f.kind, f.url)) bad.push('url')
  if (f.kind === 'ssh' && !Number(f.sshKeyId)) bad.push('sshKeyId')
  if (isNew && !f.passphrase && !(f.init && f.encryption === 'none')) bad.push('passphrase')
  return bad
}

export const encryptions = ['repokey-blake2', 'repokey', 'keyfile-blake2', 'keyfile', 'authenticated-blake2', 'none']
export const compressions = ['zstd,3', 'zstd,6', 'lz4', 'zlib', 'zlib,9', 'lzma', 'none']

// childName nennt den letzten Teil eines Pfades im Archiv.
export function childName(path) {
  const parts = String(path || '').split('/').filter(Boolean)
  return parts[parts.length - 1] || ''
}

// minimalSelection entfernt Pfade, deren Elternordner schon gewählt ist, damit nichts doppelt
// wiederhergestellt wird.
export function minimalSelection(paths) {
  const sorted = [...new Set(paths)].sort()
  const out = []
  for (const p of sorted) {
    if (!out.some((q) => p.startsWith(q + '/'))) out.push(p)
  }
  return out
}

// sshParts zerlegt eine Repository-Adresse ssh://user@host:port/pfad für die Anleitung zum
// Wiederherstellen ohne FerrumCloud. Ohne Port gilt 22. Bei "local" ist path der Pfad selbst.
export function sshParts(kind, url) {
  const u = String(url || '').trim()
  if (kind === 'local') return { user: '', host: '', port: 0, path: u }
  const m = /^ssh:\/\/([^@\s/:]+)@([^:\s/@]+)(?::(\d{1,5}))?\/(\S+)$/.exec(u)
  if (!m) return null
  return { user: m[1], host: m[2], port: m[3] ? Number(m[3]) : 22, path: m[4] }
}

// isStorageBox erkennt eine Hetzner Storage Box an ihrem Rechnernamen.
export const isStorageBox = (host) => /\.your-storagebox\.de$/i.test(String(host || ''))

// shq setzt einen Wert für die Shell in einfache Anführungszeichen.
const shq = (s) => "'" + String(s).replace(/'/g, "'\\''") + "'"

// guideCommands baut die Befehle der Anleitung "Wiederherstellen ohne FerrumCloud" für ein
// Repository. dataDir ist das Datenverzeichnis, wie es Borg beim Sichern sah (im Container
// /data); im Archiv steht es ohne den Schrägstrich am Anfang. Die Passphrase kommt nie hinein,
// sie wird beim Ausführen eingegeben.
export function guideCommands(repo, dataDir = '/data') {
  const keyFile = String(repo.name || 'repo').replace(/[^A-Za-z0-9_-]/g, '_') + '-borg-key.txt'
  const inArchive = String(dataDir || '/data').replace(/^\/+/, '').replace(/\/+$/, '') || 'data'
  const env = [`export BORG_REPO=${shq(repo.url)}`]
  if (repo.kind === 'ssh') env.push(`export BORG_RSH='ssh -i ~/.ssh/id_ed25519'`)
  env.push('read -rs BORG_PASSPHRASE && export BORG_PASSPHRASE')
  return {
    install: ['sudo apt install borgbackup', 'sudo pacman -S borg', 'sudo apk add borgbackup openssh-client'].join('\n'),
    env: env.join('\n'),
    list: 'borg list "$BORG_REPO"',
    keyImport: `borg key import "$BORG_REPO" ${keyFile}`,
    extract: ['mkdir -p ~/restore && cd ~/restore', 'borg extract --list "$BORG_REPO::ARCHIVE"'].join('\n'),
    ferrumnix: [
      'docker compose down',
      `cp -a ~/restore/${inArchive}/. /volume1/docker/ferrumcloud/data/`,
      'cd /volume1/docker/ferrumcloud/data',
      'cp backup/self/ferrumnix.db ferrumnix.db',
      'rm -f ferrumnix.db-wal ferrumnix.db-shm',
      'ls -l secret.key',
      'sudo chown -R PUID:PGID .',
      'docker compose up -d',
    ].join('\n'),
  }
}

// addSourcePath fügt einen Pfad als eigene Zeile an die Liste der Quellen an (ohne Dublette).
export function addSourcePath(text, path) {
  const lines = (text || '').split('\n').map((l) => l.trim()).filter(Boolean)
  if (!lines.includes(path)) lines.push(path)
  return lines.join('\n')
}

// defaultExcludes: Zwischenspeicher, Abhängigkeiten, Papierkörbe und Vorschauordner des NAS (wie
// DefaultExcludes im Server). Schreibweise sh: mit ** über beliebig viele Ordner; ein Treffer auf
// einen Ordner schließt alles darin aus.
export const defaultExcludes = [
  'sh:**/.cache',
  'sh:**/Library/Caches',
  'sh:**/node_modules',
  'sh:**/__pycache__',
  'sh:**/.git/objects',
  'sh:**/@eaDir',
  'sh:**/#snapshot',
  'sh:**/#recycle',
  'sh:**/.Trash-*',
  'sh:**/.stfolder',
  'sh:**/Thumbs.db',
  'sh:**/.DS_Store',
  'sh:**/tmp',
]

// mergeExcludes ergänzt die Standard-Ausschlüsse, ohne vorhandene doppelt zu nennen.
export function mergeExcludes(text, extra = defaultExcludes) {
  return extra.reduce((acc, e) => addSourcePath(acc, e), text || '')
}

const numText = (n) => (n ? String(n) : '0')

// repoDefaultsForm: Vorgaben eines Repositorys für neue Pläne als Formular. Ohne Repository
// (neu) die der Installation: täglich 30, Ausschlüsse wie oben, zlib.
export function repoDefaultsForm(repo) {
  const d = repo?.defaults || { prune: { daily: 30 }, excludes: defaultExcludes, compression: 'zlib' }
  const p = d.prune || {}
  return {
    prune: {
      hourly: p.hourly ? String(p.hourly) : '',
      daily: numText(p.daily),
      weekly: numText(p.weekly),
      monthly: numText(p.monthly),
      yearly: numText(p.yearly),
      within: p.within ? String(p.within) : '',
    },
    excludes: (d.excludes || []).join('\n'),
    compression: d.compression || 'zlib',
  }
}

// repoDefaultsBody: Formular zurück in den Körper ("defaults" beim Speichern des Repositorys).
export function repoDefaultsBody(f) {
  const n = (v) => Math.max(0, Math.trunc(Number(v) || 0))
  return {
    prune: {
      hourly: n(f.prune.hourly),
      daily: n(f.prune.daily),
      weekly: n(f.prune.weekly),
      monthly: n(f.prune.monthly),
      yearly: n(f.prune.yearly),
      within: n(f.prune.within),
    },
    excludes: lines(f.excludes),
    compression: f.compression || 'zlib',
  }
}

// applyRepoDefaults übernimmt die Vorgaben eines Repositorys in das Formular eines neuen Plans.
// Ausdünnen nur, wenn das Repository dafür etwas vorgibt.
export function applyRepoDefaults(f, repo) {
  const d = repo?.defaults
  if (!d) return
  const p = d.prune || {}
  if ((p.hourly || 0) + (p.daily || 0) + (p.weekly || 0) + (p.monthly || 0) + (p.yearly || 0) + (p.within || 0) > 0) {
    f.prune = {
      hourly: p.hourly ? String(p.hourly) : '',
      daily: numText(p.daily),
      weekly: numText(p.weekly),
      monthly: numText(p.monthly),
      yearly: numText(p.yearly),
      within: p.within ? String(p.within) : '',
    }
  }
  f.excludes = (d.excludes || []).join('\n')
  if (d.compression) f.compression = d.compression
}

// backupError: übersetzte Meldung samt der kurzen Meldung von Borg, die der Server mitschickt
// (etwa "A repository already exists at ..."), damit man sieht, woran es lag.
export function backupError(err, errorText) {
  const text = errorText(err)
  const detail = err?.data?.message
  return detail && !text.includes(detail) ? `${text} (${detail})` : text
}
