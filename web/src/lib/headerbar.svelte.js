// Aktionen in der Kopfleiste: eine Seite (oder ein Teil davon) legt dort einen Snippet ab,
// etwa die Aktionen zur Auswahl. Der Rahmen (AppFrame) zeigt ihn im Werkzeugteil der Kopfleiste.
// Je Besitzer: wer zuletzt setzt, wird gezeigt; leeren darf nur, wer gerade gezeigt wird.
import { untrack } from 'svelte'

export const headerbar = $state({ owner: null, snippet: null })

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
