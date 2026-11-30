<script>
  // Bereichsverwaltung als Dialog in der Ablage. Der Inhalt steckt in AreaAdminPanel.svelte und
  // dient ebenso der Seite "Bereiche" in den Einstellungen.
  import Dialog from './Dialog.svelte'
  import AreaAdminPanel from './AreaAdminPanel.svelte'
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'

  let { onclose, onchange } = $props()
  let panel = $state()
</script>

<Dialog title={t('files.areas')} {onclose} wide>
  <AreaAdminPanel bind:this={panel} {onchange} />

  {#snippet actions()}
    <button onclick={() => panel?.rescan()}><Icon name="refresh" size={16} /> {t('files.rescan')}</button>
  {/snippet}
</Dialog>
