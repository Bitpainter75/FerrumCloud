<script>
  // Plan anlegen oder bearbeiten, in Abschnitten: Allgemein, Ziel, Quellen mit Vorschau,
  // Ausschlüsse und Kompression, Zeitplan, Ausdünnen. Ausdünnen hat bewusst keine Vorgabe.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import ServerFolderDialog from '../ServerFolderDialog.svelte'
  import { startPathFor } from '../../lib/serverfs.js'
  import { get } from '../../lib/api.js'
  import { listKeys, createPlan, updatePlan, previewPlan, emptyPlan, planForm, planBody, planErrors, sourcePath, addSourcePath, applyRepoDefaults, mergeExcludes, weekdayName, compressions, checkIntervals, backupPath, backupError } from '../../lib/backup.js'
  import { hourlySteps, hourlyPruneHint } from '../../lib/backup.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'

  let { plan = null, repositories = [], onclose, onsaved } = $props()

  // Startwerte nur einmal übernehmen; danach gehört das Formular dem Dialog.
  let id = $state(untrack(() => plan?.id || 0))
  let f = $state(untrack(() => (plan ? planForm(plan) : emptyPlan())))
  let keys = $state([])
  let invalid = $state([])
  let error = $state('')
  let busy = $state(false)
  let preview = $state(null)

  onMount(async () => {
    keys = await listKeys().catch(() => [])
  })

  // Für "ein Repository für alles" nur Einträge, die keinem Plan je Ordner gehören.
  let singleRepos = $derived(repositories.filter((r) => !r.planId))
  let lang = $derived(currentLanguage())
  const bad = (k) => invalid.includes(k)

  async function save() {
    invalid = planErrors(f, !id)
    if (invalid.length) {
      error = t('backup.formInvalid')
      return null
    }
    busy = true
    error = ''
    try {
      const body = planBody(f)
      const saved = id ? await updatePlan(id, body) : await createPlan(body)
      id = saved.id
      f.base.passphrase = ''
      return saved
    } catch (err) {
      error = backupError(err, errorText)
      return null
    } finally {
      busy = false
    }
  }

  async function submit(e) {
    e.preventDefault()
    if (await save()) onsaved?.()
  }

  // Vorschau: der Server sucht die Ordner nach dem Formular, gespeichert wird dafür nichts.
  async function showPreview() {
    invalid = planErrors(f, !id)
    if (invalid.length) {
      error = t('backup.formInvalid')
      return
    }
    busy = true
    error = ''
    try {
      preview = await previewPlan(planBody(f))
    } catch (err) {
      error = backupError(err, errorText)
    } finally {
      busy = false
    }
  }

  // Ordner aus der Ablage: der Server kennt den Pfad dahinter (etwa /nas/Fotos).
  let picking = $state('')
  let areas = $state([])

  async function startPick(kind) {
    error = ''
    try {
      if (!areas.length) areas = (await get('/m/files/areas')) || []
      picking = kind
    } catch (err) {
      error = backupError(err, errorText)
    }
  }

  async function picked(area, path) {
    const kind = picking
    picking = ''
    try {
      const { path: abs } = await sourcePath(area, path)
      if (kind === 'root') f.selection.root = abs
      else f.selection.paths = addSourcePath(f.selection.paths, abs)
    } catch (err) {
      error = backupError(err, errorText)
    }
  }

  // Ordner auf dem Server: beliebiger Pfad, wie der Container ihn sieht (etwa /nas/Fotos).
  let serverPick = $state('')
  let serverStart = $derived(
    serverPick === 'root' ? f.selection.root : serverPick === 'base' ? f.base.url : f.selection.paths.split('\n').filter(Boolean).at(-1) || '',
  )

  function serverPicked(abs) {
    const kind = serverPick
    serverPick = ''
    if (kind === 'root') f.selection.root = abs
    else if (kind === 'base') f.base.url = abs
    else f.selection.paths = addSourcePath(f.selection.paths, abs)
  }

  function goKeys() {
    onclose?.()
    navigate(backupPath('keys'))
  }
</script>

<Dialog title={id ? t('backup.plan.edit') : t('backup.plan.add')} {onclose} large>
  <form class="bk-form" onsubmit={submit} id="plan-form">
    {#if error}<p class="error">{error}</p>{/if}

    <fieldset>
      <legend>{t('backup.plan.general')}</legend>
      <label class:bad={bad('name')}>{t('backup.name')}<input bind:value={f.name} maxlength="64" placeholder={t('backup.plan.namePlaceholder')} /></label>
      <label class="bk-check"><input type="checkbox" bind:checked={f.enabled} />{t('backup.plan.enabled')}</label>
      <p class="hint" style="margin-top: 4px">{t('backup.plan.enabledHint')}</p>
    </fieldset>

    <fieldset>
      <legend>{t('backup.plan.target')}</legend>
      <div class="bk-seg">
        <button type="button" class:on={f.mode === 'single'} onclick={() => (f.mode = 'single')}>
          {t('backup.plan.modeSingle')}<small>{t('backup.plan.modeSingleHint')}</small>
        </button>
        <button type="button" class:on={f.mode === 'perFolder'} onclick={() => (f.mode = 'perFolder')}>
          {t('backup.plan.modePerFolder')}<small>{t('backup.plan.modePerFolderHint')}</small>
        </button>
      </div>

      {#if f.mode === 'single'}
        <label class:bad={bad('repositoryId')}>{t('backup.plan.repository')}
          <select bind:value={f.repositoryId} onchange={() => !id && applyRepoDefaults(f, repositories.find((r) => r.id === Number(f.repositoryId)))}>
            <option value={0}>{t('backup.choose')}</option>
            {#each singleRepos as r (r.id)}<option value={r.id}>{r.name}</option>{/each}
          </select>
        </label>
        {#if singleRepos.length === 0}
          <p class="hint">{t('backup.plan.noRepos')}</p>
        {/if}
      {:else}
        <div class="bk-cols">
          <label>{t('backup.repo.kind')}
            <select bind:value={f.base.kind}>
              <option value="ssh">{t('backup.repo.kindSsh')}</option>
              <option value="local">{t('backup.repo.kindLocal')}</option>
            </select>
          </label>
          {#if f.base.kind === 'ssh'}
            <label class:bad={bad('sshKeyId')}>{t('backup.repo.sshKey')}
              <select bind:value={f.base.sshKeyId}>
                <option value={0}>{t('backup.choose')}</option>
                {#each keys as k (k.id)}<option value={k.id}>{k.name}</option>{/each}
              </select>
            </label>
          {/if}
        </div>
        {#if f.base.kind === 'ssh' && keys.length === 0}
          <p class="hint">{t('backup.repo.noKeys')} <button type="button" class="linkbtn" onclick={goKeys}>{t('backup.nav.keys')}</button></p>
        {/if}
        <label class:bad={bad('baseUrl')}>{t('backup.plan.baseUrl')}
          <input bind:value={f.base.url} class="bk-mono" placeholder={f.base.kind === 'ssh' ? 'ssh://u123456@u123456.your-storagebox.de:23/./borg' : '/mnt/backup/borg'} autocomplete="off" />
        </label>
        <div class="pick-row">
          <p class="hint">{t('backup.plan.baseUrlHint')}</p>
          {#if f.base.kind === 'local'}
            <button type="button" onclick={() => (serverPick = 'base')}><Icon name="server" size={16} /> {t('fspick.button')}</button>
          {/if}
        </div>
        <label class:bad={bad('passphrase')}>{t('backup.repo.passphrase')}
          <input type="password" bind:value={f.base.passphrase} autocomplete="new-password" placeholder={id ? t('backup.passphraseKeep') : ''} />
        </label>
        <label class="bk-check"><input type="checkbox" bind:checked={f.initMissing} />{t('backup.plan.initMissing')}</label>
        <p class="hint" style="margin-top: 4px">{t('backup.plan.initMissingHint')}</p>
      {/if}
    </fieldset>

    <fieldset>
      <legend>{t('backup.plan.sources')}</legend>
      <div class="self" class:on={f.ferrumnix}>
        <label class="bk-check"><input type="checkbox" bind:checked={f.ferrumnix} /><strong>{t('backup.self.label')}</strong></label>
        <p class="hint">{t('backup.self.hint')}</p>
        {#if f.ferrumnix}
          <ul class="hint">
            <li>{t('backup.self.mounts')}</li>
            <li>{t('backup.self.passphrase')}</li>
          </ul>
        {/if}
      </div>
      <label>{t('backup.plan.selectionMode')}
        <select bind:value={f.selection.mode}>
          <option value="list">{t('backup.sel.list')}</option>
          <option value="all">{t('backup.sel.all')}</option>
          <option value="whitelist">{t('backup.sel.whitelist')}</option>
          <option value="blacklist">{t('backup.sel.blacklist')}</option>
        </select>
      </label>
      {#if f.selection.mode === 'list'}
        <label class:bad={bad('paths')}>{t('backup.plan.paths')}
          <textarea bind:value={f.selection.paths} rows="4" placeholder={'/volume1/docker\n/volume1/homes'}></textarea>
        </label>
        <div class="pick-row">
          <p class="hint">{t('backup.plan.pathsHint')}</p>
          <div class="pick-btns">
            <button type="button" onclick={() => startPick('paths')}><Icon name="folder" size={16} /> {t('backup.plan.fromFiles')}</button>
            <button type="button" onclick={() => (serverPick = 'paths')}><Icon name="server" size={16} /> {t('fspick.button')}</button>
          </div>
        </div>
      {:else}
        <div class="bk-cols">
          <label class:bad={bad('root')}>{t('backup.plan.root')}<input bind:value={f.selection.root} class="bk-mono" placeholder="/volume1" /></label>
          <label>{t('backup.plan.depth')}
            <select bind:value={f.selection.depth}>
              <option value={1}>{t('backup.plan.depth1')}</option>
              <option value={2}>{t('backup.plan.depth2')}</option>
            </select>
          </label>
        </div>
        {#if f.selection.mode !== 'all'}
          <label class:bad={bad('names')}>{f.selection.mode === 'whitelist' ? t('backup.plan.namesWhite') : t('backup.plan.namesBlack')}
            <textarea bind:value={f.selection.names} rows="3" placeholder={'docker\nhomes'}></textarea>
          </label>
        {/if}
        <div class="pick-row">
          <p class="hint">{t('backup.plan.rootHint')}</p>
          <div class="pick-btns">
            <button type="button" onclick={() => startPick('root')}><Icon name="folder" size={16} /> {t('backup.plan.fromFiles')}</button>
            <button type="button" onclick={() => (serverPick = 'root')}><Icon name="server" size={16} /> {t('fspick.button')}</button>
          </div>
        </div>
      {/if}
      <div class="bk-actions" style="justify-content: flex-start; margin-bottom: 10px">
        <button type="button" onclick={showPreview} disabled={busy}><Icon name="search" size={16} /> {t('backup.plan.preview')}</button>
      </div>
      {#if preview}
        <div class="preview">
          {#each preview.folders as p (p.path)}
            <div><span class="bk-mono">{p.path}</span>{#if p.repositoryUrl}<div class="dim bk-mono bk-small">{p.repositoryUrl}</div>{/if}</div>
          {:else}
            <div class="dim">{t('backup.plan.previewEmpty')}</div>
          {/each}
          {#each preview.warnings || [] as w (w)}
            <div class="warn">{w}</div>
          {/each}
        </div>
      {/if}
    </fieldset>

    <fieldset>
      <legend>{t('backup.plan.options')}</legend>
      <label>{t('backup.plan.excludes')}
        <textarea bind:value={f.excludes} rows="6" class="bk-mono"></textarea>
      </label>
      <div class="pick-row">
        <p class="hint">{t('backup.plan.excludesHint')}</p>
        <button type="button" onclick={() => (f.excludes = mergeExcludes(f.excludes))}>{t('backup.plan.addDefaultExcludes')}</button>
      </div>
      <div class="bk-cols">
        <label>{t('backup.plan.compression')}
          <select bind:value={f.compression}>
            {#each compressions as c (c)}<option value={c}>{c}</option>{/each}
          </select>
        </label>
        <label class:bad={bad('archiveTemplate')}>{t('backup.plan.archiveTemplate')}<input bind:value={f.archiveTemplate} class="bk-mono" /></label>
      </div>
      <p class="hint">{t('backup.plan.archiveTemplateHint')}</p>
    </fieldset>

    <fieldset>
      <legend>{t('backup.plan.schedule')}</legend>
      <div class="bk-cols">
        <label>{t('backup.plan.scheduleKind')}
          <select bind:value={f.schedule.kind}>
            <option value="daily">{t('backup.schedule.daily')}</option>
            <option value="weekly">{t('backup.schedule.weekly')}</option>
            <option value="hourly">{t('backup.schedule.hourly')}</option>
            <option value="manual">{t('backup.schedule.manual')}</option>
          </select>
        </label>
        {#if f.schedule.kind === 'daily' || f.schedule.kind === 'weekly'}
          <label class:bad={bad('time')}>{t('backup.plan.time')}<input type="time" bind:value={f.schedule.time} /></label>
        {:else if f.schedule.kind === 'hourly'}
          <label class:bad={bad('everyHours')}>{t('backup.plan.everyHours')}
            <select bind:value={f.schedule.everyHours}>
              {#each hourlySteps as n (n)}<option value={n}>{t('backup.plan.everyHoursN', { n })}</option>{/each}
            </select>
          </label>
        {/if}
      </div>
      {#if f.schedule.kind === 'hourly'}
        <div class="bk-cols">
          <label class:bad={bad('from')}>{t('backup.plan.windowFrom')}<input type="time" bind:value={f.schedule.from} /></label>
          <label class:bad={bad('to')}>{t('backup.plan.windowTo')}<input type="time" bind:value={f.schedule.to} /></label>
        </div>
        <p class="hint">{t('backup.plan.windowHint')}</p>
      {/if}
      {#if f.schedule.kind === 'weekly'}
        <label>{t('backup.plan.weekday')}
          <select bind:value={f.schedule.weekday}>
            {#each [1, 2, 3, 4, 5, 6, 0] as d (d)}<option value={d}>{weekdayName(d, lang)}</option>{/each}
          </select>
        </label>
      {/if}
      <label>{t('backup.check.interval')}
        <select bind:value={f.schedule.check}>
          {#each checkIntervals as c (c)}<option value={c}>{t('backup.check.' + c)}</option>{/each}
        </select>
      </label>
      <p class="hint">{t('backup.check.hint')}</p>
      {#if f.schedule.kind === 'hourly' && f.schedule.check === 'always'}<p class="bk-note warn">{t('backup.check.hourlyAlways')}</p>{/if}
      <label class="bk-check"><input type="checkbox" bind:checked={f.schedule.testRestore} />{t('backup.plan.testRestoreAfter')}</label>
      <p class="hint" style="margin-top: 4px">{t('backup.plan.testRestoreAfterHint')}</p>
      <label class="bk-check"><input type="checkbox" bind:checked={f.schedule.catchUp} />{t('backup.plan.catchUp')}</label>
      <p class="hint" style="margin-top: 4px">{t('backup.plan.catchUpHint')}</p>
    </fieldset>

    <fieldset>
      <legend>{t('backup.plan.prune')}</legend>
      <label class="bk-check"><input type="checkbox" checked={!f.schedule.skipPrune} onchange={(e) => (f.schedule.skipPrune = !e.currentTarget.checked)} />{t('backup.plan.runPrune')}</label>
      <label class="bk-check"><input type="checkbox" checked={!f.schedule.skipCompact} onchange={(e) => (f.schedule.skipCompact = !e.currentTarget.checked)} />{t('backup.plan.runCompact')}</label>
      <p class="hint" style="margin-top: 4px">{t('backup.plan.compactHint')}</p>
      {#if !f.schedule.skipPrune}
      <p class="hint">{t('backup.plan.pruneHint')}</p>
      <div class="bk-cols5">
        {#each ['hourly', 'daily', 'weekly', 'monthly', 'yearly'] as k (k)}
          <label class:bad={bad('prune.' + k)}>{t('backup.prune.' + k)}<input type="number" min="0" step="1" bind:value={f.prune[k]} placeholder={k === 'hourly' ? '0' : undefined} /></label>
        {/each}
      </div>
      {#if hourlyPruneHint(f)}<p class="bk-note warn">{t('backup.prune.hourlyHint')}</p>{/if}
      <label class:bad={bad('prune.within')}>{t('backup.prune.within')}<input type="number" min="0" step="1" bind:value={f.prune.within} placeholder="0" /></label>
      <p class="hint">{t('backup.prune.withinHint')}</p>
      {#if bad('prune.all')}<p class="error bk-small">{t('backup.plan.pruneAllZero')}</p>{/if}
      {/if}
    </fieldset>
  </form>

  {#snippet actions()}
    <button onclick={onclose}>{t('files.cancel')}</button>
    <button class="accent" type="submit" form="plan-form" disabled={busy}>{t('backup.save')}</button>
  {/snippet}
</Dialog>

{#if picking}
  <MoveDialog
    {areas}
    startArea={areas.find((a) => a.kind === 'mount')?.id || areas.find((a) => a.kind !== 'personal')?.id || areas[0]?.id}
    startPath=""
    title={t('backup.plan.fromFiles')}
    confirmLabel={t('roots.choose')}
    minLevel={1}
    onconfirm={picked}
    onclose={() => (picking = '')}
  />
{/if}

{#if serverPick}
  <ServerFolderDialog start={startPathFor(serverStart)} onpick={serverPicked} onclose={() => (serverPick = '')} />
{/if}

<style>
  .pick-btns {
    flex: none;
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 6px;
  }

  .pick-row {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }

  .pick-row button {
    flex: none;
    justify-content: center;
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  @media (max-width: 600px) {
    .pick-row {
      flex-direction: column;
      align-items: stretch;
    }
  }

  .preview .warn {
    color: var(--warning, #d97706);
  }

  .preview {
    max-height: 200px;
    overflow: auto;
    padding: 8px 10px;
    margin-bottom: 12px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--input);
  }

  .self {
    margin-bottom: 12px;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: 8px;
  }

  .self.on {
    border-color: var(--accent);
  }

  .self .hint {
    margin: 4px 0 0;
  }

  .self ul {
    padding-left: 18px;
  }

  .linkbtn {
    border: none;
    background: none;
    padding: 0;
    color: var(--accent);
    text-decoration: underline;
  }
</style>
