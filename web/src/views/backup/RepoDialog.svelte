<script>
  // Repository einbinden (vorhandenes) oder neu anlegen, oder einen Eintrag bearbeiten. "Verbindung
  // testen" prüft ohne Speichern und zeigt beim ersten Verbinden den Host-Schlüssel.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import ServerFolderDialog from '../ServerFolderDialog.svelte'
  import { startPathFor } from '../../lib/serverfs.js'
  import { listKeys, createRepository, updateRepository, testRepository, repoErrors, encryptions, backupPath, compressions, repoDefaultsForm, repoDefaultsBody, mergeExcludes, backupError } from '../../lib/backup.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { t, errorText } from '../../lib/i18n.js'

  // repo: vorhandener Eintrag zum Bearbeiten; init: neues Repository anlegen statt einbinden.
  let { repo = null, init = false, onclose, onsaved } = $props()

  let f = $state(
    untrack(() => ({
      name: repo?.name || '',
      kind: repo?.kind || 'ssh',
      url: repo?.url || '',
      sshKeyId: repo?.sshKeyId || 0,
      passphrase: '',
      encryption: 'repokey-blake2',
      init,
    })),
  )
  // Vorgaben für neue Pläne auf diesem Repository (Ausdünnen, Ausschlüsse, Kompression).
  let d = $state(untrack(() => repoDefaultsForm(repo)))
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

  function body() {
    const b = {
      name: f.name.trim(),
      kind: f.kind,
      url: f.url.trim(),
      sshKeyId: f.kind === 'ssh' ? Number(f.sshKeyId) : 0,
      passphrase: f.passphrase,
      defaults: repoDefaultsBody(d),
    }
    if (!repo) {
      b.init = !!f.init
      if (f.init) b.encryption = f.encryption
    }
    return b
  }

  async function runTest() {
    busy = true
    test = null
    error = ''
    try {
      const b = body()
      test = await testRepository({ kind: b.kind, url: b.url, sshKeyId: b.sshKeyId, passphrase: b.passphrase, id: repo?.id })
    } catch (err) {
      error = backupError(err, errorText)
    } finally {
      busy = false
    }
  }

  async function submit(e) {
    e.preventDefault()
    invalid = repoErrors(f, !repo)
    if (invalid.length) {
      error = t('backup.formInvalid')
      return
    }
    busy = true
    error = ''
    try {
      if (repo) await updateRepository(repo.id, body())
      else await createRepository(body())
      onsaved?.()
    } catch (err) {
      error = backupError(err, errorText)
    } finally {
      busy = false
    }
  }

  // Lokales Repository: Ordner auf dem Server wählen statt den Pfad zu tippen.
  let serverPick = $state(false)

  function goKeys() {
    onclose?.()
    navigate(backupPath('keys'))
  }

  let title = $derived(repo ? t('backup.repo.edit') : init ? t('backup.repo.create') : t('backup.repo.attach'))
</script>

<Dialog {title} {onclose} wide>
  <form class="bk-form" id="repo-form" onsubmit={submit}>
    {#if error}<p class="error">{error}</p>{/if}
    {#if !repo}
      <p class="dim bk-small" style="margin-top: 0">{init ? t('backup.repo.createIntro') : t('backup.repo.attachIntro')}</p>
    {/if}
    <label class:bad={bad('name')}>{t('backup.name')}<input bind:value={f.name} maxlength="64" placeholder={t('backup.repo.namePlaceholder')} /></label>
    <div class="bk-cols">
      <label>{t('backup.repo.kind')}
        <select bind:value={f.kind}>
          <option value="ssh">{t('backup.repo.kindSsh')}</option>
          <option value="local">{t('backup.repo.kindLocal')}</option>
        </select>
      </label>
      {#if f.kind === 'ssh'}
        <label class:bad={bad('sshKeyId')}>{t('backup.repo.sshKey')}
          <select bind:value={f.sshKeyId}>
            <option value={0}>{t('backup.choose')}</option>
            {#each keys as k (k.id)}<option value={k.id}>{k.name}</option>{/each}
          </select>
        </label>
      {/if}
    </div>
    {#if f.kind === 'ssh' && keys.length === 0}
      <p class="hint">{t('backup.repo.noKeys')} <button type="button" class="linkbtn" onclick={goKeys}>{t('backup.nav.keys')}</button></p>
    {/if}
    <label class:bad={bad('url')}>{t('backup.repo.url')}
      <input bind:value={f.url} class="bk-mono" autocomplete="off" placeholder={f.kind === 'ssh' ? 'ssh://u123456@u123456.your-storagebox.de:23/./borg/nas' : '/mnt/backup/borg/nas'} />
    </label>
    <div class="pick-row">
      <p class="hint">{f.kind === 'ssh' ? t('backup.repo.urlHintSsh') : t('backup.repo.urlHintLocal')}{#if f.kind === 'local' && init && !repo}{' '}{t('fspick.repoInitHint')}{/if}</p>
      {#if f.kind === 'local'}
        <button type="button" onclick={() => (serverPick = true)}><Icon name="server" size={16} /> {t('fspick.button')}</button>
      {/if}
    </div>
    <label class:bad={bad('passphrase')}>{t('backup.repo.passphrase')}
      <input type="password" bind:value={f.passphrase} autocomplete="new-password" placeholder={repo ? t('backup.passphraseKeep') : ''} />
    </label>

    {#if !repo && init}
      <label>{t('backup.repo.encryption')}
        <select bind:value={f.encryption}>
          {#each encryptions as e (e)}<option value={e}>{e}</option>{/each}
        </select>
      </label>
      <p class="bk-note warn">{t('backup.repo.exportWarning')}</p>
    {/if}

    <fieldset>
      <legend>{t('backup.repo.defaults')}</legend>
      <p class="hint" style="margin-top: 0">{t('backup.repo.defaultsHint')}</p>
      <div class="bk-cols5">
        {#each ['hourly', 'daily', 'weekly', 'monthly', 'yearly'] as k (k)}
          <label>{t('backup.prune.' + k)}<input type="number" min="0" step="1" bind:value={d.prune[k]} placeholder="0" /></label>
        {/each}
      </div>
      <label>{t('backup.prune.within')}<input type="number" min="0" step="1" bind:value={d.prune.within} placeholder="0" /></label>
      <label>{t('backup.plan.excludes')}
        <textarea bind:value={d.excludes} rows="6" class="bk-mono"></textarea>
      </label>
      <div class="pick-row">
        <p class="hint">{t('backup.plan.excludesHint')}</p>
        <button type="button" onclick={() => (d.excludes = mergeExcludes(d.excludes))}>{t('backup.plan.addDefaultExcludes')}</button>
      </div>
      <label>{t('backup.plan.compression')}
        <select bind:value={d.compression}>
          {#each compressions as c (c)}<option value={c}>{c}</option>{/each}
        </select>
      </label>
    </fieldset>

    {#if test}
      <div class="bk-note" class:danger={!test.ok}>
        <strong>{test.ok ? t('backup.repo.testOk', { n: test.archives ?? 0 }) : t('backup.repo.testFailed')}</strong>
        {#if test.message}<div class="bk-small">{test.message}</div>{/if}
        {#if test.hostKeyFingerprint}
          <div class="bk-small" style="margin-top: 6px">{t('backup.repo.hostKey')}</div>
          <div class="bk-mono">{test.hostKeyFingerprint}</div>
          <div class="dim bk-small">{t('backup.repo.hostKeyHint')}</div>
        {/if}
      </div>
    {/if}
  </form>

  {#snippet actions()}
    <button onclick={onclose}>{t('files.cancel')}</button>
    <button onclick={runTest} disabled={busy}><Icon name="refresh" size={16} /> {t('backup.repo.test')}</button>
    <button class="accent" type="submit" form="repo-form" disabled={busy}>{repo ? t('backup.save') : init ? t('backup.repo.createSubmit') : t('backup.repo.attachSubmit')}</button>
  {/snippet}
</Dialog>

{#if serverPick}
  <ServerFolderDialog
    start={startPathFor(f.url)}
    onpick={(abs) => {
      serverPick = false
      f.url = init && !repo ? abs.replace(/\/$/, '') + '/' : abs
    }}
    onclose={() => (serverPick = false)}
  />
{/if}

<style>
  .pick-row {
    display: flex;
    align-items: flex-start;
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
</style>
