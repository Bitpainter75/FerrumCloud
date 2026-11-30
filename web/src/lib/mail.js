// Postfächer für den Mailabruf: Aufrufe und kleine Hilfen für den Dialog. Das Kennwort wird nur
// beim Anlegen oder Ändern gesendet und kommt nie zurück.
import { api } from './api.js'

export function listMailboxes() {
  return api('GET', '/m/files/mail')
}

export function createMailbox(body) {
  return api('POST', '/m/files/mail', body)
}

export function updateMailbox(id, body) {
  return api('PUT', `/m/files/mail/${id}`, body)
}

export function deleteMailbox(id) {
  return api('DELETE', `/m/files/mail/${id}`)
}

// testSmtp meldet sich am SMTP-Server eines gespeicherten Postfachs an (Mail-Client).
export function testSmtp(id) {
  return api('POST', `/m/mail/accounts/${id}/smtp-test`)
}

export function testMailbox(body) {
  return api('POST', '/m/files/mail/test', body)
}

export function fetchMailbox(id) {
  return api('POST', `/m/files/mail/${id}/fetch`)
}

// defaultPort ist der übliche Port je Verschlüsselung.
export function defaultPort(tls) {
  return tls === 'starttls' ? 143 : 993
}

// emptyMailbox ist das Formular für ein neues Postfach mit den Vorgaben des Servers.
export function emptyMailbox() {
  return {
    name: '',
    host: '',
    port: 993,
    tls: 'tls',
    username: '',
    password: '',
    folder: 'Consume',
    after: 'move',
    moveFolder: 'Consume/Erledigt',
    inboxId: 0,
    loadRemoteImages: true,
    enabled: true,
    // Mail-Client: im Client zeigen; SMTP ist für das Schreiben (Etappe 2) vorbereitet, leeres
    // Kennwort heißt: das des IMAP-Zugangs.
    clientEnabled: true,
    address: '',
    smtpHost: '',
    smtpPort: 587,
    smtpTls: 'starttls',
    smtpUsername: '',
    smtpPassword: '',
    // Schreiben: Anzeigename im Absender und Signatur (Text, wahlweise HTML).
    displayName: '',
    signatureText: '',
    signatureHtml: '',
  }
}

// defaultSmtpPort ist der übliche Port je Verschlüsselung beim Senden.
export function defaultSmtpPort(tls) {
  return tls === 'starttls' ? 587 : 465
}

// formFrom macht aus einem Postfach des Servers ein Formular (ohne Kennwort).
export function formFrom(mb) {
  const f = emptyMailbox()
  for (const k of Object.keys(f)) if (k !== 'password' && k !== 'smtpPassword' && mb[k] !== undefined) f[k] = mb[k]
  if (!f.smtpTls) f.smtpTls = 'tls'
  // Ohne gespeicherten Port (0 heißt: üblicher Port) den üblichen zeigen statt 0.
  if (!f.smtpPort) f.smtpPort = defaultSmtpPort(f.smtpTls)
  return f
}

// formErrors prüft das Formular vor dem Senden; Rückgabe sind Schlüssel der fehlerhaften
// Felder. newOne: beim Anlegen ist das Kennwort Pflicht.
export function formErrors(f, newOne) {
  const bad = []
  const host = String(f.host || '').trim()
  if (!host || /[\s/\\@]/.test(host)) bad.push('host')
  const port = Number(f.port)
  if (!Number.isInteger(port) || port < 1 || port > 65535) bad.push('port')
  if (!String(f.username || '').trim()) bad.push('username')
  if (newOne && !f.password) bad.push('password')
  // Abruf-Ordner und Ziel danach braucht nur der automatische Abruf in den Eingang; ein Postfach
  // nur für den Mail-Client kommt ohne aus (der Server setzt dann Vorgaben).
  if (f.enabled) {
    if (!String(f.folder || '').trim()) bad.push('folder')
    if (f.after === 'move' && (!String(f.moveFolder || '').trim() || f.moveFolder.trim() === String(f.folder || '').trim())) bad.push('moveFolder')
  }
  const addr = String(f.address || '').trim()
  if (addr && (!addr.includes('@') || /[\s<>]/.test(addr))) bad.push('address')
  const smtp = String(f.smtpHost || '').trim()
  if (smtp) {
    if (/[\s/\\@]/.test(smtp)) bad.push('smtpHost')
    const sp = Number(f.smtpPort || 0)
    if (!Number.isInteger(sp) || sp < 0 || sp > 65535) bad.push('smtpPort')
  }
  return bad
}

// mailErrorText übersetzt bekannte Fehlercodes des Servers (etwa den einheitlichen
// Verbindungsfehler für andere als Administratoren); andere Meldungen bleiben, wie sie sind.
export function mailErrorText(msg, tr) {
  if (msg === 'mail_connect_failed') return tr('error.mail_connect_failed')
  return msg || ''
}

// mailState fasst den Zustand eines Postfachs für die Liste zusammen: "off", "error", "ok"
// oder "new" (noch nie abgerufen).
export function mailState(mb) {
  if (!mb.enabled) return 'off'
  if (mb.lastError) return 'error'
  if (mb.lastOk) return 'ok'
  return 'new'
}
