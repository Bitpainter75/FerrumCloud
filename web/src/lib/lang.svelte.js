// Die gerade gültige Sprache als reaktiver Zustand. t() liest ihn; jede Stelle der Oberfläche,
// die einen Text zeigt, wird dadurch bei einem Sprachwechsel neu gezeichnet, ohne Neuladen.
export const langState = $state({ current: 'en' })
