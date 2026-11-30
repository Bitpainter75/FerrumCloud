<script>
  // Menü in der Werkzeugleiste einer Seite mit Symbol und Beschriftung, einheitlich für Filter
  // (mehrere Schalter mit Häkchen) und Ansicht (eine Wahl mit Häkchen). highlight: Akzentfarbe,
  // etwa solange ein Filter wirkt.
  import Icon from './Icon.svelte'
  import Menu from './Menu.svelte'

  let { icon, label, items = [], highlight = false } = $props()
</script>

<Menu {items} align="right" {label} header={label}>
  {#snippet trigger()}<span class="tool-trigger" class:on={highlight} title={label}><Icon name={icon} size={18} /><span class="lbl">{label}</span></span>{/snippet}
</Menu>
