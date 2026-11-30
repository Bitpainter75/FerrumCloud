// Regeln des Players für Fehler und verfrühtes Ende eines Titels, ohne Audio-Elemente (testbar).
//
// Grundsatz: zum nächsten Titel geht es nur, wenn der Titel wirklich zu Ende ist oder sich gar
// nicht laden lässt. Bricht die Verbindung mitten im Lied ab (Netz weg, Handy wechselt das WLAN,
// Server startet neu, Umwandlung abgebrochen), lädt der Player denselben Titel an derselben
// Stelle neu, statt still zum nächsten zu springen.

// MAX_RETRIES: so oft wird ein Titel nach einem Abbruch neu geladen, danach hält der Player an.
export const MAX_RETRIES = 3

// RETRY_RESET_SECONDS: läuft der Titel nach einem Neuladen so lange weiter, beginnt die Zählung neu.
export const RETRY_RESET_SECONDS = 60

// retryDelay: Wartezeit vor dem n-ten Neuladen (1, 2, 4 Sekunden).
export function retryDelay(attempt) {
  return 1000 * 2 ** Math.max(0, Math.min(attempt, 4))
}

// endedEarly: meldet das Element "ended", obwohl laut Tags noch ein gutes Stück fehlt? Bei
// Direktdateien kennt der Browser die Länge aus der Datei; endet er an seiner eigenen Dauer, gilt
// das als echtes Ende (die Tags können bei MP3 ohne Kopf danebenliegen). Live umgewandelte Ströme
// haben keine Länge, ein abgerissener Strom sieht für den Browser wie ein Ende aus; dort zählt
// nur die Dauer aus den Tags.
export function endedEarly({ position, elementDuration, trackDuration, live = false }) {
  const tag = Number(trackDuration) || 0
  const pos = Number(position) || 0
  if (tag <= 0) return false
  const missing = tag - pos
  if (missing <= Math.max(5, tag * 0.03)) return false
  if (live) return true
  const el = Number(elementDuration)
  if (!Number.isFinite(el) || el <= 0) return true
  return el - pos > 2
}

// onEndedAction: was nach "ended" geschieht. 'end' heißt echtes Ende (nächster Titel bzw.
// Wiederholen), 'retry' heißt an der Stelle neu laden. Endet ein Titel nach dem Neuladen wieder an
// derselben Stelle, ist das sein wirkliches Ende.
export function onEndedAction({ position, elementDuration, trackDuration, live, attempts = 0, lastStop = null }) {
  if (!endedEarly({ position, elementDuration, trackDuration, live })) return 'end'
  if (lastStop != null && Math.abs((Number(position) || 0) - lastStop) < 3) return 'end'
  if (attempts >= MAX_RETRIES) return 'end'
  return 'retry'
}

// onErrorAction: was nach einem Fehler des laufenden Elements geschieht.
// code: MediaError.code (1 abgebrochen, 2 Netz, 3 Dekodieren, 4 Quelle nicht unterstützt).
// played: der Titel hat seit dem Start schon gespielt.
// 'ignore': kein echter Fehler; 'retry': an der Stelle neu laden; 'skip': Titel lässt sich gar nicht
// abspielen (fehlende oder kaputte Datei), weiter zum nächsten; 'stop': anhalten mit Fehlermeldung.
export function onErrorAction({ code, played = false, attempts = 0 }) {
  if (code === 1) return 'ignore'
  if (attempts < MAX_RETRIES && (played || code === 2)) return 'retry'
  // Netzfehler gleich zu Beginn: nicht weiterspringen, sonst liefe bei fehlendem Netz die ganze
  // Warteschlange durch.
  if (!played && code !== 2) return 'skip'
  return 'stop'
}
