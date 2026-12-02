// Tabelleneditor: bindet die fertige Oberfläche von IronCalc (React, WebAssembly) in eine Seite
// ein. Nur über die öffentliche Schnittstelle der Pakete, ohne eigene Änderungen daran; diese
// Datei ist die einzige Stelle, die React und IronCalc kennt. Geladen erst, wenn eine Tabelle
// geöffnet wird (eigener Teil im Bau).

import { createElement, createRef } from 'react'
import { flushSync } from 'react-dom'
import { createRoot } from 'react-dom/client'
import { init, IronCalc, Model } from '@ironcalc/workbook'
import '@ironcalc/workbook/style.css'

let ready = null

// mountSheet zeigt eine Tabelle (internes Format) in host. Rückgabe: Steuerung mit bytes()
// (aktueller Stand im internen Format), changed() (gab es seit dem letzten Aufruf Änderungen),
// setEditable(), destroy().
export async function mountSheet(host, { bytes, editable, locale, language, theme }) {
  ready ??= init()
  await ready
  const model = Model.fromBytes(bytes, language.split('-')[0])
  model.setLocale(locale)
  // Einstellen der Sprache gilt nicht als Änderung der Datei.
  model.flushSendQueue()

  const root = createRoot(host)
  const ref = createRef()
  const themeVariables = theme
  let canEdit = editable
  const render = () =>
    root.render(createElement(IronCalc, { ref, model, rootContainer: host, themeVariables, canEdit }))
  // Sofort zeichnen, damit die Steuerung (ref) für die Sprache bereitsteht.
  flushSync(render)
  ref.current?.setLanguage(language)
  model.flushSendQueue()

  return {
    bytes: () => model.toBytes(),
    // Jede Änderung (Eingabe, Format, Rückgängig) legt Einträge in die Sendeschlange; leer ist
    // sie ein einzelnes Byte.
    changed: () => model.flushSendQueue().length > 1,
    setEditable(v) {
      canEdit = v
      render()
    },
    destroy() {
      root.unmount()
      model.free()
    },
  }
}
