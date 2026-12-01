<script>
  // Zielordner wählen für Verschieben oder Kopieren, auch in einem anderen Bereich. Angezeigt
  // werden nur Ordner; Ziel ist der Ordner, in dem man gerade steht.
  import { onMount, untrack } from 'svelte'
  import Dialog from './Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { get } from '../../lib/api.js'
  import { t, errorText } from '../../lib/i18n.js'
  import { joinPath, crumbs, entryPointFor, Level } from '../../lib/files.js'
  import { listnav } from '../../lib/listnav.js'

  // title und confirmLabel ersetzen die Texte für Verschieben und Kopieren, etwa bei der Wahl
  // eines Zielordners für ein Dokument. Mit pick (Prüfung je Dateiname) wählt der Dialog eine
  // Datei statt eines Ordners: passende Dateien erscheinen unter den Ordnern, ein Klick ruft
  // onpick(bereich, pfad, name, eintrag) auf.
  let { areas, startArea, startPath, copy, count, onclose, onconfirm, title = '', confirmLabel = '', pick = null, onpick, minLevel = Level.write } = $props()

  // Startwerte bewusst nur einmal übernehmen: danach wandert der Dialog selbst.
  let areaId = $state(untrack(() => startArea))
  let path = $state(untrack(() => startPath))
  let folders = $state([])
  let files = $state([])
  let level = $state(0)
  let error = $state('')

  let area = $derived(areas.find((a) => a.id === areaId))
  let entry = $derived(entryPointFor(area, path))

  async function load() {
    try {
      const q = new URLSearchParams({ area: String(areaId), path })
      const res = await get(`/m/files/list?${q}`)
      folders = res.entries.filter((e) => e.isDir)
      files = pick ? res.entries.filter((e) => !e.isDir && pick(e.name)) : []
      level = res.level
      error = ''
    } catch (err) {
      folders = []
      files = []
      level = 0
      error = errorText(err)
    }
  }

  onMount(load)

  function open(p) {
    path = p
    load()
  }

  function changeArea(id) {
    areaId = Number(id)
    path = entryPointFor(areas.find((a) => a.id === areaId), '')
    load()
  }
</script>

<Dialog title={title || (copy ? t('files.copyTo', { n: count }) : t('files.moveTo', { n: count }))} {onclose} wide>
  <select class="area" value={areaId} onchange={(e) => changeArea(e.currentTarget.value)}>
    {#each areas as a (a.id)}<option value={a.id}>{a.own ? t('files.myFiles') : a.name}</option>{/each}
  </select>

  <nav class="crumbs">
    <button class="link" disabled={entry !== ''} onclick={() => open(entry)}>{area?.own ? t('files.myFiles') : area?.name}</button>
    {#each crumbs(path, entry) as c (c.path)}
      <span class="dim">/</span>
      <button class="link" disabled={!c.reachable} onclick={() => open(c.path)}>{c.name}</button>
    {/each}
  </nav>

  {#if error}<p class="error">{error}</p>{/if}
  <div class="list" use:listnav={{ activate: false }}>
    {#each folders as f (f.name)}
      <button class="row" data-nav onclick={() => open(joinPath(path, f.name))}><Icon name="folder" size={18} />{f.name}</button>
    {:else}
      {#if !files.length}<p class="dim">{t(pick ? 'files.noMatchingFiles' : 'files.noSubfolders')}</p>{/if}
    {/each}
    {#each files as f (f.name)}
      <button class="row file" data-nav onclick={() => onpick?.(areaId, joinPath(path, f.name), f.name, f)}><Icon name="file" size={18} />{f.name}</button>
    {/each}
  </div>

  {#snippet actions()}
    <button onclick={onclose}>{t('files.cancel')}</button>
    {#if !pick}
      <button class="accent" disabled={level < minLevel} onclick={() => onconfirm(areaId, path)}>
        {confirmLabel || (copy ? t('files.copyHere') : t('files.moveHere'))}
      </button>
    {/if}
  {/snippet}
</Dialog>

<style>
  .area {
    width: 100%;
    padding: 8px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface-2);
    color: var(--text);
    font: inherit;
  }

  .crumbs {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    align-items: center;
    margin: 10px 0;
  }

  .link {
    border: none;
    background: none;
    padding: 2px 4px;
    color: var(--accent);
  }

  .link:disabled {
    color: var(--text-dim);
    opacity: 1;
  }

  .list {
    display: flex;
    flex-direction: column;
    min-height: 120px;
  }

  .row.file {
    color: var(--accent);
  }

  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    border: none;
    border-bottom: 1px solid var(--border);
    border-radius: 0;
    background: none;
    text-align: left;
    padding: 10px 4px;
  }
</style>
