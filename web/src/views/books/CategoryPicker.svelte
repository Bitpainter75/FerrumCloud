<script>
  // Kategorien eines Buchs: gewählte als Chips, darunter ein Suchfeld mit Treffern aus den eigenen
  // Kategorien. Gibt es den eingetippten Namen noch nicht, lässt er sich gleich anlegen. Aufbau
  // wie die Schlagworte der Dokumente (docs/TagPicker.svelte), Liste über lib/floating.js.
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { floating } from '../../lib/floating.js'

  // value: Nummern der gewählten Kategorien; categories: alle eigenen ({id, name}).
  // oncreate(name) legt eine an und liefert sie ({id, name}).
  let { value = [], categories = [], onchange, oncreate } = $props()

  let query = $state('')
  let open = $state(false)
  let error = $state('')
  let root
  let field = $state(null)
  let drop = $state(null)

  let chosen = $derived(value.map((id) => categories.find((c) => c.id === id)).filter(Boolean))
  let matches = $derived(
    categories.filter((c) => !value.includes(c.id) && c.name.toLowerCase().includes(query.trim().toLowerCase())).slice(0, 12),
  )
  let exact = $derived(categories.some((c) => c.name.toLowerCase() === query.trim().toLowerCase()))

  function add(id) {
    onchange([...value, id])
    query = ''
  }

  function remove(id) {
    onchange(value.filter((x) => x !== id))
  }

  async function create() {
    error = ''
    try {
      const c = await oncreate(query.trim())
      if (c) add(c.id)
    } catch (err) {
      error = errorText(err)
    }
  }

  function onkey(e) {
    if (e.key === 'Enter') {
      e.preventDefault()
      if (matches.length) add(matches[0].id)
      else if (query.trim() && !exact) create()
    } else if (e.key === 'Backspace' && !query && value.length) {
      remove(value[value.length - 1])
    } else if (e.key === 'Escape' && open) {
      e.stopPropagation()
      open = false
    }
  }

  function onwindowdown(e) {
    if (open && root && !root.contains(e.target) && !drop?.contains(e.target)) open = false
  }
</script>

<svelte:window onpointerdown={onwindowdown} />

<div class="picker" bind:this={root}>
  <div class="field" bind:this={field}>
    {#each chosen as c (c.id)}
      <span class="chip">{c.name}<button type="button" aria-label={t('books.cat.remove', { name: c.name })} onclick={() => remove(c.id)}><Icon name="close" size={12} /></button></span>
    {/each}
    <input
      bind:value={query}
      placeholder={value.length ? '' : t('books.cat.add')}
      onfocus={() => (open = true)}
      oninput={() => (open = true)}
      onkeydown={onkey}
      aria-label={t('books.cat.add')}
    />
  </div>
  {#if open && (matches.length || (query.trim() && !exact))}
    <div class="drop card" bind:this={drop} use:floating={field} role="listbox" tabindex="-1" onmousedown={(e) => e.preventDefault()}>
      {#each matches as c (c.id)}
        <button type="button" class="opt" onclick={() => add(c.id)}><Icon name="tag" size={14} />{c.name}</button>
      {/each}
      {#if query.trim() && !exact}
        <button type="button" class="opt new" onclick={create}><Icon name="plus" size={14} />{t('books.cat.createNamed', { name: query.trim() })}</button>
      {/if}
    </div>
  {/if}
  {#if error}<p class="error small">{error}</p>{/if}
</div>

<style>
  .picker {
    position: relative;
  }

  .field {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px;
    min-height: var(--field-h);
    padding: 4px 8px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--input);
  }

  .field input {
    height: auto;
    flex: 1;
    min-width: 90px;
    width: auto;
    margin: 0;
    padding: 4px 2px;
    border: none;
    background: none;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 2px 4px 2px 9px;
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 0.82rem;
  }

  .chip button {
    display: inline-flex;
    padding: 3px;
    border: none;
    border-radius: 50%;
    background: none;
    color: inherit;
  }

  .drop {
    max-height: 260px;
    overflow-y: auto;
    padding: 4px;
    box-shadow: var(--shadow);
  }

  .opt {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    padding: 7px 8px;
    border: none;
    border-radius: 6px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .opt:hover {
    background: var(--surface-2);
  }

  .opt.new {
    color: var(--accent);
  }

  .small {
    font-size: 0.8rem;
  }
</style>
