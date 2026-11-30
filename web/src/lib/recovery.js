// Wiederherstellungscodes für den zweiten Faktor: Erkennen der Eingabe, Hinweise und die
// Textdatei zum Aufbewahren. Das Alphabet entspricht dem Server (internal/auth/secondfactor.go):
// ohne 0, 1, i, l und o, damit sich nichts verwechseln lässt.

export const recoveryAlphabet = 'abcdefghjkmnpqrstuvwxyz23456789'
export const recoveryLength = 10
// Ab so wenigen offenen Codes schlägt die Oberfläche neue vor.
export const lowRecovery = 3

// normalizeRecoveryCode bringt eine Eingabe in die Form des Servers (klein, ohne Bindestriche und
// Leerraum); null, wenn sie nicht wie ein Wiederherstellungscode aussieht.
export function normalizeRecoveryCode(input) {
  const s = String(input ?? '').toLowerCase().replace(/[-\s]/g, '')
  if (s.length !== recoveryLength) return null
  for (const ch of s) if (!recoveryAlphabet.includes(ch)) return null
  return s
}

// isRecoveryCode: ein Code aus der App hat sechs Ziffern und passt nie.
export const isRecoveryCode = (input) => normalizeRecoveryCode(input) !== null

// formatRecoveryCode zeigt einen Code als xxxxx-xxxxx.
export function formatRecoveryCode(input) {
  const s = normalizeRecoveryCode(input)
  return s ? s.slice(0, 5) + '-' + s.slice(5) : String(input ?? '')
}

// recoveryHint sagt, ob die Oberfläche auf Wiederherstellungscodes hinweisen soll: "none" (noch
// nie erzeugt, etwa bei Konten aus der Zeit davor), "empty" (alle verbraucht), "low" (weniger als
// lowRecovery offen) oder null.
export function recoveryHint(me) {
  if (!me?.totpEnabled) return null
  const left = Number(me.recoveryLeft) || 0
  const total = Number(me.recoveryTotal) || 0
  if (total === 0) return 'none'
  if (left === 0) return 'empty'
  if (left < lowRecovery) return 'low'
  return null
}

// recoveryFileText baut den Inhalt der Textdatei zum Aufbewahren.
export function recoveryFileText(codes, { username = '', instance = 'FerrumCloud', date = new Date(), heading = '', note = '' } = {}) {
  const day = date.toISOString().slice(0, 10)
  const lines = [heading || 'Recovery codes', `${instance}${username ? ' / ' + username : ''} / ${day}`, '']
  for (const c of codes) lines.push(formatRecoveryCode(c))
  if (note) lines.push('', note)
  return lines.join('\n') + '\n'
}

// recoveryFileName: Name der Textdatei, ohne Zeichen, die Dateisysteme stören.
export function recoveryFileName(username = '', date = new Date()) {
  const safe = String(username).replace(/[^A-Za-z0-9._-]/g, '_')
  return `ferrumcloud-recovery-codes${safe ? '-' + safe : ''}-${date.toISOString().slice(0, 10)}.txt`
}
