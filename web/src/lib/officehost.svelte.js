// Office-Editor als Ebene in der App: die Seite /office/edit läuft in einem Rahmen über der App,
// damit die App (und mit ihr der Player) weiterläuft. Ohne angemeldete Ebene (etwa in der
// Office-Seite selbst) öffnet openOffice wie bisher die Seite.

export const officeLayer = $state({ src: '' })

let hosted = false

// registerOfficeHost meldet die Ebene an (OfficeOverlay beim Einhängen); die Rückgabe meldet ab.
export function registerOfficeHost() {
  hosted = true
  return () => {
    hosted = false
    officeLayer.src = ''
  }
}

// showOffice öffnet die Adresse in der Ebene; false, wenn keine Ebene angemeldet ist.
export function showOffice(src) {
  if (!hosted) return false
  officeLayer.src = src
  return true
}
