<script>
  // Dokumente als Anhang wählen ("Aus den Dokumenten"): Suche über die Sicht Dokumente (nur
  // Dokumente, die das Konto lesen darf), Titel, Korrespondent, Datum und kleines Vorschaubild,
  // Mehrfachauswahl. onpick(ids) bekommt die Nummern in der Reihenfolge der Wahl.
  import { onMount, onDestroy } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { listDocs, listCorrespondents, docTitle, docThumbUrl, formatDocDate } from '../../lib/docs.js'
  import { hasThumb } from '../../lib/files.js'
  import { listnav } from '../../lib/listnav.js'

  let { onpick, onclose } = $props()

  let query = $state('')
  let items = $state([])
  let total = $state(0)
  let loading = $state(false)
  let error = $state('')
  let chosen = $state([])
  let names = $state({})
  let failed = $state({})
  let timer = 0
  let searchEl = $state(null)
  let seq = 0

  async function load() {
    const my = ++seq
    loading = true
    try {
      const res = await listDocs({ q: query.trim(), limit: 50 })
      if (my !== seq) return
      items = res.items || []
      total = res.total || 0
      error = ''
    } catch (err) {
      if (my === seq) error = errorText(err)
    } finally {
      if (my === seq) loading = false
    }
  }

  function typed() {
    clearTimeout(timer)
    timer = setTimeout(load, 250)
  }

  onMount(async () => {
    load()
    searchEl?.focus()
    try {
      const list = await listCorrespondents()
      names = Object.fromEntries((list || []).map((c) => [c.id, c.name]))
    } catch {
      names = {}
    }
  })
  onDestroy(() => clearTimeout(timer))

  function toggle(id) {
    chosen = chosen.includes(id) ? chosen.filter((x) => x !== id) : [...chosen, id]
  }

  function confirm() {
    if (chosen.length) onpick(chosen)
  }
</script>

<Dialog title={t('mailclient.compose.fromDocs')} wide {onclose}>
  <input class="search" type="search" placeholder={t('docpick.search')} bind:value={query} oninput={typed} bind:this={searchEl} />
  {#if error}<p class="error">{error}</p>{/if}
  <div class="list" role="listbox" aria-multiselectable="true" use:listnav={{ activate: false }}>
    {#each items as d (d.id)}
      <button type="button" class="row" class:on={chosen.includes(d.id)} data-nav role="option" aria-selected={chosen.includes(d.id)} onclick={() => toggle(d.id)}>
        <span class="check"><Icon name={chosen.includes(d.id) ? 'check-square' : 'box'} size={18} /></span>
        <span class="thumb">
          {#if hasThumb(d.path) && !failed[d.id]}
            <img src={docThumbUrl(d.id, 128, d.mtime)} alt="" loading="lazy" onerror={() => (failed = { ...failed, [d.id]: true })} />
          {:else}
            <Icon name="file-text" size={20} />
          {/if}
        </span>
        <span class="text">
          <strong>{docTitle(d)}</strong>
          <span class="dim small">
            {#if d.correspondentId && names[d.correspondentId]}{names[d.correspondentId]}{/if}
            {#if d.date}<span> {formatDocDate(d.date)}</span>{/if}
          </span>
        </span>
      </button>
    {:else}
      {#if !loading}<p class="dim empty">{t('docpick.none')}</p>{/if}
    {/each}
    {#if total > items.length}<p class="dim small more">{t('docpick.more', { n: total - items.length })}</p>{/if}
  </div>

  {#snippet actions()}
    <span class="grow dim small">{chosen.length ? t('docpick.chosen', { n: chosen.length }) : ''}</span>
    <button type="button" onclick={onclose}>{t('files.cancel')}</button>
    <button type="button" class="accent" disabled={!chosen.length} onclick={confirm}><Icon name="paperclip" size={16} /> {t('docpick.attach')}</button>
  {/snippet}
</Dialog>

<style>
  .search {
    width: 100%;
    margin-bottom: 10px;
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-height: 200px;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    text-align: left;
    padding: 6px 8px;
    background: transparent;
    border: 1px solid transparent;
    border-radius: var(--radius-sm, 8px);
  }

  .row:hover {
    background: var(--hover);
  }

  .row.on {
    border-color: var(--accent);
  }

  .check {
    display: inline-flex;
    color: var(--accent);
  }

  .thumb {
    width: 40px;
    height: 48px;
    flex: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    border-radius: 4px;
    background: var(--input);
  }

  .thumb img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .text strong {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 500;
  }

  .small {
    font-size: 0.8rem;
  }

  .empty,
  .more {
    padding: 8px;
  }

  .grow {
    flex: 1;
  }
</style>
