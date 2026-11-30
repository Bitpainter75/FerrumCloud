// Zustand des Konfliktdialogs: askConflict öffnet ihn für einen Konflikt und liefert die
// Entscheidung ({action, name, all}) oder null. Angezeigt wird er von ConflictHost.svelte.

let current = $state(null)

export const conflictState = {
  get current() {
    return current
  },
}

export function askConflict(conflict, index, total, file = null) {
  return new Promise((resolve) => {
    if (current) current.resolve(null)
    current = { conflict, index, total, file, resolve }
  })
}

export function answerConflict(value) {
  const c = current
  current = null
  c?.resolve(value)
}
