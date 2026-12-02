<script>
  // Export der eigenen Einträge: verschlüsselt mit eigenem Kennwort (Format im Handbuch
  // beschrieben, lässt sich wieder importieren) oder ohne Verschlüsselung im JSON-Format von
  // Bitwarden (nach deutlicher Rückfrage). Geteilte Einträge anderer gehören nicht dazu. Anhänge
  // stecken nur im verschlüsselten Export (das Format von Bitwarden kann sie nicht tragen).
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { encryptExport } from '../../lib/vaultcrypto.js'
  import { toBitwardenJson } from '../../lib/vaultimport.js'
  import { vault, exportAttachments } from '../../lib/vaultstore.svelte.js'
  import { askConfirm } from '../../lib/ask.svelte.js'

  let pw = $state('')
  let pw2 = $state('')
  let busy = $state(false)
  let error = $state('')
  let plainOk = $state(false)

  let entries = $derived(vault.items.filter((i) => !i.broken).map((i) => ({ id: i.id, type: i.type, entry: $state.snapshot(i.entry) })))
  let attCount = $derived(vault.items.reduce((n, i) => n + (vault.attachments[i.id] || []).length, 0))
  let stamp = () => new Date().toISOString().slice(0, 10)

  function save(text, name) {
    const blob = new Blob([text], { type: 'application/json' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = name
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  }

  async function encrypted(e) {
    e.preventDefault()
    error = ''
    if (pw !== pw2) {
      error = t('vault.exportMismatch')
      return
    }
    busy = true
    try {
      const items = []
      for (const x of entries) {
        const attachments = await exportAttachments(x.id)
        items.push({ type: x.type, entry: x.entry, ...(attachments.length ? { attachments } : {}) })
      }
      const file = await encryptExport(pw, { exportedAt: new Date().toISOString(), items })
      save(JSON.stringify(file, null, 2), `ferrumcloud-vault-${stamp()}.json`)
      pw = ''
      pw2 = ''
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function plain() {
    if (!(await askConfirm(t('vault.exportPlainConfirm'), { danger: true, okLabel: t('vault.exportPlainOk'), title: t('vault.exportPlain') }))) return
    save(toBitwardenJson(entries.map(({ type, entry }) => ({ type, entry }))), `ferrumcloud-vault-unencrypted-${stamp()}.json`)
    plainOk = false
  }
</script>

<div class="page">
  <p class="dim">{t('vault.exportIntro', { n: entries.length })}</p>
  <section class="card pad">
    <h3><Icon name="lock" size={18} /> {t('vault.exportEncrypted')}</h3>
    <p class="dim">{t('vault.exportEncryptedHint')}</p>
    {#if attCount}<p class="dim small">{t('vault.exportWithAttachments', { n: attCount })}</p>{/if}
    <form onsubmit={encrypted}>
      <label>{t('vault.exportPassword')}<input type="password" bind:value={pw} minlength="8" autocomplete="new-password" required /></label>
      <label>{t('vault.exportPassword2')}<input type="password" bind:value={pw2} minlength="8" autocomplete="new-password" required /></label>
      <div class="page-actions"><button class="accent" disabled={busy || !entries.length}><Icon name="download" size={16} /> {t('vault.exportRun')}</button></div>
    </form>
  </section>

  <section class="card pad danger-zone">
    <h3><Icon name="alert" size={18} /> {t('vault.exportPlain')}</h3>
    <p class="dim">{t('vault.exportPlainHint')}</p>
    {#if attCount}<p class="note">{t('vault.exportPlainNoAttachments', { n: attCount })}</p>{/if}
    <label class="check"><input type="checkbox" bind:checked={plainOk} /> {t('vault.exportPlainCheck')}</label>
    <div class="page-actions"><button onclick={plain} disabled={!plainOk || !entries.length}><Icon name="download" size={16} /> {t('vault.exportPlainRun')}</button></div>
  </section>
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
    margin: 0 0 6px;
    font-size: 1rem;
  }

  form {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .check {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .danger-zone {
    border-left: 3px solid var(--danger);
  }

  .note {
    padding: 8px 12px;
    border-radius: var(--radius);
    background: var(--accent-soft);
  }

  .small {
    font-size: 0.85rem;
  }
</style>
