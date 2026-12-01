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
function offlineShell() {
  let assets = []
  let outDir = 'dist'
  return {
    name: 'ferrumcloud-offline-shell',
    apply: 'build',
    configResolved(cfg) {
      outDir = resolve(cfg.root, cfg.build.outDir)
    },
    generateBundle(_opts, bundle) {
      assets = shellAssets(Object.keys(bundle))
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

// handbook kopiert das fertige Benutzerhandbuch (handbook/site, im Repository fertig gebaut) nach
// dist/help; so steckt es mit dem übrigen Frontend in der Programmdatei und der Server liefert es
// unter /help/ aus. Fehlt der Ordner (etwa in einem Bau ohne ihn), gibt es nur einen Hinweis.
function handbook() {
  let outDir = 'dist'
  let root = '.'
  return {
    name: 'ferrumcloud-handbook',
    apply: 'build',
    configResolved(cfg) {
      root = cfg.root
      outDir = resolve(cfg.root, cfg.build.outDir)
    },
    closeBundle() {
      const from = resolve(root, '../handbook/site')
      if (!existsSync(resolve(from, 'de/index.html'))) {
        console.warn('handbook/site fehlt: die Hilfe unter /help/ bleibt leer')
        return
      }
      cpSync(from, resolve(outDir, 'help'), { recursive: true })
    },
  }
}

// Beim Entwickeln läuft Vite auf 5173 und reicht /api und /help an den Go-Server auf 8080 weiter.
// Gebaut wird nach dist; von dort bindet web/embed.go die Dateien in das Programm ein.
// Zwei Einstiege: index.html ist die App, site.html das schlanke Leselayout für veröffentlichte
// Seiten unter /p/<slug> (der Server liefert es dort statt index.html aus).
export default defineConfig({
  plugins: [svelte(), offlineShell(), handbook()],
  server: {
    proxy: {
      '/api': 'http://127.0.0.1:8080',
      '/help': 'http://127.0.0.1:8080',
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      input: {
        main: fileURLToPath(new URL('./index.html', import.meta.url)),
        site: fileURLToPath(new URL('./site.html', import.meta.url)),
      },
    },
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.js'],
  },
})
