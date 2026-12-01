<script>
  // Leiste über dem Inhalt einer Seite, gleich aufgebaut wie in der Ablage: "Neu" am Anfang (Knopf
  // oder Menü), dann eine Karte mit Symbol, Titel und Angaben und rechts die Werkzeuge. Gesucht
  // wird über das eine Suchfeld oben in der Leiste (lib/searchstore.svelte.js). Unter 1100 px
  // bleibt die Kopfleiste darüber damit frei (dort erscheint die Auswahlleiste).
  // Auf dem Handy: "Neu" nur als Symbol. Am Rechner ab 1100 px steht die Leiste in der Kopfleiste
  // (HeaderSlot), dort ersetzt eine Auswahl sie ganz. tools: Knöpfe, Menüs und Auswahlfelder als
  // direkte Kinder, die Werkzeuggruppe trennt sie mit Linien. onback: Knopf "Zurück" vorn in der
  // Titelkarte (Unterseiten wie Album, Tag-Editor), statt eines eigenen Knopfs im Inhalt.
  import { t } from '../lib/i18n.js'
  import Icon from './Icon.svelte'
  import HeaderSlot from './HeaderSlot.svelte'
  import Menu from './Menu.svelte'

  let {
    icon = '',
    title = '',
    newLabel = '',
    onnew = null,
    newItems = null,
    info = null,
    tools = null,
    onback = null,
    backLabel = '',
  } = $props()

  // Platz in der Leiste (Patrick, 2026-12-01): die Karte mit dem Titel nimmt nur, was sie braucht,
  // die Werkzeuge ihre natürliche Breite. Passt die Reihe nicht (der Titel ist schon auf seiner
  // Mindestbreite), fallen erst die Beschriftungen der Werkzeuge weg (Stufe 1), dann die von "Neu"
  // (Stufe 2), statt dass etwas abgeschnitten wird. need[i] ist die Breite, mit der Stufe i
  // überlief; ist so viel Platz wieder da, kommen die Beschriftungen zurück.
  let bar = $state(null)
  let level = $state(0)
  const need = []

  function measure() {
    if (!bar) return
    const avail = bar.clientWidth
    if (bar.scrollWidth > avail + 1 && level < 2) {
      need[level] = bar.scrollWidth
      level++
      // Nach dem Umschalten noch einmal messen: vielleicht reicht auch diese Stufe nicht.
      requestAnimationFrame(measure)
      return
    }
    while (level > 0 && need[level - 1] !== undefined && need[level - 1] <= avail) level--
  }

  $effect(() => {
    if (!bar || typeof ResizeObserver === 'undefined') return
    const ro = new ResizeObserver(() => measure())
    ro.observe(bar)
    for (const el of bar.children) ro.observe(el)
    measure()
    return () => ro.disconnect()
  })
</script>

<HeaderSlot>
<div class="pagebar" class:lv1={level >= 1} class:lv2={level >= 2} bind:this={bar}>
  {#if newItems}
    <span class="pb-new" data-write>
      <Menu items={newItems} label={newLabel}>
        {#snippet trigger()}<span class="new-btn" title={newLabel}><Icon name="plus" size={20} /><span class="lbl">{newLabel}</span></span>{/snippet}
      </Menu>
    </span>
  {:else if onnew}
    <button class="pb-new new-btn" data-write onclick={onnew} title={newLabel}><Icon name="plus" size={20} /><span class="lbl">{newLabel}</span></button>
  {/if}
  <div class="pb-title card" class:has-back={!!onback}>
    {#if onback}<button class="pb-back" title={backLabel || t('music.back')} aria-label={backLabel || t('music.back')} onclick={onback}><Icon name="chevron-left" size={18} /></button>{/if}
    {#if icon}<span class="ico"><Icon name={icon} size={18} /></span>{/if}
    <strong>{title}</strong>
    {@render info?.()}
  </div>
  {#if tools}
    <div class="pb-tools tool-group card">{@render tools()}</div>
  {/if}
</div>
</HeaderSlot>

<style>
  /* Hülle des Knopfs "Neu" als Flex-Element: als Inline-Element brachte sie eine Textzeile mit
     Unterlänge mit, der Knopf saß dann versetzt und war nicht so hoch wie die Leiste. */
  .pb-new {
    display: flex;
  }

  .pagebar {
    display: flex;
    align-items: stretch;
    gap: 10px;
    margin-bottom: 10px;
  }

  .new-btn {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: var(--bar-h, 44px);
    box-sizing: border-box;
    padding: 0 20px 0 16px;
    border: none;
    border-radius: var(--radius);
    background: var(--accent);
    color: var(--accent-text);
    font-weight: 600;
    cursor: pointer;
    white-space: nowrap;
  }

  .pb-title {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: var(--bar-h, 44px);
    padding: 4px 12px;
    overflow: hidden;
  }

  /* Am Rechner mit einer Reihe: der Titel nimmt nur, was er braucht, die Werkzeuge stehen direkt
     dahinter, der Rest der Reihe bleibt frei bis zu Glocke und Konto ([Neu] [Ort] [Werkzeuge] ...).
     Wird es eng, schrumpft der Titel bis auf eine Mindestbreite und kürzt mit Auslassung. */
  @media (min-width: 1100px) {
    .pb-title {
      flex: 0 1 auto;
      min-width: min(160px, 100%);
    }
  }

  /* Auswahlfelder in den Werkzeugen nicht breiter als nötig: das längste Element einer Liste (etwa
     ein Interpret) bestimmte sonst die Breite. */
  .pb-tools > :global(select) {
    max-width: 14em;
    text-overflow: ellipsis;
  }

  .pb-tools > :global(*) {
    flex-shrink: 0;
  }

  /* Zu wenig Platz: erst die Beschriftungen der Werkzeuge, dann die von "Neu". */
  .lv1 .pb-tools :global(.lbl) {
    display: none;
  }

  .lv2 .new-btn .lbl {
    display: none;
  }

  .lv2 .new-btn {
    padding: 0 12px;
  }

  .pb-title strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* Zurück: über die ganze Höhe der Karte, durch eine Linie vom Titel getrennt. */
  .pb-title.has-back {
    padding-left: 0;
  }

  .pb-back {
    align-self: stretch;
    display: inline-flex;
    align-items: center;
    padding: 0 10px;
    margin: -4px 2px -4px 0;
    border: none;
    border-right: 1px solid var(--border);
    border-radius: var(--radius) 0 0 var(--radius);
    background: none;
    color: var(--text);
    cursor: pointer;
  }

  .pb-back:hover:not(:disabled) {
    background: var(--surface-2);
    border-color: var(--border);
  }

  .ico {
    display: inline-flex;
    color: var(--text-dim);
  }

  /* Werkzeuge: eine Werkzeuggruppe (.tool-group in lib/theme.css) wie in der Ablage, mit Linien
     zwischen Knöpfen und Menüs. */

  @media (max-width: 900px) {
    .pagebar {
      flex-wrap: wrap;
    }

    .new-btn {
      padding: 0 12px;
    }

    .new-btn .lbl {
      display: none;
    }

    /* Auf dem Handy genau so hoch wie der Knopf "Neu" (--bar-h), als feste Höhe statt
       Mindesthöhe: mit größerer Schrift des Systems (Textskalierung) wuchsen Titel und Werkzeuge
       sonst auf 52 bis 64 px, der Knopf blieb bei 44. Was nicht passt, rollt seitlich; die Menüs
       hängen am Ende der Seite (Menu.svelte), ein Rand mit overflow schneidet sie nicht ab. */
    .pb-title,
    .pb-tools {
      height: var(--bar-h, 44px);
      min-height: 0;
    }

    .pb-tools {
      flex-wrap: nowrap;
      max-width: 100%;
      overflow-x: auto;
      overflow-y: hidden;
      scrollbar-width: none;
    }

    .pb-tools > :global(*) {
      flex-shrink: 0;
      max-height: 100%;
    }

    .pb-title {
      white-space: nowrap;
    }

    .pb-tools :global(.menu-root > button.trigger) {
      padding: 0;
    }
  }

  /* Auf dem Rechner überall dieselbe Höhe wie die Leisten von Ablage und Lesezeichen. */
  @media (min-width: 901px) {
    .pagebar {
      height: var(--bar-h, 44px);
    }

    .pb-title {
      min-height: 0;
      white-space: nowrap;
    }
  }
</style>
