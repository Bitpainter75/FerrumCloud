// Taschenrechner der Übersicht: ein kleiner eigener Parser (kein eval, kein Function; die
// Inhaltsrichtlinie der App verbietet beides ohnehin). Kann + - * / ^, Klammern, Vorzeichen,
// Dezimalkomma und Dezimalpunkt sowie Prozent wie gängige Tischrechner:
//   200 + 10 %  = 220     (Zuschlag auf den linken Wert)
//   200 - 10 %  = 180
//   200 * 10 %  = 20      (10 % sind 0,1)
//   200 / 10 %  = 2000
//   50 %        = 0,5
// Potenz bindet stärker als das Vorzeichen davor (-2^2 = -4) und von rechts (2^3^2 = 512).

const maxLength = 200
const maxDepth = 40

// Zeichen von Tastenfeldern und anderen Rechnern auf die eigenen abbilden.
const aliases = { '×': '*', '·': '*', '÷': '/', ':': '/', '−': '-', '–': '-', '＋': '+' }

class CalcError extends Error {
  constructor(code) {
    super(code)
    this.code = code
  }
}

// tokenize zerlegt die Eingabe in Zahlen und Zeichen. Eine Zahl hat höchstens ein
// Dezimaltrennzeichen (Komma oder Punkt); Tausenderpunkte gibt es nicht.
export function tokenize(input) {
  const s = String(input ?? '')
  const out = []
  let i = 0
  while (i < s.length) {
    let c = s[i]
    if (/\s/.test(c)) {
      i++
      continue
    }
    c = aliases[c] || c
    if (/[0-9.,]/.test(c)) {
      let j = i
      let seps = 0
      let digits = 0
      while (j < s.length && /[0-9.,]/.test(s[j])) {
        if (s[j] === '.' || s[j] === ',') seps++
        else digits++
        j++
      }
      if (seps > 1 || digits === 0) throw new CalcError('syntax')
      let text = s.slice(i, j).replace(',', '.')
      // Exponent wie 1e5 oder 2,5E-3.
      if (j < s.length && (s[j] === 'e' || s[j] === 'E') && /^[eE][+-]?[0-9]/.test(s.slice(j))) {
        let k = j + 1
        if (s[k] === '+' || s[k] === '-') k++
        while (k < s.length && /[0-9]/.test(s[k])) k++
        text += s.slice(j, k)
        j = k
      }
      out.push({ t: 'num', v: Number(text) })
      i = j
      continue
    }
    if ('+-*/^()%'.includes(c)) {
      out.push({ t: c })
      i++
      continue
    }
    throw new CalcError('syntax')
  }
  return out
}

// evaluate rechnet einen Ausdruck aus. Ergebnis {value} oder {error} mit den Codes empty,
// syntax, divzero, invalid (etwa Wurzel aus negativer Zahl) und overflow.
export function evaluate(input) {
  const s = String(input ?? '')
  if (s.length > maxLength) return { error: 'syntax' }
  let tokens
  try {
    tokens = tokenize(s)
  } catch (err) {
    return { error: err.code || 'syntax' }
  }
  if (!tokens.length) return { error: 'empty' }
  let pos = 0
  let depth = 0
  const peek = () => tokens[pos]?.t
  const take = () => tokens[pos++]

  // Rückgabe je Stufe: {v, pct}; pct sagt, ob der Wert ein blanker Prozentwert ist (für + und -).
  function expr() {
    let left = term()
    while (peek() === '+' || peek() === '-') {
      const op = take().t
      const right = term()
      const r = right.pct ? left.v * right.v : right.v
      left = { v: op === '+' ? left.v + r : left.v - r, pct: false }
    }
    return left
  }

  function term() {
    let left = unary()
    while (peek() === '*' || peek() === '/') {
      const op = take().t
      const right = unary()
      if (op === '/') {
        if (right.v === 0) throw new CalcError('divzero')
        left = { v: left.v / right.v, pct: false }
      } else {
        left = { v: left.v * right.v, pct: false }
      }
    }
    return left
  }

  function unary() {
    if (peek() === '+' || peek() === '-') {
      const op = take().t
      if (++depth > maxDepth) throw new CalcError('syntax')
      const x = unary()
      depth--
      return { v: op === '-' ? -x.v : x.v, pct: x.pct }
    }
    return power()
  }

  function power() {
    const base = postfix()
    if (peek() !== '^') return base
    take()
    if (++depth > maxDepth) throw new CalcError('syntax')
    const exp = unary()
    depth--
    if (base.v === 0 && exp.v < 0) throw new CalcError('divzero')
    return { v: Math.pow(base.v, exp.v), pct: false }
  }

  function postfix() {
    let x = primary()
    while (peek() === '%') {
      take()
      x = { v: x.v / 100, pct: true }
    }
    return x
  }

  function primary() {
    const tok = take()
    if (!tok) throw new CalcError('syntax')
    if (tok.t === 'num') return { v: tok.v, pct: false }
    if (tok.t === '(') {
      if (++depth > maxDepth) throw new CalcError('syntax')
      const x = expr()
      depth--
      if (take()?.t !== ')') throw new CalcError('syntax')
      return { v: x.v, pct: false }
    }
    throw new CalcError('syntax')
  }

  try {
    const res = expr()
    if (pos !== tokens.length) return { error: 'syntax' }
    if (Number.isNaN(res.v)) return { error: 'invalid' }
    if (!Number.isFinite(res.v)) return { error: 'overflow' }
    return { value: clean(res.v) }
  } catch (err) {
    if (err instanceof CalcError) return { error: err.code }
    throw err
  }
}

// clean beseitigt Rundungsreste der Gleitkommazahlen (0.1 + 0.2 = 0.3): 12 gültige Stellen
// reichen für einen Taschenrechner. -0 wird 0.
export function clean(v) {
  if (!Number.isFinite(v)) return v
  const r = Number(v.toPrecision(12))
  return r === 0 ? 0 : r
}

// formatNumber schreibt ein Ergebnis in der Schreibweise der Sprache (Komma im Deutschen), sehr
// große und sehr kleine Werte mit Exponent.
export function formatNumber(v, lang = 'en') {
  if (!Number.isFinite(v)) return ''
  const abs = Math.abs(v)
  const sep = (1.5).toLocaleString(lang).includes(',') ? ',' : '.'
  if (abs !== 0 && (abs >= 1e15 || abs < 1e-9)) {
    return v.toExponential(8).replace(/\.?0+e/, 'e').replace('.', sep)
  }
  return v.toLocaleString(lang, { maximumFractionDigits: 12, useGrouping: true })
}

// inputNumber schreibt ein Ergebnis so, dass der Parser es wieder liest (ohne Tausender), für
// "Ergebnis übernehmen".
export function inputNumber(v, lang = 'en') {
  if (!Number.isFinite(v)) return ''
  const sep = (1.5).toLocaleString(lang).includes(',') ? ',' : '.'
  return String(v).replace('.', sep)
}

// Verlauf je Browser: die letzten zehn Rechnungen.
export const historyKey = 'fnx-calc-history'
export const historyMax = 10

export function loadHistory(storage = globalThis.localStorage) {
  try {
    const list = JSON.parse(storage?.getItem(historyKey) || '[]')
    if (!Array.isArray(list)) return []
    return list
      .filter((e) => e && typeof e.expr === 'string' && typeof e.value === 'number' && Number.isFinite(e.value))
      .slice(0, historyMax)
  } catch {
    return []
  }
}

// pushHistory stellt eine Rechnung an den Anfang; dieselbe Rechnung direkt davor zählt einmal.
export function pushHistory(list, expr, value) {
  const e = { expr: String(expr).trim().slice(0, maxLength), value }
  const rest = (list || []).filter((x) => !(x.expr === e.expr && x.value === value))
  return [e, ...rest].slice(0, historyMax)
}

export function saveHistory(list, storage = globalThis.localStorage) {
  try {
    storage?.setItem(historyKey, JSON.stringify(list.slice(0, historyMax)))
  } catch {
    // Privates Fenster oder gesperrter Speicher: dann eben ohne Verlauf.
  }
}
