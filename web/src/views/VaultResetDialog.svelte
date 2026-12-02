<script>
  // Passwort-Tresor eines Kontos zurücksetzen (nur Administratoren): löscht unwiderruflich alle
  // Einträge, Anhänge, Gruppen, Freigaben und Passkeys des Kontos. Der Administrator kann dabei
  // nichts lesen. Verlangt, den Benutzernamen einzutippen.
  import Dialog from './files/Dialog.svelte'
  import { t } from '../lib/i18n.js'

  let { user, busy = false, onconfirm, onclose } = $props()
  let typed = $state('')
  let ok = $derived(typed.trim() === user.username)

  function submit(e) {
    e.preventDefault()
    if (ok) onconfirm?.(typed.trim())
  }
</script>

<Dialog title={t('accounts.vaultResetTitle', { name: user.username })} {onclose}>
  <form id="vault-reset" onsubmit={submit}>
    <p>{t('accounts.vaultResetIntro')}</p>
    <ul>
      <li>{t('accounts.vaultResetPoint1')}</li>
      <li>{t('accounts.vaultResetPoint2')}</li>
      <li>{t('accounts.vaultResetPoint3')}</li>
    </ul>
    <p class="dim">{t('accounts.vaultResetNoRead')}</p>
    <label>
      {t('accounts.deleteTypeName', { name: user.username })}
      <!-- svelte-ignore a11y_autofocus -->
      <input bind:value={typed} autocomplete="off" autofocus />
    </label>
  </form>
  {#snippet actions()}
    <button type="button" onclick={() => onclose?.()}>{t('files.cancel')}</button>
    <button class="accent danger" form="vault-reset" disabled={!ok || busy}>{t('accounts.vaultReset')}</button>
  {/snippet}
</Dialog>

<style>
  p {
    margin: 0 0 10px;
  }

  ul {
    margin: 0 0 10px;
    padding-left: 20px;
  }

  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
</style>
