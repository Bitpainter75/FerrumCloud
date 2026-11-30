// Gemeinsamer Stand der Einstellungen der Helfer-Kacheln (Wetter, Notizzettel, Uhr), damit drei
// Kacheln nicht dreimal fragen. Geladen beim ersten Bedarf, ersetzt nach jedem Speichern.
import { getWidgetConfig, putWidgetConfig } from './widgets.js'

export const widgets = $state({ config: null, error: null })

let pending = null

// ensureWidgetConfig lädt einmal; gleichzeitige Aufrufe teilen dieselbe Anfrage.
export function ensureWidgetConfig() {
  if (widgets.config) return Promise.resolve(widgets.config)
  if (!pending) {
    pending = getWidgetConfig()
      .then((c) => {
        widgets.config = c
        widgets.error = null
        return c
      })
      .catch((err) => {
        widgets.error = err
        throw err
      })
      .finally(() => {
        pending = null
      })
  }
  return pending
}

// saveWidgetConfig ändert die übergebenen Felder und speichert den ganzen Stand.
export async function saveWidgetConfig(patch) {
  const base = widgets.config || (await ensureWidgetConfig())
  const next = await putWidgetConfig({ ...$state.snapshot(base), ...patch })
  widgets.config = next
  return next
}
