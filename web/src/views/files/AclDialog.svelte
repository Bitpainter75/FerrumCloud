<script>
  // Rechte eines Ordners: wer darf hier lesen, schreiben oder Rechte vergeben. Geerbte Einträge
  // von Elternordnern stehen mit da, lassen sich aber nur dort ändern, wo sie gesetzt sind.
  import { onMount } from 'svelte'
  import Dialog from './Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { get, post } from '../../lib/api.js'
  import { t, errorText } from '../../lib/i18n.js'

  let { area, path, onclose } = $props()

  let entries = $state([])
  let principals = $state({ users: [], groups: [] })
  let info = $state({})
  let error = $state('')
  let choice = $state('')
  let level = $state(1)

  const levelNames = () => ({ 1: t('files.levelRead'), 2: t('files.levelWrite'), 3: t('files.levelManage') })

  async function load() {
    try {
      const q = new URLSearchParams({ area: String(area.id), path })
      const res = await get(`/m/files/acl?${q}`)
      entries = res.entries
      info = res
      error = ''
    } catch (err) {
      error = errorText(err)
    }
  }

  onMount(async () => {
    await load()
    principals = await get('/m/files/principals').catch(() => ({ users: [], groups: [] }))
  })

  async function set(principalType, principalId, lvl) {
    try {
      await post('/m/files/acl', { area: area.id, path, principalType, principalId, level: lvl })
      await load()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function add() {
    if (!choice) return
    const [type, id] = choice.split(':')
    await set(type, Number(id), Number(level))
    choice = ''
  }

  let own = $derived(entries.filter((e) => !e.inherited))
  let inherited = $derived(entries.filter((e) => e.inherited))
</script>

<Dialog title={t('files.rights')} {onclose}>
  <p class="dim where">{area.name}{path ? ' / ' + path : ''}</p>
  {#if info.areaKind === 'personal'}
    <p class="dim">{t('files.rightsOwner', { name: info.ownerName })}</p>
  {:else}
    <p class="dim">{t('files.rightsAdmins')}</p>
  {/if}
  {#if error}<p class="error">{error}</p>{/if}

  <h3>{t('files.rightsHere')}</h3>
  {#if own.length === 0}<p class="dim">{t('files.rightsNone')}</p>{/if}
  {#each own as e (e.principalType + e.principalId)}
    <div class="row">
      <Icon name={e.principalType === 'group' ? 'users' : 'lock'} size={18} />
      <span class="name">{e.name}</span>
      <select value={e.level} onchange={(ev) => set(e.principalType, e.principalId, Number(ev.currentTarget.value))}>
        {#each Object.entries(levelNames()) as [v, label]}<option value={Number(v)}>{label}</option>{/each}
      </select>
      <button class="icon" title={t('files.remove')} onclick={() => set(e.principalType, e.principalId, 0)}><Icon name="close" size={18} /></button>
    </div>
  {/each}

  <div class="add">
    <select bind:value={choice}>
      <option value="">{t('files.rightsChoose')}</option>
      {#if principals.groups.length}
        <optgroup label={t('files.groups')}>
          {#each principals.groups as g (g.id)}<option value={'group:' + g.id}>{g.name}</option>{/each}
        </optgroup>
      {/if}
      <optgroup label={t('files.users')}>
        {#each principals.users as u (u.id)}<option value={'user:' + u.id}>{u.name}</option>{/each}
      </optgroup>
    </select>
    <select bind:value={level}>
      {#each Object.entries(levelNames()) as [v, label]}<option value={Number(v)}>{label}</option>{/each}
    </select>
    <button class="accent" onclick={add} disabled={!choice}>{t('files.add')}</button>
  </div>

  {#if inherited.length}
    <h3>{t('files.rightsInherited')}</h3>
    {#each inherited as e (e.path + e.principalType + e.principalId)}
      <div class="row dim">
        <Icon name={e.principalType === 'group' ? 'users' : 'lock'} size={18} />
        <span class="name">{e.name}</span>
        <span>{levelNames()[e.level]}</span>
        <span class="from">{e.path || area.name}</span>
      </div>
    {/each}
  {/if}
</Dialog>

<style>
  .where {
    word-break: break-all;
  }

  h3 {
    font-size: 0.95rem;
    margin: 16px 0 8px;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 0;
    border-bottom: 1px solid var(--border);
  }

  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .from {
    font-size: 0.8rem;
  }

  select {
    padding-top: 7px;
    padding-bottom: 7px;
    background-color: var(--surface-2);
  }

  .add {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 12px;
  }

  .add select:first-child {
    flex: 1;
    min-width: 160px;
  }

  .icon {
    border: none;
    background: none;
    padding: 4px;
    color: var(--text-dim);
  }
</style>
