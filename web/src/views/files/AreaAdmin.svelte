<script>
  // Verwaltung der Bereiche, nur für Administratoren: gemeinsame Bereiche anlegen, Ordner des
  // Servers einbinden, umbenennen, entfernen, neu einlesen. Dazu verwaiste Ordner: persönliche
  // Ordner früher gelöschter Konten, die als gemeinsamer Bereich übernommen oder gelöscht werden.
  import { onMount } from 'svelte'
  import Dialog from './Dialog.svelte'
  import AclDialog from './AclDialog.svelte'
  import Icon from '../Icon.svelte'
  import { get, api, post } from '../../lib/api.js'
  import { t, errorText } from '../../lib/i18n.js'
  import { askConfirm, askText } from '../../lib/ask.svelte.js'
  import { formatBytes } from '../../lib/format.js'

  let { onclose, onchange } = $props()

  // Rechte für die Wurzel eines Bereichs: gelten für den ganzen Bereich und alle Unterordner.
  // Solange der Rechte-Dialog offen ist, tritt er an die Stelle der Bereichsliste.
  let aclArea = $state(null)
  let areas = $state([])
  let error = $state('')
  let info = $state('')
  let name = $state('')
  let kind = $state('shared')
  let root = $state('')
  let orphans = $state([])

  async function load() {
    try {
      ;[areas, orphans] = await Promise.all([get('/m/files/admin/areas'), get('/m/files/admin/orphans')])
    } catch (err) {
      error = errorText(err)
    }
  }
  onMount(load)

  async function create(e) {
    e.preventDefault()
    error = ''
    try {
      await post('/m/files/admin/areas', kind === 'mount' ? { name, kind, root } : { name, kind })
      name = ''
      root = ''
      await load()
      onchange?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function rename(a) {
    const n = await askText(t('files.newName'), a.name)
    if (!n || n === a.name) return
    try {
      await post(`/m/files/admin/areas/${a.id}/rename`, { name: n })
      await load()
      onchange?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function remove(a) {
    if (!(await askConfirm(t('files.areaDeleteConfirm', { name: a.name }), { danger: true }))) return
    try {
      await api('DELETE', `/m/files/admin/areas/${a.id}`)
      await load()
      onchange?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function adopt(o) {
    try {
      await post('/m/files/admin/orphans/adopt', { name: o.name })
      await load()
      onchange?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function removeOrphan(o) {
    // Endgültig: zur Bestätigung den Ordnernamen eintippen lassen.
    const typed = await askText(t('files.orphanDeleteConfirm', { name: o.name }))
    if (typed === null) return
    if (typed.trim() !== o.name) {
      error = t('files.orphanDeleteMismatch')
      return
    }
    try {
      await post('/m/files/admin/orphans/delete', { name: o.name })
      await load()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function rescan() {
    try {
      await post('/m/files/admin/rescan')
      info = t('files.rescanStarted')
    } catch (err) {
      error = errorText(err)
    }
  }
</script>

{#if aclArea}
  <AclDialog area={aclArea} path="" onclose={() => (aclArea = null)} />
{:else}
<Dialog title={t('files.areas')} {onclose} wide>
  {#if error}<p class="error">{error}</p>{/if}
  {#if info}<p class="dim">{info}</p>{/if}
  {#each areas as a (a.id)}
    <div class="row">
      <Icon name={a.kind === 'mount' ? 'server' : a.kind === 'personal' ? 'lock' : 'folder'} size={18} />
      <div class="info">
        <span>{a.name}</span>
        <span class="dim small">{t('files.kind.' + a.kind)} {a.path}</span>
      </div>
      {#if a.kind !== 'personal'}
        <button title={t('files.areaRights')} onclick={() => (aclArea = a)}><Icon name="lock" size={18} /></button>
        <button title={t('files.rename')} onclick={() => rename(a)}><Icon name="edit" size={18} /></button>
        <button title={t('files.areaDelete')} onclick={() => remove(a)}><Icon name="trash" size={18} /></button>
      {/if}
    </div>
  {/each}

  {#if orphans.length}
    <h3 class="orphans">{t('files.orphans')}</h3>
    <p class="dim small">{t('files.orphansHint')}</p>
    {#each orphans as o (o.name)}
      <div class="row">
        <Icon name="folder" size={18} />
        <div class="info">
          <span>{o.name}</span>
          <span class="dim small">{t('files.orphanStats', { n: o.files, size: formatBytes(o.size) })}</span>
        </div>
        <button onclick={() => adopt(o)}>{t('files.orphanAdopt')}</button>
        <button class="danger-text" title={t('files.orphanDelete')} onclick={() => removeOrphan(o)}><Icon name="trash" size={18} /></button>
      </div>
    {/each}
  {/if}

  <form class="create" onsubmit={create}>
    <h3>{t('files.areaNew')}</h3>
    <div class="kinds">
      <label class="radio"><input type="radio" bind:group={kind} value="shared" />{t('files.kind.shared')}</label>
      <label class="radio"><input type="radio" bind:group={kind} value="mount" />{t('files.kind.mount')}</label>
    </div>
    <label>{t('files.areaName')}<input bind:value={name} required maxlength="64" /></label>
    {#if kind === 'mount'}
      <label>{t('files.areaRoot')}<input bind:value={root} required placeholder="/volume1/Fotos" /></label>
      <p class="dim small">{t('files.areaRootHint')}</p>
    {/if}
    <button class="accent">{t('files.areaCreate')}</button>
  </form>

  {#snippet actions()}
    <button onclick={rescan}><Icon name="refresh" size={16} /> {t('files.rescan')}</button>
  {/snippet}
</Dialog>
{/if}

<style>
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
    word-break: break-all;
  }

  .small {
    font-size: 0.8rem;
  }

  button {
    padding: 6px 8px;
  }

  .create,
  .orphans {
    margin-top: 16px;
  }

  .danger-text {
    color: var(--danger);
  }

  h3 {
    font-size: 0.95rem;
  }

  .kinds {
    display: flex;
    gap: 16px;
    margin-bottom: 8px;
  }

  .radio {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--text);
  }

  .radio input {
    width: auto;
    margin: 0;
  }
</style>
