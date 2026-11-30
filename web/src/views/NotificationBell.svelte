<script>
  // Glocke in der Kopfleiste: Zahl ungelesener Hinweise, aufklappbare Liste. Ein Klick auf einen
  // Hinweis führt zu seinem Ziel und markiert ihn gelesen. Abfrage beim Start und jede Minute;
  // scheitert sie (etwa ein Server ohne Hinweise), bleibt die Glocke still.
  import { onMount, onDestroy } from 'svelte'
  import Icon from './Icon.svelte'
  import { listNotifications, markNotificationsRead, notificationText } from '../lib/docs.js'
  import { reloadInboxes } from '../lib/docstore.svelte.js'
  import { navigate } from '../lib/router.svelte.js'
  import { formatDateTime } from '../lib/format.js'
  import { t } from '../lib/i18n.js'

  let unread = $state(0)
  let items = $state([])
  let open = $state(false)
  let root
  let timer

  async function poll() {
    try {
      const res = await listNotifications(30)
      // Neue ungelesene Hinweise heißen meist: etwas ist im Eingang angekommen.
      if (res.unread > unread) reloadInboxes()
      unread = res.unread
      items = res.items
    } catch {
      // still bleiben
    }
  }

  onMount(() => {
    poll()
    timer = setInterval(poll, 60000)
  })
  onDestroy(() => clearInterval(timer))

  async function choose(n) {
    open = false
    if (!n.read) {
      await markNotificationsRead([n.id]).catch(() => {})
      poll()
    }
    if (n.link) navigate(n.link)
  }

  async function readAll() {
    await markNotificationsRead('all').catch(() => {})
    poll()
  }

  function onwindowclick(e) {
    if (open && root && !root.contains(e.target)) open = false
  }

  function onkey(e) {
    if (e.key === 'Escape') open = false
  }

  const when = (s) => formatDateTime(new Date(s * 1000).toISOString())
</script>

<svelte:window onclick={onwindowclick} onkeydown={onkey} />

<div class="bell" bind:this={root}>
  <button class="icon-btn" title={t('notify.title')} aria-label={t('notify.title')} onclick={() => (open = !open)}>
    <Icon name="bell" />
    {#if unread > 0}<span class="count">{unread > 99 ? '99+' : unread}</span>{/if}
  </button>
  {#if open}
    <div class="panel card">
      <div class="head">
        <strong>{t('notify.title')}</strong>
        {#if unread > 0}<button class="link" onclick={readAll}>{t('notify.readAll')}</button>{/if}
      </div>
      {#each items as n (n.id)}
        {@const text = notificationText(n, t)}
        <button class="item" class:unread={!n.read} onclick={() => choose(n)}>
          <span class="dot"></span>
          <span class="text">
            <span class="ttl">{text.title}</span>
            {#if text.body}<span class="body dim">{text.body}</span>{/if}
            <span class="when dim">{when(n.createdAt)}</span>
          </span>
        </button>
      {:else}
        <p class="dim empty">{t('notify.empty')}</p>
      {/each}
    </div>
  {/if}
</div>

<style>
  .bell {
    position: relative;
    display: inline-flex;
  }

  .icon-btn {
    position: relative;
    display: inline-flex;
    padding: 8px;
    border: none;
    border-radius: 50%;
    background: none;
    color: var(--text-dim);
  }

  .icon-btn:hover {
    background: var(--surface-2);
    color: var(--text);
  }

  .count {
    position: absolute;
    top: 2px;
    right: 0;
    min-width: 17px;
    height: 17px;
    padding: 0 4px;
    border-radius: 999px;
    background: var(--accent);
    color: var(--accent-text);
    font-size: 0.68rem;
    font-weight: 700;
    line-height: 17px;
    text-align: center;
  }

  .panel {
    position: absolute;
    top: calc(100% + 6px);
    right: 0;
    z-index: 60;
    width: min(360px, calc(100vw - 24px));
    max-height: 70dvh;
    overflow-y: auto;
    padding: 6px;
    box-shadow: var(--shadow);
  }

  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 8px 8px;
    border-bottom: 1px solid var(--border);
    margin-bottom: 4px;
  }

  .link {
    padding: 0;
    border: none;
    background: none;
    color: var(--accent);
    font-size: 0.85rem;
  }

  .item {
    display: flex;
    gap: 10px;
    width: 100%;
    padding: 9px 8px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .item:hover {
    background: var(--surface-2);
  }

  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    margin-top: 6px;
    border-radius: 50%;
    background: transparent;
  }

  .item.unread .dot {
    background: var(--accent);
  }

  .item.unread .ttl {
    font-weight: 600;
  }

  .text {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .body,
  .when {
    font-size: 0.8rem;
  }

  .empty {
    padding: 12px 8px;
    margin: 0;
  }
</style>
