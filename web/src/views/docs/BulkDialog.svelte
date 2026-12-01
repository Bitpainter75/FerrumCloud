<script>
  // Angabe für eine Massenbearbeitung der Dokumententabelle wählen: Schlagworte, Korrespondent,
  // Dokumententyp, Datum oder Ablegen (immer über einen Speicherpfad: gewählt oder der des Dokuments bzw. die
  // Vorgabe). Ausgeführt wird erst mit dem Knopf; onapply bekommt die Felder für POST /docs/bulk.
  import Dialog from '../files/Dialog.svelte'
  import TagPicker from './TagPicker.svelte'
  import CorrespondentPicker from './CorrespondentPicker.svelte'
  import DocTypePicker from './DocTypePicker.svelte'
  import { t } from '../../lib/i18n.js'
  import { validDate } from '../../lib/docsearch.js'
  import { docData } from '../../lib/docstore.svelte.js'
  import { soleStoragePath, storagePathName } from '../../lib/storagepaths.js'

  // mode: addTags, removeTags, setCorrespondent, setDocType, setDate, setStoragePath, file
  let { mode, count, areas, onapply, onclose } = $props()

  let tagIds = $state([])
  let correspondentId = $state(0)
  let docTypeId = $state(0)
  let date = $state('')
  let storagePathId = $state(0)
  let useSuggestion = $state(true)
  // Genau ein Speicherpfad: er gilt beim Ablegen ohne Wahl (wie auf dem Server).
  let sole = $derived(soleStoragePath(docData.storagePaths))

  let title = $derived(t('docbulk.title.' + mode, { n: count }))
  let ready = $derived(
    mode === 'addTags' || mode === 'removeTags' ? tagIds.length > 0 : mode === 'setDate' ? validDate(date) : true,
  )

  function apply() {
    if (mode === 'addTags' || mode === 'removeTags') onapply({ tagIds })
    else if (mode === 'setCorrespondent') onapply({ correspondentId })
    else if (mode === 'setDocType') onapply({ docTypeId })
    else if (mode === 'setDate') onapply({ date })
    else if (mode === 'setStoragePath') onapply({ storagePathId: Number(storagePathId) || 0 })
    else if (mode === 'file') onapply({ useSuggestion, storagePathId: Number(storagePathId) || 0 })
  }
</script>

<Dialog {title} {onclose}>
    {#if mode === 'addTags' || mode === 'removeTags'}
      <p class="dim">{t(mode === 'addTags' ? 'docbulk.addTagsHint' : 'docbulk.removeTagsHint')}</p>
      <TagPicker value={tagIds} onchange={(ids) => (tagIds = ids)} />
    {:else if mode === 'setCorrespondent'}
      <p class="dim">{t('docbulk.correspondentHint')}</p>
      <CorrespondentPicker value={correspondentId} onchange={(id) => (correspondentId = id)} />
    {:else if mode === 'setDocType'}
      <p class="dim">{t('docbulk.docTypeHint')}</p>
      <DocTypePicker value={docTypeId} onchange={(id) => (docTypeId = id)} />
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
      <label>{t('storage.title')}
        <select bind:value={storagePathId}>
          <option value={0}>{sole ? t('storage.autoNamed', { name: storagePathName(docData.storagePaths, sole) }) : t('docbulk.fileOwnStorage')}</option>
          {#each docData.storagePaths as sp (sp.id)}<option value={sp.id}>{sp.name}</option>{/each}
        </select>
      </label>
      <label class="choice"><input type="checkbox" bind:checked={useSuggestion} /> {t('docbulk.fileUseSuggestion')}</label>
    {/if}
    {#snippet actions()}
      <button onclick={() => onclose?.()}>{t('files.cancel')}</button>
      <button class="accent" disabled={!ready} onclick={apply}>{t('docbulk.apply')}</button>
    {/snippet}
  </Dialog>

<style>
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
