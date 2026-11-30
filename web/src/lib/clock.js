// Uhr der Übersicht: Kalenderwoche nach ISO 8601, Liste der Zeitzonen und Anzeige einer zweiten
// Zeitzone. Reine Funktionen, die Kachel selbst steht in views/overview/ClockTile.svelte.

// isoWeek liefert Kalenderwoche und das Jahr, zu dem sie gehört (ISO 8601: Woche beginnt am
// Montag, Woche 1 enthält den ersten Donnerstag des Jahres). Gerechnet mit dem Kalendertag in
// der Ortszeit des Date-Objekts, ohne Uhrzeit, damit Sommerzeit nichts verschiebt.
export function isoWeek(date) {
  const d = new Date(Date.UTC(date.getFullYear(), date.getMonth(), date.getDate()))
  const day = d.getUTCDay() || 7
  // Auf den Donnerstag derselben Woche: dessen Jahr ist das Jahr der Woche.
  d.setUTCDate(d.getUTCDate() + 4 - day)
  const year = d.getUTCFullYear()
  const jan1 = Date.UTC(year, 0, 1)
  const week = Math.floor((d.getTime() - jan1) / 86400000 / 7) + 1
  return { week, year }
}

// Kleine Auswahl, falls der Browser Intl.supportedValuesOf nicht kennt.
const fallbackZones = [
  'UTC',
  'Europe/Berlin',
  'Europe/London',
  'Europe/Lisbon',
  'Europe/Athens',
  'Europe/Moscow',
  'America/New_York',
  'America/Chicago',
  'America/Denver',
  'America/Los_Angeles',
  'America/Sao_Paulo',
  'Asia/Dubai',
  'Asia/Kolkata',
  'Asia/Bangkok',
  'Asia/Shanghai',
  'Asia/Tokyo',
  'Australia/Sydney',
  'Pacific/Auckland',
]

// timeZones: alle IANA-Namen, die der Browser kennt, sonst die kleine Auswahl.
export function timeZones(intl = globalThis.Intl) {
  try {
    const list = intl?.supportedValuesOf?.('timeZone')
    if (Array.isArray(list) && list.length) return list.includes('UTC') ? list : ['UTC', ...list]
  } catch {
    // Älterer Browser: Auswahl unten.
  }
  return fallbackZones
}

// zoneCity macht aus "America/New_York" den Anzeigenamen "New York".
export function zoneCity(zone) {
  const s = String(zone || '')
  const last = s.slice(s.lastIndexOf('/') + 1)
  return last.replace(/_/g, ' ')
}

// zoneOffsetMinutes: Abstand der Zone zur Ortszeit des Browsers in Minuten zum Zeitpunkt date
// (positiv heißt: dort ist es später). null, wenn die Zone unbekannt ist.
export function zoneOffsetMinutes(zone, date = new Date()) {
  try {
    const parts = new Intl.DateTimeFormat('en-US', {
      timeZone: zone,
      hourCycle: 'h23',
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    }).formatToParts(date)
    const get = (type) => Number(parts.find((p) => p.type === type)?.value)
    const there = Date.UTC(get('year'), get('month') - 1, get('day'), get('hour'), get('minute'))
    const here = Date.UTC(date.getFullYear(), date.getMonth(), date.getDate(), date.getHours(), date.getMinutes())
    return Math.round((there - here) / 60000)
  } catch {
    return null
  }
}

// offsetText schreibt einen Abstand wie "+6 h", "-5:30 h" oder "" bei gleicher Zeit.
export function offsetText(minutes) {
  if (!minutes) return ''
  const sign = minutes > 0 ? '+' : '-'
  const abs = Math.abs(minutes)
  const h = Math.floor(abs / 60)
  const m = abs % 60
  return `${sign}${h}${m ? ':' + String(m).padStart(2, '0') : ''} h`
}

// validZone prüft einen IANA-Namen mit dem Browser.
export function validZone(zone) {
  if (!zone) return false
  try {
    new Intl.DateTimeFormat('en', { timeZone: zone })
    return true
  } catch {
    return false
  }
}
