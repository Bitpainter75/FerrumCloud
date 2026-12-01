<script>
  // Hinweis zu einer gescheiterten Texterkennung: der übersetzte Grund, die Zeile aus der
  // Ausgabe des Programms zum Aufklappen und "Erneut versuchen" (mit Recht Bearbeiten).
  // Gemeinsam für Eingangskarte und Detailleiste; dass sie läuft, zeigen beide selbst als
  // Kennzeichen ("Text wird erkannt").
  import Icon from '../Icon.svelte'
  import { reprocessDoc, ocrReasonText } from '../../lib/docs.js'
  import { t, errorText } from '../../lib/i18n.js'

  // onretried bekommt das Dokument nach dem Anstoßen (Zustand pending).
  let { doc, canWrite = false, onretried } = $props()

  let busy = $state(false)
  let error = $state('')
  let reason = $derived(ocrReasonText(doc, t))

  async function retry() {
    busy = true
    error = ''
    try {
      const d = await reprocessDoc(doc.areaId, doc.path)
      onretried?.(d)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

{#if doc?.ocr === 'failed'}
  <div class="ocr-note failed" role="status">
    <div class="line">
      <Icon name="alert" size={16} />
      <span><strong>{t('docs.ocrFailed')}</strong>{#if reason}: {reason}{/if}</span>
    </div>
    {#if doc.ocrErrorDetail}
      <details>
        <summary class="small">{t('docs.ocrDetail')}</summary>
        <code class="small">{doc.ocrErrorDetail}</code>
      </details>
    {/if}
    {#if error}<p class="error small">{error}</p>{/if}
    {#if canWrite}
      <button disabled={busy} onclick={retry} data-write><Icon name="refresh" size={16} /> {t('docs.reprocess')}</button>
    {/if}
  </div>
{/if}

<style>
  .ocr-note {
    margin: 0;
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .ocr-note.failed {
    flex-direction: column;
    align-items: flex-start;
    gap: 6px;
    padding: 8px 10px;
    border: 1px solid color-mix(in srgb, var(--danger) 45%, transparent);
    border-radius: 8px;
    background: color-mix(in srgb, var(--danger) 8%, transparent);
  }

  .line {
    display: flex;
    gap: 6px;
    align-items: flex-start;
    color: var(--danger);
  }

  .line span {
    color: var(--text);
  }

  details code {
    display: block;
    margin-top: 4px;
    white-space: pre-wrap;
    word-break: break-word;
    font-family: var(--font-mono);
    color: var(--text-dim);
  }

  summary {
    cursor: pointer;
    color: var(--text-dim);
  }
</style>
