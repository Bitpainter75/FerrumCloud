<script>
  // Papierkorb eines Bereichs: wiederherstellen oder endgültig löschen. Nach 30 Tagen leert er
  // sich von selbst.
  import { onMount } from 'svelte'
  import Dialog from './Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { get, api, post } from '../../lib/api.js'
  import { t, errorText } from '../../lib/i18n.js'
  import { askConfirm, askText } from '../../lib/ask.svelte.js'
  import { formatBytes, formatDateTime } from '../../lib/format.js'

  let { area, onclose, onchange } = $props()
  let items = $state([])
  let error = $state('')
  let notice = $state('')

  async function load() {
    try {
      items = await get(`/m/files/trash?area=${area.id}`)
      error = ''
    } catch (err) {
      error = errorText(err)
    }
  }
  onMount(load)

  async function restore(it) {
    try {
      const res = await post(`/m/files/trash/${it.id}/restore`)
      // Rechte und Freigabelinks kommen mit zurück; eine veröffentlichte Seite nur, wenn ihre
      // Adresse noch frei ist.
      notice = res?.sitesSkipped?.length ? t('files.restoreSitesSkipped', { slugs: res.sitesSkipped.join(', ') }) : ''
      await load()
      onchange?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function remove(it) {
    if (!(await askConfirm(t('files.deleteForeverConfirm', { name: it.origPath }), { danger: true }))) return
    try {
      await api('DELETE', `/m/files/trash/${it.id}`)
      await load()
    } catch (err) {
      error = errorText(err)
    }
  }
</script>

<Dialog title={t('files.trash')} {onclose} wide>
  <p class="dim">{t('files.trashHint')}</p>
  {#if error}<p class="error">{error}</p>{/if}
  {#if notice}<p class="notice">{notice}</p>{/if}
  {#each items as it (it.id)}
    <div class="row">
      <Icon name={it.isDir ? 'folder' : 'file'} size={18} />
      <div class="info">
        <span class="name">{it.origPath}</span>
        <span class="dim small">{formatDateTime(new Date(it.deletedAt * 1000).toISOString())} {it.deletedBy} {formatBytes(it.size)}</span>
      </div>
      <button title={t('files.restore')} onclick={() => restore(it)}><Icon name="restore" size={18} /></button>
      <button title={t('files.deleteForever')} onclick={() => remove(it)}><Icon name="trash" size={18} /></button>
    </div>
  {:else}
    <p class="dim">{t('files.trashEmpty')}</p>
  {/each}
</Dialog>

<style>
  .notice {
    padding: 8px 12px;
    border-radius: 8px;
    background: var(--surface-2);
  }

  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 0;
    border-bottom: 1px solid var(--border);
  }

  .info {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .name {
    word-break: break-all;
  }

  .small {
    font-size: 0.8rem;
  }

  button {
    padding: 6px 8px;
  }
</style>
