<script>
  // Einstellungen des Tresors: automatisch sperren, Code des zweiten Faktors beim Entsperren,
  // neuer Wiederherstellungsschlüssel, Fingerabdruck des eigenen Schlüssels, Tresor löschen.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import RecoveryKeyBox from './RecoveryKeyBox.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { AUTOLOCK_CHOICES } from '../../lib/vault.js'
  import { vault, saveVaultSettings, renewRecovery, resetVault, ownPublicKey } from '../../lib/vaultstore.svelte.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { fingerprint } from '../../lib/vaultcrypto.js'

  let { me } = $props()

  let st = $derived(vault.state || {})
  let code = $state('')
  let askCode = $state(false)
  let msg = $state('')
  let error = $state('')
  let recPw = $state('')
  let newKey = $state('')
  let delPw = $state('')
  let busy = $state(false)
  let ownFp = $state('')

  onMount(async () => {
    const pk = ownPublicKey()
    if (pk) ownFp = await fingerprint(pk).catch(() => '')
  })

  function done(text) {
    msg = text
    error = ''
    setTimeout(() => (msg = ''), 3000)
  }

  async function setAutolock(e) {
    try {
      await saveVaultSettings({ autolockMinutes: Number(e.currentTarget.value) })
      done(t('vault.saved'))
    } catch (err) {
      error = errorText(err)
    }
  }

  async function setRequire(on) {
    if (!on && st.requireTotp && !askCode) {
      askCode = true
      return
    }
    try {
      await saveVaultSettings(on ? { requireTotp: true } : { requireTotp: false, code: code.replace(/\s/g, '') })
      askCode = false
      code = ''
      done(t('vault.saved'))
    } catch (err) {
      error = errorText(err)
    }
  }

  async function renew(e) {
    e.preventDefault()
    busy = true
    error = ''
    try {
      newKey = await renewRecovery(recPw)
      recPw = ''
    } catch (err) {
      error = err?.code === 'wrong_password' ? t('vault.wrongPassword') : errorText(err)
    } finally {
      busy = false
    }
  }

  async function remove(e) {
    e.preventDefault()
    if (!(await askConfirm(t('vault.resetConfirm'), { danger: true, okLabel: t('vault.resetOk') }))) return
    busy = true
    error = ''
    try {
      await resetVault(delPw)
      delPw = ''
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<div class="page">
  {#if newKey}
    <section class="card pad">
      <h3><Icon name="key" size={18} /> {t('vault.recoveryTitle')}</h3>
      <RecoveryKeyBox text={newKey} username={me.username} ondone={() => (newKey = '')} />
    </section>
  {:else}
    <section class="card pad">
      <h3><Icon name="lock" size={18} /> {t('vault.locking')}</h3>
      <label>{t('vault.autolock')}
        <select value={String(st.autolockMinutes ?? 15)} onchange={setAutolock}>
          {#each AUTOLOCK_CHOICES as m (m)}<option value={String(m)}>{m ? t('vault.autolockMinutes', { n: m }) : t('vault.autolockNever')}</option>{/each}
        </select>
      </label>
      <p class="dim small">{t('vault.autolockHint')}</p>
      <label class="check">
        <input type="checkbox" checked={!!st.requireTotp} disabled={!st.totpEnabled} onchange={(e) => setRequire(e.currentTarget.checked)} />
        {t('vault.requireTotp')}
      </label>
      {#if !st.totpEnabled}<p class="dim small">{t('vault.requireTotpNeeds')}</p>{/if}
      {#if askCode}
        <div class="row">
          <input bind:value={code} inputmode="numeric" autocomplete="one-time-code" placeholder={t('vault.code')} aria-label={t('vault.code')} />
          <button class="accent" onclick={() => setRequire(false)}>{t('vault.confirm')}</button>
          <button onclick={() => { askCode = false; code = '' }}>{t('vault.cancel')}</button>
        </div>
      {/if}
    </section>

    <section class="card pad">
      <h3><Icon name="key" size={18} /> {t('vault.recoveryRenew')}</h3>
      <p class="dim">{t('vault.recoveryRenewHint')}</p>
      <form onsubmit={renew} class="row">
        <input type="password" bind:value={recPw} placeholder={t('vault.loginPassword')} aria-label={t('vault.loginPassword')} autocomplete="current-password" required />
        <button class="accent" disabled={busy}>{t('vault.recoveryRenewRun')}</button>
      </form>
    </section>

    {#if ownFp}
      <section class="card pad">
        <h3><Icon name="shield" size={18} /> {t('vault.ownFingerprint')}</h3>
        <p class="mono">{ownFp}</p>
        <p class="dim small">{t('vault.ownFingerprintHint')}</p>
      </section>
    {/if}

    <section class="card pad danger-zone">
      <h3><Icon name="trash" size={18} /> {t('vault.resetTitle')}</h3>
      <p class="dim">{t('vault.resetIntro')}</p>
      <form onsubmit={remove} class="row">
        <input type="password" bind:value={delPw} placeholder={t('vault.loginPassword')} aria-label={t('vault.loginPassword')} autocomplete="current-password" required />
        <button class="danger" disabled={busy}>{t('vault.resetOk')}</button>
      </form>
    </section>
  {/if}
  {#if msg}<p class="ok-msg">{msg}</p>{/if}
  {#if error}<p class="error">{error}</p>{/if}
</div>

<style>
  .page {
    display: flex;
    flex-direction: column;
    gap: 12px;
    max-width: 760px;
  }

  .pad {
    padding: 16px;
  }

  h3 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 0 8px;
    font-size: 1rem;
  }

  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .row input {
    flex: 1;
    min-width: 0;
  }

  .check {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 10px;
  }

  .small {
    margin: 4px 0;
    font-size: 0.85rem;
  }

  .mono {
    font-family: var(--font-mono);
  }

  .danger-zone {
    border-left: 3px solid var(--danger);
  }

  button.danger {
    background: var(--danger);
    border-color: var(--danger);
    color: #fff;
  }

  .ok-msg {
    color: var(--ok);
  }
</style>
