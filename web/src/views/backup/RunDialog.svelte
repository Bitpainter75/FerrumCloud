<script>
  // Ein Lauf im Dialog: für Läufe ohne Plan (Prüfung eines Repositorys, Wiederherstellen aus
  // einem Archiv). Läufe eines Plans zeigt die Detailleiste der Übersicht und der Pläne.
  import Dialog from '../files/Dialog.svelte'
  import RunView from './RunView.svelte'
  import { t } from '../../lib/i18n.js'

  let { runId, title = '', onclose, onchange } = $props()
</script>

<Dialog title={title || t('backup.run.title')} {onclose} large>
  <RunView {runId} {onchange} />

  {#snippet actions()}
    <button class="accent" onclick={onclose}>{t('backup.close')}</button>
  {/snippet}
</Dialog>
