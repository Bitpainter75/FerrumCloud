<script>
  // Schlagworte verwalten: gemeinsame (für alle; ändern und löschen nur Administratoren) und
  // eigene private (nur für mich sichtbar).
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { docData, loadDocData } from '../../lib/docstore.svelte.js'
  import { createTag, updateTag, deleteTag, nextTagColor, textOn, tagAffected } from '../../lib/docs.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'

  let { me, onclose } = $props()

  let name = $state('')
  let isPrivate = $state(false)
  let error = $state('')

  let shared = $derived(docData.tags.filter((x) => !x.private))
  let mine = $derived(docData.tags.filter((x) => x.private))

  const canEdit = (tag) => tag.private || me.isAdmin

  async function create(e) {
    e.preventDefault()
    error = ''
    try {
      await createTag(name.trim(), nextTagColor(docData.tags), isPrivate)
      name = ''
      await loadDocData()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function update(tag, fields) {
    error = ''
    // Name oder Speicherpfad können abgelegte Dokumente verschieben: vorher fragen.
    if ((fields.name && fields.name !== tag.name) || fields.storagePathId !== undefined) {
      try {
        const q = {}
        if (fields.name) q.name = fields.name
        if (fields.storagePathId !== undefined) q.storagePathId = fields.storagePathId
        const aff = await tagAffected(tag.id, q)
        if (aff.count) {
          const ex = aff.examples[0]
          if (!(await askConfirm(t('storage.confirmMove', { n: aff.count, from: ex.from, to: ex.to })))) {
            await loadDocData()
            return
          }
        }
      } catch {
        // ohne Vorschau einfach speichern
      }
    }
    try {
      const extra = fields.storagePathId !== undefined ? { storagePathId: fields.storagePathId } : {}
      await updateTag(tag.id, fields.name ?? tag.name, fields.color ?? tag.color, extra)
      await loadDocData()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function remove(tag) {
    if (!(await askConfirm(t('docs.deleteTagConfirm', { name: tag.name }), { danger: true }))) return
    try {
      await deleteTag(tag.id)
      await loadDocData()
    } catch (err) {
      error = errorText(err)
    }
  }
</script>

<Dialog title={t('docs.manageTags')} {onclose}>
  {#if error}<p class="error">{error}</p>{/if}

  {#snippet row(tag)}
    <div class="row">
      <input type="color" value={tag.color} disabled={!canEdit(tag)} onchange={(e) => update(tag, { color: e.currentTarget.value })} aria-label={t('docs.color')} />
      {#if canEdit(tag)}
        <input class="name" value={tag.name} onchange={(e) => update(tag, { name: e.currentTarget.value.trim() })} aria-label={t('docs.tagName')} />
        {#if docData.storagePaths.length}
          <select class="sp" value={tag.storagePathId || 0} onchange={(e) => update(tag, { storagePathId: Number(e.currentTarget.value) })} aria-label={t('storage.default')} title={t('storage.default')}>
            <option value={0}>{t('storage.noDefault')}</option>
            {#each docData.storagePaths.filter((sp) => tag.private || !sp.private) as sp (sp.id)}<option value={sp.id}>{sp.name}</option>{/each}
          </select>
        {/if}
        <button class="plain" title={t('docs.deleteTag')} onclick={() => remove(tag)}><Icon name="trash" size={16} /></button>
      {:else}
        <span class="chip" style:background={tag.color} style:color={textOn(tag.color)}>{tag.name}</span>
      {/if}
    </div>
  {/snippet}

  <h3>{t('docs.sharedTags')}</h3>
  {#each shared as tag (tag.id)}{@render row(tag)}{:else}<p class="dim">{t('docs.noTags')}</p>{/each}
  <h3>{t('docs.privateTags')}</h3>
  {#each mine as tag (tag.id)}{@render row(tag)}{:else}<p class="dim">{t('docs.noTags')}</p>{/each}

  <form class="new" onsubmit={create}>
    <input bind:value={name} placeholder={t('docs.newTag')} required maxlength="64" />
    <label class="check"><input type="checkbox" bind:checked={isPrivate} />{t('docs.private')}</label>
    <button class="accent">{t('files.add')}</button>
  </form>
</Dialog>

<style>
  .sp {
    max-width: 150px;
  }

  h3 {
    margin: 14px 0 6px;
    font-size: 0.9rem;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 0;
  }

  input[type='color'] {
    width: 34px;
    height: 30px;
    padding: 0;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: none;
    flex: none;
  }

  .name {
    flex: 1;
    margin: 0;
    padding: 6px 8px;
  }

  .chip {
    padding: 2px 10px;
    border-radius: 999px;
    font-size: 0.82rem;
    font-weight: 600;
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
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-top: 16px;
  }

  .new input:not([type='checkbox']) {
    flex: 1;
    min-width: 140px;
    margin: 0;
  }

  .check {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    color: var(--text);
  }

  .check input {
    width: auto;
    margin: 0;
    accent-color: var(--accent);
  }
</style>
