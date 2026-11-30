<script>
  // Ordner des Kontos für eine Bibliothek (Musik, Bücher): welche Ordner der Ablage sie einliest
  // (mit Unterordnern). Laden und Speichern kommen als Props, Vorgabe sind die Musikordner.
  // Hinzufügen über die Ordnerwahl der Ablage, Entfernen je Eintrag; jede Änderung wird gleich
  // gespeichert. Ordner, die es nicht mehr gibt oder die nicht lesbar sind, bleiben mit Hinweis.
  // Darunter die Ordner, die ein Administrator zugewiesen hat: nicht entfernbar, aber je Konto
  // ein- und ausblendbar; ohne Leserecht zählen sie nicht.
  import { onMount } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { getRoots, putRoots, rootLabel, addRoot } from '../../lib/music.js'
  import { hiddenIds } from '../../lib/libroots.js'

  let { onclose, onchange, load = getRoots, store = putRoots, title = t('roots.title'), hint = t('roots.hint'), none = t('roots.none') } = $props()

  let roots = $state([])
  let assigned = $state([])
  let areas = $state([])
  let picking = $state(false)
  let error = $state('')
  let loaded = $state(false)

  onMount(async () => {
    try {
      const [r, a] = await Promise.all([load(), get('/m/files/areas')])
      roots = r.roots || []
      assigned = r.assigned || []
      areas = a || []
    } catch (err) {
      error = errorText(err)
    } finally {
      loaded = true
    }
  })

  // save speichert die eigenen Ordner und, wenn übergeben, die Ausblendungen.
  async function save(next, hidden) {
    error = ''
    try {
      const res = await store(next, hidden)
      roots = res.roots || []
      assigned = res.assigned || []
      onchange?.(roots, assigned)
    } catch (err) {
      error = errorText(err)
    }
  }

  function setShown(a, shown) {
    const hidden = hiddenIds(assigned).filter((id) => id !== a.id)
    save(roots, shown ? hidden : [...hidden, a.id])
  }

  function chosen(area, path) {
    picking = false
    save(addRoot(roots, area, path))
  }
</script>

<Dialog {title} wide {onclose}>
  <p class="dim small">{hint}</p>
  {#if loaded && !roots.length && !assigned.length}<p class="dim">{none}</p>{/if}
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
  {#if assigned.length}
    <h3 class="sub">{t('libroots.assignedTitle')}</h3>
    <p class="dim small">{t('libroots.assignedHint')}</p>
    <ul class="roots">
      {#each assigned as a (a.id)}
        <li class:bad={!a.ok} class:off={a.hidden}>
          <Icon name="folder" size={16} />
          <span class="grow">
            {rootLabel(a, areas)}
            <span class="small dim">{' '}{t('libroots.byAdmin')}</span>
            {#if !a.ok}<span class="small warn">{' '}{t('libroots.noRight')}</span>{/if}
          </span>
          <label class="show">
            <input type="checkbox" checked={!a.hidden} onchange={(e) => setShown(a, e.currentTarget.checked)} />
            {t('libroots.show')}
          </label>
        </li>
      {/each}
    </ul>
  {/if}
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

  .roots li.bad,
  .roots li.off {
    opacity: 0.75;
  }

  .sub {
    margin: 16px 0 4px;
    font-size: 1rem;
  }

  .show {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    white-space: nowrap;
  }

  .show input {
    width: auto;
    margin: 0;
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
