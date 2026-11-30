// Ein kleiner Router über die History-API. Der Server liefert für jeden Pfad ohne Datei
// index.html aus, die Adressen sind also auch nach einem Neuladen gültig.
// Die Zerlegung der Pfade steht in routes.js, damit sie ohne Svelte testbar ist.
import { parseRoute } from './routes.js'

let current = $state(parseRoute(typeof location === 'undefined' ? '/' : location.pathname + location.search))

export const route = {
  get current() {
    return current
  },
}

export function navigate(path) {
  if (location.pathname + location.search !== path) history.pushState(null, '', path)
  current = parseRoute(path)
}

if (typeof window !== 'undefined') {
  window.addEventListener('popstate', () => {
    current = parseRoute(location.pathname + location.search)
  })
}
