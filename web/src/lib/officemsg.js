// Nachrichten zwischen der Office-Seite in der Ebene und der App (gleiche Herkunft).
// Die Office-Seite sendet close (Editor geschlossen), saved (gespeichert, Listen neu laden) und
// stay (Schließen über die Zurück-Taste abgelehnt, etwa wegen ungespeicherter Änderungen);
// die App sendet requestClose (Zurück-Taste).

export const officeMsgTypes = ['fnx-office-close', 'fnx-office-saved', 'fnx-office-stay', 'fnx-office-request-close']

// officeMsg prüft eine Nachricht: gleiche Herkunft, bekannte Art, sonst null.
export function officeMsg(e, origin) {
  if (!e || e.origin !== origin) return null
  const d = e.data
  if (!d || typeof d !== 'object' || !officeMsgTypes.includes(d.type)) return null
  return d.type
}

// embeddedOffice: läuft diese Seite als Ebene in der App (Rahmen gleicher Herkunft)?
export function embeddedOffice(win = typeof window === 'undefined' ? null : window) {
  if (!win || win.parent === win) return false
  try {
    return win.parent.location.origin === win.location.origin
  } catch {
    return false
  }
}
