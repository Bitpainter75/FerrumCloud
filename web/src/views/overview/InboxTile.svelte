<script>
  // Kachel Eingänge: neue Dokumente je Eingang, darunter die zuletzt eingegangenen mit dem
  // Vorschlag der Regeln. Ein Klick öffnet den Eingang in der Sicht Dokumente.
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { listInboxes, listDocs, listTags, listCorrespondents, listStoragePaths, docTitle, formatDocDate } from '../../lib/docs.js'
  import { autoStoragePath, storagePathName } from '../../lib/storagepaths.js'
  import { docsRoute } from '../../lib/files.js'

  let { version = 0 } = $props()

  let inboxes = $state([])
  let docs = $state([])
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())
  let total = $derived(inboxes.reduce((n, i) => n + (i.count || 0), 0))

  let docData = $state({ tags: [], correspondents: [], storagePaths: [] })

  // suggestedPath: Name des Speicherpfads, mit dem das Dokument abgelegt würde (wie "Automatisch"
  // in der Eingangskarte); leer, wenn sich keiner ergibt.
  function suggestedPath(d) {
    const corr = d.correspondentId || d.suggestion?.correspondentId || 0
    const tagIds = d.tagIds?.length ? d.tagIds : d.suggestion?.tagIds || []
    const id = autoStoragePath(d, corr, tagIds, docData)
    return id ? storagePathName(docData.storagePaths, id) : ''
  }

  async function load() {
    try {
      const [ib, ds, tags, corrs, sps] = await Promise.all([
        listInboxes(),
        listDocs({ status: 'inbox', sort: 'added', limit: 5 }),
        // Für den Vorschlag über Speicherpfade (wie in der Eingangskarte); Fehler hier sind nicht schlimm.
        listTags().catch(() => []),
        listCorrespondents().catch(() => []),
        listStoragePaths().catch(() => []),
      ])
      inboxes = ib || []
      docs = ds?.items || []
      docData = { tags: tags || [], correspondents: corrs || [], storagePaths: sps || [] }
      error = ''
    } catch (err) {
      error = errorText(err)
    } finally {
      loading = false
    }
  }

  $effect(() => {
    version
    load()
  })
</script>

<Tile icon="folder-up" title={t('overview.inbox.title')} href={docsRoute()} {loading} {error} badge={total ? String(total) : ''}>
  {#if inboxes.length === 0}
    <p class="ov-empty">{t('overview.inbox.none')}</p>
  {:else}
    <ul class="ov-list">
      {#each inboxes as ib (ib.id)}
        <li>
          <button class="ov-row" onclick={() => navigate(docsRoute(ib.id))}>
            <Icon name={ib.shared ? 'users' : 'folder-up'} size={18} />
            <span class="ov-main"><span class="ov-name">{ib.name}</span>{#if ib.areaName}<span class="ov-sub">{ib.areaName}</span>{/if}</span>
            {#if ib.count > 0}<span class="ov-count">{ib.count}</span>{:else}<span class="ov-side">{t('overview.inbox.empty')}</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
    {#if docs.length}
      <h3 class="sub">{t('overview.inbox.latest')}</h3>
      <ul class="ov-list">
        {#each docs as d (d.areaId + ':' + d.path)}
          {@const sp = suggestedPath(d)}
          <li>
            <button class="ov-row" onclick={() => navigate(docsRoute(d.inboxId || null))}>
              <Icon name="file-text" size={18} />
              <span class="ov-main">
                <span class="ov-name">{docTitle(d)}</span>
                {#if sp}
                  <span class="ov-sub">{t('overview.inbox.suggested', { path: sp })}</span>
                {:else if d.suggestion?.targetPath}
                  <span class="ov-sub">{t('overview.inbox.suggested', { path: d.suggestion.targetPath })}</span>
                {:else}
                  <span class="ov-sub">{t('overview.inbox.noSuggestion')}</span>
                {/if}
              </span>
              {#if d.date || d.suggestion?.date}<span class="ov-side">{formatDocDate(d.date || d.suggestion.date, lang)}</span>{/if}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
</Tile>

<style>
  .sub {
    margin: 12px 8px 4px;
    color: var(--text-dim);
    font-size: 0.78rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
</style>
