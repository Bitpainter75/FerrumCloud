<script>
  // Leiste über dem Inhalt einer Seite, gleich aufgebaut wie in der Ablage: "Neu" am Anfang (Knopf
  // oder Menü), dann eine Karte mit Symbol, Titel und Angaben und rechts die Werkzeuge. Gesucht
  // wird über das eine Suchfeld oben in der Leiste (lib/searchstore.svelte.js). Unter 1100 px
  // bleibt die Kopfleiste darüber damit frei (dort erscheint die Auswahlleiste).
  // Auf dem Handy: "Neu" nur als Symbol. Am Rechner ab 1100 px steht die Leiste in der Kopfleiste
  // (HeaderSlot), dort ersetzt eine Auswahl sie ganz.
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
  } = $props()
</script>

<HeaderSlot>
<div class="pagebar">
  {#if newItems}
    <span class="pb-new" data-write>
      <Menu items={newItems} label={newLabel}>
        {#snippet trigger()}<span class="new-btn" title={newLabel}><Icon name="plus" size={20} /><span class="lbl">{newLabel}</span></span>{/snippet}
      </Menu>
    </span>
  {:else if onnew}
    <button class="pb-new new-btn" data-write onclick={onnew} title={newLabel}><Icon name="plus" size={20} /><span class="lbl">{newLabel}</span></button>
  {/if}
  <div class="pb-title card">
    {#if icon}<span class="ico"><Icon name={icon} size={18} /></span>{/if}
    <strong>{title}</strong>
    {@render info?.()}
  </div>
  {#if tools}
    <div class="pb-tools card">{@render tools()}</div>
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

  .pb-title strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .ico {
    display: inline-flex;
    color: var(--text-dim);
  }

  .pb-tools {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 4px 6px;
  }

  /* Werkzeuge einheitlich: Knöpfe ohne eigene Fläche, Auswahlfelder schlank. */
  .pb-tools :global(button:not(.accent)) {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 8px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
  }

  .pb-tools :global(button:not(.accent):hover) {
    background: var(--surface-2);
  }

  .pb-tools :global(select) {
    height: 34px;
    padding-top: 4px;
    padding-bottom: 4px;
  }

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
