<script>
  // Favoriten eines Lyrion-Servers in einen Ordner der Ablage spiegeln: Ordner wählen, Plan
  // ansehen (was geladen, was entfernt wird, Platzbedarf), starten; danach Fortschritt mit
  // Abbruch. Der Auftrag läuft auf dem Server weiter, auch wenn der Dialog zu ist; am Ende kommt
  // ein Hinweis.
  import { onMount, onDestroy } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { formatBytes } from '../../lib/format.js'
  import { planMirror, startMirror, getMirror, cancelMirror } from '../../lib/lyrion.js'

  let { server, onclose } = $props()

  let areas = $state([])
  let picking = $state(false)
  let target = $state(null) // {area, dir, label}
  let plan = $state(null)
  let job = $state(null)
  let error = $state('')
  let busy = $state(false)
  let timer = null

  const KEY = 'fnx-lyrion-mirror-'

  onMount(async () => {
    areas = await get('/m/files/areas').catch(() => [])
    try {
      const v = JSON.parse(localStorage.getItem(KEY + server.id) || 'null')
      if (v && v.area) target = v
    } catch {
      // ohne gemerkten Ordner
    }
    await refreshJob()
    if (target && !running()) loadPlan()
  })

  onDestroy(() => clearInterval(timer))

  function running() {
    return job && job.phase && !job.finished
  }

  async function refreshJob() {
    try {
      const j = await getMirror()
      job = j && j.phase ? j : null
    } catch {
      job = null
    }
    clearInterval(timer)
    if (running()) timer = setInterval(poll, 1000)
  }

  async function poll() {
    try {
      const j = await getMirror()
      job = j && j.phase ? j : null
      if (!running()) {
        clearInterval(timer)
        if (target) loadPlan()
      }
    } catch {
      // nächster Versuch
    }
  }

  function chosen(area, dir) {
    picking = false
    const a = areas.find((x) => x.id === area)
    target = { area, dir, label: (a?.name || '') + (dir ? ' / ' + dir : '') }
    try {
      localStorage.setItem(KEY + server.id, JSON.stringify(target))
    } catch {
      // nicht gemerkt
    }
    loadPlan()
  }

  async function loadPlan() {
    plan = null
    error = ''
    busy = true
    try {
      plan = await planMirror(server.id, target.area, target.dir)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function start() {
    error = ''
    try {
      job = await startMirror(server.id, target.area, target.dir)
      clearInterval(timer)
      timer = setInterval(poll, 1000)
    } catch (err) {
      error = errorText(err)
    }
  }

  async function cancel() {
    await cancelMirror().catch(() => {})
    poll()
  }

  let pct = $derived(job && job.total ? Math.round((job.done / job.total) * 100) : 0)
</script>

<Dialog title={t('lyrion.mirrorTitle', { name: server.name })} wide {onclose}>
  <p class="dim small">{t('lyrion.mirrorHint')}</p>

  {#if job && (running() || job.serverId === server.id)}
    <section class="job card">
      {#if running()}
        <strong>{t('lyrion.mirrorRunning', { name: job.serverName })}</strong>
        <div class="bar"><span style="width: {pct}%"></span></div>
        <p class="small">{t('lyrion.mirrorProgress', { done: job.done, total: job.total, bytes: formatBytes(job.bytesDone || 0), of: formatBytes(job.bytesTotal || 0) })}</p>
        {#if job.current}<p class="dim small cur">{job.current}</p>{/if}
        <button onclick={cancel}><Icon name="stop" size={14} /> {t('lyrion.mirrorCancel')}</button>
      {:else}
        <strong>{t('lyrion.mirrorPhase.' + job.phase)}</strong>
        <p class="small">{t('lyrion.mirrorResult', { copied: job.copied || 0, removed: job.removed || 0, failed: job.failed || 0 })}</p>
        {#if job.error}<p class="error small">{errorText({ code: job.error })}</p>{/if}
      {/if}
    </section>
  {/if}

  {#if !running()}
    <div class="target">
      <span class="grow">{t('lyrion.mirrorTarget')}: <strong>{target ? target.label : t('lyrion.mirrorNoTarget')}</strong></span>
      <button onclick={() => (picking = true)} disabled={!areas.length}><Icon name="folder" size={14} /> {t('lyrion.mirrorPick')}</button>
    </div>
    {#if busy}<p class="dim">{t('lyrion.mirrorPlanning')}</p>{/if}
    {#if plan}
      <ul class="plan">
        <li>{t('lyrion.planAlbums', { n: plan.albums, tracks: plan.tracks })}</li>
        <li>{t('lyrion.planDownload', { n: plan.download, size: formatBytes(plan.downloadBytes || 0) })}</li>
        <li>{t('lyrion.planRemove', { n: plan.remove })}</li>
        <li class="dim">{t('lyrion.planUnchanged', { n: plan.unchanged })}</li>
      </ul>
    {/if}
    {#if error}<p class="error">{error}</p>{/if}
    <div class="btns">
      <span class="grow"></span>
      <button onclick={onclose}>{t('lyrion.close')}</button>
      <button class="primary" disabled={!plan || busy || (!plan.download && !plan.remove)} onclick={start}>{t('lyrion.mirrorStart')}</button>
    </div>
  {/if}
</Dialog>

{#if picking}
  <MoveDialog
    {areas}
    startArea={target?.area || areas.find((a) => a.own)?.id || areas[0]?.id}
    startPath={target?.dir || ''}
    title={t('lyrion.mirrorPick')}
    confirmLabel={t('lyrion.mirrorHere')}
    onconfirm={chosen}
    onclose={() => (picking = false)}
  />
{/if}

<style>
  .job {
    display: flex;
    flex-direction: column;
    gap: 6px;
    margin: 8px 0;
    padding: 12px;
  }

  .job button {
    align-self: flex-start;
  }

  .bar {
    height: 6px;
    border-radius: 3px;
    background: var(--surface-2);
    overflow: hidden;
  }

  .bar span {
    display: block;
    height: 100%;
    background: var(--accent);
  }

  .cur {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .target {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 10px 0;
  }

  .grow {
    flex: 1;
    min-width: 0;
  }

  .plan {
    margin: 6px 0;
    padding-left: 20px;
  }

  .btns {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 10px;
  }
</style>
