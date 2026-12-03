import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { fileURLToPath } from 'node:url'
import { readFileSync, writeFileSync, existsSync, cpSync } from 'node:fs'
import { resolve } from 'node:path'
import { shellAssets, shellVersion } from './src/lib/offlinecore.js'

// offlineShell schreibt beim Bau, was der Service Worker für "Offline lesen" braucht:
// dist/sw-assets.json (Gerüst der App mit Version), dist/sw-core.js (die Regeln aus
// src/lib/offlinecore.js ohne export, für importScripts) und setzt die Version in dist/sw.js ein,
// damit der Browser einen neuen Service Worker erkennt, sobald sich das Gerüst ändert.
// officeOnly nennt die gebauten Dateien, die nur der Einstieg office.html braucht (Rahmen des
// Editors): erreichbar von ihm, aber nicht von der App. Sie gehören nicht ins
// Gerüst für "Offline lesen".
function officeOnly(bundle) {
  const reach = (entryName) => {
    const seen = new Set()
    const stack = Object.values(bundle)
      .filter((c) => c.type === 'chunk' && c.isEntry && c.name === entryName)
      .map((c) => c.fileName)
    while (stack.length) {
      const f = stack.pop()
      if (seen.has(f)) continue
      seen.add(f)
      const c = bundle[f]
      if (!c || c.type !== 'chunk') continue
      const meta = c.viteMetadata || {}
      for (const n of [...c.imports, ...c.dynamicImports, ...(meta.importedCss || []), ...(meta.importedAssets || [])]) stack.push(n)
    }
    return seen
  }
  const app = reach('main')
  const office = reach('office')
  return new Set([...office].filter((f) => !app.has(f)))
}

function offlineShell() {
  let assets = []
  let outDir = 'dist'
  return {
    name: 'ferrumnix-offline-shell',
    apply: 'build',
    configResolved(cfg) {
      outDir = resolve(cfg.root, cfg.build.outDir)
    },
    generateBundle(_opts, bundle) {
      assets = shellAssets(Object.keys(bundle), officeOnly(bundle))
      const version = shellVersion(assets)
      this.emitFile({ type: 'asset', fileName: 'sw-assets.json', source: JSON.stringify({ version, assets }) })
      const core = readFileSync(fileURLToPath(new URL('./src/lib/offlinecore.js', import.meta.url)), 'utf8')
      this.emitFile({ type: 'asset', fileName: 'sw-core.js', source: core.replace(/^export /gm, '') })
    },
    closeBundle() {
      const sw = resolve(outDir, 'sw.js')
      if (!existsSync(sw)) return
      const version = shellVersion(assets)
      writeFileSync(sw, readFileSync(sw, 'utf8').replace('__FNX_SHELL_VERSION__', version))
    },
  }
}

// handbook kopiert das fertige Benutzerhandbuch nach dist/help; so steckt es mit dem übrigen
// Frontend in der Programmdatei und der Server liefert es unter /help/ aus. Das Handbuch liegt im
// Repository FerrumDocs (Quellen unter FerrumNix/Doku, gebaut unter Homepage/cloud). Gesucht wird
// es in FERRUMNIX_HELP, sonst in ../FerrumDocs/Homepage/cloud neben diesem Repository. Fehlt es,
// bricht der Bau mit einer Meldung ab; FERRUMNIX_NO_HELP=1 baut bewusst ohne Hilfe.
// Die Schriften liegen in FerrumDocs gemeinsam für Website und Handbücher in Homepage/fonts, also
// neben dem Handbuch; help/assets/docs.css lädt sie relativ mit ../../fonts/. Deshalb kommt der
// Ordner fonts neben dem Handbuch mit nach dist/fonts (der Server liefert ihn unter /fonts/ aus).
// Fehlt eine Schrift, auf die docs.css zeigt, bricht der Bau ebenfalls ab.
function handbook() {
  let outDir = 'dist'
  let from = ''
  let fonts = ''
  // fontUrls: die Verweise in url('…') von assets/docs.css des Handbuchs.
  const fontUrls = () => {
    const css = resolve(from, 'assets/docs.css')
    return existsSync(css) ? [...readFileSync(css, 'utf8').matchAll(/url\('([^']+)'\)/g)].map((m) => m[1]) : []
  }
  return {
    name: 'ferrumnix-handbook',
    apply: 'build',
    configResolved(cfg) {
      outDir = resolve(cfg.root, cfg.build.outDir)
      from = process.env.FERRUMNIX_HELP ? resolve(process.env.FERRUMNIX_HELP) : resolve(cfg.root, '../../FerrumDocs/Homepage/cloud')
      fonts = resolve(from, '../fonts')
    },
    buildStart() {
      if (!existsSync(resolve(from, 'de/index.html'))) {
        if (process.env.FERRUMNIX_NO_HELP) return
        this.error(
          `Handbuch nicht gefunden unter ${from}. FerrumDocs neben FerrumNix auschecken, ` +
            'FERRUMNIX_HELP auf den Ordner Homepage/cloud setzen oder mit FERRUMNIX_NO_HELP=1 ohne Hilfe bauen.',
        )
      }
      const missing = fontUrls().filter((u) => !existsSync(resolve(from, 'assets', u)))
      if (missing.length) this.error(`Schriften des Handbuchs fehlen (erwartet in ${fonts}, dem Ordner neben dem Handbuch): ${missing.join(', ')}`)
    },
    closeBundle() {
      if (!existsSync(resolve(from, 'de/index.html'))) {
        if (process.env.FERRUMNIX_NO_HELP) console.warn('Ohne Handbuch gebaut (FERRUMNIX_NO_HELP): die Hilfe unter /help/ bleibt leer')
        return
      }
      cpSync(from, resolve(outDir, 'help'), { recursive: true })
      if (existsSync(fonts)) cpSync(fonts, resolve(outDir, 'fonts'), { recursive: true })
      const missing = fontUrls().filter((u) => !existsSync(resolve(outDir, 'help/assets', u)))
      if (missing.length) throw new Error(`Schriften der Hilfe fehlen in ${outDir}: ${missing.join(', ')}`)
    },
  }
}

// Beim Entwickeln läuft Vite auf 5173 und reicht /api, /help und /fonts (Schriften der Hilfe) an
// den Go-Server auf 8080 weiter.
// Gebaut wird nach dist; von dort bindet web/embed.go die Dateien in das Programm ein.
// Drei Einstiege: index.html ist die App, site.html das schlanke Leselayout für veröffentlichte
// Seiten unter /p/<slug> (der Server liefert es dort statt index.html aus), office.html der
// Office-Editor unter /office/ (Rahmen; der Editor selbst kommt aus /office/eo/).
export default defineConfig({
  plugins: [svelte(), offlineShell(), handbook()],
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8080',
      '/help': 'http://127.0.0.1:8080',
      '/fonts': 'http://127.0.0.1:8080',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        main: fileURLToPath(new URL('./index.html', import.meta.url)),
        site: fileURLToPath(new URL('./site.html', import.meta.url)),
        // Office-Editor (/office/edit): eigene Seite, der Editor läuft dort in einem abgeschotteten Rahmen.
        office: fileURLToPath(new URL('./office.html', import.meta.url)),
      },
    },
  },
  // kdbxweb (KeePass-Dateien im Passwort-Tresor) braucht 'crypto' und '@xmldom/xmldom' nur unter
  // Node; im Browser ersetzt ein leeres Modul sie. Die Tests (Vitest, Node) nehmen die echten.
  resolve: {
    alias: process.env.VITEST
      ? {}
      : {
          crypto: fileURLToPath(new URL('./src/lib/nodestub.js', import.meta.url)),
          '@xmldom/xmldom': fileURLToPath(new URL('./src/lib/nodestub.js', import.meta.url)),
        },
  },
  // Worker (nur Argon2 für KeePass-Dateien) als ES-Modul unter festem Namensmuster: der Server
  // erkennt assets/argon2-worker-*.js und erlaubt nur dort WebAssembly ('wasm-unsafe-eval').
  worker: {
    format: 'es',
    rollupOptions: {
      output: {
        entryFileNames: 'assets/argon2-worker-[hash].js',
        chunkFileNames: 'assets/argon2-worker-chunk-[hash].js',
      },
    },
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.js'],
  },
})
