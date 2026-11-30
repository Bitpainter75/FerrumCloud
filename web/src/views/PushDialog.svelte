<script>
  // Benachrichtigungen auf diesem Gerät: Web-Push ein- und ausschalten, Test senden. Push geht nur
  // über HTTPS und, auf iPhone und iPad, nur in der zum Homescreen hinzugefügten App.
  import { onMount } from 'svelte'
  import Dialog from './files/Dialog.svelte'
  import Icon from './Icon.svelte'
  import { t, errorText } from '../lib/i18n.js'
  import { support, currentState, enable, disable, sendTest } from '../lib/push.js'

  let { onclose } = $props()

  let mode = $state(support())
  let subscribed = $state(false)
  let busy = $state(false)
  let info = $state('')
  let error = $state('')

  async function refresh() {
    mode = support()
    if (mode === 'ready') subscribed = (await currentState()).subscribed
  }

  onMount(refresh)

  async function run(fn) {
    busy = true
    error = ''
    info = ''
    try {
      await fn()
    } catch (err) {
      error = err.code === 'denied' ? t('push.deniedNow') : errorText(err)
    } finally {
      busy = false
      await refresh()
    }
  }

  const on = () => run(enable)
  const off = () => run(disable)
  const test = () =>
    run(async () => {
      const res = await sendTest()
      info = res.sent > 0 ? t('push.testSent', { n: res.sent }) : t('push.testNone')
    })
</script>

<Dialog title={t('push.title')} {onclose}>
  <p class="dim">{t('push.intro')}</p>

  <div class="state card">
    <Icon name="bell" />
    <span>
      {#if mode === 'insecure'}{t('push.insecure')}
      {:else if mode === 'unsupported'}{t('push.unsupported')}
      {:else if mode === 'denied'}{t('push.denied')}
      {:else if subscribed}{t('push.on')}
      {:else}{t('push.off')}{/if}
    </span>
  </div>

  {#if error}<p class="error">{error}</p>{/if}
  {#if info}<p class="dim">{info}</p>{/if}

  {#snippet actions()}
    {#if mode === 'ready'}
      {#if subscribed}
        <button onclick={test} disabled={busy}>{t('push.test')}</button>
        <button onclick={off} disabled={busy}>{t('push.disable')}</button>
      {:else}
        <button class="accent" onclick={on} disabled={busy}>{t('push.enable')}</button>
      {/if}
    {:else}
      <button onclick={onclose}>{t('files.close')}</button>
    {/if}
  {/snippet}
</Dialog>

<style>
  .state {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 12px 14px;
    margin: 8px 0;
  }

  .state :global(svg) {
    flex: none;
    color: var(--accent);
  }
</style>
