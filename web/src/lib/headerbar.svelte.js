// Kopfleiste: Seiten (oder Teile davon) legen dort Snippets ab. Zwei Plätze:
// - actions: die Aktionen zur Auswahl (SelectionBar), setHeaderActions.
// - bar: die Leiste über dem Inhalt (Neu, Ort, Werkzeuge), die am Rechner ab 1100 px in die
//   Kopfleiste wandert (views/HeaderSlot.svelte), setHeaderBar.
// Je Platz und Besitzer: wer zuletzt setzt, wird gezeigt; leeren darf nur, wer gerade gezeigt wird.
// dragging: gerade wird innerhalb der App gezogen (nicht Dateien aus dem System); dann zeigt die
// Kopfleiste statt der Auswahl wieder die Leiste, damit die Brotkrumen als Ablageziel dienen.
import { untrack } from 'svelte'

export const headerbar = $state({ snippet: null, bar: null, dragging: false })

// Die Besitzer stehen bewusst außerhalb des Zustands: $state macht aus einem gewöhnlichen Objekt
// (HeaderSlot nimmt {} als Besitzer) einen Proxy, und der Vergleich mit dem ursprünglichen Objekt
// schlug dann immer fehl. Die Leiste wurde so nie geleert und blieb nach dem Wechsel etwa von der
// Ablage zur Übersicht in deren Kopfleiste stehen.
let actionsOwner = null
let barOwner = null

export function setHeaderActions(owner, snippet) {
  untrack(() => {
    if (snippet) {
      actionsOwner = owner
      headerbar.snippet = snippet
    } else if (actionsOwner === owner) {
      actionsOwner = null
      headerbar.snippet = null
    }
  })
}

export function setHeaderBar(owner, snippet) {
  untrack(() => {
    if (snippet) {
      barOwner = owner
      headerbar.bar = snippet
    } else if (barOwner === owner) {
      barOwner = null
      headerbar.bar = null
    }
  })
}

// topbarContent sagt, was die Kopfleiste im Werkzeugteil zeigt: "selection" (Auswahl, volle
// Breite), "bar" (Leiste der Seite) oder "toolbar" (eigene Werkzeuge der Seite wie in der
// Übersicht). Beim Ziehen innerhalb der App geht die Leiste der Auswahl vor.
export function topbarContent({ selection = false, bar = false, dragging = false } = {}) {
  if (selection && !(dragging && bar)) return 'selection'
  if (bar) return 'bar'
  return 'toolbar'
}
