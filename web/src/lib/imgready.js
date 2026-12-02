// imgready ist eine Svelte-Aktion für Vorschaubilder: das Bild bekommt data-img="loading",
// "ok" oder "error". theme.css blendet es aus, solange es nicht geladen ist, damit der Browser
// nie seinen Platzhalter für kaputte Bilder zeigt (etwa während eines zweiten Versuchs oder
// solange der Server das Vorschaubild noch erzeugt). Wechselt die Adresse, beginnt es neu.
export function imgready(node) {
  const mark = () => {
    node.dataset.img = node.complete ? (node.naturalWidth > 0 ? 'ok' : 'error') : 'loading'
  }
  const ok = () => (node.dataset.img = 'ok')
  const bad = () => (node.dataset.img = 'error')
  node.addEventListener('load', ok)
  node.addEventListener('error', bad)
  mark()
  const mo = typeof MutationObserver === 'function' ? new MutationObserver(mark) : null
  mo?.observe(node, { attributes: true, attributeFilter: ['src', 'srcset'] })
  return {
    destroy() {
      node.removeEventListener('load', ok)
      node.removeEventListener('error', bad)
      mo?.disconnect()
    },
  }
}
