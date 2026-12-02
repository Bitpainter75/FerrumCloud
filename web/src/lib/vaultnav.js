// Adressen und Werkzeug-Seiten des Passwort-Tresors (/m/vault). Ohne Svelte, damit testbar.

// Werkzeuge der linken Leiste als eigene Seiten; unlocked: nur mit entsperrtem Tresor (der
// Generator braucht keinen).
export const vaultTools = [
  { id: 'generator', icon: 'dice', label: 'vault.generator', unlocked: false },
  { id: 'import', icon: 'upload', label: 'vault.import', unlocked: true },
  { id: 'export', icon: 'download', label: 'vault.export', unlocked: true },
  { id: 'settings', icon: 'settings', label: 'vault.settings', unlocked: true },
]

export const vaultBase = '/m/vault'

// vaultPath: Adresse der Liste ('') oder einer Werkzeug-Seite.
export function vaultPath(page = '') {
  return page ? `${vaultBase}/${page}` : vaultBase
}

// vaultPage: die gültige Seite aus dem Rest der Adresse ('' für Unbekanntes).
export function vaultPage(rest) {
  const p = String(rest || '').split('?')[0].split('/')[0]
  return vaultTools.some((x) => x.id === p) ? p : ''
}
