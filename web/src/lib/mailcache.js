// Speicher der zuletzt geöffneten Mails im Arbeitsspeicher des Browsers: wer zwischen schon
// gesehenen Mails wechselt, sieht sie sofort. Nie in localStorage oder Cache Storage (Inhalte von
// Mails sind privat); der Offline-Speicher für Mail bleibt davon getrennt. Geleert beim Abmelden
// und beim Wechsel des Kontos.
//
// Schlüssel: Postfach, Ordner, UID; dazu die UIDVALIDITY des Ordners beim Holen. Ändert sie sich,
// gelten die Einträge des Ordners nicht mehr. Markierungen (gelesen, markiert, beantwortet) kommen
// immer aus der Liste, nie aus dem Speicher (withListFlags).

export const MAIL_CACHE_ENTRIES = 50
export const MAIL_CACHE_BYTES = 50 * 1024 * 1024

const keyOf = (account, folder, uid) => `${account}\n${folder}\n${uid}`
const folderPrefix = (account, folder) => `${account}\n${folder}\n`

// messageBytes schätzt den Speicherbedarf einer Mail (Zeichen in JavaScript je zwei Byte).
export function messageBytes(msg) {
  if (!msg) return 0
  let n = (msg.html?.length || 0) + (msg.text?.length || 0) + (msg.subject?.length || 0)
  for (const a of msg.attachments || []) n += (a.name?.length || 0) + 64
  return n * 2 + 1024
}

// createMailCache: LRU über die Einfügereihenfolge einer Map (zuletzt gelesene hinten).
export function createMailCache({ maxEntries = MAIL_CACHE_ENTRIES, maxBytes = MAIL_CACHE_BYTES } = {}) {
  const map = new Map()
  let bytes = 0
  let owner = ''

  function remove(k) {
    const e = map.get(k)
    if (!e) return
    bytes -= e.bytes
    map.delete(k)
  }

  return {
    // get liefert die Mail oder null. validity 0 heißt unbekannt (etwa Suche über alle Ordner).
    get(account, folder, uid, validity = 0) {
      const k = keyOf(account, folder, uid)
      const e = map.get(k)
      if (!e) return null
      if (validity && e.validity && validity !== e.validity) {
        remove(k)
        return null
      }
      map.delete(k)
      map.set(k, e)
      return e.msg
    },
    put(account, folder, uid, validity, msg) {
      if (!msg || msg.tooLarge) return
      const size = messageBytes(msg)
      if (size > maxBytes / 4) return
      const k = keyOf(account, folder, uid)
      remove(k)
      map.set(k, { msg, validity: validity || 0, bytes: size })
      bytes += size
      while (map.size > maxEntries || bytes > maxBytes) remove(map.keys().next().value)
    },
    // has: liegt die Mail im Speicher (ohne die Reihenfolge zu ändern)?
    has(account, folder, uid, validity = 0) {
      const e = map.get(keyOf(account, folder, uid))
      return !!e && !(validity && e.validity && validity !== e.validity)
    },
    drop(account, folder, uid) {
      remove(keyOf(account, folder, uid))
    },
    // dropFolder: alle Mails eines Ordners (geleert, gelöscht, umbenannt).
    dropFolder(account, folder) {
      const p = folderPrefix(account, folder)
      for (const k of [...map.keys()]) if (k.startsWith(p)) remove(k)
    },
    // noteValidity: die Liste meldet die UIDVALIDITY des Ordners; abweichende Einträge fallen weg.
    noteValidity(account, folder, validity) {
      if (!validity) return
      const p = folderPrefix(account, folder)
      for (const [k, e] of [...map]) if (k.startsWith(p) && e.validity && e.validity !== validity) remove(k)
    },
    clear() {
      map.clear()
      bytes = 0
    },
    // setUser: ein anderes Konto sieht nichts vom vorigen.
    setUser(id) {
      const next = String(id || '')
      if (next !== owner) {
        map.clear()
        bytes = 0
      }
      owner = next
    },
    get size() {
      return map.size
    },
    get bytes() {
      return bytes
    },
  }
}

// withListFlags: Markierungen aus dem Eintrag der Liste über die gespeicherte Mail legen.
export function withListFlags(msg, item) {
  if (!item) return msg
  const out = { ...msg }
  for (const f of ['seen', 'flagged', 'answered']) if (typeof item[f] === 'boolean') out[f] = item[f]
  return out
}

// Neue Mails vorab: nach einer Meldung über IDLE und nach dem ersten Laden des Posteingangs holt
// die Oberfläche die neuesten ungelesenen Mails (ohne markSeen) in den Speicher, weil man sie
// vermutlich als erstes ansieht. Nur bei sichtbarer Seite, nicht offline, nicht mit Datensparen.
// Große Mails kosten beim Vorausladen nur ihren Text (der Server holt Anhänge erst beim Öffnen
// oder Herunterladen); die Grenze schließt nur sehr große aus.
export const NEW_PREFETCH_MAX = 5
export const NEW_PREFETCH_MAX_SIZE = 50 * 1024 * 1024

// prefetchAllowed: darf jetzt vorab geladen werden?
export function prefetchAllowed({ offline = false, saveData = false, visible = true } = {}) {
  return !offline && !saveData && visible
}

// pickNewToPrefetch wählt aus einer Liste (Einträge mit uid, seen, date, size und wahlweise
// account, folder, validity) die neuesten ungelesenen, die noch nicht im Speicher liegen und
// nicht zu groß sind. defaults ergänzt account, folder und validity für Einträge ohne sie.
export function pickNewToPrefetch(items, cache, { account = 0, folder = 'INBOX', validity = 0, limit = NEW_PREFETCH_MAX, maxSize = NEW_PREFETCH_MAX_SIZE } = {}) {
  const out = []
  const sorted = [...(items || [])].sort((a, b) => (b.date || 0) - (a.date || 0) || (b.uid || 0) - (a.uid || 0))
  for (const it of sorted) {
    if (out.length >= limit) break
    if (!it || it.seen || !it.uid) continue
    if (maxSize && it.size > maxSize) continue
    const e = { account: it.account || account, folder: it.folder || folder, uid: it.uid, validity: it.uidValidity || validity }
    if (!e.account || cache.has(e.account, e.folder, e.uid, e.validity)) continue
    out.push(e)
  }
  return out
}

// prefetchMessages holt die gewählten Mails nacheinander (fetchOne(entry, signal) liefert die
// Mail) und legt sie ab; keep(entry) sagt zuletzt, ob sie noch gilt. Fehler übergeht es, ein
// Abbruch oder ein belegter Server (429, 503) beendet es. Liefert die Zahl der abgelegten Mails.
export async function prefetchMessages(list, cache, { fetchOne, signal, keep = () => true }) {
  let n = 0
  for (const e of list) {
    if (signal?.aborted) break
    if (cache.has(e.account, e.folder, e.uid, e.validity)) continue
    try {
      const m = await fetchOne(e, signal)
      if (signal?.aborted) break
      if (m && keep(e)) {
        cache.put(e.account, e.folder, e.uid, e.validity, m)
        n++
      }
    } catch (err) {
      if (signal?.aborted) break
      // Vorausladen ist nur ein Angebot. Meldet der Server belegt (429, er hat schon gewartet),
      // nicht gleich die nächste anfragen: sonst kamen mehrere Ablehnungen in einem Schub.
      if (err?.status === 429 || err?.status === 503) break
    }
  }
  return n
}

// Der eine Speicher der App.
export const mailCache = createMailCache()
