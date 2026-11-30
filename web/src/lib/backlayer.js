// Ebenen, die die Zurück-Taste des Handys bzw. Browsers schließen soll (offene Mail, Schreibfenster).
// Beim Öffnen legt die Ebene einen Verlaufseintrag mit derselben Adresse an; im Zustand des
// Eintrags steht die Kette der offenen Ebenen (fnxLayers). Ein popstate, nach dem die eigene
// Kennung nicht mehr in der Kette steht, schließt die Ebene. Schließt die Seite die Ebene selbst
// (eigener Zurück-Knopf, Senden), geht close() im Verlauf zurück, wenn der Eintrag von ihr stammt,
// damit kein Eintrag liegen bleibt. Der Router sieht dieselbe Adresse und ändert nichts.

let seq = 0

// layersOf liefert die Kette der offenen Ebenen aus einem Verlaufszustand.
export function layersOf(state) {
  return state && Array.isArray(state.fnxLayers) ? state.fnxLayers : []
}

// narrowScreen: die Handyansicht (wie die Regeln mit max-width: 900px).
export function narrowScreen() {
  return typeof matchMedia !== 'undefined' && matchMedia('(max-width: 900px)').matches
}

// createBackLayer: onback wird gerufen, wenn die Zurück-Taste die Ebene schließt.
export function createBackLayer(onback, win = typeof window === 'undefined' ? null : window) {
  const key = 'l' + ++seq + '-' + Math.random().toString(36).slice(2, 8)
  let active = false

  function onpop(e) {
    if (!active || layersOf(e.state).includes(key)) return
    active = false
    win.removeEventListener('popstate', onpop)
    onback?.()
  }

  return {
    get active() {
      return active
    },
    // open legt den Eintrag an; ist die Ebene schon offen (nächste Mail), bleibt es bei einem.
    open() {
      if (active || !win) return
      const st = win.history.state && typeof win.history.state === 'object' ? win.history.state : {}
      win.history.pushState({ ...st, fnxLayers: [...layersOf(st), key] }, '', win.location.href)
      active = true
      win.addEventListener('popstate', onpop)
    },
    // close schließt ohne Rückruf und nimmt den eigenen Eintrag (samt Ebenen darüber) zurück.
    close() {
      if (!active) return
      active = false
      win.removeEventListener('popstate', onpop)
      const chain = layersOf(win.history.state)
      const i = chain.indexOf(key)
      if (i >= 0) win.history.go(i - chain.length)
    },
    // dispose vergisst die Ebene, ohne den Verlauf anzufassen (Seite wird verlassen).
    dispose() {
      if (!active) return
      active = false
      win.removeEventListener('popstate', onpop)
    },
  }
}
