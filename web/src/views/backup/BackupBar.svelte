<script>
  // Leiste über einer Seite des Abschnitts Backup: dieselbe PageBar wie in Mail, Kontakte oder
  // Kalender ([Neu] [Symbol und Titel] [Werkzeuge]); am Rechner ab 1100 px steht sie in der
  // Kopfleiste. Der Titel ist "Backup / <Unterseite>" wie früher in der Kopfleiste.
  import PageBar from '../PageBar.svelte'
  import { backupPages } from '../../lib/backup.js'
  import { t } from '../../lib/i18n.js'

  let { page = '', newLabel = '', onnew = null, newItems = null, tools = null } = $props()

  let entry = $derived(backupPages.find((p) => p.id === page) || backupPages[0])
</script>

<PageBar icon={entry.icon} title={t('module.backup')} {newLabel} {onnew} {newItems} {tools}>
  {#snippet info()}<span class="sub">/ {t(entry.label)}</span>{/snippet}
</PageBar>

<style>
  .sub {
    color: var(--text-dim);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
</style>
