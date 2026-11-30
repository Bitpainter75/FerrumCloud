<script>
  // Ein Dokument im Eingang: Vorschaubild, daneben der Vorschlag aus Regeln und Datumserkennung,
  // alles direkt änderbar. "Ablegen" übernimmt die Angaben und verschiebt die Datei in den
  // Zielordner; "Später" lässt sie für diesmal liegen.
  import { untrack } from 'svelte'
  import Icon from '../Icon.svelte'
  import TagPicker from './TagPicker.svelte'
  import CorrespondentPicker from './CorrespondentPicker.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import PdfEditor from '../files/PdfEditor.svelte'
  import { pdfTools, isPdf } from '../../lib/pdf.js'
  import { fileDoc, reprocessDoc, docTitle, formatDocDate, bulkDocs } from '../../lib/docs.js'
  import { docData } from '../../lib/docstore.svelte.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { thumbUrl, hasThumb } from '../../lib/files.js'
  import { t, errorText } from '../../lib/i18n.js'
  import { iconFor } from '../files/icons.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { calendarLink } from '../../lib/calendar.js'

  // onopenother(doc): ein anderes Dokument (das Vorhandene einer Dublette) im Betrachter zeigen.
  let { doc, areas, onfiled, onopen, onopenother, onlater, onchanged } = $props()

  // Startwerte: was am Dokument schon gesetzt ist, sonst der Vorschlag. Danach gehört der Stand
  // der Karte; ein neu geladenes Dokument erzeugt eine neue Karte.
  const init = untrack(() => {
    const s = doc.suggestion || {}
    return {
      title: doc.title || s.title || '',
      correspondentId: doc.correspondentId || s.correspondentId || 0,
      date: doc.date || s.date || '',
      tagIds: doc.tagIds?.length ? doc.tagIds : s.tagIds || [],
      targetAreaId: s.targetAreaId || doc.areaId,
      targetPath: s.targetPath || '',
      // Speicherpfad: auto (am Dokument, aus Regel, Korrespondent oder Schlagwort), none (keiner,
      // es gilt der Zielordner) oder eine Nummer.
      storage: doc.storagePathId || s.storagePathId || 'auto',
    }
  })
  let title = $state(init.title)
  let correspondentId = $state(init.correspondentId)
  let date = $state(init.date)
  let tagIds = $state(init.tagIds)
  let targetAreaId = $state(init.targetAreaId)
  let targetPath = $state(init.targetPath)
  let storage = $state(init.storage)

  let busy = $state(false)
  let error = $state('')
  let choosing = $state(false)
  let thumbFailed = $state(false)

  let suggested = $derived((doc.suggestion?.ruleIds || []).length > 0)
  let targetArea = $derived(areas.find((a) => a.id === targetAreaId))
  let canWrite = $derived(doc.level >= 2)
  // Seiten bearbeiten (drehen, löschen, teilen) bei PDF, wenn der Server qpdf hat.
  let pdfOk = $state(false)
  let editingPages = $state(false)
  pdfTools().then((r) => (pdfOk = !!r.available))

  async function file() {
    if (doc.duplicateOf && !(await askConfirm(t('docs.fileDuplicateConfirm', { name: doc.duplicateOf.title || doc.duplicateOf.path })))) return
    busy = true
    error = ''
    try {
      const filed = await fileDoc({
        area: doc.areaId,
        path: doc.path,
        title,
        correspondentId,
        date,
        tagIds,
        targetAreaId: targetPath ? targetAreaId : 0,
        targetPath,
        storagePathId: storage === 'auto' ? undefined : storage === 'none' ? 0 : Number(storage),
      })
      onfiled?.(filed)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  // Dublette verwerfen: die Datei geht in den Papierkorb.
  async function deleteDuplicate() {
    if (!(await askConfirm(t('docs.deleteDuplicateConfirm'), { danger: true }))) return
    error = ''
    try {
      const res = await bulkDocs([doc.id], 'delete')
      if (res.errors?.length) throw new Error(res.errors[0].error)
      onfiled?.(doc)
    } catch (err) {
      error = errorText(err)
    }
  }

  function openExisting() {
    const o = doc.duplicateOf
    onopenother?.({ areaId: o.areaId, path: o.path, name: o.path.split('/').pop(), title: o.title })
  }

  async function reprocess() {
    error = ''
    try {
      await reprocessDoc(doc.areaId, doc.path)
      onchanged?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  function areaLabel(a) {
    if (!a) return ''
    return a.own ? t('files.myFiles') : a.kind === 'personal' ? t('files.sharedBy', { name: a.ownerName }) : a.name
  }
</script>

<article class="card inbox-card">
  <button class="preview" onclick={() => onopen?.(doc)} title={t('files.open')}>
    {#if hasThumb(doc.name) && !thumbFailed}
      <img src={thumbUrl(doc.areaId, doc.path, 256)} alt="" loading="lazy" onerror={() => (thumbFailed = true)} />
    {:else}
      <Icon name={iconFor(doc.name)} size={44} />
    {/if}
    {#if doc.ocr === 'pending'}<span class="state">{t('docs.ocrPending')}</span>{/if}
    {#if doc.ocr === 'failed'}<span class="state bad">{t('docs.ocrFailed')}</span>{/if}
  </button>

  <div class="form">
    <div class="head">
      <span class="dim small file">{doc.name}</span>
      {#if suggested}<span class="badge">{t('docs.suggested')}</span>{/if}
      {#if doc.duplicateOf}<span class="badge dup">{t('docs.duplicate')}</span>{/if}
    </div>
    {#if doc.duplicateOf}
      <div class="dupnote">
        <span>{t('docs.duplicateOf', { name: doc.duplicateOf.title || doc.duplicateOf.path })}</span>
        <button onclick={openExisting}><Icon name="eye" size={16} /> {t('docs.openExisting')}</button>
        {#if canWrite}<button class="danger-text" onclick={deleteDuplicate}><Icon name="trash" size={16} /> {t('docs.deleteDuplicate')}</button>{/if}
      </div>
    {/if}
    <input class="title" bind:value={title} placeholder={docTitle(doc)} disabled={!canWrite} aria-label={t('docs.title')} />
    <div class="grid">
      <div>
        <span class="lbl">{t('docs.correspondent')}</span>
        <CorrespondentPicker value={correspondentId} disabled={!canWrite} onchange={(id) => (correspondentId = id)} />
      </div>
      <label>
        <span class="lbl">{t('docs.date')}</span>
        <input type="date" bind:value={date} disabled={!canWrite} />
      </label>
    </div>
    <div>
      <span class="lbl">{t('docs.tags')}</span>
      <TagPicker value={tagIds} disabled={!canWrite} onchange={(ids) => (tagIds = ids)} />
    </div>
    <div class="target">
      <span class="lbl">{t('docs.target')}</span>
      <button class="pick" disabled={!canWrite} onclick={() => (choosing = true)}>
        <Icon name="folder" size={18} />
        <span>{targetPath ? areaLabel(targetArea) + ' / ' + targetPath : t('docs.stayHere')}</span>
      </button>
      {#if targetPath && canWrite}<button class="plain" title={t('docs.stayHere')} onclick={() => (targetPath = '')}><Icon name="close" size={16} /></button>{/if}
    </div>
    {#if docData.storagePaths.length}
      <label class="storage">
        <span class="lbl">{t('storage.ofDocument')}</span>
        <select bind:value={storage} disabled={!canWrite}>
          <option value="auto">{t('storage.auto')}</option>
          <option value="none">{t('storage.noneUseFolder')}</option>
          {#each docData.storagePaths as sp (sp.id)}<option value={sp.id}>{sp.name}</option>{/each}
        </select>
      </label>
    {/if}
    {#if date && !doc.date && doc.suggestion?.date === date}<p class="dim small">{t('docs.dateDetected', { date: formatDocDate(date) })}</p>{/if}
    {#if error}<p class="error small">{error}</p>{/if}
    <div class="actions">
      {#if doc.ocr === 'failed' && canWrite}<button onclick={reprocess}><Icon name="refresh" size={16} /> {t('docs.reprocess')}</button>{/if}
      {#if pdfOk && canWrite && isPdf(doc.path)}<button onclick={() => (editingPages = true)}><Icon name="pages" size={16} /> {t('pdf.edit')}</button>{/if}
      <button onclick={() => navigate(calendarLink({ doc: { area: doc.areaId, path: doc.path } }))} title={t('calendar.fromDocument')}><Icon name="calendar" size={16} /> {t('calendar.fromDocumentShort')}</button>
      <button onclick={() => onlater?.(doc)}>{t('docs.later')}</button>
      {#if canWrite}<button class="accent" disabled={busy} onclick={file}><Icon name="check" size={16} /> {t('docs.file')}</button>{/if}
    </div>
  </div>
</article>

{#if editingPages}
  <PdfEditor
    area={doc.areaId}
    path={doc.path}
    name={doc.path.split('/').pop()}
    onclose={() => (editingPages = false)}
    ondone={() => {
      editingPages = false
      onchanged?.()
    }}
  />
{/if}

{#if choosing}
  <MoveDialog
    {areas}
    startArea={targetAreaId}
    startPath={targetPath}
    copy={false}
    count={1}
    title={t('docs.chooseTarget')}
    confirmLabel={t('docs.useFolder')}
    onclose={() => (choosing = false)}
    onconfirm={(a, p) => {
      targetAreaId = a
      targetPath = p
      // Ein ausdrücklich gewählter Ordner gilt vor jedem Speicherpfad.
      storage = 'none'
      choosing = false
    }}
  />
{/if}

<style>
  .inbox-card {
    display: grid;
    grid-template-columns: 180px 1fr;
    gap: 16px;
    padding: 14px;
  }

  .preview {
    position: relative;
    display: grid;
    place-items: center;
    align-self: start;
    aspect-ratio: 3 / 4;
    padding: 0;
    overflow: hidden;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface-2);
    color: var(--text-dim);
    cursor: zoom-in;
  }

  .preview img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: top;
  }

  .state {
    position: absolute;
    left: 6px;
    bottom: 6px;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--surface);
    color: var(--text-dim);
    font-size: 0.74rem;
  }

  .state.bad {
    color: var(--danger);
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
  }

  .head {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .file {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .badge {
    padding: 1px 8px;
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 0.74rem;
    font-weight: 600;
  }

  .title {
    margin: 0;
    font-size: 1.05rem;
    font-weight: 600;
  }

  .grid {
    display: grid;
    grid-template-columns: 1fr 170px;
    gap: 10px;
  }

  label {
    margin: 0;
  }

  .lbl {
    display: block;
    margin-bottom: 4px;
    color: var(--text-dim);
    font-size: 0.82rem;
  }

  label input {
    margin: 0;
  }

  .target {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }

  .target .lbl {
    flex-basis: 100%;
  }

  .pick {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    max-width: 100%;
    text-align: left;
  }

  .pick span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .plain {
    display: inline-flex;
    padding: 4px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 8px;
  }

  .actions button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .small {
    font-size: 0.8rem;
    margin: 0;
  }

  @media (max-width: 720px) {
    .inbox-card {
      grid-template-columns: 1fr;
    }

    .preview {
      aspect-ratio: auto;
      height: 180px;
    }

    .grid {
      grid-template-columns: 1fr;
    }
  }

  .badge.dup {
    background: color-mix(in srgb, var(--danger, #e74c3c) 18%, transparent);
    color: var(--danger, #e74c3c);
  }

  .dupnote {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    border-radius: 8px;
    background: color-mix(in srgb, var(--danger, #e74c3c) 10%, transparent);
    font-size: 0.88rem;
  }

  .dupnote span {
    flex: 1;
    min-width: 160px;
  }

  .dupnote button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .danger-text {
    color: var(--danger);
  }

  .storage {
    display: flex;
    flex-direction: column;
    margin: 0;
  }
</style>
