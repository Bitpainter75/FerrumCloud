<script>
  // Vorschau einer Übertragung: was neu auf den Server kommt, was sich ändert und was dort
  // gelöscht würde (nur mit eingeschaltetem Löschen). Danach mit einem Klick übertragen.
  import { onMount } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { previewTarget, messageText, changeCount, serverText } from '../../lib/deploy.js'
  import { t, errorText } from '../../lib/i18n.js'

  let { target, onclose, onrun } = $props()

  let run = $state(null)
  let error = $state('')
  let busy = $state(true)

  onMount(async () => {
    try {
      run = await previewTarget(target.id)
    } catch (err) {
      error = err?.code === 'running' ? t('deploy.alreadyRunning') : errorText(err)
    } finally {
      busy = false
    }
  })

  let c = $derived(run?.stats?.changes || null)
  let groups = $derived(
    c
      ? [
          { id: 'new', list: c.new || [], icon: 'plus' },
          { id: 'changed', list: c.changed || [], icon: 'edit' },
          { id: 'deleted', list: c.deleted || [], icon: 'trash' },
          { id: 'errors', list: c.errors || [], icon: 'alert' },
        ].filter((g) => g.list.length)
      : [],
  )
  let failed = $derived(run && run.status === 'failed')
</script>

<Dialog title={t('deploy.preview.titleOf', { name: target.name })} {onclose} large>
  <p class="dim bk-small" style="margin-top: 0">{t('deploy.preview.to', { server: serverText(target) })}</p>
  {#if error}<p class="error">{error}</p>{/if}
  {#if busy}
    <p class="dim">{t('deploy.preview.busy')}</p>
    <div class="bk-progress"><span></span></div>
  {:else if run}
    {#if failed}
      <div class="bk-note danger">
        <strong>{t('deploy.preview.failed')}</strong>
        <div class="bk-small">{messageText(run.message, t)}</div>
      </div>
      {#if run.log?.length}
        <div class="bk-log bk-mono">
          {#each run.log.slice(-30) as l, i (i)}
            <div class={l.level === 'error' ? 'error' : l.level === 'warning' ? 'warning' : ''}>{l.text}</div>
          {/each}
        </div>
      {/if}
    {:else if c && changeCount(c) === 0}
      <div class="bk-note">{t('deploy.preview.nothing')}</div>
    {:else if c}
      <p>{t('deploy.preview.summary', { new: c.new.length, changed: c.changed.length, deleted: c.deleted.length })}</p>
      {#if c.deleted.length}<p class="bk-note danger">{t('deploy.preview.deleteWarning', { n: c.deleted.length })}</p>{/if}
      {#if c.truncated}<p class="bk-note warn">{t('deploy.preview.truncated', { n: c.total })}</p>{/if}
      {#each groups as g (g.id)}
        <details open={g.list.length <= 50}>
          <summary><Icon name={g.icon} size={14} /> {t('deploy.preview.' + g.id)} ({g.list.length})</summary>
          <ul class="bk-mono files">
            {#each g.list as p, i (i)}<li>{p}</li>{/each}
          </ul>
        </details>
      {/each}
    {/if}
    {#if c?.onlyOnServer}
      <p class="dim bk-small">{t('deploy.preview.onlyOnServer', { n: c.onlyOnServer })}</p>
    {/if}
  {/if}

  {#snippet actions()}
    <button onclick={onclose}>{t('files.cancel')}</button>
    <button class="accent" class:danger={c?.deleted?.length > 0} disabled={busy || failed || !!error} onclick={() => onrun?.(target)}>
      <Icon name="deploy" size={16} /> {t('deploy.runNow')}
    </button>
  {/snippet}
</Dialog>

<style>
  details {
    margin: 0 0 10px;
  }

  summary {
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 6px;
    font-weight: 600;
  }

  .files {
    margin: 6px 0 0;
    padding-left: 22px;
    max-height: 260px;
    overflow: auto;
  }

  .files li {
    margin: 2px 0;
  }
</style>
