<script>
  import { imgready } from '../../lib/imgready.js'
  // Bibliothek "Bücher": alle E-Books, die das Konto lesen darf, mit Cover, Titel, Autor, Serie
  // und eigenem Fortschritt. Die Bücher bleiben gewöhnliche Dateien in ihren Ordnern; hier ist nur
  // eine Sicht darauf. Oben eine Reihe "Weiterlesen", links Filter nach Stand, Autor und Serie.
  import SortMenu from '../SortMenu.svelte'
  import ToolMenu from '../ToolMenu.svelte'
  import { useSectionSearch } from '../../lib/searchstore.svelte.js'
  import PageBar from '../PageBar.svelte'
  import { onMount } from 'svelte'
  import AppFrame from '../AppFrame.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { modulePath } from '../../lib/routes.js'
  import { thumbUrl, thumbSrcset } from '../../lib/files.js'
  import { sizesOf, edgeMax } from '../../lib/srcset.js'
  import { relativeTime } from '../../lib/backup.js'
  import { getLibrary, percent, hasCoverThumb, bookTileSizes, bookTileWidth, libraryOfflineItem, getBookRoots, putBookRoots } from '../../lib/books.js'
  import RootsPage from '../music/RootsPage.svelte'
  import Viewer from '../files/Viewer.svelte'
  import { offlineSupported } from '../../lib/offline.js'
  import { listnav } from '../../lib/listnav.js'
  import { isMarked, isLoading, toggleMark, offline } from '../../lib/offlinestore.svelte.js'

  let { me, onLogout, query = '' } = $props()

  let drawer = $state(false)
  let items = $state([])
  let authors = $state([])
  let series = $state([])
  let loading = $state(true)
  let error = $state('')
  let q = $state('')
  let status = $state('')
  let author = $state('')
  let serie = $state('')
  let sort = $state('title')
  let reading = $state([])
  let open = $state(null)
  let readerModule = $state(null)
  let lang = $derived(currentLanguage())
  // Ohne Bücherordner zeigt die Seite statt der Bibliothek den Hinweis zum Wählen.
  let rootsSet = $state(true)
  // Seite Bücherordner (tab=roots) statt der Bibliothek.
  let rootsPage = $derived(new URLSearchParams(query || '').get('tab') === 'roots')
  // PDF öffnen im Betrachter der Ablage (der E-Book-Leser kann kein PDF).
  let pdf = $state(null)
  // Größe der Cover im Raster, je Browser gemerkt.
  let tileSize = $state(readTileSize())
  let tileW = $derived(bookTileWidth(tileSize))
  // Breite für sizes: das Raster dehnt die Kacheln bis knapp zur doppelten Mindestbreite.
  let gridSizes = $derived(sizesOf(`(max-width: 600px) ${Math.round(tileW * 0.78 * 1.4)}px, ${Math.round(tileW * 1.3)}px`))
  let coverMax = $derived(edgeMax(offline.active))

  function readTileSize() {
    try {
      const v = localStorage.getItem('fnx-book-tiles')
      return v in bookTileSizes ? v : 'medium'
    } catch {
      return 'medium'
    }
  }

  function setTileSize(v) {
    tileSize = v
    try {
      localStorage.setItem('fnx-book-tiles', v)
    } catch {
      // ohne Speicher gilt die Wahl nur bis zum Neuladen
    }
  }

  let run = 0
  async function load() {
    const n = ++run
    loading = true
    try {
      const [res, cont] = await Promise.all([
        getLibrary({ q, author, series: serie, status, sort }),
        getLibrary({ status: 'reading', sort: 'read' }),
      ])
      if (n !== run) return
      items = res.items || []
      rootsSet = res.rootsSet !== false
      authors = res.authors || []
      series = res.series || []
      reading = (cont.items || []).slice(0, 8)
      error = ''
    } catch (err) {
      if (n === run) error = errorText(err)
    } finally {
      if (n === run) loading = false
    }
  }

  onMount(load)

  let timer

  // Das Suchfeld oben sucht in diesem Bereich (lib/searchstore.svelte.js).
  $effect(() => useSectionSearch('books', () => t('search.in', { area: t('books.title') }), (v) => {
    q = v
    onsearch()
  }))

  function onsearch() {
    clearTimeout(timer)
    timer = setTimeout(load, 250)
  }

  function pick(kind, value) {
    if (rootsPage) navigate('/books')
    if (kind === 'status') status = value
    if (kind === 'author') author = author === value ? '' : value
    if (kind === 'series') serie = serie === value ? '' : value
    drawer = false
    load()
  }

  function openBook(b) {
    if (b.kind === 'pdf') {
      pdf = { area: b.areaId, path: b.path, name: b.name, size: b.size, mtime: b.mtime, isDir: false }
      return
    }
    readerModule ??= import('../files/BookReader.svelte')
    open = b
  }

  function closeBook() {
    open = null
    load()
  }

  function go(path) {
    drawer = false
    navigate(path)
  }

  const statuses = ['', 'reading', 'unread', 'finished']

  // Offline verfügbar je Buch (nur über HTTPS mit Service Worker).
  const canOffline = typeof window !== 'undefined' && offlineSupported()
  const itemOf = (b) => libraryOfflineItem(b)
</script>

<AppFrame {me} {onLogout} bind:drawer>
  {#snippet sidebar()}
    <nav class="side">
      <div class="section">{t('books.title')}</div>
      {#each statuses as s (s)}
        <button class="item" class:here={status === s && !author && !serie && !rootsPage} onclick={() => ((author = ''), (serie = ''), pick('status', s))}>
          <Icon name="book" size={18} /><span>{t('books.status.' + (s || 'all'))}</span>
        </button>
      {/each}
      {#if authors.length}
        <div class="section">{t('books.authors')}</div>
        {#each authors as a (a)}
          <button class="item sub" class:here={author === a} onclick={() => pick('author', a)}><span>{a}</span></button>
        {/each}
      {/if}
      {#if series.length}
        <div class="section">{t('books.series')}</div>
        {#each series as s (s)}
          <button class="item sub" class:here={serie === s} onclick={() => pick('series', s)}><span>{s}</span></button>
        {/each}
      {/if}
      <div class="section">{t('books.tools')}</div>
      <button class="item" class:here={rootsPage} onclick={() => ((drawer = false), navigate('/books?tab=roots'))}>
        <Icon name="folder" size={18} /><span>{t('books.roots.title')}</span>
      </button>
    </nav>
  {/snippet}


  {#if rootsPage}
    <RootsPage
      kind="books"
      isAdmin={!!me?.isAdmin}
      load={getBookRoots}
      store={putBookRoots}
      title={t('books.roots.title')}
      hint={t('books.roots.hint')}
      none={t('books.roots.none')}
      onchange={() => load()}
    />
  {:else}
  <!-- Die Leiste steht immer da, damit der Ort auch ohne Bücherordner in der Titelkarte steht. -->
  {#snippet bookTools()}
    <SortMenu fields={['title', 'author', 'added', 'read'].map((id) => ({ id, label: t('books.sort.' + id) }))} key={sort} onpick={(id) => ((sort = id), load())} />
    <ToolMenu icon="grid" label={t('docs.tileSize')} items={Object.keys(bookTileSizes).map((k) => ({ label: t('docs.tileSize.' + k), active: tileSize === k, action: () => setTileSize(k) }))} />
  {/snippet}
  <PageBar icon="book" title={author || serie || t('books.status.' + (status || 'all'))} tools={rootsSet ? bookTools : null} />

  {#if error}<p class="error">{error}</p>{/if}

  <!-- Pfeiltasten (lib/listnav.js): Weiterlesen und Bibliothek als ein Raster, nur Fokus, Enter
       öffnet wie ein Klick. -->
  <div use:listnav={{ grid: true, activate: false }}>
  {#if reading.length && !q && !author && !serie && !status}
    <section>
      <h2>{t('books.continue')}</h2>
      <div class="row">
        {#each reading as b (b.areaId + ':' + b.path)}
          <button class="cont card" data-nav onclick={() => openBook(b)}>
            <span class="cover small">
              {#if b.hasCover && hasCoverThumb(b.name)}<img use:imgready src={thumbUrl(b.areaId, b.path, 256, b.mtime)} srcset={thumbSrcset(b.areaId, b.path, b.mtime, { min: 128, max: Math.min(512, coverMax), aspect: 0.67 })} sizes={sizesOf('64px')} alt="" loading="lazy" />{:else}<span class="ph">{b.title.slice(0, 1)}</span>{/if}
            </span>
            <span class="meta">
              <strong>{b.title}</strong>
              <span class="dim">{b.author}</span>
              <span class="bar"><span style:width={percent(b.fraction) + '%'}></span></span>
              <span class="dim small">{percent(b.fraction)} % · {relativeTime(b.lastRead, lang)}</span>
            </span>
          </button>
        {/each}
      </div>
    </section>
  {/if}

  {#if !rootsSet}
    <div class="noroots card">
      <Icon name="folder" size={32} />
      <h2>{t('books.roots.emptyTitle')}</h2>
      <p class="dim">{t('books.roots.emptyText')}</p>
      <button class="accent" onclick={() => navigate('/books?tab=roots')}>{t('books.roots.pick')}</button>
    </div>
  {:else if loading && items.length === 0}
    <p class="dim">{t('app.loading')}</p>
  {:else if items.length === 0}
    <div class="empty card">
      <Icon name="book" size={44} />
      <p>{q || author || serie || status ? t('books.noneFiltered') : t('books.none')}</p>
    </div>
  {:else}
    <div class="grid" style="--tile: {tileW}px">
      {#each items as b (b.areaId + ':' + b.path)}
        <button class="book" data-nav onclick={() => openBook(b)} title={b.path}>
          <span class="cover">
            {#if b.hasCover && hasCoverThumb(b.name)}<img use:imgready src={thumbUrl(b.areaId, b.path, 256, b.mtime)} srcset={thumbSrcset(b.areaId, b.path, b.mtime, { max: coverMax, aspect: 0.67 })} sizes={gridSizes} alt="" loading="lazy" />{:else}<span class="ph">{b.title}</span>{/if}
            {#if b.finished}<span class="badge done"><Icon name="check" size={14} /></span>{:else if b.fraction > 0}<span class="bar on-cover"><span style:width={percent(b.fraction) + '%'}></span></span>{/if}
          </span>
          {#if canOffline}
            <span
              class="off"
              class:on={isMarked(itemOf(b))}
              role="button"
              tabindex="0"
              title={isMarked(itemOf(b)) ? t('books.offlineOn') : t('books.offline')}
              aria-label={t('books.offline')}
              onclick={(e) => { e.stopPropagation(); if (!isLoading(itemOf(b))) toggleMark(itemOf(b)) }}
              onkeydown={(e) => { if (e.key === 'Enter') { e.stopPropagation(); e.preventDefault(); if (!isLoading(itemOf(b))) toggleMark(itemOf(b)) } }}
            ><Icon name="download" size={14} /></span>
          {/if}
          <strong class="bt">{b.title}</strong>
          <span class="dim ba">{b.author}{#if b.series}<br />{b.series}{b.seriesIndex ? ' ' + b.seriesIndex : ''}{/if}</span>
        </button>
      {/each}
    </div>
  {/if}
  </div>
  {/if}
</AppFrame>


{#if pdf}
  <Viewer items={[pdf]} index={0} onclose={() => (pdf = null)} onindex={() => {}} />
{/if}

{#if open && readerModule}
  {#await readerModule then mod}
    {@const Reader = mod.default}
    <Reader area={open.areaId} path={open.path} name={open.name} mtime={open.mtime} size={open.size} onclose={closeBook} />
  {/await}
{/if}

<style>
  .noroots {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    max-width: 520px;
    margin: 40px auto;
    padding: 28px;
    text-align: center;
  }

  .side {
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .section {
    margin: 14px 12px 4px;
    color: var(--text-dim);
    font-size: 0.75rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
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

  .item span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .item.sub {
    padding-left: 40px;
  }

  .item:hover {
    background: var(--surface-2);
  }

  .item.here {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  h2 {
    margin: 0 0 10px;
    font-size: 1rem;
  }

  section {
    margin-bottom: 22px;
  }

  .row {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(260px, 320px);
    gap: var(--gap-edge, 14px);
    overflow-x: auto;
    padding-bottom: 6px;
  }

  .cont {
    display: flex;
    gap: 12px;
    padding: 10px;
    border: 1px solid var(--border);
    color: var(--text);
    text-align: left;
  }

  .meta {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    flex: 1;
  }

  .meta strong,
  .meta .dim {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(var(--tile, 140px), 100%), 1fr));
    gap: 18px var(--gap-edge, 14px);
  }

  .book {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 0;
    border: none;
    background: none;
    color: var(--text);
    text-align: left;
    min-width: 0;
  }

  .cover {
    position: relative;
    aspect-ratio: 2 / 3;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    border-radius: 6px;
    background: linear-gradient(160deg, var(--accent-soft), var(--surface-2));
    box-shadow: var(--shadow);
  }

  .cover.small {
    flex: none;
    width: 64px;
    box-shadow: none;
  }

  .cover img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .ph {
    padding: 10px;
    color: var(--accent);
    font-weight: 600;
    text-align: center;
    overflow: hidden;
    display: -webkit-box;
    -webkit-line-clamp: 5;
    line-clamp: 5;
    -webkit-box-orient: vertical;
  }

  .book {
    position: relative;
  }

  .off {
    position: absolute;
    top: 6px;
    left: 6px;
    display: inline-flex;
    padding: 5px;
    border-radius: 50%;
    background: rgb(0 0 0 / 0.5);
    color: #fff;
    opacity: 0;
  }

  .book:hover .off,
  .off.on,
  .off:focus-visible {
    opacity: 1;
  }

  .off.on {
    background: var(--accent);
    color: var(--accent-text);
  }

  @media (hover: none) {
    .off {
      opacity: 0.85;
    }
  }

  .book:hover .cover {
    outline: 2px solid var(--accent);
  }

  .bt,
  .ba {
    overflow: hidden;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .ba {
    font-size: 0.85rem;
  }

  .bar {
    display: block;
    height: 4px;
    border-radius: 2px;
    background: var(--surface-2);
    overflow: hidden;
  }

  .bar span {
    display: block;
    height: 100%;
    background: var(--accent);
  }

  .bar.on-cover {
    position: absolute;
    left: 6px;
    right: 6px;
    bottom: 6px;
    background: rgb(0 0 0 / 0.45);
  }

  .badge.done {
    position: absolute;
    top: 6px;
    right: 6px;
    display: inline-flex;
    padding: 3px;
    border-radius: 50%;
    background: var(--accent);
    color: var(--accent-text);
  }

  .small {
    font-size: 0.8rem;
  }

  .empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 60px 16px;
    color: var(--text-dim);
    text-align: center;
  }

  @media (max-width: 600px) {
    .grid {
      grid-template-columns: repeat(auto-fill, minmax(min(calc(var(--tile, 140px) * 0.78), 100%), 1fr));
    }

  }
</style>
