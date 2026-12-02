<script>
  // Einstellungen der Installation, nur für Administratoren. Die Felder entstehen aus dem Schema
  // des Servers; Einstellungen aus der Umgebung (FERRUMCLOUD_*) sind gesperrt und zeigen, woher
  // sie kommen. Gespeichert wird alles auf einmal, und nur was sich geändert hat.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import LogoSetting from '../LogoSetting.svelte'
  import { get } from '../../lib/api.js'
  import { t, errorText, languages } from '../../lib/i18n.js'
  import { loadSettings, saveSettings, bySection, changedValues, toggleMulti, shortKey } from '../../lib/adminsettings.js'
  import { applyInstance } from '../../lib/instance.svelte.js'

  let { me } = $props()

  let sections = $state([])
  let items = $state([])
  let edited = $state({})
  let error = $state('')
  let saved = $state(false)
  let busy = $state(false)
  let areas = $state([])
  let picking = $state(false)

  async function load() {
    try {
      const res = await loadSettings()
      sections = res.sections
      items = res.items
      edited = Object.fromEntries(res.items.map((it) => [it.key, it.value]))
      error = ''
    } catch (err) {
      error = errorText(err)
    }
  }

  onMount(async () => {
    await load()
    // Für die Wahl des Zielordners der Schnappschüsse: nur gemeinsame Bereiche und Serverordner.
    areas = (await get('/m/files/areas').catch(() => [])).filter((a) => a.kind !== 'personal')
  })

  let groups = $derived(bySection(sections, items))
  let changes = $derived(changedValues(items, edited))
  let dirty = $derived(Object.keys(changes).length > 0)

  // Text zu einem Schlüssel, oder "" wenn es keinen gibt (t gibt sonst den Schlüssel zurück).
  function maybe(key, params) {
    const s = t(key, params)
    return s === key ? '' : s
  }

  function label(it) {
    return maybe('settings.field.' + shortKey(it.key)) || it.key
  }

  function optionLabel(it, opt) {
    if (it.key === 'cfg.instance.defaultLanguage') {
      return opt === '' ? t('settings.option.browserLanguage') : (languages.find((l) => l.code === opt)?.name ?? opt)
    }
    if (it.key === 'cfg.instance.defaultTheme') return maybe('theme.' + opt) || opt
    if (it.key === 'cfg.instance.defaultAccent') return maybe('accent.' + opt.slice(1)) || opt
    if (it.key === 'cfg.accounts.defaultSections') return t('sections.name.' + opt)
    return maybe('settings.option.' + opt) || opt
  }

  async function save() {
    busy = true
    error = ''
    saved = false
    try {
      const res = await saveSettings(changes)
      items = res.items
      edited = Object.fromEntries(res.items.map((it) => [it.key, it.value]))
      saved = true
      // Name, Adresse und Regeln für Links sofort überall übernehmen.
      const inst = await get('/instance').catch(() => null)
      applyInstance(inst)
      setTimeout(() => (saved = false), 2500)
    } catch (err) {
      if (err.code === 'invalid_setting') error = t('settings.invalid')
      else error = errorText(err)
    } finally {
      busy = false
    }
  }

  function reset() {
    edited = Object.fromEntries(items.map((it) => [it.key, it.value]))
    error = ''
  }

  let backupArea = $derived(Number(edited['cfg.backup.area'] || 0))
  let backupAreaName = $derived(areas.find((a) => a.id === backupArea)?.name ?? '')

  function chooseBackup(areaId, path) {
    picking = false
    edited['cfg.backup.area'] = String(areaId)
    edited['cfg.backup.path'] = path
  }

  function resetBackup() {
    edited['cfg.backup.area'] = '0'
    edited['cfg.backup.path'] = ''
  }
</script>

<div class="settings">
  <p class="dim intro">{t('settings.intro')}</p>
  {#if error}<p class="error">{error}</p>{/if}

  {#each groups as g (g.id)}
    <section class="card">
      <h2>{t('settings.section.' + g.id)}</h2>
      {#if g.id === 'backup'}
        <p class="warn"><Icon name="lock" size={16} /> {t('settings.backupWarning')}</p>
      {/if}

      {#each g.items as it (it.key)}
        {#if it.key === 'cfg.backup.path'}
          <!-- Pfad gehört zur Wahl des Bereichs darüber. -->
        {:else}
          <div class="field" class:locked={it.locked}>
            <div class="head">
              <span class="label">{label(it)}</span>
              {#if it.restart}<span class="badge">{t('settings.restart')}</span>{/if}
            </div>

            {#if it.type === 'area'}
              <div class="target">
                <span class="where">
                  {#if backupArea}
                    <Icon name="folder" size={16} /> {backupAreaName || '#' + backupArea}{edited['cfg.backup.path'] ? ' / ' + edited['cfg.backup.path'] : ''}
                  {:else}
                    <Icon name="hdd" size={16} /> {t('settings.backupDefault')}
                  {/if}
                </span>
                <button type="button" onclick={() => (picking = true)} disabled={areas.length === 0}>{t('settings.chooseFolder')}</button>
                {#if backupArea}<button type="button" onclick={resetBackup}>{t('settings.useDefault')}</button>{/if}
              </div>
              {#if areas.length === 0}<p class="dim small">{t('settings.noSharedAreas')}</p>{/if}
            {:else if it.type === 'bool'}
              <label class="switch">
                <input
                  type="checkbox"
                  checked={edited[it.key] === 'true'}
                  disabled={it.locked}
                  onchange={(e) => (edited[it.key] = e.currentTarget.checked ? 'true' : 'false')}
                />
                <span>{edited[it.key] === 'true' ? t('settings.on') : t('settings.off')}</span>
              </label>
            {:else if it.type === 'int'}
              <input
                type="number"
                min={it.min}
                max={it.max}
                value={edited[it.key]}
                disabled={it.locked}
                oninput={(e) => (edited[it.key] = e.currentTarget.value)}
              />
            {:else if it.type === 'enum'}
              <select value={edited[it.key]} disabled={it.locked} onchange={(e) => (edited[it.key] = e.currentTarget.value)}>
                {#each it.options as opt (opt)}<option value={opt}>{optionLabel(it, opt)}</option>{/each}
              </select>
            {:else if it.type === 'multi'}
              <div class="chips">
                {#each it.options || [] as opt (opt)}
                  <button
                    type="button"
                    class="chip"
                    class:on={String(edited[it.key]).split('+').includes(opt)}
                    disabled={it.locked}
                    onclick={() => (edited[it.key] = toggleMulti(edited[it.key], opt, it.options))}
                  >{optionLabel(it, opt)}</button>
                {/each}
              </div>
            {:else}
              <input type="text" value={edited[it.key]} disabled={it.locked} placeholder={maybe('settings.placeholder.' + shortKey(it.key))} oninput={(e) => (edited[it.key] = e.currentTarget.value)} />
            {/if}

            {#if it.locked}
              <p class="dim small">{t('settings.locked', { env: it.env })}</p>
            {:else if maybe('settings.help.' + shortKey(it.key))}
              <p class="dim small">{t('settings.help.' + shortKey(it.key))}</p>
            {/if}
          </div>
        {/if}
      {/each}
      {#if g.id === 'general'}<LogoSetting />{/if}
    </section>
  {/each}

  {#if items.length}
    <div class="actions sticky-foot">
      {#if saved}<span class="ok"><Icon name="check" size={16} /> {t('settings.saved')}</span>{/if}
      <button type="button" onclick={reset} disabled={!dirty || busy}>{t('files.cancel')}</button>
      <button type="button" class="accent" onclick={save} disabled={!dirty || busy}>{t('editor.save')}</button>
    </div>
  {/if}
</div>

{#if picking}
  <MoveDialog
    {areas}
    startArea={backupArea || areas[0]?.id}
    startPath={backupArea ? edited['cfg.backup.path'] || '' : ''}
    copy={false}
    count={0}
    title={t('settings.chooseFolder')}
    confirmLabel={t('settings.useThisFolder')}
    onclose={() => (picking = false)}
    onconfirm={chooseBackup}
  />
{/if}

<style>
  .settings {
    display: flex;
    flex-direction: column;
    gap: 14px;
    max-width: 760px;
  }

  .intro {
    margin: 0;
  }

  section h2 {
    margin-bottom: 14px;
  }

  .field {
    padding: 10px 0;
    border-top: 1px solid var(--border);
  }

  .field:first-of-type {
    border-top: none;
  }

  .field.locked {
    opacity: 0.75;
  }

  .head {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 6px;
  }

  .label {
    font-weight: 600;
  }

  .badge {
    padding: 1px 8px;
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 0.75rem;
  }

  input[type='number'] {
    max-width: 180px;
  }

  select {
    min-width: 220px;
  }

  .switch {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    color: var(--text);
  }

  .switch input {
    width: auto;
    margin: 0;
    accent-color: var(--accent);
  }

  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .chip {
    padding: 5px 12px;
    border-radius: 999px;
  }

  .chip.on {
    border-color: var(--accent);
    background: var(--accent-soft);
    color: var(--accent);
  }

  .target {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }

  .where {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-right: auto;
    word-break: break-all;
  }

  .warn {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    padding: 10px 12px;
    border: 1px solid var(--accent);
    border-radius: 8px;
    background: var(--accent-soft);
    margin: 0 0 8px;
  }

  .small {
    font-size: 0.82rem;
    margin: 6px 0 0;
  }

  .actions {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 8px;
    padding: 12px 0;
    background: var(--bg);
  }

  .ok {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-right: auto;
    color: var(--ok);
  }

  @media (max-width: 720px) {
    select,
    input[type='number'] {
      width: 100%;
      max-width: none;
      min-width: 0;
    }
  }
</style>
