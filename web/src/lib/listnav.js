// Pfeiltasten für Listen und Kachelraster als Svelte-Aktion: use:listnav={{ ... }} am Behälter,
// die Einträge tragen data-nav. Gleiche Regel wie in Ablage und Sicht Dokumente (lib/gridnav.js):
// Hoch und Runter gehen zur Zeile darüber bzw. darunter, Links und Rechts (nur im Raster) zum
// vorigen bzw. nächsten Eintrag, Bild auf und Bild ab um eine Seite (so viele Zeilen bzw. Reihen,
// wie zu sehen sind), Pos1 und Ende an den Anfang bzw. das Ende. Der Zieleintrag bekommt
// den Fokus und wird sichtbar gerollt; danach wird er wie mit einem Klick gewählt (activate, Vorgabe)
// oder nur fokussiert. Enter öffnet über open, sonst wie ein Klick, wenn der Eintrag kein Knopf ist.
// Umschalt mit Pfeil, Bild, Pos1 oder Ende wählt über range einen Bereich, wo die Liste Mehrfachauswahl kennt.
//
// Optionen: grid (Links und Rechts), activate (true: Klick, false: nur Fokus, Funktion (el, e)),
// open (el, e) für Enter, range (anker, el, els) für Umschalt, current () => Element (der gewählte
// Eintrag, wenn keiner den Fokus hat; sonst gilt ein Eintrag mit .on, .sel, .picked, .active,
// aria-selected oder aria-current), disabled.

import { jumpKeys, navIndex, navKeys, revealItem } from './gridnav.js'

const SELECTED = '.on, .sel, .picked, .active, .current, [aria-selected="true"], [aria-current="true"], [aria-current="page"]'

// Ist das Element ein Eingabefeld, in dem Pfeiltasten dem Text gehören?
export function isEditable(el) {
  if (!el) return false
  const tag = el.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true
  return !!el.isContentEditable
}

// navKeyOf: die Taste, auf die die Liste reagiert, sonst null. Links und Rechts nur im Raster,
// mit Alt nie, Bild auf und ab nur ohne Strg (Strg+Bild wechselt den Reiter des Browsers).
export function navKeyOf(e, grid) {
  if (!e || e.altKey) return null
  if (!navKeys.includes(e.key)) return null
  if ((e.key === 'PageUp' || e.key === 'PageDown') && (e.ctrlKey || e.metaKey)) return null
  if (!grid && (e.key === 'ArrowLeft' || e.key === 'ArrowRight')) return null
  return e.key
}

// pickContainer: welcher Behälter reagiert. Der mit dem Fokus, sonst der zuletzt benutzte, sonst
// der erste sichtbare (containers in der Reihenfolge der Seite). contains(c, el) und visible(c) kommen von außen, damit es testbar bleibt.
export function pickContainer(containers, focused, last, contains, visible) {
  const live = containers.filter((c) => visible(c))
  if (focused) {
    const hit = live.filter((c) => contains(c, focused))
    // Verschachtelte Behälter: der innerste gewinnt.
    if (hit.length) return hit.find((c) => !hit.some((o) => o !== c && contains(c, o))) || hit[0]
  }
  if (last && live.includes(last)) return last
  return live[0] || null
}

// startIndex: Lage, von der aus gerechnet wird. Fokus zählt vor der Auswahl: bei schnellem
// Drücken ist die Auswahl (oft nach einem Laden) noch nicht nachgezogen.
export function startIndex(focusedIdx, currentIdx) {
  return focusedIdx >= 0 ? focusedIdx : currentIdx
}

const containers = []
let last = null
let listening = false

function visible(c) {
  if (!c.isConnected) return false
  const r = c.getBoundingClientRect()
  return r.width > 0 && r.height > 0
}

function itemsOf(c) {
  return [...c.querySelectorAll('[data-nav]')].filter((el) => {
    // Einträge eines inneren Behälters gehören diesem.
    const owner = el.parentElement?.closest('[data-listnav]')
    if (owner && owner !== c) return false
    const r = el.getBoundingClientRect()
    return r.width > 0 || r.height > 0
  })
}

// Offene Menüs nehmen alle Tasten; bei offenen Dialogen nur Listen im obersten (etwa die
// Warteschlange in der Volldarstellung des Players).
function blocked(node) {
  if (document.querySelector('[role="menu"]')) return true
  const dlgs = document.querySelectorAll('[role="dialog"]')
  return dlgs.length > 0 && !dlgs[dlgs.length - 1].contains(node)
}

function onKey(e) {
  if (e.defaultPrevented) return
  const focused = document.activeElement
  if (isEditable(e.target) || isEditable(focused)) return
  if (document.querySelector('[role="menu"]')) return
  const order = containers.map((x) => x.node).filter((n) => !blocked(n)).sort((a, b) => (a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1))
  const node = pickContainer(order, focused && focused !== document.body ? focused : null, last, (c, el) => c.contains(el), visible)
  if (!node) return
  const st = containers.find((x) => x.node === node)
  const o = st.opts || {}
  if (o.disabled) return
  const els = itemsOf(node)
  if (!els.length) return
  const fEl = focused?.closest?.('[data-nav]')
  const fi = fEl ? els.indexOf(fEl) : -1

  if (e.key === 'Enter' && !e.altKey && fi >= 0 && !e.ctrlKey && !e.metaKey && !e.shiftKey) {
    // Knöpfe und Links lösen Enter selbst aus; innere Knöpfe eines Eintrags ebenso.
    if (focused !== fEl) return
    if (o.open) {
      e.preventDefault()
      o.open(fEl, e)
    } else if (!fEl.matches('button, a[href], summary')) {
      e.preventDefault()
      fEl.click()
    }
    return
  }

  const key = navKeyOf(e, !!o.grid)
  if (!key) return
  let ci = -1
  if (fi < 0) {
    const cur = o.current?.() || els.find((el) => el.matches(SELECTED))
    ci = cur ? els.indexOf(cur.closest?.('[data-nav]') || cur) : -1
    // Pos1, Ende und Bild nur, wenn die Liste schon im Spiel ist.
    if (jumpKeys.includes(key) && ci < 0 && last !== node) return
  }
  const i = startIndex(fi, ci)
  const j = navIndex(els, i, key)
  if (j < 0) return
  e.preventDefault()
  if (j === i && fi >= 0) return
  const el = els[j]
  last = node
  if (!el.hasAttribute('tabindex') && !el.matches('button, a[href], input, select, textarea')) el.setAttribute('tabindex', '-1')
  el.focus({ preventScroll: true })
  revealItem(els, j)
  if (e.shiftKey && o.range) {
    if (!st.anchor || !st.anchor.isConnected || !els.includes(st.anchor)) st.anchor = els[i] || el
    o.range(st.anchor, el, els, e)
    return
  }
  st.anchor = el
  if (e.ctrlKey || e.metaKey) return
  const act = o.activate ?? true
  if (typeof act === 'function') act(el, e)
  else if (act) el.click()
}

function touch(e) {
  const st = containers.find((x) => x.node === e.currentTarget)
  last = e.currentTarget
  const item = e.target?.closest?.('[data-nav]')
  if (st && item && e.type === 'pointerdown' && !e.shiftKey) st.anchor = item
}

export function listnav(node, opts = {}) {
  const st = { node, opts, anchor: null }
  containers.push(st)
  node.setAttribute('data-listnav', '')
  node.addEventListener('pointerdown', touch)
  node.addEventListener('focusin', touch)
  if (!listening && typeof window !== 'undefined') {
    window.addEventListener('keydown', onKey)
    listening = true
  }
  return {
    update(next) {
      st.opts = next || {}
    },
    destroy() {
      const k = containers.indexOf(st)
      if (k >= 0) containers.splice(k, 1)
      node.removeEventListener('pointerdown', touch)
      node.removeEventListener('focusin', touch)
      if (last === node) last = null
      if (!containers.length && listening) {
        window.removeEventListener('keydown', onKey)
        listening = false
      }
    },
  }
}

// rangeOf: die Einträge zwischen a und b einschließlich, in der Reihenfolge von els (für range).
export function rangeOf(els, a, b) {
  const i = els.indexOf(a)
  const j = els.indexOf(b)
  if (i < 0 || j < 0) return [b]
  return els.slice(Math.min(i, j), Math.max(i, j) + 1)
}
