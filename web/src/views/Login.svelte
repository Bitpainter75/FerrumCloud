<script>
  import { instance, logoUrl } from '../lib/instance.svelte.js'
  import { post } from '../lib/api.js'
  import { t, errorText, currentLanguage } from '../lib/i18n.js'
  import { helpUrl } from '../lib/help.js'

  let { onDone } = $props()
  let username = $state('')
  let password = $state('')
  let code = $state('')
  let needCode = $state(false)
  // Statt des Codes aus der App ein Wiederherstellungscode (Telefon nicht zur Hand).
  let useRecovery = $state(false)
  let error = $state('')
  let busy = $state(false)

  async function submit(e) {
    e.preventDefault()
    error = ''
    busy = true
    try {
      await post('/login', needCode ? { username, password, code } : { username, password })
      onDone()
    } catch (err) {
      if (err.code === 'totp_required') {
        // Das Kennwort stimmte; jetzt kommt das Feld für den Code dazu.
        needCode = true
      } else {
        error = errorText(err)
        code = ''
      }
    } finally {
      busy = false
    }
  }
</script>

<div class="page-center">
  <form class="card" onsubmit={submit}>
    <div class="brand"><img src={logoUrl(instance.logo, '/icon-192.png')} alt="" />{instance.name}</div>
    <h1>{t('login.title')}</h1>
    {#if error}<p class="error">{error}</p>{/if}
    <label>{t('login.username')}<input bind:value={username} autocomplete="username" required /></label>
    <label>{t('login.password')}<input type="password" bind:value={password} autocomplete="current-password" required /></label>
    {#if needCode}
      {#if useRecovery}
        <!-- svelte-ignore a11y_autofocus -->
        <label>{t('login.recoveryCode')}<input bind:value={code} autocomplete="off" autocapitalize="off" spellcheck="false" maxlength="16" placeholder="xxxxx-xxxxx" autofocus required /></label>
      {:else}
        <!-- Platz für 16 Zeichen: auch ein Wiederherstellungscode gilt hier und wird nicht abgeschnitten. -->
        <!-- svelte-ignore a11y_autofocus -->
        <label>{t('login.code')}<input bind:value={code} inputmode="numeric" autocomplete="one-time-code" maxlength="16" autofocus required /></label>
      {/if}
      <p><button type="button" class="link" onclick={() => { useRecovery = !useRecovery; code = '' }}>{useRecovery ? t('login.useApp') : t('login.useRecovery')}</button></p>
    {/if}
    <button class="accent" disabled={busy}>{t('login.submit')}</button>
    <p class="help"><a href={helpUrl(currentLanguage(), '01-welcome.html')} target="_blank" rel="noopener">{t('help.title')}</a></p>
  </form>
</div>

<style>
  .help {
    margin: 4px 0 0;
    text-align: center;
    font-size: 0.85rem;
  }

  .help a {
    color: var(--text-dim);
  }

  .link {
    border: none;
    background: none;
    padding: 0;
    color: var(--text-dim);
    text-decoration: underline;
  }
</style>
