// Hilfen für die Verwaltung der Bereiche (Seite "Bereiche" in den Einstellungen und Dialog in
// der Ablage). Ohne Svelte, damit testbar.

// areaHasAccess sagt, ob Administratoren für die Wurzel dieses Bereichs Rechte vergeben
// können: gemeinsame Bereiche und Serverordner. Persönliche Bereiche verwaltet ihr Besitzer.
export function areaHasAccess(area) {
  return !!area && area.kind !== 'personal'
}

// accessSummary fasst die an der Wurzel gesetzten Rechte (Antwort von GET /acl, nur eigene
// Einträge) knapp zusammen: Gruppen zuerst, dann Konten, je nach Name sortiert, mit Stufe.
// Liefert { count, items: [{ name, group, level }] }.
export function accessSummary(entries) {
  const own = (entries || []).filter((e) => !e.inherited && e.level > 0)
  const items = own
    .map((e) => ({ name: e.name, group: e.principalType === 'group', level: e.level }))
    .sort((a, b) => (a.group === b.group ? a.name.localeCompare(b.name) : a.group ? -1 : 1))
  return { count: items.length, items }
}
