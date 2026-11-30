<script>
  // Pläne: Liste mit Zustand und Zeitplan, Anlegen, Bearbeiten, sofort sichern, Läufe ansehen,
  // Entfernen. "?new=1" in der Adresse öffnet gleich den Dialog für einen neuen Plan.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import Dialog from '../files/Dialog.svelte'
  import PlanDialog from './PlanDialog.svelte'
  import RunDialog from './RunDialog.svelte'
  import { getOverview, listRuns, runPlan, checkPlan, testRestorePlan, deletePlan, planState, dotClass, runClass, when, relativeTime, scheduleText, backupPath } from '../../lib/backup.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { navigate, route } from '../../lib/router.svelte.js'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'

  let data = $state(null)
  let error = $state('')
  let editing = $state(null) // null, 'new' oder ein Plan
  let openRun = $state(null)
  let history = $state(null) // { plan, runs }

  async function load() {
    try {
      data = await getOverview()
      error = ''
    } catch (err) {
      error = errorText(err)
    }
  }

  onMount(async () => {
    await load()
    if (route.current.rest.includes('new=1')) {
      editing = 'new'
      navigate(backupPath('plans'))
    }
  })

  async function start(plan) {
    try {
      const res = await runPlan(plan.id)
      openRun = { id: res.runId, title: plan.name }
      load()
    } catch (err) {
      error = err?.code === 'running' ? t('backup.alreadyRunning') : errorText(err)
    }
  }

  // Prüfung (borg check) und Probe-Wiederherstellung laufen wie Sicherungen als eigener Lauf.
  async function startSide(plan, fn, title) {
    try {
      const res = await fn(plan.id)
      openRun = { id: res.runId, title: plan.name + ' / ' + title }
      load()
    } catch (err) {
      error = err?.code === 'running' ? t('backup.alreadyRunning') : errorText(err)
    }
  }

  async function showHistory(plan) {
    try {
      history = { plan, runs: await listRuns(plan.id, 50) }
    } catch (err) {
      error = errorText(err)
    }
  }

  async function remove(plan) {
    if (!(await askConfirm(t('backup.plan.deleteConfirm', { name: plan.name }), { danger: true }))) return
    try {
      await deletePlan(plan.id)
      await load()
    } catch (err) {
      error = errorText(err)
    }
  }

  let lang = $derived(currentLanguage())
  const repoName = (id) => data?.repositories.find((r) => r.id === id)?.name || '?'
</script>

<div class="bk-head">
  <h2>{t('backup.nav.plans')}</h2>
  <button class="accent" onclick={() => (editing = 'new')}><Icon name="plus" size={16} /> {t('backup.plan.add')}</button>
</div>
<p class="dim bk-small" style="margin-top: -4px">{t('backup.plan.intro')}</p>
{#if error}<p class="error">{error}</p>{/if}

{#if data}
  <div class="bk-list">
    {#each data.plans as plan (plan.id)}
      {@const st = planState(plan, data.recentRuns)}
      <div class="card bk-row">
        <span class="bk-dot {dotClass(st)}" title={t('backup.state.' + st)}></span>
        <div class="bk-row-text">
          <strong>{plan.name}</strong>
          <span class="dim bk-small">
            {plan.mode === 'single' ? t('backup.plan.toRepo', { name: repoName(plan.repositoryId) }) : t('backup.plan.perFolderTo', { url: plan.base?.url || '' })}
          </span>
          <span class="dim bk-small">
            {scheduleText(plan.schedule, t, lang)}{plan.enabled && plan.nextRun ? ', ' + t('backup.nextRunAt', { when: relativeTime(plan.nextRun, lang) }) : ''}{plan.enabled ? '' : ', ' + t('backup.state.off')}
          </span>
          {#if plan.lastError && st === 'error'}<span class="error bk-small" style="margin: 0">{plan.lastError}</span>{/if}
        </div>
        <div class="bk-row-actions">
          <button title={t('backup.runNow')} disabled={plan.running || !data.borgFound} onclick={() => start(plan)}><Icon name="play" size={16} /></button>
          <button title={t('backup.check.now')} disabled={plan.running || !data.borgFound} onclick={() => startSide(plan, checkPlan, t('backup.check.title'))}><Icon name="check" size={16} /></button>
          <button title={t('backup.testRestore.now')} disabled={plan.running || !data.borgFound} onclick={() => startSide(plan, testRestorePlan, t('backup.testRestore.title'))}><Icon name="search" size={16} /></button>
          <button title={t('backup.plan.runs')} onclick={() => showHistory(plan)}><Icon name="clock" size={16} /></button>
          <button title={t('backup.edit')} onclick={() => (editing = plan)}><Icon name="edit" size={16} /></button>
          <button title={t('backup.delete')} onclick={() => remove(plan)}><Icon name="trash" size={16} /></button>
        </div>
      </div>
    {:else}
      <div class="card bk-empty dim">{t('backup.noPlans')}</div>
    {/each}
  </div>
{:else if !error}
  <p class="dim">{t('app.loading')}</p>
{/if}

{#if editing && data}
  <PlanDialog
    plan={editing === 'new' ? null : editing}
    repositories={data.repositories}
    onclose={() => (editing = null)}
    onsaved={() => {
      editing = null
      load()
    }}
  />
{/if}

{#if history}
  <Dialog title={t('backup.plan.runsOf', { name: history.plan.name })} onclose={() => (history = null)} wide>
    <div class="bk-list">
      {#each history.runs as r (r.id)}
        <button class="hist" onclick={() => (openRun = { id: r.id, title: history.plan.name })}>
          <span class="bk-dot {runClass(r.status)}"></span>
          <span class="bk-row-text">
            <span>{when(r.startedAt)} <span class="dim">{t('backup.run.status.' + r.status)}</span></span>
            {#if r.repository}<span class="bk-mono dim">{r.repository}</span>{/if}
            {#if r.kind && r.kind !== 'backup'}<span class="dim bk-small">{t('backup.run.kind.' + r.kind)}</span>{/if}
            {#if r.message}<span class="bk-small">{r.message}</span>{/if}
          </span>
        </button>
      {:else}
        <p class="dim">{t('backup.noRuns')}</p>
      {/each}
    </div>
  </Dialog>
{/if}

{#if openRun}
  <RunDialog runId={openRun.id} title={openRun.title} onclose={() => (openRun = null)} onchange={load} />
{/if}

<style>
  .hist {
    display: flex;
    align-items: center;
    gap: 10px;
    text-align: left;
    background: none;
  }
</style>
