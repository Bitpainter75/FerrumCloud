// Kopfleiste: Seiten (oder Teile davon) legen dort Snippets ab. Zwei Plätze:
// - actions: die Aktionen zur Auswahl (SelectionBar), setHeaderActions.
// - bar: die Leiste über dem Inhalt (Neu, Ort, Werkzeuge), die am Rechner ab 1100 px in die
//   Kopfleiste wandert (views/HeaderSlot.svelte), setHeaderBar.
// Je Platz und Besitzer: wer zuletzt setzt, wird gezeigt; leeren darf nur, wer gerade gezeigt wird.
// dragging: gerade wird innerhalb der App gezogen (nicht Dateien aus dem System); dann zeigt die
// Kopfleiste statt der Auswahl wieder die Leiste, damit die Brotkrumen als Ablageziel dienen.
import { untrack } from 'svelte'

export const headerbar = $state({ owner: null, snippet: null, barOwner: null, bar: null, dragging: false })

export function setHeaderActions(owner, snippet) {
  untrack(() => {
    if (snippet) {
      headerbar.owner = owner
      headerbar.snippet = snippet
    } else if (headerbar.owner === owner) {
      headerbar.owner = null
      headerbar.snippet = null
    }
  })
}

export function setHeaderBar(owner, snippet) {
  untrack(() => {
    if (snippet) {
      headerbar.barOwner = owner
      headerbar.bar = snippet
    } else if (headerbar.barOwner === owner) {
      headerbar.barOwner = null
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
