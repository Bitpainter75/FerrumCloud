<script>
  // Aktionen zur Auswahl, einheitlich für Ablage und Dokumente: Zahl, Knöpfe (als children, je mit
  // Symbol und Beschriftung in <span class="lbl">), am Ende Auswahl aufheben. Steht in der
  // Kopfleiste. Reicht der Platz nicht, verschwinden Beschriftungen nach Wichtigkeit: jeder Knopf
  // trägt data-prio (1 am wichtigsten, ohne Angabe 5); zuerst fallen die mit der höchsten Zahl weg,
  // bis die Leiste passt. Ohne Beschriftung bleibt der Tooltip.
  import { onMount } from 'svelte'
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.js'
  import { labelCutoff } from '../lib/selectionbar.js'

  let { label, onclear, children } = $props()
  let el = $state(null)

  function fit() {
    if (!el) return
    const buttons = [...el.querySelectorAll('button')].filter((b) => b.querySelector('.lbl'))
    for (const b of buttons) b.classList.remove('nolbl')
    // Breite mit allen Beschriftungen, für die Kopfleiste (AppFrame entscheidet damit, ob die
    // Werkzeuge der Seite daneben Platz haben).
    el.dataset.full = String(el.scrollWidth)
    const prios = buttons.map((b) => Number(b.dataset.prio) || 5)
    const fits = () => el.scrollWidth <= el.clientWidth + 1
    const cut = labelCutoff(prios, (limit) => {
      buttons.forEach((b, i) => b.classList.toggle('nolbl', prios[i] > limit))
      return fits()
    })
    buttons.forEach((b, i) => b.classList.toggle('nolbl', prios[i] > cut))
  }

  let frame = 0
  function schedule() {
    cancelAnimationFrame(frame)
    frame = requestAnimationFrame(fit)
  }

  onMount(() => {
    schedule()
    const ro = new ResizeObserver(schedule)
    ro.observe(el.parentElement || el)
    const mo = new MutationObserver(schedule)
    mo.observe(el, { childList: true, subtree: true, characterData: true })
    return () => {
      ro.disconnect()
      mo.disconnect()
      cancelAnimationFrame(frame)
    }
  })
</script>

<div class="selbar" role="toolbar" aria-label={label} bind:this={el}>
  <span class="count">{label}</span>
  {@render children?.()}
  <button class="clear" title={t('select.none')} aria-label={t('select.none')} onclick={onclear}><Icon name="close" size={16} /></button>
</div>

<style>
  .selbar {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: 4px;
    min-width: 0;
    max-width: 100%;
    overflow-x: auto;
    padding: 3px 4px 3px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius-lg, 12px);
    background: var(--surface);
    scrollbar-width: thin;
  }

  /* Die Anzahl in Akzentfarbe zeigt, dass eine Auswahl läuft; die Knöpfe ohne eigene Fläche wie
     in einer Werkzeugleiste, hinterlegt erst beim Darüberfahren. */
  .count {
    margin-right: 6px;
    color: var(--accent);
    font-weight: 600;
    white-space: nowrap;
  }

  /* Auf dem Handy keine Anzahl: der Platz gehört den Knöpfen (die Zahl steht weiter im
     aria-label der Leiste). */
  @media (max-width: 900px) {
    .count {
      display: none;
    }

    .selbar {
      padding-left: 4px;
    }
  }

  .selbar :global(button) {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 9px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
    white-space: nowrap;
  }

  .selbar :global(button:hover) {
    background: var(--surface-2);
  }

  .selbar :global(.nolbl .lbl) {
    display: none;
  }

  .selbar :global(.sep) {
    flex: none;
    width: 1px;
    height: 22px;
    background: var(--border);
  }

  .selbar :global(.danger-text) {
    color: var(--danger);
  }

  .clear {
    border: none;
    background: none;
    color: var(--text-dim);
  }
</style>
