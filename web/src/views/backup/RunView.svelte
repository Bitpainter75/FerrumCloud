<script>
  // Ein Lauf im Einzelnen: Zustand, Schritt, Fortschritt und Protokoll. Solange er läuft, wird
  // alle zwei Sekunden nachgeladen; Abbrechen mit Rückfrage. Gemeinsam für den Lauf-Dialog
  // (Repositorys, Archive) und die aufgeklappten Läufe in der Detailleiste eines Plans.
  import { onMount, onDestroy, tick } from 'svelte'
  import Icon from '../Icon.svelte'
  import { getRun, cancelRun, when, runClass, fmtDuration, stepRows, stepDuration } from '../../lib/backup.js'
  import { formatBytes } from '../../lib/format.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'

  // compact: in der Detailleiste ohne Kopf mit Zustand (den zeigt dort schon die Zeile des Laufs).
  let { runId, onchange, compact = false } = $props()

  let run = $state(null)
  let error = $state('')
  let logEl = $state()
  let timer
  let stopped = false
  let follow = true
  let now = $state(Date.now())

  async function load() {
    clearTimeout(timer)
    try {
      const wasRunning = run?.status === 'running'
      run = await getRun(runId)
      error = ''
      now = Date.now()
      if (follow) {
        await tick()
        if (logEl) logEl.scrollTop = logEl.scrollHeight
      }
      if (stopped) return
      if (run.status === 'running') timer = setTimeout(load, 2000)
      else if (wasRunning) onchange?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  onMount(load)
  onDestroy(() => {
    stopped = true
    clearTimeout(timer)
  })

  function onscroll() {
    // Wer im Protokoll nach oben scrollt, will lesen; erst am Ende wieder mitlaufen.
    if (logEl) follow = logEl.scrollHeight - logEl.scrollTop - logEl.clientHeight < 24
  }

  async function cancel() {
    if (!(await askConfirm(t('backup.run.cancelConfirm'), { danger: true, okLabel: t('backup.run.cancel') }))) return
    try {
      await cancelRun(runId)
      load()
    } catch (err) {
      error = errorText(err)
    }
  }

  let duration = $derived(run && run.startedAt ? Math.max(0, (run.finishedAt || now / 1000) - run.startedAt) : 0)
</script>

<div class="run-view" class:compact>
  {#if error}<p class="error">{error}</p>{/if}
  {#if run}
    {#if !compact}
      <div class="bk-tile-head">
        <span class="bk-dot {runClass(run.status)}"></span>
        <strong>{t('backup.run.status.' + run.status)}</strong>
        {#if run.status === 'running'}<span class="dim">{t('backup.run.step.' + run.step)}</span>{/if}
      </div>
    {/if}
    <dl class="bk-facts">
      {#if compact && run.status === 'running'}<dt>{t('backup.run.stepLabel')}</dt><dd>{t('backup.run.step.' + run.step)}</dd>{/if}
      {#if run.repository}<dt>{t('backup.run.repository')}</dt><dd class="bk-mono">{run.repository}</dd>{/if}
      <dt>{t('backup.run.started')}</dt><dd>{when(run.startedAt)}</dd>
      <dt>{t('backup.run.duration')}</dt><dd>{fmtDuration(duration)}</dd>
      {#if run.progress}
        <dt>{t('backup.run.files')}</dt><dd>{run.progress.files ?? 0}</dd>
        <dt>{t('backup.size.original')}</dt><dd>{formatBytes(run.progress.originalSize ?? 0)}</dd>
        {#if run.progress.deduplicatedSize}<dt>{t('backup.size.deduplicated')}</dt><dd>{formatBytes(run.progress.deduplicatedSize)}</dd>{/if}
      {/if}
      {#if run.message && !compact}<dt>{t('backup.run.message')}</dt><dd>{run.message}</dd>{/if}
    </dl>
    {#if run.status === 'running'}
      <div class="bk-progress"><span></span></div>
      {#if run.progress?.path}<p class="bk-mono dim path">{run.progress.path}</p>{/if}
      <div class="bk-actions start">
        <button onclick={cancel}><Icon name="stop" size={16} /> {t('backup.run.cancel')}</button>
      </div>
    {/if}

    {@const steps = stepRows(run, now)}
    {#if steps.length}
      <h3>{t('backup.run.steps')}</h3>
      <table class="bk-steps">
        <tbody>
          {#each steps as s, i (i)}
            <tr class:running={s.running}>
              <td>{t('backup.run.step.' + s.step)}</td>
              {#if s.withRepo}<td class="bk-mono dim repo">{s.repository}</td>{/if}
              <td class="num">{stepDuration(s.seconds)}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}

    <h3>{t('backup.run.log')}</h3>
    <div class="bk-log bk-mono" bind:this={logEl} {onscroll}>
      {#each run.log || [] as l, i (i)}
        <div class={l.level === 'error' || l.level === 'critical' ? 'error' : l.level === 'warning' ? 'warning' : ''}>
          <span class="dim">{new Date(l.at * 1000).toLocaleTimeString()}</span> {l.text}
        </div>
      {:else}
        <div class="dim">{t('backup.run.noLog')}</div>
      {/each}
    </div>
  {:else if !error}
    <p class="dim">{t('app.loading')}</p>
  {/if}
</div>

<style>
  .run-view {
    display: flex;
    flex-direction: column;
    gap: 10px;
    min-width: 0;
  }

  .run-view.compact {
    gap: 8px;
  }

  h3 {
    margin: 4px 0 0;
    font-size: 0.92rem;
  }

  .path {
    margin: 0;
  }

  .start {
    justify-content: flex-start;
  }

  .compact .bk-log {
    max-height: 260px;
  }

  .error {
    margin: 0;
  }

  /* Dauer der Schritte eines Laufs (Sichern, Ausdünnen, Platz freigeben, Prüfen). */
  .bk-steps {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.9rem;
  }

  .bk-steps td {
    padding: 4px 6px;
    border-bottom: 1px solid var(--border);
  }

  .bk-steps .num {
    text-align: right;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .bk-steps .repo {
    overflow-wrap: anywhere;
  }

  .bk-steps tr.running td {
    color: var(--accent);
  }
</style>
