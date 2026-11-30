// Sicht Dokumente: alle Aufrufe an den Server an einer Stelle (Vertrag in docs/dokumente-api.md)
// und kleine Hilfen für die Anzeige. Weicht der Server vom Vertrag ab, wird nur hier angepasst.
import { api } from './api.js'
import { currentLanguage, errorText } from './i18n.js'
import { formatDateTime } from './format.js'

const q = (o) => {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(o)) {
    if (v === undefined || v === null || v === '') continue
    if (Array.isArray(v)) for (const x of v) p.append(k, String(x))
    else p.set(k, String(v))
  }
  const s = p.toString()
  return s ? '?' + s : ''
}

// --- Eingänge ---
export const listInboxes = () => api('GET', '/m/files/docs/inboxes')
export const createInbox = (area, path, name) => api('POST', '/m/files/docs/inboxes', { area, path, name })
export const deleteInbox = (id) => api('DELETE', `/m/files/docs/inboxes/${id}`)

// --- Dokumente ---
// filter: { status, inbox, tag: [ids], correspondent, q, sort, desc, limit, offset }
export const listDocs = (filter = {}) =>
  api('GET', '/m/files/docs' + q({ ...filter, desc: filter.desc ? 1 : undefined }))
export const getDoc = (area, path) => api('GET', '/m/files/docs/item' + q({ area, path }))
// fields: nur die Angaben, die sich ändern sollen (title, correspondentId, date, tagIds)
export const updateDoc = (area, path, fields) => api('POST', '/m/files/docs/item', { area, path, ...fields })
export const fileDoc = (body) => api('POST', '/m/files/docs/file', body)
export const reprocessDoc = (area, path) => api('POST', '/m/files/docs/reprocess', { area, path })
// Zahlen je Schlagwort und Korrespondent für die linke Leiste.
export const docFacets = () => api('GET', '/m/files/docs/facets')
// bulkDocs: action addTags, removeTags (tagIds), setCorrespondent (correspondentId), setDate
// (date), file (useSuggestion oder targetAreaId und targetPath), delete. Antwort {done, errors}.
export const bulkDocs = (ids, action, fields = {}) => api('POST', '/m/files/docs/bulk', { ids, action, ...fields })

// --- Schlagworte und Korrespondenten ---
export const listTags = () => api('GET', '/m/files/docs/tags')
export const createTag = (name, color, isPrivate) => api('POST', '/m/files/docs/tags', { name, color, private: isPrivate })
// fields kann zusätzlich storagePathId enthalten (0: keiner).
export const updateTag = (id, name, color, fields = {}) => api('POST', `/m/files/docs/tags/${id}`, { name, color, ...fields })
export const deleteTag = (id) => api('DELETE', `/m/files/docs/tags/${id}`)

export const listCorrespondents = () => api('GET', '/m/files/docs/correspondents')
export const createCorrespondent = (name) => api('POST', '/m/files/docs/correspondents', { name })
export const updateCorrespondent = (id, name, fields = {}) => api('POST', `/m/files/docs/correspondents/${id}`, { name, ...fields })
export const deleteCorrespondent = (id) => api('DELETE', `/m/files/docs/correspondents/${id}`)

// --- Speicherpfade ---
export const listStoragePaths = () => api('GET', '/m/files/docs/storagepaths')
export const createStoragePath = (body) => api('POST', '/m/files/docs/storagepaths', body)
export const updateStoragePath = (id, body) => api('PUT', `/m/files/docs/storagepaths/${id}`, body)
export const deleteStoragePath = (id) => api('DELETE', `/m/files/docs/storagepaths/${id}`)
// Vorschau des Pfads an einem Beispiel oder einem Dokument; Antwort {path} oder {error}.
export const previewStoragePath = (template, docId = 0) => api('POST', '/m/files/docs/storagepaths/preview', { template, docId })
// Welche Dokumente eine Änderung verschieben würde: {count, examples:[{id, from, to}]}.
export const storagePathAffected = (id, template, areaId) =>
  api('GET', `/m/files/docs/storagepaths/${id}/affected` + q({ template, areaId }))
export const correspondentAffected = (id, fields) => api('GET', `/m/files/docs/correspondents/${id}/affected` + q(fields))
export const tagAffected = (id, fields) => api('GET', `/m/files/docs/tags/${id}/affected` + q(fields))

// --- Regeln ---
export const listRules = () => api('GET', '/m/files/docs/rules')
export const createRule = (rule) => api('POST', '/m/files/docs/rules', rule)
export const saveRule = (rule) => api('PUT', `/m/files/docs/rules/${rule.id}`, rule)
export const deleteRule = (id) => api('DELETE', `/m/files/docs/rules/${id}`)
export const testRule = (rule, area, path) => api('POST', '/m/files/docs/rules/test', { rule, area, path })

// --- Hinweise (Kern) ---
export const listNotifications = (limit = 30) => api('GET', '/notifications' + q({ limit }))
export const markNotificationsRead = (ids) =>
  api('POST', '/notifications/read', ids === 'all' ? { all: true } : { ids })

// emptyRule ist eine neue Regel mit allen Feldern des Vertrags.
export function emptyRule() {
  return {
    name: '',
    shared: false,
    enabled: true,
    position: 0,
    match: 'any',
    contentContains: '',
    filenameContains: '',
    // Art der Bedingung: words (eines der Wörter), phrase (genau so), regex (regulärer Ausdruck).
    contentMode: 'words',
    filenameMode: 'words',
    // Absender aus dem Mailabruf: Adressen oder Domains, mit Komma getrennt.
    senderIs: '',
    correspondentId: 0,
    tagIds: [],
    targetAreaId: 0,
    targetPathTemplate: '',
    titleTemplate: '',
    // Speicherpfad, den die Regel vorschlägt (0: keiner).
    storagePathId: 0,
  }
}

// Vorgaben für Farben neuer Schlagworte, gut unterscheidbar auf hellem und dunklem Grund.
export const tagPalette = ['#f08a1a', '#3b82f6', '#22c55e', '#e5534b', '#a855f7', '#14b8a6', '#eab308', '#ec4899', '#64748b']

// nextTagColor wählt die erste Farbe der Palette, die noch kein Schlagwort trägt.
export function nextTagColor(tags) {
  const used = new Set(tags.map((t) => (t.color || '').toLowerCase()))
  return tagPalette.find((c) => !used.has(c)) ?? tagPalette[tags.length % tagPalette.length]
}

// textOn gibt die besser lesbare Schriftfarbe (schwarz oder weiß) auf einer Hintergrundfarbe.
export function textOn(hex) {
  const m = /^#?([0-9a-f]{6})$/i.exec(hex || '')
  if (!m) return '#ffffff'
  const n = parseInt(m[1], 16)
  const lum = (0.2126 * ((n >> 16) & 255) + 0.7152 * ((n >> 8) & 255) + 0.0722 * (n & 255)) / 255
  return lum > 0.6 ? '#111827' : '#ffffff'
}

// fillTemplate setzt die Platzhalter einer Vorlage ein, wie es der Server beim Vorschlag tut:
// {correspondent} {year} {month} {day} {title} {filename}. Unbekannte Platzhalter bleiben stehen,
// leere Werte fallen weg; doppelte und führende Schrägstriche werden bereinigt.
export function fillTemplate(template, values) {
  const date = /^(\d{4})-(\d{2})-(\d{2})$/.exec(values.date || '')
  const map = {
    correspondent: values.correspondent || '',
    year: date ? date[1] : '',
    month: date ? date[2] : '',
    day: date ? date[3] : '',
    title: values.title || '',
    filename: values.filename || '',
  }
  // Schreibweise von paperless: {{ correspondent }}, {{ created_year }} usw.
  Object.assign(map, {
    created: date ? date[0] : '',
    created_year: map.year,
    created_year_short: map.year.slice(2),
    created_month: map.month,
    created_day: map.day,
    original_name: map.filename,
  })
  const sub = (all, key) => (key in map ? map[key].replace(/\//g, '-') : all)
  const filled = (template || '').replace(/\{\{\s*(\w+)\s*\}\}/g, sub).replace(/\{(\w+)\}/g, sub)
  return filled
    .split('/')
    .map((s) => s.trim())
    .filter(Boolean)
    .join('/')
}

// formatDocDate zeigt ein Dokumentdatum ("YYYY-MM-DD") in der Sprache der Oberfläche.
export function formatDocDate(value, locale = currentLanguage()) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value || '')
  if (!m) return ''
  const d = new Date(Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3])))
  return d.toLocaleDateString(locale, { year: 'numeric', month: '2-digit', day: '2-digit', timeZone: 'UTC' })
}

// docTitle ist der angezeigte Titel: der gesetzte, sonst der Dateiname ohne Endung.
export function docTitle(doc) {
  if (doc.title) return doc.title
  const name = doc.name || ''
  const i = name.lastIndexOf('.')
  return i > 0 ? name.slice(0, i) : name
}

// byId baut aus einer Liste eine Nachschlagetabelle nach id.
export function byId(list) {
  return Object.fromEntries((list || []).map((x) => [x.id, x]))
}

// notificationText baut aus einem Hinweis Überschrift und Satz in der Sprache der Oberfläche.
// Der Server liefert nur Angaben (siehe docs/dokumente-api.md, Präzisierungen): bei "inbox"
// den Namen des Eingangs und die Zahl neuer Dokumente, bei "ocr_failed" den Dateinamen und die
// Meldung des Werkzeugs. Unbekannte Arten erscheinen so, wie sie kommen.
export function notificationText(n, tr) {
  switch (n.kind) {
    case 'inbox': {
      const count = Number(n.body) || 1
      return {
        title: tr('notify.inboxTitle', { name: n.title }),
        body: count === 1 ? tr('notify.inboxOne') : tr('notify.inboxMany', { n: count }),
      }
    }
    case 'ocr_failed':
      return { title: tr('notify.ocrFailedTitle', { name: n.title }), body: n.body }
    case 'mail_failed':
      return {
        title: tr('notify.mailFailedTitle', { name: n.title }),
        body: n.body === 'mail_connect_failed' ? tr('error.mail_connect_failed') : n.body,
      }
    case 'backup_failed':
      return { title: tr('notify.backupFailedTitle', { name: n.title }), body: n.body }
    case 'backup_warning':
      return { title: tr('notify.backupWarningTitle', { name: n.title }), body: n.body }
    case 'watch_release':
      return { title: tr('notify.watchReleaseTitle', { name: n.title }), body: n.body }
    case 'watch_change':
      return { title: tr('notify.watchChangeTitle', { name: n.title }), body: n.body || tr('notify.watchChangeBody') }
    case 'watch_failed':
      return { title: tr('notify.watchFailedTitle', { name: n.title }), body: n.body }
    case 'music_convert_done':
      // title: Zielordner, body: Zahl umgewandelter Titel.
      return { title: tr('notify.convertDoneTitle', { name: n.title }), body: tr('notify.convertDoneBody', { n: Number(n.body) || 0 }) }
    case 'music_convert_failed': {
      // title: Zielordner, body: "fertig|fehlgeschlagen".
      const [done, failed] = String(n.body || '').split('|')
      return { title: tr('notify.convertFailedTitle', { name: n.title }), body: tr('notify.convertFailedBody', { done: Number(done) || 0, failed: Number(failed) || 0 }) }
    }
    case 'docs_refiled': {
      // title: Zahl verschobener Dokumente, body: Zahl derer, die nicht gingen.
      const failed = Number(n.body) || 0
      return { title: tr('notify.refiledTitle', { n: Number(n.title) || 0 }), body: failed ? tr('notify.refiledFailed', { n: failed }) : '' }
    }
    case 'lyrion_mirror': {
      // title: Name des Lyrion-Servers, body: "kopiert|entfernt|fehlgeschlagen|Zustand[|Fehler]".
      const [copied, removed, failed, phase, code] = String(n.body || '').split('|')
      if (phase === 'failed') return { title: tr('notify.lyrionMirrorFailed', { name: n.title }), body: code ? errorText({ code }) : '' }
      const body = tr('lyrion.mirrorResult', { copied: Number(copied) || 0, removed: Number(removed) || 0, failed: Number(failed) || 0 })
      if (phase === 'cancelled') return { title: tr('notify.lyrionMirrorCancelled', { name: n.title }), body }
      return { title: tr('notify.lyrionMirrorTitle', { name: n.title }), body }
    }
    case 'diag_hang':
      return { title: tr('notify.diagHangTitle'), body: n.body }
    case 'calendar_reminder': {
      // body: Beginn als RFC 3339 oder, ganztägig, als JJJJ-MM-TT.
      const allDay = /^\d{4}-\d{2}-\d{2}$/.test(n.body || '')
      const when = allDay ? new Date(n.body + 'T00:00:00').toLocaleDateString(currentLanguage()) : formatDateTime(n.body)
      return {
        title: n.title,
        body: when ? (allDay ? tr('notify.calendarAllDay', { date: when }) : tr('notify.calendarStarts', { time: when })) : '',
      }
    }
    case 'calendar_birthday': {
      // body: Art|Datum|Alter (Alter 0: unbekannt).
      const [kind, , age] = String(n.body || '').split('|')
      const years = Number(age) || 0
      return {
        title: tr(kind === 'anniversary' ? 'notify.calendarAnniversaryTitle' : 'notify.calendarBirthdayTitle', { name: n.title }),
        body: years ? tr('calendar.turns', { n: years }) : '',
      }
    }
    case 'recovery_code_used':
      return { title: tr('notify.recoveryUsedTitle'), body: tr('notify.recoveryUsedBody', { n: Number(n.body) || 0 }) }
    default:
      return { title: n.title, body: n.body }
  }
}
