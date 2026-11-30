<script>
  // Sortieren, einheitlich in allen Bereichen: Menü mit den Feldern; das aktive trägt einen Pfeil
  // für die Richtung (wenn es eine gibt), ein erneuter Klick darauf kehrt sie um. Die Seite
  // entscheidet über onpick(id), was passiert. extra: weitere Einträge unter einem Strich.
  import Icon from './Icon.svelte'
  import Menu from './Menu.svelte'
  import { t } from '../lib/i18n.js'

  let { fields = [], key = '', desc = undefined, onpick, extra = [] } = $props()

  let items = $derived([
    ...fields.map((f) => ({
      icon: key === f.id && desc !== undefined ? (desc ? 'chevron-down' : 'chevron-up') : 'sort',
      label: f.label,
      active: key === f.id,
      action: () => onpick(f.id),
    })),
    ...(extra.length ? [{ divider: true }, ...extra] : []),
  ])
</script>

<Menu {items} align="right" label={t('files.sort')} header={t('files.sort')}>
  {#snippet trigger()}<span class="tool-trigger" title={t('files.sort')}><Icon name="sort" size={18} /><span class="lbl">{t('files.sort')}</span></span>{/snippet}
</Menu>
