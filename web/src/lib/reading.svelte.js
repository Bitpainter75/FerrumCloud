// Lesebreite für Markdown im Betrachter und in der Vorschau des Editors, drei Stufen. Je Browser
// gemerkt; ein reaktiver Zustand, damit Betrachter und Editor sofort dieselbe Breite zeigen.
import { loadPref, savePref } from './theme.js'

export const readingWidths = [
  { id: 'narrow', px: 680 },
  { id: 'normal', px: 860 },
  { id: 'wide', px: 1240 },
]

function normalize(id) {
  return readingWidths.some((w) => w.id === id) ? id : 'normal'
}

export const reading = $state({ width: normalize(loadPref('mdWidth', 'normal')) })

export function setReadingWidth(id) {
  reading.width = normalize(id)
  savePref('mdWidth', reading.width)
}

// readingPx gibt die Breite in Pixeln zur Stufe.
export function readingPx(id) {
  return (readingWidths.find((w) => w.id === normalize(id)) ?? readingWidths[1]).px
}
