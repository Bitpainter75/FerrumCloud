import { describe, it, expect } from 'vitest'
import { EditorState, EditorSelection } from '@codemirror/state'
import { wrapSpec, linkSpec, linkApplyEnd } from './mdedit.js'

const stateWith = (doc, from, to = from) => EditorState.create({ doc, selection: EditorSelection.single(from, to) })

// Der neue Zustand muss sich weiter bearbeiten lassen; mit einem einfachen Objekt als Auswahl
// scheiterte schon die nächste Änderung ("this.ranges[i].eq is not a function").
function typeAfter(state, text) {
  return state.update({ changes: { from: state.selection.main.head, insert: text }, selection: { anchor: state.selection.main.head + text.length } }).state
}

describe('wrapSpec', () => {
  it('wraps the selection and keeps it on the text', () => {
    const s = stateWith('ab cd', 3, 5).update(wrapSpec(stateWith('ab cd', 3, 5), '**')).state
    expect(s.doc.toString()).toBe('ab **cd**')
    expect([s.selection.main.from, s.selection.main.to]).toEqual([5, 7])
    expect(typeAfter(s, 'x').doc.toString()).toBe('ab **cdx**')
  })

  it('inserts an empty pair at the cursor', () => {
    const s0 = stateWith('ab', 2)
    const s = s0.update(wrapSpec(s0, '`')).state
    expect(s.doc.toString()).toBe('ab``')
    expect(s.selection.main.head).toBe(3)
    expect(typeAfter(s, 'x').doc.toString()).toBe('ab`x`')
  })
})

describe('linkSpec', () => {
  it('puts the cursor between the brackets without selection', () => {
    const s0 = stateWith('Text ', 5)
    const s = s0.update(linkSpec(s0)).state
    expect(s.doc.toString()).toBe('Text [](https://)')
    expect(s.selection.main.empty).toBe(true)
    expect(s.selection.main.head).toBe(6)
    expect(typeAfter(s, 'abc').doc.toString()).toBe('Text [abc](https://)')
  })

  it('selects the address placeholder when text was selected', () => {
    const s0 = stateWith('mehr Infos', 5, 10)
    const s = s0.update(linkSpec(s0)).state
    expect(s.doc.toString()).toBe('mehr [Infos](https://)')
    expect(s.sliceDoc(s.selection.main.from, s.selection.main.to)).toBe('https://')
    const typed = s.update(s.replaceSelection('seite.md')).state
    expect(typed.doc.toString()).toBe('mehr [Infos](seite.md)')
  })
})

describe('linkApplyEnd', () => {
  it('takes an existing target after the link text', () => {
    expect(linkApplyEnd('text', '](https://) weiter')).toEqual({ length: 11, rest: '' })
    expect(linkApplyEnd('text', 'c](x.md)')).toEqual({ length: 8, rest: 'c' })
    expect(linkApplyEnd('text', ' und mehr')).toEqual({ length: 0, rest: '' })
  })

  it('takes the rest of the target up to the closing parenthesis', () => {
    expect(linkApplyEnd('target', 'tps://) x')).toEqual({ length: 6, rest: '' })
    expect(linkApplyEnd('target', ')')).toEqual({ length: 0, rest: '' })
  })
})
