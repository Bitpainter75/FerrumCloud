<script>
  // Kachel Suche: ein eigenes Suchfeld über alle Bereiche, darunter die Treffer der globalen Suche
  // (GlobalSearch ohne eigene Karte). Das Feld teilt das Suchwort mit dem Suchfeld der App
  // (globalSearch.query), es gibt also nur eine Suche; Taste "/" setzt den Fokus hierher
  // (data-search-primary). Am Rechner ist es das einzige Suchfeld der Übersicht.
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import GlobalSearch from './GlobalSearch.svelte'
  import { t } from '../../lib/i18n.js'
  import { globalSearch } from '../../lib/searchstore.svelte.js'

  let { modules = null } = $props()

  let query = $derived(globalSearch.query)

  function onkeydown(e) {
    if (e.key === 'Escape' && globalSearch.query) {
      e.preventDefault()
      globalSearch.query = ''
    }
  }

  function clear(e) {
    globalSearch.query = ''
    e.currentTarget.closest('.searchtile')?.querySelector('input')?.focus()
  }
</script>

<div class="searchtile">
  <Tile icon="search" title={t('overview.search.title')}>
    <label class="field">
      <Icon name="search" size={18} />
      <input
        type="search"
        data-global-search
        data-search-primary
        placeholder={t('search.everywhere')}
        aria-label={t('search.everywhere')}
        enterkeyhint="search"
        autocomplete="off"
        bind:value={globalSearch.query}
        {onkeydown}
      />
      {#if query}
        <button class="clear" onclick={clear} title={t('overview.search.clear')} aria-label={t('overview.search.clear')}><Icon name="close" size={16} /></button>
      {:else}
        <kbd>/</kbd>
      {/if}
    </label>
    {#if query.trim().length >= 2}
      <GlobalSearch {query} {modules} bare />
    {:else}
      <p class="dim small hint">{t('overview.search.hint')}</p>
    {/if}
  </Tile>
</div>

<style>
  .field {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    height: 44px;
    margin: 0;
    padding: 0 8px 0 12px;
    box-sizing: border-box;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg);
    color: var(--text-dim);
  }

  .field:focus-within {
    border-color: var(--accent);
  }

  /* 16 px, damit Handys beim Fokus nicht in die Seite zoomen. */
  input {
    flex: 1;
    min-width: 0;
    height: 100%;
    margin: 0;
    padding: 0;
    border: none;
    background: none;
    color: var(--text);
    font-size: 16px;
  }

  input:focus {
    outline: none;
  }

  input::-webkit-search-cancel-button {
    display: none;
  }

  .clear {
    display: inline-flex;
    padding: 6px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text-dim);
  }

  .clear:hover {
    background: var(--surface-2);
    color: var(--text);
  }

  kbd {
    padding: 0 6px;
    border: 1px solid var(--border);
    border-radius: 4px;
    font-family: var(--font-mono);
    font-size: 0.72rem;
  }

  .hint {
    margin: 8px 2px 0;
  }

  .small {
    font-size: 0.85rem;
  }

  @media (max-width: 900px) {
    kbd {
      display: none;
    }
  }
</style>
