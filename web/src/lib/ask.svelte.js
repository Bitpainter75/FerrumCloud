// Rückfragen im Stil von FerrumCloud statt der Fenster des Browsers. Aufruf wie gewohnt, nur mit
// await:
//   if (!(await askConfirm(t('...')))) return
//   const name = await askText(t('...'), 'Vorgabe')   // null bei Abbruch
// Angezeigt werden sie von AskHost.svelte, das einmal in App.svelte steht.

let current = $state(null)

export const asking = {
  get current() {
    return current
  },
}

function open(request) {
  return new Promise((resolve) => {
    // Eine offene Frage wird als abgebrochen beantwortet, bevor die neue erscheint.
    if (current) current.resolve(current.kind === 'text' ? null : false)
    current = { ...request, resolve }
  })
}

export function askConfirm(message, { okLabel = '', danger = false } = {}) {
  return open({ kind: 'confirm', message, okLabel, danger })
}

export function askText(message, initial = '', { password = false } = {}) {
  return open({ kind: 'text', message, initial, password })
}

// answer schließt die Frage mit dem Ergebnis.
export function answer(value) {
  const c = current
  current = null
  c?.resolve(value)
}
