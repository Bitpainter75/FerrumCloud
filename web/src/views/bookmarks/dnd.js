// Ziehen und Ablegen in den Lesezeichen: Lesezeichen und Ordner auf Ordner im Baum (oder auf
// "Ohne Ordner"). Wie in der Ablage merkt sich die Seite das Gezogene hier, weil der Browser die
// Daten erst beim Ablegen herausgibt. Eigener Typ, damit sich Ablage und Lesezeichen nicht
// in die Quere kommen. Nur mit der Maus; auf dem Handy ist langes Drücken das Kontextmenü.
export const DRAG_TYPE = 'application/x-ferrumnix-bookmarks'

let current = null

// drag: { bookmarks: [id, ...] } oder { folder: id }
export function startDrag(e, drag) {
  current = drag
  e.dataTransfer.effectAllowed = 'move'
  e.dataTransfer.setData(DRAG_TYPE, JSON.stringify(drag))
}

export function currentDrag(e) {
  if (!current || !e.dataTransfer?.types?.includes(DRAG_TYPE)) return null
  return current
}

export function endDrag() {
  current = null
}
