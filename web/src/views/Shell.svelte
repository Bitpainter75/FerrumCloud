<script>
  // Verteilt auf die Seiten. Die Ablage ist die Startseite und bringt ihre eigene linke Leiste
  // mit, ebenso Übersicht, Lesezeichen und Beobachten; Verwaltungsseiten (Konten, System) bekommen eine schlichte
  // Leiste mit dem Weg zurück.
  import { onMount } from 'svelte'
  import { get } from '../lib/api.js'
  import { t } from '../lib/i18n.js'
  import { route, navigate } from '../lib/router.svelte.js'
  import { modulePath, legacyPath } from '../lib/routes.js'
  import AppFrame from './AppFrame.svelte'
  import Icon from './Icon.svelte'
  import Files from './modules/Files.svelte'
  import System from './modules/System.svelte'
  import Accounts from './modules/Accounts.svelte'
  import Settings from './modules/Settings.svelte'
  import Backup from './modules/Backup.svelte'
  import Deploy from './modules/Deploy.svelte'
  import Bookmarks from './modules/Bookmarks.svelte'
  import Watch from './modules/Watch.svelte'
  import Overview from './modules/Overview.svelte'
  import Books from './modules/Books.svelte'
  import Contacts from './modules/Contacts.svelte'
  import Mail from './modules/Mail.svelte'
  import Calendar from './modules/Calendar.svelte'
  import Music from './modules/Music.svelte'
  import Account from './modules/Account.svelte'
  import PlayerHost from './music/PlayerHost.svelte'
  import WikiPage from './wiki/WikiPage.svelte'
  import { backupPages, backupPath, pageOf } from '../lib/backup.js'

  let { me, onLogout } = $props()
  let modules = $state([])

  // Seiten der Verwaltung. Ein Modul ohne Eintrag zeigt einen Hinweis statt einer Seite.
  const pages = { system: System, accounts: Accounts, settings: Settings, backup: Backup, deploy: Deploy }

  onMount(async () => {
    modules = await get('/modules').catch(() => [])
  })

  let current = $derived(route.current)
  let isFiles = $derived(current.view === 'home' || (current.view === 'module' && current.id === 'files'))
  let isBookmarks = $derived(current.view === 'module' && current.id === 'bookmarks')
  let isWatch = $derived(current.view === 'module' && current.id === 'watch')
  let active = $derived(current.view === 'module' ? modules.find((m) => m.id === current.id) : null)
  // "Bereiche" ist seit 2026-12-01 eine Seite der Ablage (/m/files/areas); die alte Adresse aus
  // den Einstellungen zeigt sie ebenfalls (parseRoute) und wird in der Adresszeile ersetzt.
  $effect(() => {
    current
    const next = legacyPath(location.pathname)
    if (next) history.replaceState(history.state, '', next + location.search)
  })
  // Backup hat einen eigenen Abschnitt mit Unterseiten statt eines Eintrags unter Verwaltung.
  let adminModules = $derived(modules.filter((m) => m.id !== 'files' && m.id !== 'backup' && m.id !== 'bookmarks' && m.id !== 'watch' && m.id !== 'contacts' && m.id !== 'calendar' && m.id !== 'mail' && m.id !== 'music' && m.id !== 'lyrion' && m.id !== 'widgets'))
  let hasBackup = $derived(modules.some((m) => m.id === 'backup'))
  let backupPage = $derived(active?.id === 'backup' ? pageOf(current.rest).page : null)

  function label(m) {
    const key = 'module.' + m.id
    const text = t(key)
    return text === key ? m.name : text
  }

  function go(e, path) {
    e.preventDefault()
    navigate(path)
  }
</script>

{#if current.view === 'overview'}
  <Overview {me} {onLogout} sub={current.sub || ''} />
{:else if current.view === 'account'}
  <Account {me} {onLogout} page={current.page} />
{:else if current.view === 'books'}
  <Books {me} {onLogout} query={current.query} />
{:else if current.view === 'contacts'}
  <Contacts {me} {onLogout} sub={current.sub || ''} />
{:else if current.view === 'mail'}
  <Mail {me} {onLogout} query={current.query} sub={current.sub || ''} />
{:else if current.view === 'music'}
  <Music {me} {onLogout} query={current.query} />
{:else if current.view === 'calendar'}
  <Calendar {me} {onLogout} query={current.query} sub={current.sub || ''} />
{:else if current.view === 'wiki'}
  {#key current.id}<WikiPage {me} {onLogout} id={current.id} page={current.page} subpage={current.tab || ''} />{/key}
{:else if isFiles}
  <Files {me} {onLogout} rest={current.view === 'home' ? '' : current.rest} />
{:else if isBookmarks}
  <Bookmarks {me} {onLogout} rest={current.rest} />
{:else if isWatch}
  <Watch {me} {onLogout} rest={current.rest} />
{:else}
  <AppFrame {me} {onLogout}>
    {#snippet sidebar()}
      <nav class="nav">
        <div class="section">{t('frame.admin')}</div>
        {#each adminModules as m (m.id)}
          <a href={modulePath(m.id)} class:active={active?.id === m.id} onclick={(e) => go(e, modulePath(m.id))}>
            <Icon name={m.icon} />{label(m)}
          </a>
        {/each}
        {#if hasBackup}
          <div class="section">{t('module.backup')}</div>
          {#each backupPages as p (p.id)}
            <a href={backupPath(p.id)} class:active={backupPage === p.id} onclick={(e) => go(e, backupPath(p.id))}>
              <Icon name={p.icon} />{t(p.label)}
            </a>
          {/each}
        {/if}
      </nav>
    {/snippet}
    {#snippet toolbar()}
      <h1 class="title">{active ? label(active) : ''}{#if backupPage}<span class="sub">{' '}/ {t(backupPages.find((p) => p.id === backupPage).label)}</span>{/if}</h1>
    {/snippet}
    <div class="page">
      {#if current.view === 'module' && active}
        {@const Page = pages[active.id]}
        {#if Page}<Page {me} rest={current.rest} />{:else}<p class="dim">{t('module.missing')}</p>{/if}
      {:else if modules.length === 0}
        <p class="dim">{t('app.loading')}</p>
      {:else}
        <p class="dim">{t('notfound')}</p>
      {/if}
    </div>
  </AppFrame>
{/if}

<!-- Der Player lebt über allen Seiten und läuft beim Blättern weiter. -->
<PlayerHost />

<style>
  .nav {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .nav a {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 9px 12px;
    border-radius: 999px;
    color: var(--text);
    text-decoration: none;
  }

  .nav a:hover {
    background: var(--surface-2);
  }

  .nav a.active {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  .section {
    margin: 16px 12px 6px;
    color: var(--text-dim);
    font-size: 0.8rem;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .title {
    margin: 0;
    font-size: 1.2rem;
  }

  .page {
    padding: 8px 4px;
    max-width: 1100px;
  }

  /* Seiten mit Detailleiste (Backup: Übersicht und Pläne) nutzen die ganze Breite, sonst stünde
     die Leiste mitten im Fenster statt am rechten Rand. */
  .page:has(:global(.bk-layout)) {
    max-width: none;
  }

  .sub {
    color: var(--text-dim);
    font-weight: 400;
  }
</style>
