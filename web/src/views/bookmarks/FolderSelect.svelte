<script>
  // Auswahl eines Ordners für Lesezeichen, eingerückt nach Tiefe; daneben ein Knopf für einen
  // neuen Ordner (unter dem gerade gewählten).
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { askText } from '../../lib/ask.svelte.js'
  import { folderOptions, createFolder } from '../../lib/bookmarks.js'

  // value: 0 ohne Ordner, sonst Nummer. oncreated(folder) meldet einen neuen Ordner.
  let { value = $bindable(0), folders, oncreated, onerror, id = '' } = $props()

  let options = $derived(folderOptions(folders))

  async function newFolder() {
    const name = await askText(t('bookmarks.newFolderName'))
    if (!name || !name.trim()) return
    try {
      const f = await createFolder(name.trim(), value || 0)
      oncreated?.(f)
      value = f.id
    } catch (err) {
      onerror?.(errorText(err))
    }
  }
</script>

<div class="row">
  <select {id} bind:value>
    <option value={0}>{t('bookmarks.unfiled')}</option>
    {#each options as o (o.id)}
      <option value={o.id}>{'   '.repeat(o.depth)}{o.name}</option>
    {/each}
  </select>
  <button type="button" class="new" title={t('bookmarks.newFolder')} aria-label={t('bookmarks.newFolder')} onclick={newFolder}><Icon name="folder-plus" size={18} /></button>
</div>

<style>
  .row {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  select {
    flex: 1;
    min-width: 0;
    margin: 0;
  }

  .new {
    display: inline-flex;
    flex: none;
    padding: 9px;
  }
</style>
