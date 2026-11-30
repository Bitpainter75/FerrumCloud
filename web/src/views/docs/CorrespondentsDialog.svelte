<script>
  // Korrespondenten verwalten. Anlegen darf jeder, umbenennen und löschen nur Administratoren:
  // die Liste gilt für den ganzen Haushalt.
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { docData, loadDocData } from '../../lib/docstore.svelte.js'
  import { createCorrespondent, updateCorrespondent, deleteCorrespondent, correspondentAffected } from '../../lib/docs.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'

  let { me, onclose } = $props()

  let name = $state('')
  let error = $state('')

  async function create(e) {
    e.preventDefault()
    error = ''
    try {
      await createCorrespondent(name.trim())
      name = ''
      await loadDocData()
    } catch (err) {
      error = errorText(err)
    }
  }

  // Vor dem Speichern fragen, wenn die Änderung abgelegte Dokumente verschiebt (Speicherpfade).
  async function confirmMoves(c, fields) {
    try {
      const aff = await correspondentAffected(c.id, fields)
      if (!aff.count) return true
      const ex = aff.examples[0]
      return await askConfirm(t('storage.confirmMove', { n: aff.count, from: ex.from, to: ex.to }))
    } catch {
      return true
    }
  }

  async function rename(c, value) {
    if (!value || value === c.name) return
    error = ''
    if (!(await confirmMoves(c, { name: value }))) {
      await loadDocData()
      return
    }
    try {
      await updateCorrespondent(c.id, value)
      await loadDocData()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function setStorage(c, id) {
    error = ''
    if (!(await confirmMoves(c, { storagePathId: id }))) {
      await loadDocData()
      return
    }
    try {
      await updateCorrespondent(c.id, c.name, { storagePathId: id })
      await loadDocData()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function remove(c) {
    if (!(await askConfirm(t('docs.deleteCorrespondentConfirm', { name: c.name }), { danger: true }))) return
    try {
      await deleteCorrespondent(c.id)
      await loadDocData()
    } catch (err) {
      error = errorText(err)
    }
  }
</script>

<Dialog title={t('docs.manageCorrespondents')} {onclose}>
  {#if error}<p class="error">{error}</p>{/if}
  {#each docData.correspondents as c (c.id)}
    <div class="row">
      {#if me.isAdmin}
        <input value={c.name} onchange={(e) => rename(c, e.currentTarget.value.trim())} aria-label={t('docs.correspondent')} />
      {:else}
        <span class="name">{c.name}</span>
      {/if}
      {#if me.isAdmin && docData.storagePaths.length}
        <select class="sp" value={c.storagePathId || 0} onchange={(e) => setStorage(c, Number(e.currentTarget.value))} aria-label={t('storage.default')} title={t('storage.default')}>
          <option value={0}>{t('storage.noDefault')}</option>
          {#each docData.storagePaths.filter((sp) => !sp.private) as sp (sp.id)}<option value={sp.id}>{sp.name}</option>{/each}
        </select>
      {/if}
      <span class="dim small">{t('docs.documentCount', { n: c.documents ?? 0 })}</span>
      {#if me.isAdmin}<button class="plain" title={t('files.delete')} onclick={() => remove(c)}><Icon name="trash" size={16} /></button>{/if}
    </div>
  {:else}
    <p class="dim">{t('docs.noCorrespondents')}</p>
  {/each}

  <form class="new" onsubmit={create}>
    <input bind:value={name} placeholder={t('docs.newCorrespondent')} required maxlength="128" />
    <button class="accent">{t('files.add')}</button>
  </form>
</Dialog>

<style>
  .sp {
    max-width: 160px;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 0;
  }

  .row input {
    flex: 1;
    margin: 0;
    padding: 6px 8px;
  }

  .name {
    flex: 1;
  }

  .small {
    font-size: 0.8rem;
    white-space: nowrap;
  }

  .plain {
    display: inline-flex;
    padding: 6px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .new {
    display: flex;
    gap: 8px;
    margin-top: 16px;
  }

  .new input {
    flex: 1;
    margin: 0;
  }
</style>
