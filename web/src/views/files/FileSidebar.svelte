<script>
  // Linke Leiste der Ablage. Gruppe Ablage: eigene Dateien als Baum, gemeinsame Bereiche und
  // Serverordner, was andere mit mir teilen, dann Meine Freigaben, Papierkorb und für
  // Administratoren Bereiche und Backup (mit Punkt für den Zustand der Sicherungen). Darunter
  // Dokumente mit ihren Eingängen und unten der belegte Speicher.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import FolderTree from './FolderTree.svelte'
  import { get } from '../../lib/api.js'
  import { t } from '../../lib/i18n.js'
  import { formatBytes } from '../../lib/format.js'
  import { baseName, manageKinds } from '../../lib/files.js'
  import { docData, ensureDocData } from '../../lib/docstore.svelte.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { getOverview, worstState, dotClass, backupPath } from '../../lib/backup.js'

  // dropTarget: Ablageziel für gezogene Einträge, an jeden Knoten des Ordnerbaums weitergereicht.
  let { areas, current, kind, version, onnavigate, ontrash, onareas, onshares, sharesActive = false, trashActive = false, areasActive = false, isAdmin, dropTarget = null,
    docs = null, ondocs, onmanage } = $props()
  // docs: { inbox, view, tag, correspondent, type, manage } wenn die Ansicht Dokumente offen ist,
  // sonst null; ondocs(inbox, view, filter) öffnet sie, mit view eine gespeicherte Ansicht, mit
  // filter ({tag}, {correspondent} oder {type}) gefiltert. onmanage(art) öffnet eine Seite unter
  // "Verwalten" (Korrespondenten, Schlagworte, Dokumententypen, ...).

  let usage = $state(null)

  // Aufgeklappte Gruppen "Schlagworte", "Korrespondenten", "Dokumententypen" und "Verwalten" unter
  // Dokumente, je Browser gemerkt.
  // Einmal beim Laden gelesen, nie beim Zeichnen geschrieben.
  function loadOpen(key) {
    try {
      return localStorage.getItem('fnx-docs-group-' + key) === '1'
    } catch {
      return false
    }
  }
  let openGroups = $state({ tags: loadOpen('tags'), correspondents: loadOpen('correspondents'), types: loadOpen('types'), manage: loadOpen('manage') })

  function toggleGroup(key) {
    openGroups[key] = !openGroups[key]
    try {
      localStorage.setItem('fnx-docs-group-' + key, openGroups[key] ? '1' : '0')
    } catch {
      // nicht gemerkt
    }
  }

  // Symbole der Seiten unter "Verwalten".
  const manageIcons = { correspondents: 'users', tags: 'tag', types: 'file', storagepaths: 'folder', rules: 'wand', inboxes: 'inbox', mailboxes: 'mail', views: 'filter' }

  // Nur Schlagworte, Korrespondenten und Dokumententypen mit lesbaren Dokumenten, nach Namen.
  let tagFacets = $derived(
    docData.tags.filter((x) => docData.facets.tags[x.id] > 0).sort((a, b) => a.name.localeCompare(b.name)),
  )
  let corrFacets = $derived(
    docData.correspondents.filter((x) => docData.facets.correspondents[x.id] > 0).sort((a, b) => a.name.localeCompare(b.name)),
  )
  let typeFacets = $derived(
    docData.types.filter((x) => docData.facets.types?.[x.id] > 0).sort((a, b) => a.name.localeCompare(b.name)),
  )
  // Ist eine Seite unter "Verwalten" offen, bleibt die Gruppe aufgeklappt.
  let manageOpen = $derived(openGroups.manage || !!docs?.manage)

  onMount(async () => {
    usage = await get('/m/files/usage').catch(() => null)
  })

  onMount(ensureDocData)

  // Zustand der Sicherungen für den Punkt am Eintrag "Backup", nur für Administratoren. Fehlt das
  // Modul (404), bleibt der Eintrag weg.
  let backup = $state(null)
  onMount(async () => {
    if (!isAdmin) return
    try {
      const o = await getOverview()
      backup = { state: worstState(o.plans, o.recentRuns) }
    } catch (err) {
      backup = err?.status === 404 ? null : { state: '' }
    }
  })

  let own = $derived(areas.find((a) => a.own))
  let common = $derived(areas.filter((a) => a.kind !== 'personal'))
  let sharedWithMe = $derived(areas.filter((a) => a.kind === 'personal' && !a.own))

  const tree = $derived(kind || sharesActive || trashActive || areasActive || docs ? null : current)
</script>

<nav class="sidebar">
  <!-- Gruppen statt einer Überschrift je Modul: Ablage, Dokumente, Organisieren, Medien und Wissen. -->
  <div class="section">{t('nav.files')}</div>
  {#if own}
    <FolderTree area={own.id} path="" name={t('files.myFiles')} icon="home" current={tree} {onnavigate} {version} {dropTarget} />
  {/if}
  {#each common as a (a.id)}
    {#each a.entryPoints as ep (ep)}
      <FolderTree area={a.id} path={ep} name={ep ? baseName(ep) : a.name} icon={a.kind === 'mount' ? 'hdd' : 'folder'} current={tree} {onnavigate} {version} {dropTarget} />
    {/each}
  {/each}
  {#each sharedWithMe as a (a.id)}
    {#each a.entryPoints as ep (ep)}
      <FolderTree area={a.id} path={ep} name={ep ? baseName(ep) : a.ownerName} icon="share" current={tree} {onnavigate} {version} {dropTarget} />
    {/each}
  {/each}
  <button class="item" class:here={sharesActive} onclick={onshares}><Icon name="share" size={18} /><span>{t('share.mine')}</span></button>
  <button class="item" class:here={trashActive} onclick={ontrash}><Icon name="trash" size={18} /><span>{t('files.trash')}</span></button>
  {#if isAdmin}
    <button class="item" class:here={areasActive} onclick={onareas}><Icon name="layers" size={18} /><span>{t('files.areas')}</span></button>
  {/if}
  {#if isAdmin && backup}
    <button class="item" onclick={() => navigate(backupPath(''))}>
      <Icon name="backup" size={18} /><span class="grow">{t('module.backup')}</span>
      <span class="dot {dotClass(backup.state)}" title={t('backup.state.' + (backup.state || 'none'))}></span>
    </button>
  {/if}

  <div class="section">{t('docs.section')}</div>
  <button class="item" class:here={docs && !docs.inbox && !docs.view && !docs.tag && !docs.correspondent && !docs.type && !docs.manage} onclick={() => ondocs?.(null)}>
    <Icon name="file-text" size={18} /><span>{t('docs.all')}</span>
  </button>
  {#each docData.views.filter((v) => v.showInSidebar) as view (view.id)}
    <button class="item" class:here={docs?.view === view.id} onclick={() => ondocs?.(null, view.id)}>
      <Icon name="filter" size={18} /><span class="grow">{view.name}</span>
      {#if view.count != null}<span class="count-dim">{view.count}</span>{/if}
    </button>
  {/each}
  {#each docData.inboxes as inbox (inbox.id)}
    <button class="item" class:here={docs?.inbox === inbox.id} onclick={() => ondocs?.(inbox.id)}>
      <Icon name={inbox.shared ? 'users' : 'folder-up'} size={18} /><span class="grow">{inbox.name}</span>
      {#if inbox.count > 0}<span class="badge">{inbox.count}</span>{/if}
    </button>
  {/each}
  {#if tagFacets.length}
    <button class="item group" aria-expanded={openGroups.tags} onclick={() => toggleGroup('tags')}>
      <Icon name={openGroups.tags ? 'chevron-down' : 'chevron-right'} size={16} /><span class="grow">{t('docs.tags')}</span>
    </button>
    {#if openGroups.tags}
      {#each tagFacets as tag (tag.id)}
        <button class="item sub" class:here={docs?.tag === tag.id} onclick={() => ondocs?.(null, null, { tag: tag.id })}>
          <span class="swatch" style="background: {tag.color || 'var(--accent)'}"></span><span class="grow">{tag.name}</span>
          <span class="count-dim">{docData.facets.tags[tag.id]}</span>
        </button>
      {/each}
    {/if}
  {/if}
  {#if corrFacets.length}
    <button class="item group" aria-expanded={openGroups.correspondents} onclick={() => toggleGroup('correspondents')}>
      <Icon name={openGroups.correspondents ? 'chevron-down' : 'chevron-right'} size={16} /><span class="grow">{t('docs.correspondents')}</span>
    </button>
    {#if openGroups.correspondents}
      {#each corrFacets as c (c.id)}
        <button class="item sub" class:here={docs?.correspondent === c.id} onclick={() => ondocs?.(null, null, { correspondent: c.id })}>
          <Icon name="users" size={14} /><span class="grow">{c.name}</span>
          <span class="count-dim">{docData.facets.correspondents[c.id]}</span>
        </button>
      {/each}
    {/if}
  {/if}
  {#if typeFacets.length}
    <button class="item group" aria-expanded={openGroups.types} onclick={() => toggleGroup('types')}>
      <Icon name={openGroups.types ? 'chevron-down' : 'chevron-right'} size={16} /><span class="grow">{t('doctypes.title')}</span>
    </button>
    {#if openGroups.types}
      {#each typeFacets as x (x.id)}
        <button class="item sub" class:here={docs?.type === x.id} onclick={() => ondocs?.(null, null, { type: x.id })}>
          <Icon name="file" size={14} /><span class="grow">{x.name}</span>
          <span class="count-dim">{docData.facets.types[x.id]}</span>
        </button>
      {/each}
    {/if}
  {/if}
  <button class="item group" aria-expanded={manageOpen} onclick={() => toggleGroup('manage')}>
    <Icon name={manageOpen ? 'chevron-down' : 'chevron-right'} size={16} /><span class="grow">{t('docs.manage')}</span>
  </button>
  {#if manageOpen}
    {#each manageKinds as k (k)}
      <button class="item sub" class:here={docs?.manage === k} onclick={() => onmanage?.(k)}>
        <Icon name={manageIcons[k]} size={14} /><span class="grow">{t('docmanage.' + k)}</span>
      </button>
    {/each}
  {/if}


  <div class="spacer"></div>
  {#if usage && usage.total > 0}
    <div class="storage card">
      <div class="storage-head"><strong>{t('files.storage')}</strong></div>
      <div class="bar"><span style:width={Math.min(100, ((usage.total - usage.free) / usage.total) * 100) + '%'}></span></div>
      <div class="dim small">{t('files.storageUsed', { used: formatBytes(usage.total - usage.free), total: formatBytes(usage.total) })}</div>
      <div class="dim small">{t('files.storageMine', { used: formatBytes(usage.used) })}</div>
    </div>
  {/if}
</nav>

<style>
  .grow {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .badge {
    min-width: 20px;
    padding: 0 6px;
    border-radius: 999px;
    background: var(--accent);
    color: var(--accent-text);
    font-size: 0.72rem;
    font-weight: 700;
    line-height: 18px;
    text-align: center;
  }

  .dot {
    flex: none;
    width: 9px;
    height: 9px;
    margin-right: 4px;
    border-radius: 50%;
    background: var(--text-dim);
  }

  .dot.ok {
    background: var(--ok);
  }

  .dot.warning {
    background: var(--warn, #d29922);
  }

  .dot.error {
    background: var(--danger);
  }

  .dot.running {
    background: var(--accent);
  }

  .sidebar {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-height: 100%;
  }

  .section {
    margin: 16px 12px 4px;
    color: var(--text-dim);
    font-size: 0.78rem;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px 8px 30px;
    border: none;
    border-radius: 999px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .item.top {
    padding-left: 12px;
    margin-bottom: 4px;
  }

  .item:hover {
    background: var(--surface-2);
  }

  .item.here {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  .spacer {
    flex: 1;
    min-height: 16px;
  }

  .storage {
    padding: 12px 14px;
    margin: 0;
  }

  .storage-head {
    margin-bottom: 8px;
  }

  .bar {
    height: 6px;
    border-radius: 3px;
    background: var(--surface-3);
    overflow: hidden;
    margin-bottom: 6px;
  }

  .bar span {
    display: block;
    height: 100%;
    background: var(--accent);
  }

  .small {
    font-size: 0.8rem;
  }

  .count-dim {
    color: var(--text-dim);
    font-size: 0.8rem;
  }

  .item.group {
    color: var(--text-dim);
    font-size: 0.9rem;
  }

  .item.sub {
    padding-left: 46px;
    font-size: 0.9rem;
  }

  .swatch {
    flex: none;
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }
</style>
