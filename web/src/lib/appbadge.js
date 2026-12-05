// Zahl am Symbol der installierten App (Badging-Schnittstelle): ungelesene Mails im Posteingang
// aller eigenen Postfächer mit Mail-Client, wie "Mail: n ungelesen" in der Statusleiste. Je Konto
// abschaltbar (GET /api/me appBadge, Vorgabe an). Ohne Unterstützung im Browser geschieht still
// nichts; nichts hier wirft.

// appBadgeCount: welche Zahl gilt? 0 heißt keine Zahl (entfernen).
//   enabled: Schalter des Kontos, mailOn: Bereich mail eingeschaltet, mail: nav.mail
//   (null, solange unbekannt oder ohne Modul).
export function appBadgeCount({ enabled, mailOn, mail }) {
  if (!enabled || !mailOn || !mail) return 0
  const n = Number(mail.unseen)
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : 0
}

// appBadgeSupported: kann der Browser eine Zahl am App-Symbol zeigen?
export function appBadgeSupported(nav = typeof navigator === 'undefined' ? null : navigator) {
  return !!nav && typeof nav.setAppBadge === 'function'
}

// applyAppBadge setzt die Zahl (0 entfernt sie). Jedes Mal an den Browser, auch bei gleichem
// Wert: der Service Worker kann sie inzwischen mit einer Push-Nachricht geändert haben.
export function applyAppBadge(n, nav = typeof navigator === 'undefined' ? null : navigator) {
  if (!appBadgeSupported(nav)) return
  try {
    const p = n > 0 ? nav.setAppBadge(n) : typeof nav.clearAppBadge === 'function' ? nav.clearAppBadge() : nav.setAppBadge(0)
    if (p && typeof p.catch === 'function') p.catch(() => {})
  } catch {
    // Ohne Erlaubnis (etwa iOS ohne Mitteilungen) lehnt der Browser ab: still nichts tun.
  }
}

// clearAppBadge entfernt die Zahl (Abmelden), auch wenn sie nur der Service Worker gesetzt hat.
export function clearAppBadge(nav = typeof navigator === 'undefined' ? null : navigator) {
  applyAppBadge(0, nav)
}
