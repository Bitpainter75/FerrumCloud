<script>
  // Auswahl eines Korrespondenten mit Suchfeld; ein neuer Name lässt sich gleich anlegen.
  import { docData, addCorrespondent } from '../../lib/docstore.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'
  import { floating } from '../../lib/floating.js'

  let { value = 0, onchange, disabled = false } = $props()

  let query = $state('')
  let open = $state(false)
  let error = $state('')
  let root
  let input = $state(null)
  let drop = $state(null)

  let current = $derived(docData.correspondents.find((c) => c.id === value))
  let matches = $derived(
    docData.correspondents.filter((c) => c.name.toLowerCase().includes(query.trim().toLowerCase())).slice(0, 12),
  )
  let exact = $derived(docData.correspondents.some((c) => c.name.toLowerCase() === query.trim().toLowerCase()))

  function choose(id) {
    onchange(id)
    query = ''
    open = false
  }

  async function create() {
    error = ''
    try {
      const c = await addCorrespondent(query)
      choose(c.id)
    } catch (err) {
      error = errorText(err)
    }
  }

  function onkey(e) {
    if (e.key === 'Enter') {
      e.preventDefault()
      if (matches.length && query.trim()) choose(matches[0].id)
      else if (query.trim() && !exact) create()
    } else if (e.key === 'Escape' && open) {
      // Nur die Liste schließen, nicht den Dialog darum.
      e.stopPropagation()
      open = false
    }
  }

  // Die Liste hängt am Ende der Seite (lib/floating.js): ein Druck außerhalb von Feld und Liste
  // schließt sie.
  function onwindowdown(e) {
    if (open && root && !root.contains(e.target) && !drop?.contains(e.target)) open = false
  }
</script>

<svelte:window onpointerdown={onwindowdown} />

<div class="picker" bind:this={root}>
  {#if disabled}
    <div class="static">{current ? current.name : t('docs.noCorrespondent')}</div>
  {:else}
    <input
      bind:this={input}
      bind:value={query}
      placeholder={current ? current.name : t('docs.chooseCorrespondent')}
      class:has={!!current}
      onfocus={() => (open = true)}
      oninput={() => (open = true)}
      onkeydown={onkey}
      aria-label={t('docs.correspondent')}
    />
    {#if open}
      <div class="drop card" bind:this={drop} use:floating={input} role="listbox" tabindex="-1" onmousedown={(e) => e.preventDefault()}>
        {#if value}
          <button type="button" class="opt dim" onclick={() => choose(0)}>{t('docs.noCorrespondent')}</button>
        {/if}
        {#each matches as c (c.id)}
          <button type="button" class="opt" class:on={c.id === value} onclick={() => choose(c.id)}>{c.name}</button>
        {/each}
        {#if query.trim() && !exact}
          <button type="button" class="opt new" onclick={create}>{t('docs.createCorrespondent', { name: query.trim() })}</button>
        {/if}
      </div>
    {/if}
  {/if}
  {#if error}<p class="error small">{error}</p>{/if}
</div>

<style>
  .picker {
    position: relative;
  }

  input {
    margin: 0;
  }

  input.has::placeholder {
    color: var(--text);
    opacity: 1;
  }

  .static {
    padding: 8px 0;
  }

  /* Lage, Breite und Höhe setzt lib/floating.js (fest, am Ende der Seite). */
  .drop {
    max-height: 260px;
    overflow-y: auto;
    padding: 4px;
    box-shadow: var(--shadow);
  }

  .opt {
    display: block;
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

  .opt.on {
    color: var(--accent);
    font-weight: 600;
  }

  .opt.new {
    color: var(--accent);
  }

  .small {
    font-size: 0.78rem;
  }
</style>
