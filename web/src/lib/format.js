// Formatierung von Werten für die Anzeige. Datumsangaben folgen der gewählten Sprache der
// Oberfläche, nicht nur der des Browsers.
import { currentLanguage } from './i18n.js'

// formatDateTime zeigt einen Zeitpunkt aus der API (ISO 8601) in der Sprache des Browsers.
// Ein leerer oder unlesbarer Wert ergibt einen leeren Text.
export function formatDateTime(value, locale = currentLanguage()) {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleString(locale, { dateStyle: 'short', timeStyle: 'short' })
}

// formatBytes zeigt eine Größe in Byte mit passender Einheit (1024er-Stufen).
export function formatBytes(n) {
  if (!Number.isFinite(n) || n < 0) return ''
  const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']
  let i = 0
  while (n >= 1024 && i < units.length - 1) {
    n /= 1024
    i++
  }
  return `${i === 0 ? n : n.toFixed(1)} ${units[i]}`
}
