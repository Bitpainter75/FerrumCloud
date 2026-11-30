<script>
  // Knopf für die Lesebreite von Markdown: schmal, normal, breit.
  import Menu from './Menu.svelte'
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.js'
  import { reading, readingWidths, setReadingWidth } from '../lib/reading.svelte.js'

  let items = $derived(
    readingWidths.map((w) => ({
      icon: 'width-' + w.id,
      label: t('reading.' + w.id),
      active: reading.width === w.id,
      action: () => setReadingWidth(w.id),
    })),
  )
</script>

<Menu {items} align="right" header={t('reading.title')} label={t('reading.title')}>
  {#snippet trigger()}<span class="btn" title={t('reading.title')}><Icon name={'width-' + reading.width} /></span>{/snippet}
</Menu>

<style>
  .btn {
    display: inline-flex;
    padding: 8px;
    border-radius: 8px;
    color: var(--text);
    cursor: pointer;
  }

  .btn:hover {
    background: var(--surface-2);
  }
</style>
