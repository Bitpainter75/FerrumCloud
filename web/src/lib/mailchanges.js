// Neue Mails sofort: der Server hält je Postfach eine IDLE-Verbindung auf den Posteingang und
// zählt Änderungen mit. Die Oberfläche fragt GET /m/mail/changes?since=<stand> alle paar
// Sekunden (ohne IMAP, also billig) und lädt nur nach, wenn sich etwas geändert hat. Für
// Postfächer ohne IDLE bleibt es beim Abfragen jede Minute. Hier nur reine Hilfen.

// Abstand der Abfrage bei sichtbarer Seite.
export const CHANGES_POLL_MS = 12_000

export function changesPath(since) {
  const v = Math.floor(Number(since) || 0)
  return v > 0 ? `/m/mail/changes?since=${v}` : '/m/mail/changes'
}

// readChanges wertet eine Antwort aus. prev ist der bisherige Stand (0: noch keiner). changed
// sind die Nummern der geänderten Postfächer; reload sagt, ob überhaupt nachgeladen werden muss.
// Die erste Antwort legt nur den Stand fest.
export function readChanges(prev, resp) {
  const version = Number(resp?.version) || 0
  const idle = {}
  for (const [id, on] of Object.entries(resp?.idle || {})) idle[Number(id)] = !!on
  const changed = Array.isArray(resp?.changed) ? resp.changed.map(Number) : []
  if (!prev) return { version, idle, changed: [], reset: false, reload: false }
  const reset = !!resp?.reset || version < prev
  return { version, idle, changed, reset, reload: reset || changed.length > 0 }
}

// idleFor sagt, ob Änderungen eines Postfachs sofort gemeldet werden.
export function idleFor(idle, account) {
  return !!idle?.[Number(account)]
}

// needsPolling: fehlt IDLE für eines der Postfächer, fragt die Oberfläche weiter jede Minute.
export function needsPolling(idle, accounts) {
  return (accounts || []).some((id) => !idleFor(idle, id))
}

// affects: betrifft eine Meldung das gerade offene Postfach?
export function affects(detail, account) {
  if (!detail) return false
  if (detail.reset) return true
  return (detail.changed || []).map(Number).includes(Number(account))
}
