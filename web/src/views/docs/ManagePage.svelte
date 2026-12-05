<script>
  // Seiten unter "Verwalten" in der Sicht Dokumente (linke Leiste der Ablage): Korrespondenten,
  // Schlagworte, Dokumententypen, Speicherpfade, Regeln, Eingänge, Postfächer und gespeicherte
  // Ansichten. Je Seite die Leiste mit "Neu", Titel und Werkzeugen (Sortieren, Aktualisieren);
  // gesucht wird über das eine Suchfeld der App. Rechte an Kategorien vergeben Administratoren
  // je Eintrag über "Zugriff".
  import { onMount } from 'svelte'
  import PageBar from '../PageBar.svelte'
  import SortMenu from '../SortMenu.svelte'
  import { useSectionViewPref, sectionViewKeys } from '../../lib/sectionviews.js'
  import Icon from '../Icon.svelte'
  import CategoryTable from './CategoryTable.svelte'
  import RulesTable from './RulesTable.svelte'
  import InboxesDialog from './InboxesDialog.svelte'
  import MailboxesDialog from './MailboxesDialog.svelte'
  import ViewsDialog from './ViewsDialog.svelte'
  import { docData, ensureDocData, loadDocData } from '../../lib/docstore.svelte.js'
  import { useSectionSearch } from '../../lib/searchstore.svelte.js'
  import { t } from '../../lib/i18n.js'

  // kind: Art der Seite (lib/files.js, manageKinds); grant: Eintrag, dessen Zugriff gleich offen
  // sein soll.
  let { kind, me, areas = [], grant = 0 } = $props()

  const icons = { correspondents: 'users', tags: 'tag', types: 'file', storagepaths: 'folder', rules: 'wand', inboxes: 'inbox', mailboxes: 'mail', views: 'filter' }
  const categories = ['correspondents', 'tags', 'types', 'storagepaths']

  let query = $state('')
  let sort = $state('name')
  let desc = $state(false)
  let content = $state()

  onMount(ensureDocData)

  // Suchfeld der App: sucht auf dieser Seite (Name, bei Speicherpfaden auch die Vorlage).
  $effect(() => useSectionSearch('docs-manage', () => t('search.in', { area: t('docmanage.' + kind) }), (v) => (query = v)))

  // Beim Wechsel der Seite die Suche zurücksetzen und die gemerkte Sortierung dieser Seite holen
  // (viewprefs, Schlüssel docs:manage:<Art>, je Konto).
  let lastKind = ''
  let sortPref = null
  $effect(() => {
    if (kind === lastKind) return
    const k = kind
    lastKind = k
    query = ''
    sort = 'name'
    desc = false
    sortPref = null
    const key = 'docs:manage:' + k
    if (!sectionViewKeys[key]) return
    sortPref = useSectionViewPref(key, { view: 'list', sort: 'name', desc: false }, (p) => {
      if (lastKind !== k) return
      sort = p.sort
      desc = p.desc
    })
  })

  let isCategory = $derived(categories.includes(kind))
  let sortFields = $derived(
    isCategory
      ? [
          { id: 'name', label: t('storage.name') },
          ...(kind !== 'storagepaths' ? [{ id: 'count', label: t('docmanage.documents') }] : []),
          ...(me?.isAdmin ? [{ id: 'access', label: t('docgrants.access') }] : []),
        ]
      : kind === 'rules'
        ? [
            { id: 'name', label: t('docs.ruleName') },
            { id: 'position', label: t('docmanage.order') },
          ]
        : [],
  )

  function pickSort(id) {
    if (sort === id) desc = !desc
    else {
      sort = id
      desc = id === 'count' || id === 'access'
    }
    sortPref?.save({ sort, desc })
  }

  // "Neu": Typen und Korrespondenten nur Administratoren ändern, anlegen dürfen alle.
  let newLabel = $derived(
    {
      correspondents: t('docs.newCorrespondent'),
      tags: t('docs.newTag'),
      types: t('doctypes.new'),
      storagepaths: t('storage.add'),
      rules: t('docs.newRule'),
      inboxes: t('docs.addInbox'),
      mailboxes: t('mail.add'),
    }[kind] || '',
  )
  let newItems = $derived(
    kind === 'tags'
      ? [
          { icon: 'tag', label: t('docmanage.newSharedTag'), action: () => content?.add(false) },
          { icon: 'lock', label: t('docmanage.newPrivateTag'), action: () => content?.add(true) },
        ]
      : null,
  )
  let onnew = $derived(newLabel && kind !== 'tags' ? () => content?.add() : null)

  async function refresh() {
    await loadDocData()
    await content?.load?.()
  }

  let total = $derived(
    isCategory ? (docData[kind === 'storagepaths' ? 'storagePaths' : kind]?.length ?? 0) : kind === 'inboxes' ? docData.inboxes.length : kind === 'views' ? docData.views.length : null,
  )
</script>

<div class="manage">
  <PageBar icon={icons[kind]} title={t('docmanage.' + kind)} {newLabel} {onnew} {newItems}>
    {#snippet info()}
      {#if total != null}<span class="dim count">{total}</span>{/if}
    {/snippet}
    {#snippet tools()}
      {#if sortFields.length}<SortMenu fields={sortFields} key={sort} {desc} onpick={pickSort} />{/if}
      <button class="tool-trigger" title={t('files.refresh')} onclick={refresh}><Icon name="refresh" size={18} /><span class="lbl">{t('files.refresh')}</span></button>
    {/snippet}
  </PageBar>

  <div class="card body">
    {#key kind}
      {#if isCategory}
        <CategoryTable bind:this={content} page={kind} {me} {areas} {query} {sort} {desc} {grant} />
      {:else if kind === 'rules'}
        <RulesTable bind:this={content} {me} {areas} {query} sort={sort === 'name' ? 'name' : 'position'} {desc} />
      {:else if kind === 'inboxes'}
        <InboxesDialog bind:this={content} {areas} inline />
      {:else if kind === 'mailboxes'}
        <MailboxesDialog bind:this={content} {me} {areas} inline />
      {:else if kind === 'views'}
        <p class="dim intro">{t('docmanage.viewsHint')}</p>
        <ViewsDialog inline />
      {/if}
    {/key}
  </div>
</div>

<style>
  .manage {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .body {
    padding: 10px 14px 16px;
  }

  /* Eingebettete Dialoge bringen ihre eigene Karte mit: hier ohne zweiten Rahmen. */
  .body :global(.inline.card) {
    border: none;
    background: none;
    box-shadow: none;
  }

  .body :global(.inline .ibody) {
    padding: 0;
  }

  .count {
    font-size: 0.85rem;
  }

  .intro {
    margin: 0 0 8px;
  }
</style>
