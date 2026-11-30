<script>
  // Übersicht: die wichtigsten Angaben aus allen Teilen der App auf einen Blick, als Kacheln.
  // Welche Kacheln erscheinen und in welcher Reihenfolge, legt jedes Konto selbst fest
  // (users.dashboard); Kacheln für Administratoren und zu fehlenden Modulen fallen weg. Jede
  // Kachel lädt für sich; neu geladen wird beim Zurückkehren auf die Seite und alle 60 Sekunden,
  // solange sie sichtbar ist. Vertrag in docs/uebersicht-api.md.
  import GlobalSearch from '../overview/GlobalSearch.svelte'
  import { useSectionSearch, globalSearch, focusSearch } from '../../lib/searchstore.svelte.js'
  import SearchField from '../SearchField.svelte'
  import SearchTile from '../overview/SearchTile.svelte'
  import '../overview/tile.css'
  import { onMount } from 'svelte'
  import AppFrame from '../AppFrame.svelte'
  import Icon from '../Icon.svelte'
  import InboxTile from '../overview/InboxTile.svelte'
  import WatchTile from '../overview/WatchTile.svelte'
  import BackupTile from '../overview/BackupTile.svelte'
  import RecentTile from '../overview/RecentTile.svelte'
  import SystemTile from '../overview/SystemTile.svelte'
  import CustomizeDialog from '../overview/CustomizeDialog.svelte'
  import { get } from '../../lib/api.js'
  import { t } from '../../lib/i18n.js'
  import { availableTiles, visibleTiles, splitWide } from '../../lib/overview.js'
  import BooksTile from '../overview/BooksTile.svelte'
  import CalendarTile from '../overview/CalendarTile.svelte'
  import MailTile from '../overview/MailTile.svelte'
  import ClockTile from '../overview/ClockTile.svelte'
  import WeatherTile from '../overview/WeatherTile.svelte'
  import NoteTile from '../overview/NoteTile.svelte'
  import CalcTile from '../overview/CalcTile.svelte'

  let { me, onLogout } = $props()

  const components = { search: SearchTile, inbox: InboxTile, mail: MailTile, watch: WatchTile, backup: BackupTile, recent: RecentTile, books: BooksTile, calendar: CalendarTile, system: SystemTile, clock: ClockTile, weather: WeatherTile, note: NoteTile, calc: CalcTile }

  let modules = $state(null)
  // Globale Suche: in der Übersicht sucht das Suchfeld der App über alle Bereiche. Das Suchwort
  // steht in globalSearch.query und gilt für das Feld der App (Schublade, Kopfleiste) wie für die
  // Suchkachel; ist die Kachel an, erscheinen die Treffer nur dort, sonst über den Kacheln.
  let gquery = $derived(globalSearch.query)
  $effect(() => useSectionSearch('overview', () => t('search.everywhere'), () => {}))
  let version = $state(0)
  let drawer = $state(false)
  let customizing = $state(false)

  let available = $derived(availableTiles(!!me?.isAdmin, modules))
  let shown = $derived(visibleTiles(me?.dashboard, available))

  // Spalten wie eine Pinnwand: Breite messen, Zahl der Spalten daraus, Kacheln der Reihe nach
  // von links nach rechts verteilen; in jeder Spalte folgt die nächste direkt darunter. Ein
  // starres Raster machte jede Reihe so hoch wie ihre höchste Kachel.
  let gridWidth = $state(0)
  // Mit fester Spaltenzahl (dashboardColumns) bestimmt das Konto die Spalte jeder Kachel.
  // Steht die Suchkachel oben links, geht sie über die ganze Breite (splitWide).
  let layout = $derived(splitWide(shown, me?.dashboardColumns || 0, gridWidth))
  let searchTile = $derived(shown.some((tl) => tl.id === 'search'))

  // Taste "/" setzt den Fokus in die Suche (Kachel vor dem Feld der App).
  function onkey(e) {
    const tag = e.target?.tagName
    if (customizing || tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || e.target?.isContentEditable) return
    if (e.key === '/' && !e.ctrlKey && !e.metaKey && !e.altKey) {
      e.preventDefault()
      focusSearch()
    }
  }

  onMount(() => {
    get('/modules')
      .then((list) => (modules = list || []))
      .catch(() => (modules = []))

    const tick = setInterval(() => {
      if (document.visibilityState === 'visible') version++
    }, 60000)
    const onvis = () => {
      if (document.visibilityState === 'visible') version++
    }
    document.addEventListener('visibilitychange', onvis)
    return () => {
      clearInterval(tick)
      document.removeEventListener('visibilitychange', onvis)
    }
  })

  function saved(dashboard, cols) {
    me.dashboard = dashboard
    me.dashboardColumns = cols
    customizing = false
  }

</script>

<svelte:window onkeydown={onkey} />

<AppFrame {me} {onLogout} bind:drawer>
  {#snippet toolbar()}
    <h1 class="title">{t('overview.title')}</h1>
    {#if !searchTile}
      <!-- Ohne Suchkachel: am Rechner hat die Übersicht keine Leiste, also das Suchfeld hier
           (auf dem Handy steht es in der Schublade). -->
      <div class="topsearch"><SearchField /></div>
    {/if}
    <span class="tools">
      <button class="plain" onclick={() => version++} title={t('overview.reload')} aria-label={t('overview.reload')}><Icon name="refresh" size={18} /></button>
      <button class="customize" onclick={() => (customizing = true)} disabled={!modules}><Icon name="settings" size={18} /><span>{t('overview.customize')}</span></button>
    </span>
  {/snippet}

  {#if !searchTile && gquery.trim().length >= 2}
    <GlobalSearch query={gquery} {modules} />
  {/if}

  {#if modules === null}
    <p class="dim">{t('app.loading')}</p>
  {:else if shown.length === 0}
    <div class="empty card">
      <Icon name="dashboard" size={44} />
      <p>{t('overview.empty')}</p>
      <button class="accent" onclick={() => (customizing = true)}>{t('overview.customize')}</button>
    </div>
  {:else}
    {#if layout.wide}
      {@const Wide = components[layout.wide.id]}
      <div class="wide"><Wide {version} {modules} /></div>
    {/if}
    <div class="grid" bind:clientWidth={gridWidth}>
      {#each layout.columns as col, ci (ci)}
        <div class="col">
          {#each col as tl (tl.id)}
            {@const Tile = components[tl.id]}
            <Tile {version} {modules} />
          {/each}
        </div>
      {/each}
    </div>
  {/if}
</AppFrame>

{#if customizing}
  <CustomizeDialog {me} {available} onclose={() => (customizing = false)} onsaved={saved} />
{/if}

<style>

  .title {
    margin: 0;
    font-size: 1.2rem;
  }

  .tools {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-left: auto;
  }

  .plain {
    display: inline-flex;
    padding: 8px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text-dim);
  }

  .plain:hover {
    background: var(--surface-2);
    color: var(--text);
  }

  .customize {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .topsearch {
    flex: 0 1 420px;
    min-width: 160px;
    margin-left: 12px;
  }

  .wide {
    margin-bottom: var(--gap-edge, 14px);
  }

  .grid {
    display: flex;
    align-items: flex-start;
    gap: var(--gap-edge, 14px);
  }

  .col {
    display: flex;
    flex: 1 1 0;
    flex-direction: column;
    gap: var(--gap-edge, 14px);
    min-width: 0;
  }

  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    margin: 0;
    padding: 60px 16px;
    color: var(--text-dim);
    text-align: center;
  }

  .empty p {
    margin: 0;
  }

  /* Auf dem Handy nur das Symbol, damit Titel und Knöpfe in eine Zeile passen. */
  @media (max-width: 600px) {
    .customize span {
      display: none;
    }
  }

  /* Auf dem Handy steht das Suchfeld der App in der Schublade. */
  @media (max-width: 900px) {
    .topsearch {
      display: none;
    }
  }
</style>
