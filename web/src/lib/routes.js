// parseRoute zerlegt einen Pfad in die Ansicht und ihre Angaben:
//   "/"           ergibt { view: 'home' }
//   "/overview"   ergibt { view: 'overview' } (Übersicht)
//   "/books"      ergibt { view: 'books' } (Bibliothek der E-Books)
//   "/music"      ergibt { view: 'music', query } (Musik; die Abfrage wählt Album, Künstler, Liste)
//   "/contacts"   ergibt { view: 'contacts' } (Kontakte)
//   "/mail"       ergibt { view: 'mail' } (Mail-Client)
//   "/calendar"   ergibt { view: 'calendar', query } (Kalender; die Abfrage wählt Tag und Termin)
//   "/m/<id>/..." ergibt { view: 'module', id, rest }
//   "/wiki/<n>/<pfad>" ergibt { view: 'wiki', id: n, page: pfad } (Wiki-Ansicht)
//   "/m/areas"    ergibt die Seite Bereiche der Ablage wie "/m/files/areas" (alte Adresse aus den
//                 Einstellungen; legacyPath nennt die neue)
//   alles andere  ergibt { view: 'notfound' }
// Eine Abfrage ("?inbox=3") hängt unverändert am Ende von rest, damit das Modul sie selbst
// auswerten kann.
export function parseRoute(pathname) {
  const [path, query] = (pathname || '/').split('?')
  const parts = path.split('/').filter(Boolean)
  if (parts.length === 0) return { view: 'home' }
  if (parts.length === 1 && parts[0] === 'overview') return { view: 'overview' }
  if (parts.length === 1 && parts[0] === 'books') return { view: 'books', query: query || '' }
  if (parts.length === 1 && parts[0] === 'music') return { view: 'music', query: query || '' }
  if (parts.length === 1 && parts[0] === 'contacts') return { view: 'contacts' }
  if (parts.length === 1 && parts[0] === 'mail') return { view: 'mail', query: query || '' }
  if (parts.length === 1 && parts[0] === 'calendar') return { view: 'calendar', query: query || '' }
  if (parts[0] === 'wiki' && /^[1-9][0-9]{0,15}$/.test(parts[1] || '')) {
    let page = ''
    try {
      page = parts.slice(2).map(decodeURIComponent).join('/')
    } catch {
      page = ''
    }
    return { view: 'wiki', id: Number(parts[1]), page }
  }
  if (parts[0] === 'm' && parts[1] === 'areas' && parts.length === 2) return { view: 'module', id: 'files', rest: 'areas' }
  if (parts[0] === 'm' && parts.length >= 2 && /^[a-z][a-z0-9-]{0,31}$/.test(parts[1])) {
    return { view: 'module', id: parts[1], rest: parts.slice(2).join('/') + (query ? '?' + query : '') }
  }
  return { view: 'notfound' }
}

// legacyPath nennt zu einer alten Adresse die heutige (sonst ''), damit die Adresszeile sie zeigt.
export function legacyPath(pathname) {
  const path = (pathname || '').split('?')[0].replace(/\/+$/, '')
  return path === '/m/areas' ? '/m/files/areas' : ''
}

export function modulePath(id) {
  return `/m/${id}`
}
