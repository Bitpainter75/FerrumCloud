<script>
  // Lesezeichen aus der HTML-Datei importieren, die jeder Browser beim Exportieren schreibt.
  // Ohne gewählten Ordner legt der Server einen neuen an ("Import JJJJ-MM-TT").
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import FolderSelect from './FolderSelect.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { importFile } from '../../lib/bookmarks.js'

  let { folders, onclose, ondone, onfolder } = $props()

  let file = $state(null)
  let target = $state(0)
  let busy = $state(false)
  let error = $state('')
  let result = $state(null)

  async function run() {
    if (!file) return
    busy = true
    error = ''
    try {
      result = await importFile(file, Number(target) || null)
      ondone?.()
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('bookmarks.import')} {onclose}>
  {#if result}
    <p class="ok"><Icon name="check" size={18} /> {t('bookmarks.importDone')}</p>
    <ul class="nums">
      <li><strong>{result.bookmarks ?? 0}</strong> {t('bookmarks.importBookmarks')}</li>
      <li><strong>{result.folders ?? 0}</strong> {t('bookmarks.importFolders')}</li>
      {#if result.skipped}<li><strong>{result.skipped}</strong> {t('bookmarks.importSkipped')}</li>{/if}
    </ul>
  {:else}
    <p class="dim">{t('bookmarks.importHint')}</p>
    <label for="bm-import-file">{t('bookmarks.importFile')}</label>
    <input id="bm-import-file" type="file" accept=".html,.htm,text/html" onchange={(e) => (file = e.currentTarget.files?.[0] ?? null)} />
    <label for="bm-import-target">{t('bookmarks.importTarget')}</label>
    <FolderSelect id="bm-import-target" bind:value={target} {folders} oncreated={onfolder} onerror={(m) => (error = m)} />
    <p class="dim small">{target ? t('bookmarks.importIntoFolder') : t('bookmarks.importNewFolder')}</p>
    {#if error}<p class="error">{error}</p>{/if}
  {/if}

  {#snippet actions()}
    {#if result}
      <button class="accent" onclick={onclose}>{t('bookmarks.close')}</button>
    {:else}
      <button onclick={onclose}>{t('bookmarks.cancel')}</button>
      <button class="accent" onclick={run} disabled={!file || busy}>{busy ? t('bookmarks.importing') : t('bookmarks.import')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  label {
    margin: 12px 0 4px;
  }

  input[type='file'] {
    margin: 0;
  }

  .small {
    font-size: 0.8rem;
    margin: 4px 0 0;
  }

  .ok {
    display: flex;
    gap: 8px;
    align-items: center;
    color: var(--ok);
    font-weight: 600;
  }

  .nums {
    margin: 0;
    padding-left: 20px;
    line-height: 1.8;
  }
</style>
