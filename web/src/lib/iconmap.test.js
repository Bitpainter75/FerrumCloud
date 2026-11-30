import { describe, it, expect } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import { iconMap, phosphorFile } from './iconmap.js'
import { phosphor } from './phosphor.js'

const src = join(dirname(fileURLToPath(import.meta.url)), '..')

function files(dir, out = []) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) files(p, out)
    else if (/\.(svelte|js)$/.test(name) && !/\.test\.js$/.test(name) && !/(phosphor|iconmap)\.js$/.test(name)) out.push(p)
  }
  return out
}

// Alle Symbolnamen, die im Quelltext fest stehen: <Icon name="x">, Ausdrücke in name={...},
// Menüeinträge mit icon: 'x' und Tabellen wie kindIcons = { image: 'image', ... }.
// Nur Werte, die als Name herauskommen: am Anfang des Ausdrucks oder nach ?, :, || und ??
// (nicht Vergleichswerte wie x === 'expired', nicht Teile wie 'width-' + id).
function resultLiterals(expr) {
  const out = []
  for (const m of expr.matchAll(/(^|\?|:|\|\||\?\?)\s*'([a-z][a-z0-9-]*)'(?!\s*\+)/g)) out.push(m[2])
  return out
}

function usedNames() {
  const names = new Set()
  for (const f of files(src)) {
    const s = readFileSync(f, 'utf8')
    for (const m of s.matchAll(/<Icon\b[^>]*?\bname="([a-z][a-z0-9-]*)"/g)) names.add(m[1])
    for (const m of s.matchAll(/<Icon\b[^>]*?\bname=\{([^}]*)\}/g)) for (const l of resultLiterals(m[1].trim())) names.add(l)
    for (const m of s.matchAll(/\bicon:\s*([^,}\n]+)/g)) for (const l of resultLiterals(m[1].trim())) names.add(l)
    for (const m of s.matchAll(/[A-Za-z]*[iI]cons\s*=\s*\{([^}]*)\}/g)) for (const l of m[1].matchAll(/:\s*'([a-z][a-z0-9-]*)'/g)) names.add(l[1])
  }
  return [...names]
}

describe('icons', () => {
  it('maps every name used in the source', () => {
    const missing = usedNames().filter((n) => !(n in iconMap))
    expect(missing).toEqual([])
  })

  it('has a drawing for every mapped name', () => {
    const missing = Object.keys(iconMap).filter((n) => !phosphor[n])
    expect(missing).toEqual([])
  })

  it('knows the reading widths built from width- and an id', () => {
    for (const w of ['narrow', 'normal', 'wide']) expect(phosphor['width-' + w]).toBeTruthy()
  })

  it('reads weights from the map', () => {
    expect(phosphorFile('star:fill')).toEqual({ file: 'star', weight: 'fill' })
    expect(phosphorFile('house')).toEqual({ file: 'house', weight: 'regular' })
  })
})
