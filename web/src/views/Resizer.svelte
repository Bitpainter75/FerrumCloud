<script>
  // Griff an der Kante einer Leiste: ziehen mit Maus oder Finger, Pfeiltasten bei Fokus,
  // Doppelklick setzt auf die Vorgabe zurück. side sagt, wo die Leiste liegt: "left" heißt, die
  // Leiste steht links vom Griff (Ziehen nach rechts macht sie breiter), "right" umgekehrt.
  import { panelWidth, setPanelWidth, resetPanelWidth, panelSpec } from '../lib/panels.svelte.js'

  let { name, side = 'left', label = '' } = $props()

  let dragging = $state(false)
  let startX = 0
  let startW = 0
  let s = $derived(panelSpec(name))
  let width = $derived(panelWidth(name))

  function down(e) {
    if (e.button !== undefined && e.button !== 0) return
    e.preventDefault()
    dragging = true
    startX = e.clientX
    startW = width
    e.currentTarget.setPointerCapture?.(e.pointerId)
    document.body.classList.add('panel-resizing')
  }

  function move(e) {
    if (!dragging) return
    const dx = e.clientX - startX
    setPanelWidth(name, startW + (side === 'left' ? dx : -dx))
  }

  function up(e) {
    dragging = false
    document.body.classList.remove('panel-resizing')
    e.currentTarget.releasePointerCapture?.(e.pointerId)
  }

  function key(e) {
    const step = e.shiftKey ? 48 : 16
    let d = 0
    if (e.key === 'ArrowLeft') d = side === 'left' ? -step : step
    else if (e.key === 'ArrowRight') d = side === 'left' ? step : -step
    else if (e.key === 'Home') return (e.preventDefault(), setPanelWidth(name, s.min))
    else if (e.key === 'End') return (e.preventDefault(), setPanelWidth(name, s.max))
    else return
    e.preventDefault()
    setPanelWidth(name, width + d)
  }
</script>

<!-- Ein fokussierbarer Trenner ist laut ARIA ein Bedienelement (Fenster-Splitter). -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
<div
  class="resizer {side}"
  class:dragging
  role="separator"
  aria-orientation="vertical"
  aria-label={label}
  aria-valuenow={width}
  aria-valuemin={s.min}
  aria-valuemax={s.max}
  tabindex="0"
  title={label}
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={up}
  ondblclick={() => resetPanelWidth(name)}
  onkeydown={key}
></div>

<style>
  .resizer {
    position: absolute;
    top: 0;
    bottom: 0;
    z-index: 5;
    width: 9px;
    cursor: col-resize;
    touch-action: none;
  }

  /* Innen an der Kante, damit ein Rollbalken der Leiste den Griff nicht abschneidet. */
  .resizer.left {
    right: 0;
  }

  .resizer.right {
    left: 0;
  }

  .resizer::after {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: 4px;
    width: 1px;
    background: transparent;
    transition: background 0.15s;
  }

  .resizer:hover::after,
  .resizer:focus-visible::after,
  .resizer.dragging::after {
    left: 3px;
    width: 3px;
    background: var(--accent);
  }

  .resizer:focus-visible {
    outline: none;
  }

  /* Während des Ziehens: überall der Zeiger zum Verschieben und keine Textauswahl, auch wenn der
     Zeiger den schmalen Griff verlässt. */
  :global(body.panel-resizing),
  :global(body.panel-resizing *) {
    cursor: col-resize !important;
    user-select: none !important;
  }

  /* Auf dem Handy liegen die Leisten als Schublade: kein Griff. */
  @media (max-width: 900px), (pointer: coarse) and (max-width: 1100px) {
    .resizer {
      display: none;
    }
  }
</style>
