<script>
  // Auswahlkreis auf Kacheln, gestaltet wie in der Galerie von FerrumPix: sichtbar ist ein Kreis
  // von 22 px oben rechts, die Trefferfläche darum ist 28 px groß. Nicht ausgewählt erscheint er
  // erst beim Überfahren der Kachel (die Kachel setzt dafür die Klasse "sel-host"), auf Geräten
  // ohne Maus und während einer Auswahl immer. Ausgewählt: Akzentfläche mit kräftigem Haken.
  import Icon from './Icon.svelte'

  let { on = false, label = '', onclick, visible = false, style = '' } = $props()
</script>

<button
  type="button"
  class="sel-dot"
  class:on
  class:visible
  {style}
  aria-pressed={on}
  aria-label={label}
  title={label}
  onclick={(e) => {
    e.stopPropagation()
    onclick?.(e)
  }}
  ondblclick={(e) => e.stopPropagation()}
>
  <span class="dot">{#if on}<Icon name="check-bold" size={16} />{/if}</span>
</button>

<style>
  .sel-dot {
    position: absolute;
    top: 5px;
    right: 5px;
    z-index: 2;
    width: 28px;
    height: 28px;
    padding: 0;
    border: 0;
    border-radius: 14px;
    background: transparent;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .dot {
    width: 22px;
    height: 22px;
    border-radius: 11px;
    box-sizing: border-box;
    background: rgb(16 22 27 / 0.8);
    border: 1px solid var(--border-strong, rgb(255 255 255 / 0.35));
    color: var(--accent-text);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    opacity: 0;
    transition: opacity 0.1s, background 0.1s, border-color 0.1s;
  }

  .sel-dot:hover .dot {
    border-color: var(--accent);
  }

  :global(.sel-host:hover) .dot,
  :global(.sel-host:focus-within) .dot,
  .visible .dot,
  .on .dot,
  .sel-dot:focus-visible .dot {
    opacity: 1;
  }

  .on .dot {
    background: var(--accent);
    border-color: var(--accent);
  }

  @media (hover: none) {
    .dot {
      opacity: 1;
    }
  }
</style>
