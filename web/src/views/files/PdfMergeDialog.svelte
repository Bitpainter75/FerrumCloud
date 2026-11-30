<script>
  // Mehrere PDF zu einer neuen Datei zusammenführen. Reihenfolge per Ziehen (Maus) oder mit den
  // Pfeilknöpfen (Finger); die neue Datei entsteht im aktuellen Ordner.
  import { untrack } from 'svelte'
  import Dialog from './Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { mergePdf, moveItem, stem } from '../../lib/pdf.js'

  let { area, dir, items, onclose, ondone } = $props()

  // Startwerte aus der Auswahl; danach gehört die Reihenfolge dem Dialog.
  const start = untrack(() => items.map((it) => ({ path: it.path, name: it.name })))
  let list = $state(start)
  let name = $state(t('pdf.mergedName', { name: stem(start[0]?.name) }))
  let busy = $state(false)
  let error = $state('')
  let dragFrom = $state(-1)

  function shift(i, delta) {
    list = moveItem(list, i, i + delta)
  }

  function drop(e, to) {
    e.preventDefault()
    if (dragFrom >= 0) list = moveItem(list, dragFrom, to)
    dragFrom = -1
  }

  async function submit(e) {
    e?.preventDefault()
    busy = true
    error = ''
    try {
      const res = await mergePdf({ area, paths: list.map((x) => x.path), dir, name: name.trim() })
      ondone?.([res.path])
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('pdf.mergeTitle', { n: list.length })} {onclose} wide>
  <p class="dim">{t('pdf.mergeHint')}</p>
  <ol class="list">
    {#each list as it, i (it.path)}
      <li
        draggable="true"
        ondragstart={() => (dragFrom = i)}
        ondragover={(e) => e.preventDefault()}
        ondrop={(e) => drop(e, i)}
        ondragend={() => (dragFrom = -1)}
      >
        <span class="grip"><Icon name="grip" size={16} /></span>
        <span class="nm" title={it.path}>{it.name}</span>
        <button onclick={() => shift(i, -1)} disabled={i === 0} aria-label={t('pdf.moveLeft')}><Icon name="chevron-up" size={16} /></button>
        <button class="down" onclick={() => shift(i, 1)} disabled={i === list.length - 1} aria-label={t('pdf.moveRight')}><Icon name="chevron-up" size={16} /></button>
      </li>
    {/each}
  </ol>
  <form id="pdf-merge" onsubmit={submit}>
    <label>{t('pdf.newName')}<input bind:value={name} required /></label>
  </form>
  {#if error}<p class="error">{error}</p>{/if}
  {#snippet actions()}
    <button onclick={onclose}>{t('pdf.cancel')}</button>
    <button class="accent" type="submit" form="pdf-merge" disabled={busy || list.length < 2}><Icon name="merge" size={16} /> {t('pdf.merge')}</button>
  {/snippet}
</Dialog>

<style>
  .list {
    margin: 0 0 12px;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 8px;
    border: 1px solid var(--border);
    border-radius: 8px;
    margin-bottom: 6px;
    background: var(--surface);
  }

  .grip {
    color: var(--text-dim);
    cursor: grab;
  }

  .nm {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  li button {
    display: inline-flex;
    padding: 4px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .down :global(svg) {
    transform: rotate(180deg);
  }
</style>
