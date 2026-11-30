<script>
  // Ein Lauf im Einzelnen: Zustand, Schritt, Fortschritt und Protokoll. Solange er läuft, wird
  // alle zwei Sekunden nachgeladen; Abbrechen mit Rückfrage.
  import { onMount, onDestroy, tick } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { getRun, cancelRun, when, runClass } from '../../lib/backup.js'
  import { formatBytes } from '../../lib/format.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'

  let { runId, title = '', onclose, onchange } = $props()

  let run = $state(null)
  let error = $state('')
  let logEl = $state()
  let timer
  let follow = true

  async function load() {
    try {
      run = await getRun(runId)
      error = ''
      if (follow) {
        await tick()
        if (logEl) logEl.scrollTop = logEl.scrollHeight
      }
      if (run.status === 'running') timer = setTimeout(load, 2000)
      else onchange?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  onMount(load)
  onDestroy(() => clearTimeout(timer))

  function onscroll() {
    // Wer im Protokoll nach oben scrollt, will lesen; erst am Ende wieder mitlaufen.
    if (logEl) follow = logEl.scrollHeight - logEl.scrollTop - logEl.clientHeight < 24
  }

  async function cancel() {
    if (!(await askConfirm(t('backup.run.cancelConfirm'), { danger: true, okLabel: t('backup.run.cancel') }))) return
    try {
      await cancelRun(runId)
      clearTimeout(timer)
      load()
    } catch (err) {
      error = errorText(err)
    }
  }

  let duration = $derived(run && run.startedAt ? Math.max(0, (run.finishedAt || Date.now() / 1000) - run.startedAt) : 0)
  const fmtDuration = (s) => {
    const h = Math.floor(s / 3600)
    const m = Math.floor((s % 3600) / 60)
    const sec = Math.floor(s % 60)
    return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(sec).padStart(2, '0')
  }
</script>

<Dialog title={title || t('backup.run.title')} {onclose} large>
  {#if error}<p class="error">{error}</p>{/if}
  {#if run}
    <div class="bk-tile-head">
      <span class="bk-dot {runClass(run.status)}"></span>
      <strong>{t('backup.run.status.' + run.status)}</strong>
      {#if run.status === 'running'}<span class="dim">{t('backup.run.step.' + run.step)}</span>{/if}
    </div>
    <dl class="bk-facts" style="margin: 10px 0 12px">
      {#if run.repository}<dt>{t('backup.run.repository')}</dt><dd class="bk-mono">{run.repository}</dd>{/if}
      <dt>{t('backup.run.started')}</dt><dd>{when(run.startedAt)}</dd>
      <dt>{t('backup.run.duration')}</dt><dd>{fmtDuration(duration)}</dd>
      {#if run.progress}
        <dt>{t('backup.run.files')}</dt><dd>{run.progress.files ?? 0}</dd>
        <dt>{t('backup.size.original')}</dt><dd>{formatBytes(run.progress.originalSize ?? 0)}</dd>
        {#if run.progress.deduplicatedSize}<dt>{t('backup.size.deduplicated')}</dt><dd>{formatBytes(run.progress.deduplicatedSize)}</dd>{/if}
      {/if}
      {#if run.message}<dt>{t('backup.run.message')}</dt><dd>{run.message}</dd>{/if}
    </dl>
    {#if run.status === 'running'}
      <div class="bk-progress"><span></span></div>
      {#if run.progress?.path}<p class="bk-mono dim" style="margin: 6px 0 12px">{run.progress.path}</p>{/if}
    {/if}

    <h3 style="margin-top: 12px">{t('backup.run.log')}</h3>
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

  {#snippet actions()}
    {#if run?.status === 'running'}
      <button onclick={cancel}><Icon name="stop" size={16} /> {t('backup.run.cancel')}</button>
    {/if}
    <button class="accent" onclick={onclose}>{t('backup.close')}</button>
  {/snippet}
</Dialog>
