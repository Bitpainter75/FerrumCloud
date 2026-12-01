<script>
  // Umschalter der rechten Hälfte der Zwei-Fenster-Ansicht (nur Administratoren): Ablage oder eine
  // Verbindung. Die Liste (gespeicherte Verbindungen und Ziele von "Auf Server übertragen") holt
  // er beim ersten Öffnen; "Verbindungen verwalten" führt zur Seite unter Einstellungen.
  import Icon from '../Icon.svelte'
  import Menu from '../Menu.svelte'
  import { listSources, sourceText, connectionsPath } from '../../lib/remote.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { t } from '../../lib/i18n.js'

  // current: Quelle der Hälfte ("c12", "t3") oder null für die Ablage.
  let { current = null, onchange } = $props()

  let sources = $state(null)

  $effect(() => {
    if (sources === null) load()
  })

  async function load() {
    try {
      sources = (await listSources()).sources || []
    } catch {
      sources = []
    }
  }

  let items = $derived([
    { icon: 'hdd', label: t('remote.storage'), active: !current, action: () => onchange?.(null) },
    ...((sources || []).some((s) => s.kind === 'connection') ? [{ section: t('remote.connections') }] : []),
    ...(sources || [])
      .filter((s) => s.kind === 'connection')
      .map((s) => ({ icon: 'cloud', label: `${s.name} (${sourceText(s)})`, active: current === s.ref, action: () => onchange?.(s.ref) })),
    ...((sources || []).some((s) => s.kind === 'target') ? [{ section: t('remote.targets') }] : []),
    ...(sources || [])
      .filter((s) => s.kind === 'target')
      .map((s) => ({ icon: 'deploy', label: `${s.name} (${sourceText(s)})`, active: current === s.ref, action: () => onchange?.(s.ref) })),
    { divider: true },
    { icon: 'settings', label: t('remote.manage'), action: () => navigate(connectionsPath) },
  ])
</script>

<Menu {items} label={t('remote.source')}>
  {#snippet trigger()}
    <span class="src" title={t('remote.source')}><Icon name={current ? 'cloud' : 'hdd'} size={16} /><Icon name="chevron-down" size={12} /></span>
  {/snippet}
</Menu>

<style>
  .src {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 5px 6px;
    border-radius: 6px;
    color: var(--text);
  }

  .src:hover {
    background: var(--surface-2);
  }
</style>
