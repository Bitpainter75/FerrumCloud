// Gemeinsames Suchfeld ganz oben in der Bereichsleiste (und auf dem Handy in der Kopfleiste).
// Die Ablage führt die Suche aus: sie beobachtet seq und übernimmt query. Von anderen Seiten aus
// führt Enter in die Ablage, die dann mit dem Suchwort startet.
export const globalSearch = $state({ query: '', seq: 0 })

// submitSearch setzt das Suchwort und stößt die Suche an.
export function submitSearch(q) {
  globalSearch.query = q
  globalSearch.seq++
}

// setSearchText übernimmt ein Suchwort, das die Ablage selbst gesetzt hat (etwa beim Leeren),
// ohne eine neue Suche anzustoßen.
export function setSearchText(q) {
  globalSearch.query = q
}

// focusSearch setzt den Fokus in das sichtbare Suchfeld (Taste "/").
export function focusSearch() {
  if (typeof document === 'undefined') return
  for (const el of document.querySelectorAll('input[data-global-search]')) {
    if (el.offsetParent !== null) {
      el.focus()
      el.select?.()
      return
    }
  }
}
