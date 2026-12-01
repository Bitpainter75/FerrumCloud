// Rechte an Kategorien der Sicht Dokumente (Schlagwort, Korrespondent, Speicherpfad,
// Dokumententyp): Hilfen ohne Oberfläche für den Dialog "Zugriff" und die Seiten unter
// "Verwalten". Stufen wie beim Server: 1 Lesen, 2 Bearbeiten.

export const GrantLevel = { read: 1, write: 2 }

// grantKey: eindeutiger Schlüssel eines Eintrags ("u:<konto>" oder "g:<gruppe>").
export function grantKey(g) {
  return g.groupId ? 'g:' + g.groupId : 'u:' + g.userId
}

// addGrant nimmt ein Konto oder eine Gruppe auf ("u:3", "g:2"); schon vorhandene bekommen nur
// die neue Stufe. Namen kommen aus den Listen der Kontenverwaltung.
export function addGrant(grants, key, level, { users = [], groups = [] } = {}) {
  const [kind, raw] = String(key).split(':')
  const id = Number(raw)
  if (!id || (kind !== 'u' && kind !== 'g')) return grants
  const lv = level === GrantLevel.write ? GrantLevel.write : GrantLevel.read
  if (grants.some((g) => grantKey(g) === key)) return grants.map((g) => (grantKey(g) === key ? { ...g, level: lv } : g))
  const entry =
    kind === 'g'
      ? { groupId: id, name: groups.find((x) => x.id === id)?.name || String(id), level: lv }
      : { userId: id, name: users.find((x) => x.id === id)?.username || String(id), level: lv }
  // Gruppen zuerst, dann Konten, je nach Namen.
  return [...grants, entry].sort((a, b) => (!!b.groupId - !!a.groupId) || (a.name || '').localeCompare(b.name || ''))
}

// grantsBody macht aus der Liste den Körper für PUT /docs/grants (ohne Namen).
export function grantsBody(grants) {
  return (grants || []).map((g) => (g.groupId ? { groupId: g.groupId, level: g.level } : { userId: g.userId, level: g.level }))
}

// grantKind: Art der Rechte zur Seite unter "Verwalten" ('' heißt: keine Rechte dort).
export function grantKind(page) {
  return { tags: 'tag', correspondents: 'correspondent', storagepaths: 'storage_path', types: 'doc_type' }[page] || ''
}

// canGrant: hat dieser Eintrag Rechte? Private Schlagworte und Speicherpfade nicht.
export function canGrant(entry) {
  return !!entry && !entry.private
}
