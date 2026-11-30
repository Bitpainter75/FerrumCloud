<script module>
  // Offene Dialoge von unten nach oben: ESC schließt nur den obersten, sonst schlösse ein
  // Unterdialog (etwa Zuschnitt im PDF-Editor) gleich alle darunter mit.
  const stack = []
</script>

<script>
  // Ein schlichter Dialog über der Seite. Schließt mit ESC, mit dem Knopf oben und mit einem
  // Klick auf den Hintergrund. Auf dem Handy füllt er die Breite und sitzt unten. Breite in drei
  // Stufen: normal für kurze Rückfragen, wide für Formulare, large für große Formulare mit
  // Vorschau oder Vergleich.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'

  let { title, onclose, children, actions, wide = false, large = false } = $props()

  const token = {}
  onMount(() => {
    stack.push(token)
    return () => {
      const i = stack.indexOf(token)
      if (i >= 0) stack.splice(i, 1)
    }
  })

  // Schließen per Klick auf den Hintergrund nur, wenn auch das Drücken dort begann. Sonst
  // schlösse ein Markieren im Eingabefeld, das außerhalb des Dialogs losgelassen wird, den
  // Dialog: der Browser meldet den Klick dann auf dem gemeinsamen Vorfahren, dem Hintergrund.
  let downOnBackdrop = false

  function backdropDown(e) {
    downOnBackdrop = e.target === e.currentTarget
  }

  function backdropClick(e) {
    if (downOnBackdrop && e.target === e.currentTarget) onclose?.()
    downOnBackdrop = false
  }

  function onkey(e) {
    if (e.key === 'Escape' && stack[stack.length - 1] === token) onclose?.()
  }
</script>

<svelte:window onkeydown={onkey} />

<!-- svelte-ignore a11y_click_events_have_key_events -->
<div class="backdrop" role="presentation" onpointerdown={backdropDown} onclick={backdropClick}>
  <div class="dialog card" class:wide class:large role="dialog" aria-modal="true" aria-label={title}>
    <header>
      <h2>{title}</h2>
      <button class="icon" onclick={() => onclose?.()} aria-label="close"><Icon name="close" /></button>
    </header>
    <div class="body">{@render children?.()}</div>
    {#if actions}<footer>{@render actions()}</footer>{/if}
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    z-index: 50;
    display: grid;
    place-items: center;
    padding: 16px;
    background: rgb(0 0 0 / 0.55);
  }

  .dialog {
    width: 100%;
    max-width: 480px;
    max-height: calc(100dvh - 32px);
    display: flex;
    flex-direction: column;
    padding: 0;
  }

  .dialog.wide {
    max-width: 880px;
  }

  .dialog.large {
    max-width: 1100px;
  }

  header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 12px 0 16px;
  }

  header h2 {
    margin: 0;
  }

  .body {
    padding: 12px 16px;
    overflow: auto;
  }

  footer {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    padding: 12px 16px;
    border-top: 1px solid var(--border);
  }

  .icon {
    border: none;
    background: none;
    padding: 6px;
    color: var(--text-dim);
  }

  @media (max-width: 720px) {
    .backdrop {
      place-items: end stretch;
      padding: 0;
    }

    .dialog,
    .dialog.wide,
    .dialog.large {
      max-width: none;
      border-radius: var(--radius) var(--radius) 0 0;
      padding-bottom: env(safe-area-inset-bottom);
    }
  }
</style>
