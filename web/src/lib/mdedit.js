// Bearbeitungsschritte des Markdown-Editors als reine Funktionen über den Zustand von
// CodeMirror (ohne Ansicht), damit sie sich ohne Browser prüfen lassen. cm.js wendet sie an.
import { EditorSelection } from '@codemirror/state'

// wrapSpec umschließt jede Auswahl mit before und after (ohne Auswahl ein leeres Paar am
// Cursor); die Auswahl bleibt auf dem umschlossenen Text. Die neue Auswahl muss ein echter
// SelectionRange sein: ein einfaches Objekt { anchor, head } zerstört den Zustand des Editors
// (danach scheitert jede Aktualisierung, der Cursor bleibt stehen).
export function wrapSpec(state, before, after = before) {
  return state.changeByRange((range) => {
    const text = state.sliceDoc(range.from, range.to)
    const start = range.from + before.length
    return {
      changes: { from: range.from, to: range.to, insert: before + text + after },
      range: EditorSelection.range(start, start + text.length),
    }
  })
}

// Platzhalter für die Adresse eines neuen Links.
export const linkPlaceholder = 'https://'

// linkSpec setzt einen Link: ohne Auswahl "[](https://)" mit dem Cursor zwischen den eckigen
// Klammern (zuerst der Text); mit Auswahl wird sie zum Linktext, und der Platzhalter der Adresse
// ist ausgewählt, damit Tippen ihn ersetzt.
export function linkSpec(state) {
  return state.changeByRange((range) => {
    const text = state.sliceDoc(range.from, range.to)
    const insert = `[${text}](${linkPlaceholder})`
    if (!text) return { changes: { from: range.from, insert }, range: EditorSelection.cursor(range.from + 1) }
    const start = range.from + text.length + 3
    return {
      changes: { from: range.from, to: range.to, insert },
      range: EditorSelection.range(start, start + linkPlaceholder.length),
    }
  })
}

// linkApplyEnd sagt, bis wohin ein Linkvorschlag ersetzen soll. after ist der Rest der Zeile
// hinter dem Cursor. Im Linktext ("[ab|c](https://)") gehören der restliche Text und ein schon
// vorhandenes Ziel dazu, sonst entstünde "[ab](seite.md)c](https://)"; im Ziel der Rest bis zur
// schließenden Klammer. Ergebnis: { length } Zeichen hinter dem Cursor werden mit ersetzt,
// rest ist der Teil des Linktexts hinter dem Cursor.
export function linkApplyEnd(kind, after) {
  if (kind === 'text') {
    const m = /^([^\[\]\n]*)\]\([^()\s]*\)/.exec(after)
    return m ? { length: m[0].length, rest: m[1] } : { length: 0, rest: '' }
  }
  return { length: /^[^()\s]*/.exec(after)[0].length, rest: '' }
}
