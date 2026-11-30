// Was gerade gezogen wird. Während des Ziehens gibt der Browser die Daten im dataTransfer aus
// Schutzgründen nicht heraus (nur ihre Typen); deshalb merkt sich die Seite die gezogenen
// Einträge hier, damit jedes Ablageziel schon beim Darüberziehen weiß, ob es passt.
import { DRAG_TYPE } from '../../lib/files.js'

let current = null

export function startDrag(e, drag) {
  current = drag
  e.dataTransfer.effectAllowed = 'copyMove'
  e.dataTransfer.setData(DRAG_TYPE, JSON.stringify(drag))
}

export function currentDrag(e) {
  // Nur echtes Ziehen innerhalb der Ablage zählt, nicht Dateien aus dem System.
  if (!current || !e.dataTransfer?.types?.includes(DRAG_TYPE)) return null
  return current
}

export function endDrag() {
  current = null
}

// Feiner Zeiger (Maus): nur dann lässt sich ziehen. Auf dem Handy ist langes Drücken schon das
// Kontextmenü.
export function finePointer() {
  return typeof matchMedia !== 'undefined' && matchMedia('(pointer: fine)').matches
}
