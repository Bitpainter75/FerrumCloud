// Pfeiltasten in Listen und Rastern (Ablage, Sicht Dokumente). Reine Hilfen ohne Oberfläche:
// welcher Eintrag nach einer Taste dran ist, gerechnet über die Lage der Einträge auf dem
// Bildschirm, damit dieselbe Regel für Tabellen, Listen und Kachelraster jeder Breite gilt.

export const navKeys = ['ArrowDown', 'ArrowUp', 'ArrowLeft', 'ArrowRight', 'Home', 'End', 'PageDown', 'PageUp']

// Tasten, die nur wirken, wenn die Liste schon einen gewählten oder fokussierten Eintrag hat;
// sonst rollen sie die Seite wie gewohnt.
export const jumpKeys = ['Home', 'End', 'PageDown', 'PageUp']

// navStep: Index des nächsten Eintrags. rects sind die Rechtecke der Einträge in Reihenfolge
// ({left, top, right, bottom, width}), i der aktuelle (-1: keiner). Links und Rechts gehen zum
// vorigen bzw. nächsten, Hoch und Runter zum Eintrag in der Zeile darüber bzw. darunter, der der
// Mitte am nächsten liegt; gibt es keine solche Zeile, bleibt es beim aktuellen. Bild ab und Bild
// auf gehen um eine Seite: zur entferntesten Zeile, die höchstens page Punkte (Höhe des sichtbaren
// Bereichs) weiter liegt, mindestens aber eine Zeile; also um so viele Zeilen bzw. Reihen eines
// Rasters, wie zu sehen sind, und am Ende der Liste zur letzten Zeile. Ohne page wie Hoch und Runter.
export function navStep(rects, i, key, page = 0) {
  const n = rects.length
  if (!n) return -1
  const last = n - 1
  if (i < 0 || i > last) return key === 'ArrowUp' || key === 'ArrowLeft' || key === 'End' || key === 'PageUp' ? last : 0
  if (key === 'Home') return 0
  if (key === 'End') return last
  if (key === 'ArrowLeft') return Math.max(0, i - 1)
  if (key === 'ArrowRight') return Math.min(last, i + 1)
  const dir = key === 'ArrowDown' || key === 'PageDown' ? 1 : -1
  const paging = (key === 'PageDown' || key === 'PageUp') && page > 0
  const r = rects[i]
  const cx = r.left + r.width / 2
  let best = i
  let bestRow = Infinity
  let bestDx = Infinity
  rects.forEach((o, k) => {
    if (k === i) return
    const dy = dir > 0 ? o.top - (r.bottom - 2) : r.top + 2 - o.bottom
    if (dy < 0) return
    // Seite: Abstand der Oberkanten höchstens page; die nächste Zeile zählt immer.
    let row = dir > 0 ? o.top : -o.bottom
    if (paging) {
      const dist = Math.abs(o.top - r.top)
      const far = dist <= page + 2
      // Innerhalb der Seite gewinnt die entfernteste Zeile (kleinster Rang), außerhalb die nächste.
      row = far ? -1e9 - dist : dir > 0 ? o.top : -o.bottom
      if (!far && bestRow < -1e8) return
    }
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

// viewHeight: Höhe des sichtbaren Teils des Rollbereichs, in dem el liegt (für Bild auf und ab).
// Ohne eigenen Rollbereich das Fenster ohne den Abstand zu Kopfleiste, Player und Statusleiste
// (scroll-padding, theme.css).
export function viewHeight(el) {
  if (!el || typeof window === 'undefined') return 0
  for (let p = el.parentElement; p && p !== document.body && p !== document.documentElement; p = p.parentElement) {
    const oy = getComputedStyle(p).overflowY
    if ((oy === 'auto' || oy === 'scroll') && p.scrollHeight > p.clientHeight) {
      const pr = p.getBoundingClientRect()
      return Math.max(0, Math.min(pr.top + p.clientHeight, window.innerHeight) - Math.max(pr.top, 0))
    }
  }
  const cs = getComputedStyle(document.documentElement)
  const pad = (parseFloat(cs.scrollPaddingTop) || 0) + (parseFloat(cs.scrollPaddingBottom) || 0)
  return Math.max(0, window.innerHeight - pad)
}

// navIndex: navStep über die Elemente einer Liste, mit der Seitenhöhe aus ihrem Rollbereich.
export function navIndex(els, i, key) {
  if (!els.length) return -1
  const page = key === 'PageDown' || key === 'PageUp' ? viewHeight(els[Math.max(0, Math.min(i, els.length - 1))]) : 0
  return navStep(els.map((x) => x.getBoundingClientRect()), i, key, page)
}

// rangeKeys: alle Schlüssel zwischen a und b einschließlich (Reihenfolge wie keys).
export function rangeKeys(keys, a, b) {
  const i = keys.indexOf(a)
  const j = keys.indexOf(b)
  if (i < 0 || j < 0) return [b]
  return keys.slice(Math.min(i, j), Math.max(i, j) + 1)
}

// revealItem rollt den mit den Pfeiltasten angesteuerten Eintrag ganz in Sicht. Am ersten Eintrag
// rollen alle umgebenden Rollbereiche (auch die Seite) ganz nach oben, damit Leisten und Filter
// über der Liste wieder zu sehen sind; am letzten ganz nach unten. Das gilt für die ganze erste bzw.
// letzte Reihe eines Rasters. Sonst genügt "nearest": die Seite hält über scroll-padding (theme.css)
// Abstand zu Kopfleiste, Player und Statusleiste. els: alle Einträge der Liste, index: der neue.
export function revealItem(els, index) {
  const el = els[index]
  if (!el) return
  const r = el.getBoundingClientRect()
  const firstRow = Math.abs(r.top - els[0].getBoundingClientRect().top) < 4
  const lastRow = Math.abs(r.top - els[els.length - 1].getBoundingClientRect().top) < 4
  if (firstRow || lastRow) {
    const top = firstRow
    for (let p = el.parentElement; p; p = p.parentElement) {
      const oy = getComputedStyle(p).overflowY
      if ((oy === 'auto' || oy === 'scroll') && p.scrollHeight > p.clientHeight) p.scrollTop = top ? 0 : p.scrollHeight
    }
    const root = document.scrollingElement || document.documentElement
    if (top) root.scrollTop = 0
    else root.scrollTop = root.scrollHeight
    // Ein Eintrag in einem Rollbereich mit Kopf oder Fuß (Tabellenkopf, Tastenleiste) bleibt so
    // trotzdem sichtbar.
    el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    return
  }
  el.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}
