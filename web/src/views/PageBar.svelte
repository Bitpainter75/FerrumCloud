<script>
  // Leiste über dem Inhalt einer Seite, gleich aufgebaut wie in der Ablage: "Neu" am Anfang (Knopf
  // oder Menü), dann eine Karte mit Symbol, Titel und Angaben, die Suche der Seite und rechts die
  // Werkzeuge. Die Kopfleiste darüber bleibt damit frei (dort erscheint die Auswahlleiste).
  // Auf dem Handy: "Neu" nur als Symbol, die Suche in einer eigenen Zeile.
  import Icon from './Icon.svelte'
  import Menu from './Menu.svelte'

  let {
    icon = '',
    title = '',
    newLabel = '',
    onnew = null,
    newItems = null,
    search = $bindable(undefined),
    searchPlaceholder = '',
    oninput = null,
    info = null,
    tools = null,
  } = $props()
</script>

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
  {#if search !== undefined}
    <label class="pb-search">
      <Icon name="search" size={18} />
      <input type="search" placeholder={searchPlaceholder} aria-label={searchPlaceholder} bind:value={search} {oninput} />
    </label>
  {/if}
  {#if tools}
    <div class="pb-tools card">{@render tools()}</div>
  {/if}
</div>

<style>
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
    height: 44px;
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
    min-height: 44px;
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

  .pb-search {
    display: flex;
    flex: 0 1 300px;
    align-items: center;
    gap: 8px;
    min-width: 160px;
    height: 44px;
    margin: 0;
    padding: 0 10px 0 14px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--surface);
    color: var(--text-dim);
  }

  .pb-search input {
    flex: 1;
    min-width: 0;
    height: 100%;
    margin: 0;
    padding: 0;
    border: none;
    background: none;
    color: var(--text);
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

    .pb-search {
      flex: 1 1 100%;
      order: 5;
    }

    .pb-tools {
      overflow-x: auto;
    }
  }
</style>
