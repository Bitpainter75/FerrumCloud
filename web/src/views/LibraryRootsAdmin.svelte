<script>
  // Bibliotheksordner (nur Administratoren): Musik- und Bücherordner zentral zuweisen, für alle
  // Konten, Gruppen oder einzelne Konten. Rechte setzt die Zuweisung nicht; je Eintrag steht,
  // welchen Konten das Leserecht auf den Ordner fehlt (für sie zählt er nicht).
  import { onMount } from 'svelte'
  import Dialog from './files/Dialog.svelte'
  import MoveDialog from './files/MoveDialog.svelte'
  import Icon from './Icon.svelte'
  import { t, errorText } from '../lib/i18n.js'
  import { get } from '../lib/api.js'
  import { askConfirm } from '../lib/ask.svelte.js'
  import { rootLabel } from '../lib/music.js'
  import {
    libraryKinds,
    listLibRoots,
    createLibRoot,
    updateLibRoot,
    deleteLibRoot,
    targetsOf,
    hasTargets,
    rootState,
    toggleId,
  } from '../lib/libroots.js'

  // users und groups kommen von der Kontenverwaltung; ändern sie sich (etwa Mitglieder einer
  // Gruppe), wird die Liste neu geladen, damit die fehlenden Leserechte stimmen.
  let { users = [], groups = [] } = $props()

  let roots = $state([])
  let areas = $state([])
  let error = $state('')
  let busy = $state(false)
  // Ordnerwahl für eine Art, danach der Dialog der Ziele.
  let picking = $state('')
  // editing: {id?, kind, area, path, label, targets}
  let editing = $state(null)

  async function load() {
    try {
      roots = (await listLibRoots()).roots || []
    } catch (err) {
      error = errorText(err)
    }
  }

  onMount(async () => {
    try {
      areas = (await get('/m/files/areas')) || []
    } catch (err) {
      error = errorText(err)
    }
  })

  $effect(() => {
    // Abhängigkeiten: Konten und Gruppen samt Mitgliedern.
    JSON.stringify(users)
    JSON.stringify(groups)
    load()
  })

  function chosen(area, path) {
    const kind = picking
    picking = ''
    editing = { kind, area, path: path || '', label: rootLabel({ area, path }, areas), targets: { all: true, groups: [], users: [] } }
  }

  function edit(r) {
    editing = { id: r.id, kind: r.kind, area: r.area, path: r.path, label: rootLabel(r, areas), targets: targetsOf(r) }
  }

  async function saveTargets() {
    error = ''
    busy = true
    try {
      if (editing.id) await updateLibRoot(editing.id, editing.targets)
      else await createLibRoot(editing.kind, editing.area, editing.path, editing.targets)
      editing = null
      await load()
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function remove(r) {
    if (!(await askConfirm(t('libroots.confirmRemove', { name: rootLabel(r, areas) })))) return
    error = ''
    try {
      await deleteLibRoot(r.id)
      await load()
    } catch (err) {
      error = errorText(err)
    }
  }

  function names(list) {
    return list.map((p) => p.name).join(', ')
  }

  function targetText(r) {
    const parts = []
    if (r.all) parts.push(t('libroots.allUsers'))
    if (r.groups.length) parts.push(t('libroots.groupsList', { names: names(r.groups) }))
    if (r.users.length) parts.push(t('libroots.usersList', { names: names(r.users) }))
    return parts.join('; ')
  }
</script>

<section>
  <div class="head">
    <h2>{t('libroots.title')}</h2>
  </div>
  <p class="dim small">{t('libroots.adminHint')}</p>
  {#if error}<p class="error">{error}</p>{/if}

  {#each libraryKinds as kind (kind)}
    {@const list = roots.filter((r) => r.kind === kind)}
    <div class="kind">
      <div class="row">
        <h3>{t('libroots.kind.' + kind)}</h3>
        <button disabled={!areas.length} onclick={() => (picking = kind)}><Icon name="plus" size={14} /> {t('libroots.add')}</button>
      </div>
      {#if !list.length}<p class="dim small">{t('libroots.none')}</p>{/if}
      <div class="list">
        {#each list as r (r.id)}
          {@const st = rootState(r)}
          <div class="card item">
            <div class="row">
              <span class="label"><Icon name="folder" size={16} /> {rootLabel(r, areas)}</span>
              <span class="buttons">
                <button onclick={() => edit(r)}>{t('libroots.targets')}</button>
                <button class="danger" onclick={() => remove(r)}>{t('libroots.remove')}</button>
              </span>
            </div>
            <div class="dim small">{targetText(r) || t('libroots.nobody')}</div>
            {#if st === 'folder'}
              <div class="small warn">{t('libroots.folderMissing')}</div>
            {:else if st === 'rights'}
              <div class="small warn">
                {t('libroots.missingRights', { n: r.missing.length, total: r.accounts })}: {names(r.missing)}
              </div>
            {:else if st === 'ok'}
              <div class="small ok">{t('libroots.allCanRead', { n: r.accounts })}</div>
            {/if}
          </div>
        {/each}
      </div>
    </div>
  {/each}
</section>

{#if picking}
  <MoveDialog
    {areas}
    startArea={areas.find((a) => a.kind !== 'personal')?.id || areas[0]?.id}
    startPath=""
    title={t('libroots.add')}
    confirmLabel={t('roots.choose')}
    onconfirm={chosen}
    onclose={() => (picking = '')}
  />
{/if}

{#if editing}
  <Dialog title={t('libroots.targetsTitle', { name: editing.label })} wide onclose={() => (editing = null)}>
    <p class="dim small">{t('libroots.targetsHint')}</p>
    <label class="check strong">
      <input type="checkbox" bind:checked={editing.targets.all} />
      {t('libroots.allUsers')}
    </label>
    {#if groups.length}
      <div class="dim small">{t('accounts.groups')}</div>
      <div class="members">
        {#each groups as g (g.id)}
          <label class="check">
            <input
              type="checkbox"
              checked={editing.targets.groups.includes(g.id)}
              onchange={(e) => (editing.targets.groups = toggleId(editing.targets.groups, g.id, e.currentTarget.checked))}
            />{g.name}
          </label>
        {/each}
      </div>
    {/if}
    <div class="dim small">{t('accounts.users')}</div>
    <div class="members">
      {#each users as u (u.id)}
        <label class="check">
          <input
            type="checkbox"
            checked={editing.targets.users.includes(u.id)}
            onchange={(e) => (editing.targets.users = toggleId(editing.targets.users, u.id, e.currentTarget.checked))}
          />{u.username}
        </label>
      {/each}
    </div>
    {#if !hasTargets(editing.targets)}<p class="small warn">{t('libroots.nobody')}</p>{/if}
    {#if error}<p class="error">{error}</p>{/if}
    <div class="btns">
      <span class="grow"></span>
      <button onclick={() => (editing = null)}>{t('libroots.cancel')}</button>
      <button class="primary" disabled={busy} onclick={saveTargets}>{t('libroots.save')}</button>
    </div>
  </Dialog>
{/if}

<style>
  section {
    margin-bottom: 28px;
  }

  .head h2 {
    margin: 0 0 6px;
  }

  .kind {
    margin-top: 14px;
  }

  .kind h3 {
    margin: 0;
    font-size: 1rem;
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 8px;
  }

  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }

  .label {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  .buttons {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .buttons button {
    padding: 6px 10px;
    font-size: 0.85rem;
  }

  .small {
    font-size: 0.85rem;
    margin-top: 6px;
  }

  .warn {
    color: var(--danger);
  }

  .ok {
    color: var(--ok);
  }

  .danger:hover:not(:disabled) {
    border-color: var(--danger);
    color: var(--danger);
  }

  label.check {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--text);
    margin: 0;
  }

  label.check input {
    width: auto;
    margin: 0;
  }

  label.strong {
    margin: 10px 0;
    font-weight: 600;
  }

  .members {
    display: flex;
    flex-wrap: wrap;
    gap: 6px 18px;
    margin: 6px 0 12px;
  }

  .btns {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 12px;
  }

  .grow {
    flex: 1;
  }
</style>
