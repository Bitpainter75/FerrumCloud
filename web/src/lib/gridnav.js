// Pfeiltasten in Listen und Rastern (Ablage, Sicht Dokumente). Reine Hilfen ohne Oberfläche:
// welcher Eintrag nach einer Taste dran ist, gerechnet über die Lage der Einträge auf dem
// Bildschirm, damit dieselbe Regel für Tabellen, Listen und Kachelraster jeder Breite gilt.

export const navKeys = ['ArrowDown', 'ArrowUp', 'ArrowLeft', 'ArrowRight', 'Home', 'End']

// navStep: Index des nächsten Eintrags. rects sind die Rechtecke der Einträge in Reihenfolge
// ({left, top, right, bottom, width}), i der aktuelle (-1: keiner). Links und Rechts gehen zum
// vorigen bzw. nächsten, Hoch und Runter zum Eintrag in der Zeile darüber bzw. darunter, der der
// Mitte am nächsten liegt; gibt es keine solche Zeile, bleibt es beim aktuellen.
export function navStep(rects, i, key) {
  const n = rects.length
  if (!n) return -1
  const last = n - 1
  if (i < 0 || i > last) return key === 'ArrowUp' || key === 'ArrowLeft' || key === 'End' ? last : 0
  if (key === 'Home') return 0
  if (key === 'End') return last
  if (key === 'ArrowLeft') return Math.max(0, i - 1)
  if (key === 'ArrowRight') return Math.min(last, i + 1)
  const dir = key === 'ArrowDown' ? 1 : -1
  const r = rects[i]
  const cx = r.left + r.width / 2
  let best = i
  let bestRow = Infinity
  let bestDx = Infinity
  rects.forEach((o, k) => {
    if (k === i) return
    const dy = dir > 0 ? o.top - (r.bottom - 2) : r.top + 2 - o.bottom
    if (dy < 0) return
    const row = dir > 0 ? o.top : -o.bottom
    const dx = Math.abs(o.left + o.width / 2 - cx)
    if (row < bestRow - 2) {
      bestRow = row
      best = k
      bestDx = dx
    } else if (Math.abs(row - bestRow) <= 2 && dx < bestDx) {
      best = k
      bestDx = dx
    }
  })
  return best
}

// rangeKeys: alle Schlüssel zwischen a und b einschließlich (Reihenfolge wie keys).
export function rangeKeys(keys, a, b) {
  const i = keys.indexOf(a)
  const j = keys.indexOf(b)
  if (i < 0 || j < 0) return [b]
  return keys.slice(Math.min(i, j), Math.max(i, j) + 1)
}
