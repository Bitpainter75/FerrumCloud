// Gemeinsamer Stand der Schlagworte, Korrespondenten und Eingänge für alle Teile der Oberfläche
// (Ansicht Dokumente, Detailleiste, linke Leiste). Einmal geladen, nach Änderungen neu geholt.
import { listTags, listCorrespondents, listInboxes, createTag, createCorrespondent, nextTagColor, docFacets, listStoragePaths } from './docs.js'
import { listViews } from './docviews.js'

// facets: Zahl der lesbaren Dokumente je Schlagwort und Korrespondent ({tags: {id: n},
// correspondents: {id: n}}) für die linke Leiste.
export const docData = $state({ tags: [], correspondents: [], inboxes: [], views: [], storagePaths: [], facets: { tags: {}, correspondents: {} }, loaded: false })

// byName sortiert alphabetisch nach der Sprache des Browsers: Umlaute an ihren Platz (Ä bei A),
// Groß und Klein egal, Zahlen natürlich ("Rechnung 2" vor "Rechnung 10"). Der Server sortiert
// nur nach Bytes, und neu angelegte Einträge hingen sonst hinten an.
export const byName = (list) =>
  [...(list || [])].sort((a, b) => (a.name || '').localeCompare(b.name || '', undefined, { sensitivity: 'base', numeric: true }))

const toMap = (list) => Object.fromEntries((list || []).map((f) => [f.id, f.count]))

let pending = null

// loadDocData holt alles neu; gleichzeitige Aufrufe teilen sich eine Anfrage. Fehler (etwa ein
// Server ohne Sicht Dokumente) lassen die Listen leer, ohne die Oberfläche zu stören.
export function loadDocData() {
  if (pending) return pending
  pending = Promise.all([
    listTags().catch(() => []),
    listCorrespondents().catch(() => []),
    listInboxes().catch(() => []),
    listViews(true).catch(() => []),
    docFacets().catch(() => null),
    listStoragePaths().catch(() => []),
  ]).then(([tags, correspondents, inboxes, views, facets, storagePaths]) => {
    docData.storagePaths = byName(storagePaths)
    docData.tags = byName(tags)
    docData.correspondents = byName(correspondents)
    docData.inboxes = inboxes
    docData.views = views
    if (facets) docData.facets = { tags: toMap(facets.tags), correspondents: toMap(facets.correspondents) }
    docData.loaded = true
    pending = null
  })
  return pending
}

export function ensureDocData() {
  return docData.loaded ? Promise.resolve() : loadDocData()
}

export async function reloadInboxes() {
  docData.inboxes = await listInboxes().catch(() => docData.inboxes)
}

// reloadFacets holt die Zahlen für die linke Leiste neu (nach Änderungen an Dokumenten).
export async function reloadFacets() {
  const f = await docFacets().catch(() => null)
  if (f) docData.facets = { tags: toMap(f.tags), correspondents: toMap(f.correspondents) }
}

// reloadStoragePaths holt die Speicherpfade neu.
export async function reloadStoragePaths() {
  docData.storagePaths = byName(await listStoragePaths().catch(() => docData.storagePaths))
}

// reloadLists holt Schlagworte und Korrespondenten neu (etwa nach Änderung eines Speicherpfads).
export async function reloadLists() {
  const [tags, correspondents] = await Promise.all([listTags().catch(() => null), listCorrespondents().catch(() => null)])
  if (tags) docData.tags = byName(tags)
  if (correspondents) docData.correspondents = byName(correspondents)
}

// reloadViews holt die gespeicherten Ansichten samt Trefferzahl neu.
export async function reloadViews() {
  docData.views = await listViews(true).catch(() => docData.views)
}

// addTag legt ein Schlagwort an und nimmt es sofort in die Liste auf.
export async function addTag(name, isPrivate = false) {
  const tag = await createTag(name.trim(), nextTagColor(docData.tags), isPrivate)
  docData.tags = byName([...docData.tags, tag])
  return tag
}

export async function addCorrespondent(name) {
  const c = await createCorrespondent(name.trim())
  docData.correspondents = byName([...docData.correspondents, c])
  return c
}
