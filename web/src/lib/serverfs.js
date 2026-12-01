// Ordnerwahl auf dem Server (nur Administratoren): Aufruf und kleine Hilfen für
// views/ServerFolderDialog.svelte. Der Server listet nur Ordnernamen, nie Dateien.
import { api } from './api.js'

export const listServerDir = (path) => api('GET', `/m/backup/fs/list?${new URLSearchParams({ path: path || '/' })}`)

// cleanServerInput bereinigt eine Eingabe zu einem absoluten Pfad ohne "." und "..", ohne
// doppelte und abschließende Schrägstriche. Relative Eingaben ergeben ''.
export function cleanServerInput(text) {
  const s = (text || '').trim()
  if (!s.startsWith('/')) return ''
  const parts = []
  for (const p of s.split('/')) {
    if (!p || p === '.') continue
    if (p === '..') parts.pop()
    else parts.push(p)
  }
  return '/' + parts.join('/')
}

// serverCrumbs zerlegt einen absoluten Pfad in Brotkrumen; der erste ist immer "/".
export function serverCrumbs(path) {
  const out = [{ name: '/', path: '/' }]
  let acc = ''
  for (const p of cleanServerInput(path).split('/').filter(Boolean)) {
    acc += '/' + p
    out.push({ name: p, path: acc })
  }
  return out
}

// startPathFor: Startordner des Dialogs aus dem Feldinhalt (erste Zeile, nur absolut), sonst ''.
export function startPathFor(value) {
  const first = (value || '').split('\n').map((l) => l.trim()).find(Boolean) || ''
  return cleanServerInput(first)
}

// rootLabel: Anzeige eines Einstiegs (Datenverzeichnis, Bereich, NAS, Wurzel).
export function rootLabel(root, t) {
  if (root.kind === 'area') return root.name || root.path
  if (root.kind === 'data') return t('fspick.root.data')
  if (root.kind === 'nas') return t('fspick.root.nas')
  return t('fspick.root.root')
}

// rootIcon: Symbol eines Einstiegs.
export function rootIcon(root) {
  return { data: 'home', area: 'server', nas: 'hdd', root: 'folder' }[root.kind] || 'folder'
}

// parentOf: übergeordneter Ordner eines absoluten Pfads ("/" bleibt "/").
export function parentOf(path) {
  const p = cleanServerInput(path)
  if (!p || p === '/') return '/'
  return p.slice(0, p.lastIndexOf('/')) || '/'
}

// canEnter: ein Eintrag lässt sich öffnen (keine Symlinks, keine Pseudo-Dateisysteme).
export const canEnter = (e) => !e.symlink && !e.system
