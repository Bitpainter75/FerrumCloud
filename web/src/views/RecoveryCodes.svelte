<script>
  // Zeigt frisch erzeugte Wiederherstellungscodes, genau einmal: Kopieren und als Textdatei
  // herunterladen, mit dem Hinweis, sie gut aufzubewahren.
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.js'
  import { instance } from '../lib/instance.svelte.js'
  import { recoveryFileText, recoveryFileName } from '../lib/recovery.js'

  let { codes, username = '' } = $props()
  let copied = $state(false)

  function text() {
    return recoveryFileText(codes, {
      username,
      instance: instance.name || 'FerrumCloud',
      heading: t('recovery.fileHeading'),
      note: t('recovery.fileNote'),
    })
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(text())
      copied = true
      setTimeout(() => (copied = false), 2000)
    } catch {
      copied = false
    }
  }

  function download() {
    const url = URL.createObjectURL(new Blob([text()], { type: 'text/plain;charset=utf-8' }))
    const a = document.createElement('a')
    a.href = url
    a.download = recoveryFileName(username)
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  }
</script>

<p class="dim">{t('recovery.showIntro')}</p>
<ul class="codes">
  {#each codes as c (c)}<li>{c}</li>{/each}
</ul>
<p class="warn">{t('recovery.keepSafe')}</p>
<div class="row">
  <button type="button" onclick={copy}><Icon name="copy" size={16} /> {copied ? t('recovery.copied') : t('recovery.copy')}</button>
  <button type="button" onclick={download}><Icon name="download" size={16} /> {t('recovery.download')}</button>
</div>

<style>
  .codes {
    list-style: none;
    margin: 8px 0;
    padding: 12px;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 6px 16px;
    background: var(--surface-2);
    border-radius: 8px;
    font-family: ui-monospace, 'JetBrains Mono', Menlo, monospace;
    font-size: 1.05rem;
    letter-spacing: 0.04em;
    user-select: all;
  }

  .warn {
    color: var(--text);
    font-weight: 600;
  }

  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .row button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
</style>
