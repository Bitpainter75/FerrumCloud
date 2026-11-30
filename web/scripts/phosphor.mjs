// Schreibt src/lib/phosphor.js aus src/lib/iconmap.js: je Symbol der Inhalt des SVG aus
// @phosphor-icons/core (nur die Pfade innerhalb von <svg>, viewBox 0 0 256 256). So landen nur
// die verwendeten Symbole im Bundle, und die App braucht das Paket zur Laufzeit nicht.
// Aufruf: npm run icons
import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { iconMap, phosphorFile } from '../src/lib/iconmap.js'

const here = dirname(fileURLToPath(import.meta.url))
const assets = join(here, '..', 'node_modules', '@phosphor-icons', 'core', 'assets')
const pkg = JSON.parse(readFileSync(join(here, '..', 'node_modules', '@phosphor-icons', 'core', 'package.json'), 'utf8'))

const out = {}
const missing = []
for (const [name, entry] of Object.entries(iconMap).sort(([a], [b]) => a.localeCompare(b))) {
  const { file, weight } = phosphorFile(entry)
  const fname = weight === 'regular' ? `${file}.svg` : `${file}-${weight}.svg`
  try {
    const svg = readFileSync(join(assets, weight, fname), 'utf8')
    const inner = svg.replace(/^[\s\S]*?<svg[^>]*>/, '').replace(/<\/svg>\s*$/, '').trim()
    out[name] = inner
  } catch {
    missing.push(`${name} (${weight}/${fname})`)
  }
}
if (missing.length) {
  console.error('Fehlende Phosphor-Symbole: ' + missing.join(', '))
  process.exit(1)
}

const lines = Object.entries(out).map(([k, v]) => `  ${JSON.stringify(k)}: ${JSON.stringify(v)},`)
const text = `// Erzeugt von scripts/phosphor.mjs aus src/lib/iconmap.js, nicht von Hand ändern.
// Quelle: Phosphor Icons ${pkg.version} (@phosphor-icons/core, MIT, https://phosphoricons.com).
// Je Symbol der Inhalt des SVG (viewBox 0 0 256 256, gefüllte Pfade in currentColor).
export const phosphor = {
${lines.join('\n')}
}
`
writeFileSync(join(here, '..', 'src', 'lib', 'phosphor.js'), text)
console.log(`phosphor.js: ${Object.keys(out).length} Symbole`)
