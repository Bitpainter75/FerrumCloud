<script>
  // Ziel anlegen oder bearbeiten: Ordner der Ablage, Server, Benutzer, SSH-Schlüssel, Zielordner,
  // Löschen, Ausschlüsse und Abstand. "Verbindung testen" holt den Host-Schlüssel des Servers;
  // gespeichert wird ein neuer Rechner erst, wenn sein Fingerabdruck so bestätigt ist.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import Icon from '../Icon.svelte'
  import { listKeys, backupPath } from '../../lib/backup.js'
  import {
    createTarget,
    updateTarget,
    testTarget,
    emptyForm,
    formOf,
    bodyOf,
    formErrors,
    connectionChanged,
    intervals,
    intervalText,
    sourceText,
    defaultExcludes,
  } from '../../lib/deploy.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'

  // target: vorhandenes Ziel; sonst neu, wahlweise mit Ordner (area, path).
  let { target = null, area = 0, path = '', areas = [], areaLabel = (a) => a.name, onclose, onsaved } = $props()

  let f = $state(untrack(() => (target ? formOf(target) : emptyForm(area, path))))
  let keys = $state([])
  let invalid = $state([])
  let error = $state('')
  let test = $state(null)
  let busy = $state(false)
  let picking = $state(false)

  onMount(async () => {
    keys = await listKeys().catch(() => [])
    if (!f.sshKeyId && keys.length === 1) f.sshKeyId = keys[0].id
  })

  const bad = (k) => invalid.includes(k)

  // Ein Test gilt nur für den Rechner und Port, mit denen er lief.
  let tested = $state(null) // { host, port }
  let testValid = $derived(!!tested && tested.host === f.host.trim() && Number(tested.port) === (Number(f.port) || 22))
  let needsConfirm = $derived(connectionChanged(target, f))

  async function runTest() {
    invalid = formErrors(f).filter((k) => ['host', 'port', 'username', 'sshKeyId', 'remotePath'].includes(k))
    if (invalid.length) {
      error = t('deploy.formInvalid')
      return
    }
    busy = true
    test = null
    error = ''
    try {
      const b = bodyOf(f)
      test = await testTarget({ host: b.host, port: b.port, username: b.username, sshKeyId: b.sshKeyId, remotePath: b.remotePath, targetId: target?.id || 0 })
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
    invalid = formErrors(f)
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
      const b = bodyOf(f)
      // Ohne neuen Test bleibt der gespeicherte Host-Schlüssel.
      if (!testValid) b.hostKeyFingerprint = ''
      const saved = target ? await updateTarget(target.id, b) : await createTarget(b)
      onsaved?.(saved)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  function picked(a, p) {
    f.areaId = a
    f.path = p
    if (!f.name.trim() && p) f.name = p.split('/').pop()
    picking = false
  }

  function goKeys() {
    onclose?.()
    navigate(backupPath('keys'))
  }

  function addDefaults() {
    const have = f.excludes.split('\n').map((s) => s.trim())
    const add = defaultExcludes.filter((x) => !have.includes(x))
    if (add.length) f.excludes = [f.excludes.trim(), ...add].filter(Boolean).join('\n')
  }
</script>

<Dialog title={target ? t('deploy.edit') : t('deploy.add')} {onclose} wide>
  <form class="bk-form" id="deploy-form" onsubmit={submit}>
    {#if error}<p class="error">{error}</p>{/if}
    <label class:bad={bad('name')}>{t('deploy.name')}<input bind:value={f.name} maxlength="200" placeholder={t('deploy.namePlaceholder')} /></label>

    <div class="field" class:bad={bad('source')}>
      <span>{t('deploy.source')}</span>
      <div class="pick-row">
        <span class="bk-mono">{f.areaId ? sourceText(areas, f.areaId, f.path, areaLabel) : t('deploy.noSource')}</span>
        <button type="button" onclick={() => (picking = true)}><Icon name="folder" size={16} /> {t('deploy.chooseSource')}</button>
      </div>
    </div>

    <fieldset>
      <legend>{t('deploy.server')}</legend>
      <div class="bk-cols">
        <label class:bad={bad('host')}>{t('deploy.host')}<input bind:value={f.host} class="bk-mono" autocomplete="off" placeholder="www.example.com" /></label>
        <label class:bad={bad('port')}>{t('deploy.port')}<input type="number" min="1" max="65535" bind:value={f.port} /></label>
      </div>
      <div class="bk-cols">
        <label class:bad={bad('username')}>{t('deploy.username')}<input bind:value={f.username} class="bk-mono" autocomplete="off" /></label>
        <label class:bad={bad('sshKeyId')}>{t('deploy.sshKey')}
          <select bind:value={f.sshKeyId}>
            <option value={0}>{t('backup.choose')}</option>
            {#each keys as k (k.id)}<option value={k.id}>{k.name}</option>{/each}
          </select>
        </label>
      </div>
      <p class="hint">
        {keys.length === 0 ? t('deploy.noKeys') : t('deploy.keyHint')}
        <button type="button" class="linkbtn" onclick={goKeys}>{t('backup.nav.keys')}</button>
      </p>
      <label class:bad={bad('remotePath')}>{t('deploy.remotePath')}<input bind:value={f.remotePath} class="bk-mono" autocomplete="off" placeholder="/var/www/html" /></label>
      <p class="hint">{t('deploy.remotePathHint')}</p>

      {#if test}
        <div class="bk-note" class:danger={!test.ok || test.changed}>
          <strong>{test.ok ? (test.missing ? t('deploy.testMissing') : t('deploy.testOk', { n: test.entries?.length ?? 0 })) : t('deploy.testFailed')}</strong>
          {#if test.message}<div class="bk-small">{test.message}</div>{/if}
          {#if test.fingerprint}
            <div class="bk-small" style="margin-top: 6px">{t('deploy.hostKey')}</div>
            <div class="bk-mono">{test.fingerprint}</div>
            {#if test.changed}
              <div class="bk-small error">{t('deploy.hostKeyChanged', { old: test.storedFingerprint })}</div>
            {:else}
              <div class="dim bk-small">{t('deploy.hostKeyHint')}</div>
            {/if}
          {/if}
        </div>
      {:else if needsConfirm}
        <p class="hint">{t('deploy.testFirst')}</p>
      {/if}
    </fieldset>

    <label class="bk-check">
      <input type="checkbox" bind:checked={f.deleteExtra} />
      {t('deploy.deleteExtra')}
    </label>
    {#if f.deleteExtra}
      <p class="bk-note danger">{t('deploy.deleteExtraWarning')}</p>
    {:else}
      <p class="hint" style="margin-top: 4px">{t('deploy.deleteExtraHint')}</p>
    {/if}

    <label>{t('deploy.excludes')}
      <textarea bind:value={f.excludes} rows="4" class="bk-mono"></textarea>
    </label>
    <div class="pick-row">
      <p class="hint">{t('deploy.excludesHint')}</p>
      <button type="button" onclick={addDefaults}>{t('deploy.addDefaultExcludes')}</button>
    </div>

    <label>{t('deploy.interval')}
      <select bind:value={f.intervalMinutes}>
        {#each intervals as n (n)}<option value={n}>{intervalText(n, t)}</option>{/each}
      </select>
    </label>
  </form>

  {#snippet actions()}
    <button onclick={onclose}>{t('files.cancel')}</button>
    <button onclick={runTest} disabled={busy}><Icon name="refresh" size={16} /> {t('deploy.test')}</button>
    <button class="accent" type="submit" form="deploy-form" disabled={busy}>{t('backup.save')}</button>
  {/snippet}
</Dialog>

{#if picking}
  <MoveDialog
    {areas}
    startArea={f.areaId || areas.find((a) => a.kind !== 'personal')?.id || areas[0]?.id}
    startPath={f.areaId ? f.path : ''}
    title={t('deploy.chooseSource')}
    confirmLabel={t('roots.choose')}
    minLevel={1}
    onconfirm={picked}
    onclose={() => (picking = false)}
  />
{/if}

<style>
  .field {
    display: block;
    margin-bottom: 12px;
  }

  .field > span {
    display: block;
    margin-bottom: 4px;
    font-size: 0.9rem;
    color: var(--text-dim);
  }

  .field.bad .bk-mono {
    color: var(--danger);
  }

  .pick-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .pick-row button {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 6px;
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
