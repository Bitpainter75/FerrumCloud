// Welche Überschrift im Inhaltsverzeichnis gerade aktiv ist. Bestimmt nach Position, nicht nach
// der Reihenfolge von Meldungen: aktiv ist die letzte Überschrift, deren Oberkante schon über der
// Lesekante (offset Pixel unter dem oberen Rand) liegt. Nach einem Klick im Verzeichnis bleibt
// die angeklickte Überschrift aktiv, bis das Scrollen zur Ruhe kommt; sonst würde beim sanften
// Springen jede durchlaufene Überschrift kurz aktiv, und am Seitenende, wo eine Überschrift nicht
// ganz nach oben kommt, bliebe am Ende die vorige markiert.

// activeFor wählt aus den Abständen der Überschriften zum oberen Rand (in Dokumentreihenfolge)
// die aktive: die letzte mit Abstand höchstens offset; liegt keine darüber, die erste.
export function activeFor(tops, offset) {
  let current = tops.length ? 0 : -1
  for (let i = 0; i < tops.length; i++) {
    if (tops[i] <= offset) current = i
    else break
  }
  return current
}

// createScrollSpy beobachtet das Scrollen von root (ein Element; null heißt das Fenster).
// headings() liefert die Überschriften-Elemente in Dokumentreihenfolge, onchange bekommt die id.
export function createScrollSpy(root, headings, onchange, offset = 80) {
  let locked = false
  let timer
  const target = root || window

  function compute() {
    const list = headings()
    if (!list.length) return
    const base = root ? root.getBoundingClientRect().top : 0
    const i = activeFor(list.map((h) => h.getBoundingClientRect().top - base), offset)
    if (i >= 0) onchange(list[i].id)
  }

  function release(ms) {
    clearTimeout(timer)
    timer = setTimeout(() => (locked = false), ms)
  }

  function onscroll() {
    // Während eines Sprungs nach einem Klick: erst 150 ms nach der letzten Bewegung freigeben.
    if (locked) release(150)
    else compute()
  }

  target.addEventListener('scroll', onscroll, { passive: true })
  compute()

  return {
    // lock markiert die angeklickte Überschrift sofort und hält sie, bis das Scrollen endet. Kommt
    // gar keine Bewegung (Ziel schon im Bild), gibt eine Sekunde später frei.
    lock(id) {
      locked = true
      onchange(id)
      release(1000)
    },
    compute,
    destroy() {
      clearTimeout(timer)
      target.removeEventListener('scroll', onscroll)
    },
  }
}
