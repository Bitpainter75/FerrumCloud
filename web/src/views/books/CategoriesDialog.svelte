<script>
  // Kategorien für mehrere ausgewählte Bücher: je Kategorie ein Kästchen mit drei Zuständen (alle,
  // einige, keines). Ein Klick schaltet zwischen alle und keines; "einige" bleibt, bis man es
  // ändert. Übernommen wird nur, was sich geändert hat (lib/books.js categoryChanges). Neue
  // Kategorien lassen sich gleich anlegen.
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { categoryState, categoryChanges } from '../../lib/books.js'

  let { books = [], categories = [], oncreate, onapply, onclose } = $props()

  const before = {}
  // svelte-ignore state_referenced_locally
  for (const c of categories) before[c.id] = categoryState(books, c.id)
  let choice = $state({ ...before })
  let name = $state('')
  let error = $state('')

  function toggle(id) {
    choice[id] = choice[id] === 'all' ? 'none' : 'all'
  }

  async function create() {
    const n = name.trim()
    if (!n) return
    error = ''
    try {
      const c = await oncreate(n)
      if (c) {
        before[c.id] = 'none'
        choice[c.id] = 'all'
      }
      name = ''
    } catch (err) {
      error = errorText(err)
    }
  }

  let changes = $derived(categoryChanges(before, choice))
</script>

<Dialog title={t('books.cat.forMany', { n: books.length })} {onclose}>
  {#if categories.length}
    <div class="list">
      {#each categories as c (c.id)}
        <label class="row">
          <input
            type="checkbox"
            checked={choice[c.id] === 'all'}
            indeterminate={choice[c.id] === 'some'}
            onchange={() => toggle(c.id)}
          />
          <span>{c.name}</span>
        </label>
      {/each}
    </div>
  {:else}
    <p class="dim">{t('books.cat.none')}</p>
  {/if}
  <div class="new">
    <input bind:value={name} placeholder={t('books.cat.newName')} aria-label={t('books.cat.newName')} onkeydown={(e) => e.key === 'Enter' && (e.preventDefault(), create())} />
    <button onclick={create} disabled={!name.trim()}><Icon name="plus" size={16} />{t('books.cat.create')}</button>
  </div>
  {#if error}<p class="error">{error}</p>{/if}
  {#snippet actions()}
    <button onclick={() => onclose?.()}>{t('files.cancel')}</button>
    <button class="accent" disabled={!changes.add.length && !changes.remove.length} onclick={() => onapply?.(changes)}>{t('docbulk.apply')}</button>
  {/snippet}
</Dialog>

<style>
  .list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-height: 50dvh;
    overflow-y: auto;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 10px;
    margin: 0;
    padding: 6px 4px;
    border-radius: 6px;
  }

  .row:hover {
    background: var(--surface-2);
  }

  .row input {
    width: auto;
    height: auto;
    margin: 0;
  }

  .new {
    display: flex;
    gap: 8px;
    margin-top: 12px;
  }

  .new input {
    flex: 1;
  }

  .new button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
</style>
