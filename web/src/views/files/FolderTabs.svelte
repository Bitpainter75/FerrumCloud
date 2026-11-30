<script>
  // Reiterleiste über der Liste der Ablage (Gestaltung "Werkbank"), wie Reiter im Browser. Den
  // Zustand hält die Seite (Files.svelte, Logik in lib/foldertabs.js); hier nur Anzeige und
  // Rückmeldungen: aktivieren, schließen (Kreuz oder Mittelklick), neuer Reiter (Plus).
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { MAX_TABS } from '../../lib/foldertabs.js'

  // model: { tabs: [{ id, area, path }], active }; titleOf(tab) und hintOf(tab) liefern Titel und
  // Hinweis (Bereich und Pfad).
  let { model, titleOf, hintOf, onactivate, onclose, onadd } = $props()

  let canClose = $derived(model.tabs.length > 1)
  let canAdd = $derived(model.tabs.length < MAX_TABS)

  function aux(e, id) {
    if (e.button !== 1) return
    e.preventDefault()
    if (canClose) onclose(id)
  }
</script>

<div class="folder-tabs" role="tablist" aria-label={t('files.tabs.label')}>
  {#each model.tabs as tab (tab.id)}
    {@const on = tab.id === model.active}
    <div
      class="tab"
      class:on
      role="tab"
      tabindex={on ? 0 : -1}
      aria-selected={on}
      title={hintOf(tab)}
      onclick={() => !on && onactivate(tab.id)}
      onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), onactivate(tab.id))}
      onmousedown={(e) => e.button === 1 && e.preventDefault()}
      onauxclick={(e) => aux(e, tab.id)}
    >
      <Icon name="folder" size={14} />
      <span class="title">{titleOf(tab)}</span>
      {#if canClose}
        <button
          class="close"
          title={t('files.tabs.close')}
          aria-label={t('files.tabs.close')}
          onclick={(e) => {
            e.stopPropagation()
            onclose(tab.id)
          }}><Icon name="close" size={12} /></button
        >
      {/if}
    </div>
  {/each}
  <button class="add" title={t('files.tabs.new')} aria-label={t('files.tabs.new')} disabled={!canAdd} onclick={onadd}><Icon name="plus" size={14} /></button>
</div>

<style>
  /* Die Leiste überlappt den oberen Rand der Liste um 1 px, damit der aktive Reiter mit ihr
     verschmilzt; den Abstand darüber regelt die Seite. */
  .folder-tabs {
    display: flex;
    align-items: flex-end;
    gap: 2px;
    flex: none;
    min-width: 0;
    padding: 0 6px;
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: thin;
    margin-bottom: calc(-1px - var(--folder-tabs-gap, 0px));
    position: relative;
    z-index: 1;
  }

  .tab {
    display: inline-flex;
    flex: 0 1 200px;
    align-items: center;
    gap: 6px;
    min-width: 90px;
    height: 34px;
    padding: 0 6px 0 12px;
    border: 1px solid transparent;
    border-bottom: none;
    border-top: 2px solid transparent;
    border-radius: 8px 8px 0 0;
    color: var(--text-dim);
    font-size: 0.85rem;
    cursor: pointer;
    user-select: none;
  }

  .tab:hover {
    background: var(--surface-2);
    color: var(--text);
  }

  .tab.on {
    background: var(--surface);
    color: var(--text);
    border-color: var(--border);
    border-top: 2px solid var(--accent);
    cursor: default;
  }

  .tab.on :global(svg) {
    color: var(--accent);
  }

  .tab:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }

  .title {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .close {
    display: inline-flex;
    flex: none;
    padding: 3px;
    border: none;
    border-radius: 4px;
    background: none;
    color: var(--text-dim);
    opacity: 0;
  }

  .tab:hover .close,
  .tab.on .close,
  .close:focus-visible {
    opacity: 1;
  }

  .close:hover {
    background: var(--surface-3);
    color: var(--text);
  }

  .add {
    display: inline-flex;
    flex: none;
    align-self: center;
    padding: 6px;
    margin-left: 2px;
    border: none;
    border-radius: 6px;
    background: none;
    color: var(--text-dim);
  }

  .add:hover:not(:disabled) {
    background: var(--surface-2);
    color: var(--text);
  }

  .add:disabled {
    opacity: 0.4;
  }
</style>
