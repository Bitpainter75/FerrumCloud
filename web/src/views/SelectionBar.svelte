<script>
  // Aktionen zur Auswahl, einheitlich für Ablage und Dokumente: Zahl, Knöpfe (als children, je mit
  // Symbol und Beschriftung in <span class="lbl">), am Ende Auswahl aufheben. Steht in der
  // Kopfleiste; Beschriftungen nur bei breitem Fenster, sonst Symbole mit Tooltip.
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.js'

  let { label, onclear, children } = $props()
</script>

<div class="selbar" role="toolbar" aria-label={label}>
  <span class="count">{label}</span>
  {@render children?.()}
  <button class="clear" title={t('select.none')} aria-label={t('select.none')} onclick={onclear}><Icon name="close" size={16} /></button>
</div>

<style>
  .selbar {
    display: flex;
    flex-wrap: nowrap;
    align-items: center;
    gap: 4px;
    min-width: 0;
    max-width: 100%;
    overflow-x: auto;
    padding: 4px 6px 4px 12px;
    border: 1px solid var(--accent);
    border-radius: var(--radius-lg, 12px);
    background: var(--accent-soft);
    scrollbar-width: thin;
  }

  .count {
    margin-right: 6px;
    font-weight: 600;
    white-space: nowrap;
  }

  .selbar :global(button) {
    flex: none;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 9px;
    white-space: nowrap;
  }

  .selbar :global(.lbl) {
    display: none;
  }

  @media (min-width: 1500px) {
    .selbar :global(.lbl) {
      display: inline;
    }
  }

  .selbar :global(.sep) {
    flex: none;
    width: 1px;
    height: 22px;
    background: var(--border);
  }

  .selbar :global(.danger-text) {
    color: var(--danger);
  }

  .clear {
    border: none;
    background: none;
    color: var(--text-dim);
  }
</style>
