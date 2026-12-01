// Gespeicherte Ansichten der Sicht Dokumente: Name und Filter der Tabelle, privat je Konto.
import { api } from './api.js'

const base = '/m/files/docs/views'

export const listViews = (count = false) => api('GET', base + (count ? '?count=1' : ''))
export const createView = (body) => api('POST', base, body)
export const updateView = (id, body) => api('PUT', `${base}/${id}`, body)
export const deleteView = (id) => api('DELETE', `${base}/${id}`)
export const orderViews = (ids) => api('PUT', `${base}/order`, { ids })

// viewBody macht aus dem Zustand der Tabelle den gespeicherten Filter und die Sortierung.
// Leere Werte fallen weg, damit eine Ansicht nur enthält, was wirklich gefiltert wird.
export function viewBody(state) {
  const filter = {}
  if (state.status) filter.status = state.status
  if (state.correspondent) filter.correspondent = Number(state.correspondent)
  if (state.type) filter.type = Number(state.type)
  if (state.tags?.length) filter.tags = [...state.tags]
  const q = (state.query || '').trim()
  if (q) filter.q = q
  // Zeitraum: ein mitwandernder Name (thisYear, lastYear, last30) oder eigene Grenzen.
  if (state.range && state.range !== 'custom') filter.range = state.range
  else if (state.range === 'custom') {
    if (state.from) filter.from = state.from
    if (state.to) filter.to = state.to
  }
  if (state.duplicates) filter.duplicates = true
  if (state.ocrFailed) filter.ocrFailed = true
  if (state.layout === 'tiles') filter.layout = 'tiles'
  return { filter, sort: { key: state.sort || 'date', desc: !!state.desc } }
}

// stateOf ist der umgekehrte Weg: die Felder der Tabelle aus einer gespeicherten Ansicht.
export function stateOf(view) {
  const f = view?.filter || {}
  const s = view?.sort || {}
  const sort = s.key || 'date'
  return {
    status: f.status || '',
    correspondent: f.correspondent || 0,
    type: f.type || 0,
    tags: [...(f.tags || [])],
    query: f.q || '',
    range: f.range || (f.from || f.to ? 'custom' : ''),
    from: f.from || '',
    to: f.to || '',
    sort,
    desc: s.key ? !!s.desc : sort === 'date' || sort === 'added',
    duplicates: !!f.duplicates,
    ocrFailed: !!f.ocrFailed,
    layout: f.layout === 'tiles' ? 'tiles' : 'table',
  }
}

// sameState sagt, ob der Zustand der Tabelle noch der gespeicherten Ansicht entspricht.
export function sameState(view, state) {
  return JSON.stringify(viewBody(stateOf(view))) === JSON.stringify(viewBody(state))
}

// moveView verschiebt einen Eintrag in der Liste um delta Plätze.
export function moveView(list, index, delta) {
  const j = index + delta
  if (j < 0 || j >= list.length) return list
  const out = [...list]
  ;[out[index], out[j]] = [out[j], out[index]]
  return out
}
