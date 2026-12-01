<script>
  // Linke Leiste der Lesezeichen: zur Übersicht, zurück zur Ablage, Alle, Ohne Ordner, der Ordnerbaum und die
  // Schlagworte mit Zahl (Klick filtert, mehrere lassen sich kombinieren).
  import { SvelteSet } from 'svelte/reactivity'
  import Icon from '../Icon.svelte'
  import FolderNode from './FolderNode.svelte'
  import { t } from '../../lib/i18n.js'
  import { buildTree, initialOpen, bookmarkToolPages, bookmarkToolPath } from '../../lib/bookmarks.js'
  import { loadPref, savePref } from '../../lib/theme.js'
  import { longpress } from '../files/press.js'
  import { navigate } from '../../lib/router.svelte.js'

  // folder: null alle, 0 ohne Ordner, sonst Nummer (undefined: keiner hervorgehoben, eine Seite
  // unter "Werkzeuge" ist offen). drop: { accepts(e, id), drop(e, id) }. page: offene Seite unter
  // "Werkzeuge", onpage(id) öffnet eine.
  let {
    folders,
    tags,
    folder,
    activeTags,
    total = null,
    unfiled = null,
    onfiles,
    onfolder,
    ontag,
    onnewfolder,
    onfolderctx,
    ontagctx,
    drop,
    page = '',
    onpage = null,
  } = $props()

  let tree = $derived(buildTree(folders))
  let sortedTags = $derived([...tags].sort((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: 'base' })))

  // Offene Ordner merkt sich der Browser.
  // Ohne gemerkten Stand (erster Besuch) sind die oberen Ebenen offen (initialOpen), sobald die
  // Ordner geladen sind.
  const stored = loadPref('bmOpen', null)
  const expanded = new SvelteSet(Array.isArray(stored) ? stored.filter((n) => Number.isInteger(n)) : [])
  let firstOpen = !Array.isArray(stored)
  $effect(() => {
    if (!firstOpen || !folders.length) return
    firstOpen = false
    for (const id of initialOpen(folders)) expanded.add(id)
  })
  function toggle(id) {
    if (expanded.has(id)) expanded.delete(id)
    else expanded.add(id)
    savePref('bmOpen', [...expanded])
  }

  // Der gewählte Ordner soll sichtbar sein: seine Eltern aufklappen.
  $effect(() => {
    if (!folder) return
    const byId = new Map(folders.map((f) => [f.id, f]))
    let cur = byId.get(byId.get(folder)?.parentId)
    const seen = new Set()
    while (cur && !seen.has(cur.id)) {
      seen.add(cur.id)
      if (!expanded.has(cur.id)) expanded.add(cur.id)
      cur = byId.get(cur.parentId)
    }
  })

  let overUnfiled = $state(false)
  function dragoverUnfiled(e) {
    if (!drop.accepts(e, 0)) return
    e.preventDefault()
    e.dataTransfer.dropEffect = 'move'
    overUnfiled = true
  }
  function dropUnfiled(e) {
    if (!overUnfiled) return
    e.preventDefault()
    overUnfiled = false
    drop.drop(e, 0)
  }
</script>

<nav class="sidebar">

  <div class="section">{t('bookmarks.title')}</div>
  <button class="item" class:here={folder === null && !activeTags.length} onclick={() => onfolder(null)}>
    <Icon name="bookmark" size={18} /><span class="grow">{t('bookmarks.all')}</span>
    {#if total !== null}<span class="count">{total}</span>{/if}
  </button>
  <button
    class="item"
    class:here={folder === 0}
    class:over={overUnfiled}
    onclick={() => onfolder(0)}
    ondragover={dragoverUnfiled}
    ondragleave={() => (overUnfiled = false)}
    ondrop={dropUnfiled}
  >
    <Icon name="box" size={18} /><span class="grow">{t('bookmarks.unfiled')}</span>
    {#if unfiled}<span class="count">{unfiled}</span>{/if}
  </button>

  <div class="section row">
    <span>{t('bookmarks.folders')}</span>
    <button class="add" title={t('bookmarks.newFolder')} aria-label={t('bookmarks.newFolder')} onclick={() => onnewfolder(0)}><Icon name="plus" size={16} /></button>
  </div>
  <div role="tree" aria-label={t('bookmarks.folders')}>
    {#each tree as node (node.id)}
      <FolderNode {node} current={folder} {expanded} ontoggle={toggle} onselect={onfolder} oncontext={onfolderctx} {drop} />
    {:else}
      <p class="dim hint">{t('bookmarks.noFolders')}</p>
    {/each}
  </div>

  {#if sortedTags.length}
    <div class="section">{t('bookmarks.tags')}</div>
    <div class="tags">
      {#each sortedTags as tag (tag.id)}
        <button
          class="tag"
          class:on={activeTags.some((a) => a.toLowerCase() === tag.name.toLowerCase())}
          onclick={() => ontag(tag.name)}
          oncontextmenu={(e) => { e.preventDefault(); ontagctx(e, tag) }}
          use:longpress={() => ontagctx(null, tag)}
        >
          <span>{tag.name}</span><span class="n">{tag.count}</span>
        </button>
      {/each}
    </div>
  {/if}

  {#if onpage}
    <div class="section">{t('bookmarks.toolsSection')}</div>
    {#each bookmarkToolPages as p (p.id)}
      <a class="item" class:here={page === p.id} href={bookmarkToolPath(p.id)} onclick={(e) => { e.preventDefault(); onpage(p.id) }}>
        <Icon name={p.icon} size={18} /><span class="grow">{t(p.label)}</span>
      </a>
    {/each}
  {/if}
</nav>

<style>
  .sidebar {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-height: 100%;
    padding-bottom: 16px;
  }

  .section {
    margin: 16px 12px 4px;
    color: var(--text-dim);
    font-size: 0.78rem;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .section.row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-right: 4px;
  }

  .add {
    display: inline-flex;
    padding: 4px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .add:hover {
    color: var(--accent);
  }

  .item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    border: none;
    border-radius: 999px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  a.item {
    text-decoration: none;
  }

  .item:hover {
    background: var(--surface-2);
  }

  .item.here {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  .item.over {
    outline: 1px dashed var(--accent);
    background: var(--accent-soft);
  }

  .grow {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .count {
    color: var(--text-dim);
    font-size: 0.78rem;
    font-weight: 400;
  }

  .hint {
    margin: 4px 12px;
    font-size: 0.85rem;
  }

  .tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    padding: 4px 8px;
  }

  .tag {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 10px;
    border: 1px solid var(--border);
    border-radius: 999px;
    background: none;
    color: var(--text);
    font-size: 0.85rem;
    user-select: none;
  }

  .tag:hover {
    background: var(--surface-2);
  }

  .tag.on {
    border-color: var(--accent);
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  .tag .n {
    color: var(--text-dim);
    font-size: 0.75rem;
    font-weight: 400;
  }
</style>
