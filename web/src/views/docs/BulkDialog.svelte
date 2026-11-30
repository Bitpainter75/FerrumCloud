<script>
  // Angabe für eine Massenbearbeitung der Dokumententabelle wählen: Schlagworte, Korrespondent,
  // Datum oder Ablegen (nach Vorschlag oder in einen Ordner). Ausgeführt wird erst mit dem Knopf;
  // onapply bekommt die Felder für POST /docs/bulk.
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import TagPicker from './TagPicker.svelte'
  import CorrespondentPicker from './CorrespondentPicker.svelte'
  import { t } from '../../lib/i18n.js'
  import { validDate } from '../../lib/docsearch.js'
  import { docData } from '../../lib/docstore.svelte.js'

  // mode: addTags, removeTags, setCorrespondent, setDate, setStoragePath, file
  let { mode, count, areas, onapply, onclose } = $props()

  let tagIds = $state([])
  let correspondentId = $state(0)
  let date = $state('')
  let storagePathId = $state(0)
  let fileMode = $state('suggestion')
  let picking = $state(false)

  let title = $derived(t('docbulk.title.' + mode, { n: count }))
  let ready = $derived(
    mode === 'addTags' || mode === 'removeTags' ? tagIds.length > 0 : mode === 'setDate' ? validDate(date) : true,
  )

  function apply() {
    if (mode === 'addTags' || mode === 'removeTags') onapply({ tagIds })
    else if (mode === 'setCorrespondent') onapply({ correspondentId })
    else if (mode === 'setDate') onapply({ date })
    else if (mode === 'setStoragePath') onapply({ storagePathId: Number(storagePathId) || 0 })
    else if (mode === 'file') {
      if (fileMode === 'suggestion') onapply({ useSuggestion: true })
      else if (fileMode === 'stay') onapply({})
      else picking = true
    }
  }
</script>

{#if picking}
  <MoveDialog
    {areas}
    startArea={areas.find((a) => a.own)?.id ?? areas[0]?.id}
    startPath=""
    count={count}
    title={t('docbulk.pickFolder', { n: count })}
    confirmLabel={t('docbulk.fileHere')}
    onclose={() => (picking = false)}
    onconfirm={(area, path) => onapply({ targetAreaId: area, targetPath: path })}
  />
{:else}
  <Dialog {title} {onclose}>
    {#if mode === 'addTags' || mode === 'removeTags'}
      <p class="dim">{t(mode === 'addTags' ? 'docbulk.addTagsHint' : 'docbulk.removeTagsHint')}</p>
      <TagPicker value={tagIds} onchange={(ids) => (tagIds = ids)} />
    {:else if mode === 'setCorrespondent'}
      <p class="dim">{t('docbulk.correspondentHint')}</p>
      <CorrespondentPicker value={correspondentId} onchange={(id) => (correspondentId = id)} />
    {:else if mode === 'setDate'}
      <label>{t('docbulk.date')}<input type="date" bind:value={date} /></label>
      <p class="dim small">{t('docbulk.dateHint')}</p>
    {:else if mode === 'setStoragePath'}
      <p class="dim">{t('docbulk.storagePathHint')}</p>
      <select bind:value={storagePathId} aria-label={t('storage.title')}>
        <option value={0}>{t('storage.noneChosen')}</option>
        {#each docData.storagePaths as sp (sp.id)}<option value={sp.id}>{sp.name}</option>{/each}
      </select>
    {:else if mode === 'file'}
      <p class="dim">{t('docbulk.fileHint')}</p>
      <div class="choices">
        <label class="choice"><input type="radio" bind:group={fileMode} value="suggestion" /> {t('docbulk.fileSuggestion')}</label>
        <label class="choice"><input type="radio" bind:group={fileMode} value="folder" /> {t('docbulk.fileFolder')}</label>
        <label class="choice"><input type="radio" bind:group={fileMode} value="stay" /> {t('docbulk.fileStay')}</label>
      </div>
    {/if}
    {#snippet actions()}
      <button onclick={() => onclose?.()}>{t('files.cancel')}</button>
      <button class="accent" disabled={!ready} onclick={apply}>{mode === 'file' && fileMode === 'folder' ? t('docbulk.chooseFolder') : t('docbulk.apply')}</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .choices {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .choice {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
  }

  .small {
    font-size: 0.85rem;
  }
</style>
