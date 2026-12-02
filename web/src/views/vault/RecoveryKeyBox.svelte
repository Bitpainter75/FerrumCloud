<script>
  // Wiederherstellungsschlüssel anzeigen: kopieren, als Datei speichern, drucken. Weiter geht es
  // erst, wenn er auf einem dieser Wege gesichert und das Häkchen gesetzt ist.
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { instance } from '../../lib/instance.svelte.js'

  let { text, username = '', ondone, doneLabel = '' } = $props()

  let saved = $state(false)
  let confirmed = $state(false)
  let copied = $state(false)

  function fileText() {
    return [
      t('vault.recoveryFileTitle', { name: instance.name || 'FerrumCloud' }),
      '',
      t('vault.recoveryFileAccount', { user: username }),
      t('vault.recoveryFileDate', { date: new Date().toLocaleDateString() }),
      '',
      text,
      '',
      t('vault.recoveryFileHint'),
      ''
    ].join('\n')
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(text)
      copied = true
      saved = true
    } catch {
      copied = false
    }
  }

  function download() {
    const blob = new Blob([fileText()], { type: 'text/plain;charset=utf-8' })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = `ferrumcloud-recovery-key-${username || 'vault'}.txt`
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
    saved = true
  }

  function print() {
    document.body.classList.add('fnx-print-recovery')
    const done = () => {
      document.body.classList.remove('fnx-print-recovery')
      window.removeEventListener('afterprint', done)
    }
    window.addEventListener('afterprint', done)
    window.print()
    saved = true
    setTimeout(done, 1000)
  }
</script>

<div class="box recovery-print">
  <p class="print-only"><strong>{t('vault.recoveryFileTitle', { name: instance.name || 'FerrumCloud' })}</strong><br />{t('vault.recoveryFileAccount', { user: username })}</p>
  <p class="warn"><Icon name="alert" size={18} /> {t('vault.recoveryWarn')}</p>
  <div class="key mono" data-testid="recovery-key">{text}</div>
  <p class="print-only">{t('vault.recoveryFileHint')}</p>
  <div class="row no-print">
    <button onclick={copy}><Icon name="copy" size={16} /> {copied ? t('vault.copied') : t('vault.copy')}</button>
    <button onclick={download}><Icon name="download" size={16} /> {t('vault.recoveryDownload')}</button>
    <button onclick={print}><Icon name="printer" size={16} /> {t('vault.recoveryPrint')}</button>
  </div>
  <label class="confirm no-print"><input type="checkbox" bind:checked={confirmed} disabled={!saved} /> {t('vault.recoveryConfirm')}</label>
  {#if !saved}<p class="dim small no-print">{t('vault.recoverySaveFirst')}</p>{/if}
  <div class="page-actions no-print">
    <button class="accent" disabled={!saved || !confirmed} onclick={() => ondone?.()}>{doneLabel || t('vault.recoveryDone')}</button>
  </div>
</div>

<style>
  .box {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .warn {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    margin: 0;
  }

  .key {
    padding: 14px 16px;
    border: 1px dashed var(--accent);
    border-radius: var(--radius);
    background: var(--surface-2);
    font-family: var(--font-mono);
    font-size: 1.15rem;
    letter-spacing: 0.06em;
    word-break: break-all;
    user-select: all;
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

  .confirm {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .small {
    margin: 0;
    font-size: 0.85rem;
  }

  .print-only {
    display: none;
  }

  :global(body.fnx-print-recovery) .print-only {
    display: block;
  }

  @media print {
    :global(body.fnx-print-recovery *) {
      visibility: hidden;
    }

    :global(body.fnx-print-recovery .recovery-print),
    :global(body.fnx-print-recovery .recovery-print *) {
      visibility: visible;
      color: #000 !important;
      background: #fff !important;
    }

    :global(body.fnx-print-recovery .recovery-print) {
      position: fixed;
      top: 0;
      left: 0;
      right: 0;
      padding: 24px;
    }

    :global(body.fnx-print-recovery .no-print) {
      display: none !important;
    }
  }
</style>
