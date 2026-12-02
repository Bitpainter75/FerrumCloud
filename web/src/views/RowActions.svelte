<script>
  // Zeilenaktionen: eine Reihe kleiner Symbolknöpfe direkt vor dem Knopf "..." einer Listenzeile
  // (Beobachten, Lesezeichen). Nur die wichtigsten Aktionen, nie Löschen; das Menü "..." und das
  // Kontextmenü behalten alle Einträge mit Beschriftung. Der Text eines Eintrags steht als Tooltip
  // und aria-label am Knopf.
  //
  // actions: [{ icon, label, action, hidden, disabled }]. Ein Klick erreicht die Zeile nicht.
  // Am Rechner (ab 900 px mit feinem Zeiger) immer sichtbar, gedämpft; bei Mausberührung, Fokus in
  // der Zeile oder Auswahl der Zeile in voller Farbe. Auf dem Handy und mit grobem Zeiger keine
  // Symbole (dort gelten langes Drücken und "..."). Ist die Zeile schmaler als minWidth, fallen die
  // Symbole weg, damit der Text Platz behält. overlay: in Kacheln nur bei Mausberührung, Fokus oder
  // Auswahl sichtbar (die Kachel legt die Lage fest).
  import Icon from './Icon.svelte'

  let { actions = [], minWidth = 480, overlay = false } = $props()

  let node = $state(null)
  let narrow = $state(false)
  let shown = $derived(actions.filter((a) => a && !a.hidden))

  // Die Zeile ist der nächste Eintrag mit data-nav, sonst das Elternelement. Sie bekommt die Klasse
  // ra-host, über die die Farbe bei Mausberührung, Fokus und Auswahl wechselt.
  $effect(() => {
    const host = node?.closest('[data-nav]') || node?.parentElement
    if (!host) return
    host.classList.add('ra-host')
    let ro = null
    if (typeof ResizeObserver !== 'undefined') {
      ro = new ResizeObserver((entries) => {
        const w = entries[0]?.contentRect?.width || 0
        narrow = w > 0 && w < minWidth
      })
      ro.observe(host)
    }
    return () => {
      ro?.disconnect()
      host.classList.remove('ra-host')
    }
  })

  function run(e, a) {
    e.stopPropagation()
    e.preventDefault()
    a.action?.()
  }
</script>

{#if shown.length}
  <span class="row-actions" class:narrow class:overlay bind:this={node} role="group">
    {#each shown as a (a.label)}
      <button
        type="button"
        class="ra"
        title={a.label}
        aria-label={a.label}
        disabled={a.disabled}
        draggable="false"
        onclick={(e) => run(e, a)}
        ondblclick={(e) => e.stopPropagation()}
      ><Icon name={a.icon} size={16} /></button>
    {/each}
  </span>
{/if}

<style>
  .row-actions {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: 2px;
  }

  .ra {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    padding: 0;
    border: 1px solid transparent;
    border-radius: 6px;
    background: none;
    color: var(--text-dim);
    transition: color 0.1s;
  }

  :global(.ra-host:is(:hover, :focus-within, .sel, .on, .active, .picked, [aria-selected='true'])) .ra {
    color: var(--text);
  }

  .ra:hover:not(:disabled),
  .ra:focus-visible {
    border-color: transparent;
    background: var(--surface-3);
    color: var(--accent);
  }

  /* Zu schmal: die Knöpfe fallen weg, der leere Behälter hält seine Spalte im Raster der Zeile. */
  .narrow .ra {
    display: none;
  }

  /* Kacheln: erst bei Mausberührung, Fokus oder Auswahl, mit Fläche, damit nichts durchscheint.
     Die Fläche gleicht die Kachel über --ra-bg an (Vorgabe wie eine Kachel unter der Maus). */
  .overlay {
    padding: 1px;
    border-radius: 8px;
    background: var(--ra-bg, var(--surface-2));
    opacity: 0;
    transition: opacity 0.1s;
  }

  :global(.ra-host:is(:hover, :focus-within, .sel)) .overlay {
    opacity: 1;
  }

  /* Handy und Geräte ohne feinen Zeiger: keine Symbole. */
  @media (max-width: 900px), (pointer: coarse), (pointer: none) {
    .row-actions {
      display: none;
    }
  }
</style>
