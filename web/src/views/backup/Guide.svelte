<script>
  // Wiederherstellen ohne FerrumCloud: Schritt für Schritt mit Borg auf einem beliebigen Rechner,
  // mit den Werten des gewählten Repositorys (Adresse, Rechner, Port). Die Passphrase erscheint
  // nie; sie steht verschlüsselt in FerrumCloud und muss getrennt aufbewahrt werden. Ausführlich
  // in docs/wiederherstellen-ohne-ferrumcloud.md.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import { getOverview, keyExportUrl, sshParts, isStorageBox, guideCommands } from '../../lib/backup.js'
  import { t, errorText } from '../../lib/i18n.js'

  let data = $state(null)
  let error = $state('')
  let repoId = $state(0)

  onMount(async () => {
    try {
      data = await getOverview()
      // Vorauswahl: ein Repository eines Plans, der FerrumCloud selbst sichert.
      const self = data.plans.find((p) => p.enabled && p.selection?.ferrumnix)
      const pick = self ? data.repositories.find((r) => r.id === self.repositoryId || r.planId === self.id) : null
      repoId = (pick || data.repositories[0])?.id || 0
    } catch (err) {
      error = errorText(err)
    }
  })

  let repo = $derived(data?.repositories.find((r) => r.id === Number(repoId)) || null)
  let parts = $derived(repo ? sshParts(repo.kind, repo.url) : null)
  let cmd = $derived(repo ? guideCommands(repo, data?.dataDir || '/data') : null)

  async function copy(text) {
    try {
      await navigator.clipboard.writeText(text)
    } catch {
      // ohne Zwischenablage (http im Heimnetz): Text steht zum Markieren da
    }
  }
</script>

<div class="bk-head">
  <h2>{t('backup.guide.title')}</h2>
</div>
<p class="dim bk-small" style="margin-top: -4px">{t('backup.guide.intro')}</p>
{#if error}<p class="error">{error}</p>{/if}

{#if data}
  {#if data.repositories.length === 0}
    <div class="card bk-empty dim">{t('backup.repo.none')}</div>
  {:else}
    <label class="pick">{t('backup.guide.repository')}
      <select bind:value={repoId}>
        {#each data.repositories as r (r.id)}<option value={r.id}>{r.name}</option>{/each}
      </select>
    </label>

    {#if repo && cmd}
      <div class="card facts">
        <dl class="bk-facts">
          <dt>{t('backup.guide.url')}</dt><dd class="bk-mono">{repo.url}</dd>
          {#if parts && repo.kind === 'ssh'}
            <dt>{t('backup.guide.host')}</dt><dd class="bk-mono">{parts.host}</dd>
            <dt>{t('backup.guide.port')}</dt><dd class="bk-mono">{parts.port}</dd>
            <dt>{t('backup.guide.user')}</dt><dd class="bk-mono">{parts.user}</dd>
          {/if}
          <dt>{t('backup.guide.encryption')}</dt><dd>{repo.encryption || '-'}</dd>
        </dl>
        <div class="bk-actions" style="justify-content: flex-start">
          <a class="dl" href={keyExportUrl(repo.id)} download><Icon name="key" size={16} /> {t('backup.guide.keyExport')}</a>
        </div>
      </div>

      <p class="bk-note warn">{t('backup.guide.keepSeparately')}</p>

      <ol class="steps">
        <li>
          <h3>{t('backup.guide.s1')}</h3>
          <p>{t('backup.guide.s1Text')}</p>
          <pre><code>{cmd.install}</code><button type="button" class="copy" onclick={() => copy(cmd.install)} title={t('backup.guide.copy')}><Icon name="copy" size={14} /></button></pre>
        </li>
        {#if repo.kind === 'ssh'}
          <li>
            <h3>{t('backup.guide.s2')}</h3>
            <p>{t('backup.guide.s2Text')}{isStorageBox(parts?.host) ? ' ' + t('backup.guide.s2StorageBox') : ''}</p>
          </li>
        {/if}
        <li>
          <h3>{t('backup.guide.s3')}</h3>
          <p>{t('backup.guide.s3Text')}</p>
          <pre><code>{cmd.env}</code><button type="button" class="copy" onclick={() => copy(cmd.env)} title={t('backup.guide.copy')}><Icon name="copy" size={14} /></button></pre>
        </li>
        <li>
          <h3>{t('backup.guide.s4')}</h3>
          <pre><code>{cmd.list}</code><button type="button" class="copy" onclick={() => copy(cmd.list)} title={t('backup.guide.copy')}><Icon name="copy" size={14} /></button></pre>
          <p class="dim bk-small">{t('backup.guide.s4Key')}</p>
          <pre><code>{cmd.keyImport}</code></pre>
        </li>
        <li>
          <h3>{t('backup.guide.s5')}</h3>
          <p>{t('backup.guide.s5Text')}</p>
          <pre><code>{cmd.extract}</code><button type="button" class="copy" onclick={() => copy(cmd.extract)} title={t('backup.guide.copy')}><Icon name="copy" size={14} /></button></pre>
        </li>
        <li>
          <h3>{t('backup.guide.s6')}</h3>
          <p>{t('backup.guide.s6Text')}</p>
          <pre><code>{cmd.ferrumnix}</code><button type="button" class="copy" onclick={() => copy(cmd.ferrumnix)} title={t('backup.guide.copy')}><Icon name="copy" size={14} /></button></pre>
          <p class="dim bk-small">{t('backup.guide.s6Access')}</p>
        </li>
      </ol>
    {/if}
  {/if}
{:else if !error}
  <p class="dim">{t('app.loading')}</p>
{/if}

<style>
  .pick {
    max-width: 420px;
  }

  .dl {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 8px 14px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface-2);
    color: var(--text);
    text-decoration: none;
  }

  .facts {
    margin-bottom: 12px;
  }

  .steps {
    padding-left: 22px;
  }

  .steps li {
    margin-bottom: 18px;
  }

  .steps h3 {
    margin: 0 0 4px;
    font-size: 1rem;
  }

  .steps p {
    margin: 0 0 8px;
  }

  pre {
    position: relative;
    margin: 0 0 8px;
    padding: 12px 40px 12px 14px;
    overflow-x: auto;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--code-bg, var(--surface-2));
    font-size: 0.85rem;
    line-height: 1.5;
  }

  .copy {
    position: absolute;
    top: 6px;
    right: 6px;
    display: inline-flex;
    padding: 5px;
    border: 1px solid var(--border);
    border-radius: 6px;
    background: var(--surface);
    color: var(--text-dim);
  }
</style>
