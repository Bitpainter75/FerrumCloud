<script>
  // Seite Benachrichtigungen im Bereich Konto, gilt für dieses Gerät: Web-Push ein- und ausschalten, Test senden. Push geht nur
  // über HTTPS und, auf iPhone und iPad, nur in der zum Homescreen hinzugefügten App. Dazu der
  // Schalter des Kontos für die Zahl der ungelesenen Mails am Symbol der installierten App.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { support, currentState, enable, disable, sendTest } from '../../lib/push.js'
  import { post } from '../../lib/api.js'
  import { setAppBadgeEnabled } from '../../lib/navstate.svelte.js'
  import { appBadgeSupported } from '../../lib/appbadge.js'

  let { me } = $props()
  let badgeOn = $state(me?.appBadge !== false)
  let badgeBusy = $state(false)
  let badgeError = $state('')
  const badgeSupported = appBadgeSupported()

  async function toggleBadge() {
    const next = !badgeOn
    badgeBusy = true
    badgeError = ''
    try {
      const res = await post('/me/settings', { appBadge: next })
      badgeOn = res.appBadge !== false
      if (me) me.appBadge = badgeOn
      setAppBadgeEnabled(badgeOn)
    } catch (err) {
      badgeError = errorText(err)
    } finally {
      badgeBusy = false
    }
  }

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

<div class="panel">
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

  {#if mode === 'ready'}
    <div class="page-actions">
      {#if subscribed}
        <button onclick={test} disabled={busy}>{t('push.test')}</button>
        <button onclick={off} disabled={busy}>{t('push.disable')}</button>
      {:else}
        <button class="accent" onclick={on} disabled={busy}>{t('push.enable')}</button>
      {/if}
    </div>
  {/if}

  <h3>{t('appBadge.title')}</h3>
  <label class="check">
    <input type="checkbox" checked={badgeOn} disabled={badgeBusy} onchange={toggleBadge} data-write />
    {t('appBadge.toggle')}
  </label>
  {#if badgeError}<p class="error">{badgeError}</p>{/if}
  <p class="dim small">{t('appBadge.hint')}</p>
  {#if !badgeSupported}<p class="dim small">{t('appBadge.unsupported')}</p>{/if}
</div>

<style>
  .check {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .small {
    font-size: 0.85rem;
  }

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
