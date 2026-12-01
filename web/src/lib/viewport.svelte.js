// Breite des Fensters als reaktiver Zustand. wide: ab 1100 px stehen die Leiste über dem Inhalt
// (Neu, Ort, Werkzeuge) und die Kopfleiste in einer Reihe (siehe views/HeaderSlot.svelte).
export const WIDE_QUERY = '(min-width: 1100px)'

export const viewport = $state({ wide: false })

if (typeof matchMedia !== 'undefined') {
  const mq = matchMedia(WIDE_QUERY)
  viewport.wide = mq.matches
  mq.addEventListener?.('change', (e) => (viewport.wide = e.matches))
}
