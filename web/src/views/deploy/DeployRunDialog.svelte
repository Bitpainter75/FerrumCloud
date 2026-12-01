<script>
  // Eine Übertragung im Einzelnen: Zustand, Zahlen, gerade übertragene Dateien und Protokoll.
  // Solange sie läuft, wird alle zwei Sekunden nachgeladen; Abbrechen mit Rückfrage.
  import { onMount, onDestroy, tick } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { getDeployRun, cancelDeployRun, stateClass, messageText } from '../../lib/deploy.js'
  import { when } from '../../lib/backup.js'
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
      run = await getDeployRun(runId)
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
    if (!(await askConfirm(t('deploy.run.cancelConfirm'), { danger: true, okLabel: t('deploy.run.cancel') }))) return
    try {
      await cancelDeployRun(runId)
      clearTimeout(timer)
      load()
    } catch (err) {
      error = errorText(err)
    }
  }

  let s = $derived(run?.stats || {})
  let pct = $derived(s.totalBytes > 0 ? Math.min(100, Math.round((s.bytes / s.totalBytes) * 100)) : 0)
  let duration = $derived(run && run.startedAt ? Math.max(0, (run.finishedAt || Date.now() / 1000) - run.startedAt) : 0)
  const fmtDuration = (sec) => {
    const h = Math.floor(sec / 3600)
    const m = Math.floor((sec % 3600) / 60)
    const x = Math.floor(sec % 60)
    return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(x).padStart(2, '0')
  }
</script>

<Dialog title={title || t('deploy.run.title')} {onclose} large>
  {#if error}<p class="error">{error}</p>{/if}
  {#if run}
    <div class="bk-tile-head">
      <span class="bk-dot {stateClass(run.status)}"></span>
      <strong>{t('deploy.run.status.' + run.status)}</strong>
      {#if run.kind === 'preview'}<span class="dim">{t('deploy.preview.title')}</span>{/if}
    </div>
    <dl class="bk-facts" style="margin: 10px 0 12px">
      <dt>{t('deploy.run.started')}</dt><dd>{when(run.startedAt)}</dd>
      <dt>{t('deploy.run.duration')}</dt><dd>{fmtDuration(duration)}</dd>
      <dt>{t('deploy.run.files')}</dt><dd>{s.transfers ?? 0} / {s.totalTransfers ?? 0}</dd>
      <dt>{t('deploy.run.bytes')}</dt><dd>{formatBytes(s.bytes ?? 0)} / {formatBytes(s.totalBytes ?? 0)}</dd>
      {#if s.deletes}<dt>{t('deploy.run.deletes')}</dt><dd>{s.deletes}</dd>{/if}
      {#if s.errors}<dt>{t('deploy.run.errors')}</dt><dd class="error-text">{s.errors}</dd>{/if}
      {#if run.message}<dt>{t('deploy.run.message')}</dt><dd>{messageText(run.message, t)}</dd>{/if}
    </dl>
    {#if run.status === 'running'}
      <div class="bk-progress" class:known={pct > 0}><span style={pct > 0 ? `width: ${pct}%` : ''}></span></div>
      {#each s.current || [] as name (name)}<p class="bk-mono dim cur">{name}</p>{/each}
    {/if}

    <h3 style="margin-top: 12px">{t('deploy.run.log')}</h3>
    <div class="bk-log bk-mono" bind:this={logEl} {onscroll}>
      {#each run.log || [] as l, i (i)}
        <div class={l.level === 'error' ? 'error' : l.level === 'warning' ? 'warning' : ''}>
          <span class="dim">{new Date(l.at * 1000).toLocaleTimeString()}</span> {l.text}
        </div>
      {:else}
        <div class="dim">{t('deploy.run.noLog')}</div>
      {/each}
    </div>
  {:else if !error}
    <p class="dim">{t('app.loading')}</p>
  {/if}

  {#snippet actions()}
    {#if run?.status === 'running'}
      <button onclick={cancel}><Icon name="stop" size={16} /> {t('deploy.run.cancel')}</button>
    {/if}
    <button class="accent" onclick={onclose}>{t('backup.close')}</button>
  {/snippet}
</Dialog>

<style>
  .known span {
    animation: none;
    transition: width 0.4s;
  }

  .cur {
    margin: 4px 0 0;
  }

  .error-text {
    color: var(--danger);
  }
</style>
