<script>
  // Verbindung anlegen oder bearbeiten: Server, Benutzer, Anmeldung mit SSH-Schlüssel des Backups
  // oder Kennwort, Startordner. "Verbindung testen" holt den Host-Schlüssel des Servers und meldet
  // sich zur Probe an; gespeichert wird ein neuer Rechner erst mit bestätigtem Fingerabdruck.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { listKeys, backupPath } from '../../lib/backup.js'
  import { createConnection, updateConnection, testConnection, emptyConnForm, connFormOf, connBodyOf, connFormErrors, codeText } from '../../lib/remote.js'
  import { connectionChanged } from '../../lib/deploy.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'

  let { connection = null, onclose, onsaved } = $props()

  let f = $state(untrack(() => (connection ? connFormOf(connection) : emptyConnForm())))
  let keys = $state([])
  let invalid = $state([])
  let error = $state('')
  let test = $state(null)
  let busy = $state(false)

  onMount(async () => {
    keys = await listKeys().catch(() => [])
    if (!f.sshKeyId && keys.length === 1) f.sshKeyId = keys[0].id
  })

  const bad = (k) => invalid.includes(k)
  let hasPassword = $derived(!!connection?.hasPassword && connection?.auth === 'password')

  let tested = $state(null) // { host, port }
  let testValid = $derived(!!tested && tested.host === f.host.trim() && Number(tested.port) === (Number(f.port) || 22))
  let needsConfirm = $derived(connectionChanged(connection, f))

  async function runTest() {
    invalid = connFormErrors(f, hasPassword).filter((k) => k !== 'name')
    if (invalid.length) {
      error = t('deploy.formInvalid')
      return
    }
    busy = true
    test = null
    error = ''
    try {
      const b = connBodyOf(f)
      test = await testConnection({ ...b, connectionId: connection?.id || 0 })
      tested = { host: f.host.trim(), port: Number(f.port) || 22 }
      f.hostKeyFingerprint = test.fingerprint || ''
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function submit(e) {
    e.preventDefault()
    invalid = connFormErrors(f, hasPassword)
    if (invalid.length) {
      error = t('deploy.formInvalid')
      return
    }
    if (needsConfirm && (!testValid || !f.hostKeyFingerprint)) {
      error = t('deploy.testFirst')
      return
    }
    busy = true
    error = ''
    try {
      const b = connBodyOf(f)
      if (!testValid) b.hostKeyFingerprint = ''
      const saved = connection ? await updateConnection(connection.id, b) : await createConnection(b)
      onsaved?.(saved)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  function goKeys() {
    onclose?.()
    navigate(backupPath('keys'))
  }
</script>

<Dialog title={connection ? t('connections.edit') : t('connections.add')} {onclose} wide>
  <form class="bk-form" id="conn-form" onsubmit={submit}>
    {#if error}<p class="error">{error}</p>{/if}
    <label class:bad={bad('name')}>{t('deploy.name')}<input bind:value={f.name} maxlength="200" placeholder={t('connections.namePlaceholder')} /></label>

    <fieldset>
      <legend>{t('deploy.server')}</legend>
      <div class="bk-cols">
        <label class:bad={bad('host')}>{t('deploy.host')}<input bind:value={f.host} class="bk-mono" autocomplete="off" placeholder="sftp.example.com" /></label>
        <label class:bad={bad('port')}>{t('deploy.port')}<input type="number" min="1" max="65535" bind:value={f.port} /></label>
      </div>
      <label class:bad={bad('username')}>{t('deploy.username')}<input bind:value={f.username} class="bk-mono" autocomplete="off" /></label>

      <div class="auth" role="radiogroup" aria-label={t('connections.auth')}>
        <label class="bk-check"><input type="radio" bind:group={f.auth} value="key" /> {t('connections.authKey')}</label>
        <label class="bk-check"><input type="radio" bind:group={f.auth} value="password" /> {t('connections.authPassword')}</label>
      </div>
      {#if f.auth === 'key'}
        <label class:bad={bad('sshKeyId')}>{t('deploy.sshKey')}
          <select bind:value={f.sshKeyId}>
            <option value={0}>{t('backup.choose')}</option>
            {#each keys as k (k.id)}<option value={k.id}>{k.name}</option>{/each}
          </select>
        </label>
        <p class="hint">
          {keys.length === 0 ? t('deploy.noKeys') : t('deploy.keyHint')}
          <button type="button" class="linkbtn" onclick={goKeys}>{t('backup.nav.keys')}</button>
        </p>
      {:else}
        <label class:bad={bad('password')}>{t('connections.password')}
          <input type="password" bind:value={f.password} autocomplete="new-password" placeholder={hasPassword ? t('connections.passwordKeep') : ''} />
        </label>
        <p class="hint">{t('connections.passwordHint')}</p>
      {/if}

      <label class:bad={bad('startPath')}>{t('connections.startPath')}<input bind:value={f.startPath} class="bk-mono" autocomplete="off" placeholder="/var/www" /></label>
      <p class="hint">{t('connections.startPathHint')}</p>

      {#if test}
        <div class="bk-note" class:danger={!test.ok || test.changed}>
          <strong>{test.ok ? t('connections.testOk', { n: test.entries?.length ?? 0, path: test.path }) : t('deploy.testFailed')}</strong>
          {#if test.message}<div class="bk-small">{codeText(test.message, t)}</div>{/if}
          {#if test.fingerprint}
            <div class="bk-small" style="margin-top: 6px">{t('deploy.hostKey')}</div>
            <div class="bk-mono">{test.fingerprint}</div>
            {#if test.changed}
              <div class="bk-small error">{t('deploy.hostKeyChanged', { old: test.storedFingerprint })}</div>
            {:else}
              <div class="dim bk-small">{t('connections.hostKeyHint')}</div>
            {/if}
          {/if}
        </div>
      {:else if needsConfirm}
        <p class="hint">{t('deploy.testFirst')}</p>
      {/if}
    </fieldset>
  </form>

  {#snippet actions()}
    <button onclick={onclose}>{t('files.cancel')}</button>
    <button onclick={runTest} disabled={busy}><Icon name="refresh" size={16} /> {t('deploy.test')}</button>
    <button class="accent" type="submit" form="conn-form" disabled={busy}>{t('backup.save')}</button>
  {/snippet}
</Dialog>

<style>
  .auth {
    display: flex;
    gap: 18px;
    margin-bottom: 10px;
  }

  .linkbtn {
    border: none;
    background: none;
    padding: 0;
    color: var(--accent);
    text-decoration: underline;
  }

  fieldset {
    margin-bottom: 12px;
  }
</style>
