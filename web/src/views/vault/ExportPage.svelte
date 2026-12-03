<script>
  // Export der eigenen Einträge: verschlüsselt mit eigenem Kennwort (Format im Handbuch
  // beschrieben, lässt sich wieder importieren) oder ohne Verschlüsselung im JSON-Format von
  // Bitwarden (nach deutlicher Rückfrage). Geteilte Einträge anderer gehören nicht dazu. Anhänge
  // stecken nur im verschlüsselten Export (das Format von Bitwarden kann sie nicht tragen).
  // Dazu eine KeePass-Datei (KDBX 4, Argon2id, AES-256) mit eigenem Kennwort und wahlweise einer
  // erzeugten Schlüsseldatei; gebaut im Browser über lib/kdbxload.js, nichts geht an den Server.
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { encryptExport } from '../../lib/vaultcrypto.js'
  import { toBitwardenJson } from '../../lib/vaultimport.js'
  import { vault, exportAttachments, exportAttachmentBytes } from '../../lib/vaultstore.svelte.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { kdbxModule } from '../../lib/kdbxload.js'
  import { strength } from '../../lib/passgen.js'

  let pw = $state('')
  let pw2 = $state('')
  let busy = $state(false)
  let error = $state('')
  let plainOk = $state(false)
  let kpPw = $state('')
  let kpPw2 = $state('')
  let kpWithKey = $state(false)
  let kpOk = $state(false)
  let kpBusy = $state(false)
  let kpError = $state('')
  // Erzeugte Schlüsseldatei bis zum Speichern (ein zweiter Download direkt danach würde vom
  // Browser oft blockiert).
  let kpKey = $state.raw(null)
  let kpStrength = $derived(kpPw ? strength(kpPw) : null)

  let entries = $derived(vault.items.filter((i) => !i.broken).map((i) => ({ id: i.id, type: i.type, entry: $state.snapshot(i.entry) })))
  let attCount = $derived(vault.items.reduce((n, i) => n + (vault.attachments[i.id] || []).length, 0))
  let stamp = () => new Date().toISOString().slice(0, 10)

  function save(text, name, type = 'application/json') {
    const blob = new Blob([text], { type })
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
      save(JSON.stringify(file, null, 2), `ferrumnix-vault-${stamp()}.json`)
      pw = ''
      pw2 = ''
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function keepass(e) {
    e.preventDefault()
    kpError = ''
    if (kpPw !== kpPw2) {
      kpError = t('vault.exportMismatch')
      return
    }
    if (!(await askConfirm(t('vault.kdbx.exportConfirm'), { okLabel: t('vault.kdbx.exportRun'), title: t('vault.kdbx.export') }))) return
    kpBusy = true
    kpKey = null
    try {
      const m = await kdbxModule()
      const list = []
      for (const x of entries) list.push({ type: x.type, entry: x.entry, attachments: await exportAttachmentBytes(x.id) })
      const keyFile = kpWithKey ? await m.newKeyFile() : null
      const bytes = await m.entriesToKdbx(list, { password: kpPw, keyFile })
      save(bytes, `ferrumnix-vault-${stamp()}.kdbx`, 'application/octet-stream')
      if (keyFile) kpKey = { bytes: keyFile, name: `ferrumnix-vault-${stamp()}.keyx` }
      kpPw = ''
      kpPw2 = ''
      kpOk = false
    } catch (err) {
      kpError = String(err?.code || '').startsWith('kdbx_') ? t('vault.' + err.code.replace(/^kdbx_/, 'kdbx.')) : errorText(err)
    } finally {
      kpBusy = false
    }
  }

  async function plain() {
    if (!(await askConfirm(t('vault.exportPlainConfirm'), { danger: true, okLabel: t('vault.exportPlainOk'), title: t('vault.exportPlain') }))) return
    save(toBitwardenJson(entries.map(({ type, entry }) => ({ type, entry }))), `ferrumnix-vault-unencrypted-${stamp()}.json`)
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

  <section class="card pad">
    <h3><Icon name="key" size={18} /> {t('vault.kdbx.export')}</h3>
    <p class="dim">{t('vault.kdbx.exportHint')}</p>
    {#if attCount}<p class="dim small">{t('vault.exportWithAttachments', { n: attCount })}</p>{/if}
    <form onsubmit={keepass}>
      <label>{t('vault.kdbx.exportPassword')}<input type="password" bind:value={kpPw} minlength="8" autocomplete="new-password" required /></label>
      {#if kpStrength}<span class="dim small">{t('vault.strength' + Math.max(1, kpStrength.score))} · {t('vault.strengthBits', { n: kpStrength.bits })}</span>{/if}
      <label>{t('vault.exportPassword2')}<input type="password" bind:value={kpPw2} minlength="8" autocomplete="new-password" required /></label>
      <label class="check"><input type="checkbox" bind:checked={kpWithKey} /> {t('vault.kdbx.withKeyFile')}</label>
      <label class="check"><input type="checkbox" bind:checked={kpOk} /> {t('vault.kdbx.exportCheck')}</label>
      <div class="page-actions"><button class="accent" disabled={kpBusy || !kpOk || !entries.length}><Icon name="download" size={16} /> {kpBusy ? t('vault.kdbx.exporting') : t('vault.kdbx.exportRun')}</button></div>
    </form>
    {#if kpKey}
      <div class="note">
        <p>{t('vault.kdbx.keyFileSave')}</p>
        <div class="page-actions"><button class="accent" onclick={() => save(kpKey.bytes, kpKey.name, 'application/xml')}><Icon name="download" size={16} /> {t('vault.kdbx.keyFileDownload')}</button></div>
      </div>
    {/if}
    {#if kpError}<p class="error">{kpError}</p>{/if}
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
