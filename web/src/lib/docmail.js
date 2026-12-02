// Dokumente per Mail senden: die Sicht Dokumente öffnet den Mail-Client mit
// /mail?attachDocs=1,2,3, der Mail-Client legt ein neues Schreibfenster an und hängt die
// Dokumente über /uploads/docs an (Zugriffsregel der Sicht Dokumente, kein Ordnerrecht nötig).
import { listAccounts, mailPath } from './mailclient.js'
import { hasSection } from './navstate.svelte.js'

// Höchstens so viele Dokumente auf einmal (der Server begrenzt Anhänge ohnehin auf 50).
export const maxMailDocs = 50

// mailDocsPath ist die Adresse, die den Mail-Client mit diesen Dokumenten öffnet.
export function mailDocsPath(ids) {
  const list = normalizeIds(ids)
  return list.length ? `${mailPath}?attachDocs=${list.join(',')}` : mailPath
}

// parseAttachDocs liest die Nummern aus der Abfrage des Mail-Clients; ohne gültige leer.
export function parseAttachDocs(query) {
  const raw = new URLSearchParams(query || '').get('attachDocs') || ''
  return normalizeIds(raw.split(','))
}

// normalizeIds: nur positive ganze Zahlen, ohne Doppelte, in der gegebenen Reihenfolge.
export function normalizeIds(ids) {
  const out = []
  for (const x of ids || []) {
    const n = Number(String(x).trim())
    if (Number.isInteger(n) && n > 0 && !out.includes(n)) out.push(n)
    if (out.length >= maxMailDocs) break
  }
  return out
}

// sendAccount wählt das Postfach für ein neues Schreibfenster: das aktuelle, wenn es senden
// kann, sonst das erste mit SMTP; 0, wenn keines senden kann.
export function sendAccount(accounts, current) {
  const list = accounts || []
  const cur = list.find((a) => a.id === current)
  if (cur?.canSend) return cur.id
  return list.find((a) => a.canSend)?.id || 0
}

// canSendMail sagt, ob das Konto ein Postfach mit SMTP hat (einmal je Seite gefragt; ohne
// Mail-Modul oder bei Fehlern nein).
let sendCheck = null
export function canSendMail() {
  // Ohne Mail-Client (Bereiche je Konto) gibt es kein Schreibfenster.
  if (!hasSection('mail')) return Promise.resolve(false)
  if (!sendCheck) {
    sendCheck = listAccounts()
      .then((list) => Array.isArray(list) && list.some((a) => a.canSend))
      .catch(() => false)
  }
  return sendCheck
}
