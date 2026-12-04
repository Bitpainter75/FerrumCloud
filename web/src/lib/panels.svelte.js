// Breiten verstellbarer Leisten (Seitenbaum, Inhaltsverzeichnis, Navigation). Jede Leiste hat
// einen Namen, Grenzen und eine Vorgabe; die gewählte Breite merkt sich der Browser. Fehlt der
// Speicher (privates Fenster, gesperrte Website-Daten), gilt einfach die Vorgabe.

const PREFIX = 'fnx-panel-'

// Bekannte Leisten mit Vorgabe und Grenzen in Pixeln.
export const panelDefaults = {
  'wiki-tree': { width: 280, min: 200, max: 520 },
  'wiki-toc': { width: 240, min: 180, max: 420 },
  'viewer-toc': { width: 240, min: 180, max: 420 },
  // Linke Leiste aller Seiten im Rahmen der App (Ablage, Lesezeichen, Beobachten, Backup usw.):
  // ein gemeinsamer Name, damit die Leiste beim Wechseln zwischen den Seiten nicht springt.
  nav: { width: 260, min: 200, max: 440 },
  details: { width: 320, min: 260, max: 560 },
  // Detailleiste der Sicht Dokumente (eigene Breite, die Formularfelder brauchen etwas mehr).
  'doc-details': { width: 340, min: 280, max: 600 },
  // Detailleiste der Bücher (Cover, Angaben, Lesestand, Kategorien).
  'book-details': { width: 320, min: 260, max: 560 },
  'watch-detail': { width: 400, min: 300, max: 720 },
  // Detailleiste eines Backup-Plans (Übersicht und Pläne) mit Verlauf und Protokoll.
  'backup-detail': { width: 400, min: 300, max: 720 },
  'site-nav': { width: 270, min: 200, max: 440 },
  'site-toc': { width: 220, min: 160, max: 400 },
  // Cover-Spalte der Volldarstellung des Players.
  'player-cover': { width: 380, min: 260, max: 640 },
  // Nachrichtenliste des Mail-Clients.
  'mail-list': { width: 380, min: 260, max: 720 },
  // Kontaktliste.
  'contacts-list': { width: 420, min: 280, max: 720 },
  // Liste des Passwort-Tresors.
  'vault-list': { width: 420, min: 280, max: 720 },
}

const widths = $state({})

function spec(name) {
  return panelDefaults[name] || { width: 260, min: 160, max: 600 }
}

// clampWidth hält eine Breite in den Grenzen der Leiste; Unsinn ergibt die Vorgabe.
export function clampWidth(name, w) {
  const s = spec(name)
  const n = Number(w)
  if (!Number.isFinite(n)) return s.width
  return Math.round(Math.min(s.max, Math.max(s.min, n)))
}

function load(name) {
  try {
    const v = localStorage.getItem(PREFIX + name)
    if (v !== null) return clampWidth(name, v)
  } catch {
    // ohne Speicher: Vorgabe
  }
  return spec(name).width
}

// Gemerkte Breiten der bekannten Leisten einmal beim Laden des Moduls lesen. panelWidth darf
// NICHT schreiben: es wird in Templates aufgerufen, und Svelte 5 bricht das Zeichnen ab, wenn
// dabei Zustand geändert wird (state_unsafe_mutation). Genau das ließ die App nach der
// Anmeldung auf "Wird geladen" stehen.
for (const name of Object.keys(panelDefaults)) widths[name] = load(name)

// panelWidth gibt die gültige Breite zurück (reaktiv lesbar, ohne Nebenwirkung).
export function panelWidth(name) {
  const w = widths[name]
  return w === undefined ? load(name) : w
}

// setPanelWidth setzt und merkt die Breite.
export function setPanelWidth(name, w) {
  const v = clampWidth(name, w)
  widths[name] = v
  try {
    localStorage.setItem(PREFIX + name, String(v))
  } catch {
    // nicht gemerkt, gilt aber bis zum Neuladen
  }
  return v
}

// resetPanelWidth setzt auf die Vorgabe zurück und vergisst die gemerkte Breite.
export function resetPanelWidth(name) {
  widths[name] = spec(name).width
  try {
    localStorage.removeItem(PREFIX + name)
  } catch {
    // nichts zu tun
  }
  return widths[name]
}

export function panelSpec(name) {
  return spec(name)
}

// panelStyle liefert die CSS-Variable für eine Leiste, etwa "--panel-wiki-tree: 280px".
export function panelStyle(name) {
  return `--panel-${name}: ${panelWidth(name)}px`
}
