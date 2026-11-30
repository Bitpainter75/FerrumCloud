<script>
  // Ordner des Kontos für eine Bibliothek (Musik, Bücher): welche Ordner der Ablage sie einliest
  // (mit Unterordnern). Laden und Speichern kommen als Props, Vorgabe sind die Musikordner.
  // Hinzufügen über die Ordnerwahl der Ablage, Entfernen je Eintrag; jede Änderung wird gleich
  // gespeichert. Ordner, die es nicht mehr gibt oder die nicht lesbar sind, bleiben mit Hinweis.
  import { onMount } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { getRoots, putRoots, rootLabel, addRoot } from '../../lib/music.js'

  let { onclose, onchange, load = getRoots, store = putRoots, title = t('roots.title'), hint = t('roots.hint'), none = t('roots.none') } = $props()

  let roots = $state([])
  let areas = $state([])
  let picking = $state(false)
  let error = $state('')
  let loaded = $state(false)

  onMount(async () => {
    try {
      const [r, a] = await Promise.all([load(), get('/m/files/areas')])
      roots = r.roots || []
      areas = a || []
    } catch (err) {
      error = errorText(err)
    } finally {
      loaded = true
    }
  })

  async function save(next) {
    error = ''
    try {
      roots = (await store(next)).roots || []
      onchange?.(roots)
    } catch (err) {
      error = errorText(err)
    }
  }

  function chosen(area, path) {
    picking = false
    save(addRoot(roots, area, path))
  }
</script>

<Dialog {title} wide {onclose}>
  <p class="dim small">{hint}</p>
  {#if loaded && !roots.length}<p class="dim">{none}</p>{/if}
  <ul class="roots">
    {#each roots as r, i (r.area + ':' + r.path)}
      <li class:bad={!r.ok}>
        <Icon name="folder" size={16} />
        <span class="grow">
          {rootLabel(r, areas)}
          {#if !r.ok}<span class="small warn">{' '}{t('roots.missing')}</span>{/if}
        </span>
        <button class="ib" title={t('roots.remove')} aria-label={t('roots.remove')} onclick={() => save(roots.filter((_, j) => j !== i))}><Icon name="close" size={14} /></button>
      </li>
    {/each}
  </ul>
  {#if error}<p class="error">{error}</p>{/if}
  <div class="btns">
    <button disabled={!areas.length} onclick={() => (picking = true)}><Icon name="plus" size={14} /> {t('roots.add')}</button>
    <span class="grow"></span>
    <button class="primary" onclick={onclose}>{t('tags.close')}</button>
  </div>
</Dialog>

{#if picking}
  <MoveDialog
    {areas}
    startArea={areas.find((a) => a.own)?.id || areas[0]?.id}
    startPath=""
    title={t('roots.add')}
    confirmLabel={t('roots.choose')}
    onconfirm={chosen}
    onclose={() => (picking = false)}
  />
{/if}

<style>
  .roots {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin: 10px 0;
    padding: 0;
    list-style: none;
  }

  .roots li {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 8px;
    border-radius: 6px;
    background: var(--surface-2);
  }

  .roots li.bad {
    opacity: 0.75;
  }

  .warn {
    color: var(--danger);
  }

  .grow {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .btns {
    display: flex;
    align-items: center;
    gap: 8px;
  }
</style>
