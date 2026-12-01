<script>
  // Leselayout einer veröffentlichten Seite: dieselbe Lesesicht wie die Wiki-Ansicht der App, nur
  // ohne Bearbeiten. Seitenbaum links in der Reihenfolge des Wikis (Baustein WikiTreeNode),
  // Startseite als eigene Zeile darüber, Seite in der Mitte mit Brotkrumen, Inhaltsverzeichnis
  // rechts, Zurück und Weiter unten. Angemeldet mit Schreibrecht führt "Bearbeiten" zur selben
  // Seite in der Wiki-Ansicht. Navigiert wird über die History-API ohne Neuladen; Adresse
  // /p/<slug>/<seitenpfad ohne .md>.
  import { onMount, tick, untrack } from 'svelte'
  import Icon from '../views/Icon.svelte'
  import WikiTreeNode from '../views/wiki/WikiTreeNode.svelte'
  import Toc from './Toc.svelte'
  import Resizer from '../views/Resizer.svelte'
  import { panelStyle } from '../lib/panels.svelte.js'
  import { createScrollSpy } from '../lib/scrollspy.js'
  import { expandTrail, loadOpenChapters, saveOpenChapters } from '../lib/wiki.js'
  import { t } from '../lib/i18n.js'
  import { renderMarkdown, enhanceMarkdown } from '../lib/markdown.js'
  import { snippetParts } from '../lib/files.js'
  import { logoUrl } from '../lib/instance.svelte.js'
  import {
    siteInfo,
    sitePage,
    siteSearch,
    unlockSite,
    assetUrl,
    styleUrl,
    applySiteStyle,
    siteLocation,
    pageHref,
    stripMd,
    flattenNav,
    findPagePath,
    navToTree,
    homeOf,
    treeTrail,
    siteFiles,
    resolveSiteLink,
    editRoute,
    collectToc,
  } from '../lib/sites.js'

  const { slug } = siteLocation(location.pathname)

  let phase = $state('loading') // loading | password | login | missing | error | ready
  let lockTitle = $state('')
  let password = $state('')
  let pwError = $state('')

  let info = $state(null)
  let urlPage = $state(siteLocation(location.pathname).page)
  let page = $state(null)
  let pageMissing = $state(false)
  let html = $state('')
  let toc = $state([])
  let activeId = $state('')
  let drawer = $state(false)
  let contentEl = $state()
  // Aufgeklappte Kapitel, je veröffentlichter Seite im Browser gemerkt.
  const openKey = 'site-' + slug
  let open = $state(loadOpenChapters(openKey))

  let query = $state('')
  let hits = $state(null)
  let searchTimer

  let knownPaths = $derived(info ? flattenNav(info.nav).map((n) => n.path) : [])
  let files = $derived(info ? siteFiles(info.nav) : [])
  let tree = $derived(info ? navToTree(info.nav) : [])
  let home = $derived(info ? homeOf(info.nav) : null)
  let currentPath = $derived(page?.path ?? '')
  let trail = $derived(page && currentPath ? treeTrail(tree, currentPath) : [])

  function setOpen(next) {
    open = next
    saveOpenChapters(openKey, next)
  }

  // Aufklappen bis zur aktuellen Seite, wie in der Wiki-Ansicht einmal je Seite, damit sich auch
  // die Kapitel auf dem Weg zuklappen lassen.
  let expandedFor = null
  $effect(() => {
    const p = currentPath
    const tr = trail
    if (!tr.length || p === expandedFor) return
    expandedFor = p
    const next = untrack(() => expandTrail(open, tr))
    if (next) setOpen(next)
  })

  // --- Aussehen ---

  function applyLook(i) {
    const root = document.documentElement
    // Fester Einstieg für eigenes CSS: Selektoren mit html.site gewinnen gegen die eingebauten Stile.
    root.classList.add('site')
    applySiteStyle(document, styleUrl(slug, i.css))
    const dark = i.theme === 'dark' || (i.theme !== 'light' && matchMedia('(prefers-color-scheme: dark)').matches)
    root.dataset.theme = dark ? 'dark' : 'light'
    if (/^#[0-9a-f]{6}$/i.test(i.accent || '')) {
      root.style.setProperty('--accent', i.accent)
      root.style.setProperty('--accent-soft', `color-mix(in srgb, ${i.accent} 16%, transparent)`)
    }
    const meta = document.querySelector('meta[name="theme-color"]')
    if (meta) meta.setAttribute('content', dark ? '#0b0e11' : '#fcfcfc')
  }

  // --- Laden ---

  async function loadInfo() {
    phase = 'loading'
    try {
      info = await siteInfo(slug)
      applyLook(info)
      phase = 'ready'
      await loadPage()
    } catch (err) {
      lockTitle = err.data?.title || ''
      if (err.code === 'password_required') phase = 'password'
      else if (err.code === 'login_required') phase = 'login'
      else if (err.status === 404) phase = 'missing'
      else phase = 'error'
    }
  }

  async function loadPage() {
    pageMissing = false
    try {
      page = await sitePage(slug, findPagePath(urlPage, knownPaths))
      html = renderMarkdown(page.markdown, resolve)
      setTitle(page.title)
    } catch (err) {
      if (err.code === 'password_required' || err.code === 'login_required') {
        await loadInfo()
        return
      }
      page = null
      html = ''
      pageMissing = true
      setTitle(t('site.notFound'))
    }
    await tick()
    buildToc()
    if (location.hash) document.getElementById(decodeURIComponent(location.hash.slice(1)))?.scrollIntoView()
    else window.scrollTo(0, 0)
  }

  function setTitle(p) {
    document.title = p && info ? `${p} - ${info.title}` : info?.title || 'FerrumCloud'
  }

  // Logo der Installation als Rückfall, wenn die Seite kein eigenes hat.
  let instanceLogo = $state('')

  async function loadInstanceLogo() {
    try {
      const res = await fetch('/api/instance', { credentials: 'same-origin' })
      if (res.ok) instanceLogo = (await res.json()).logo || ''
    } catch {
      instanceLogo = ''
    }
  }

  onMount(() => {
    if (!slug) {
      phase = 'missing'
      return
    }
    loadInfo()
    loadInstanceLogo()
    const onpop = () => {
      urlPage = siteLocation(location.pathname).page
      drawer = false
      loadPage()
    }
    window.addEventListener('popstate', onpop)
    return () => {
      window.removeEventListener('popstate', onpop)
      spy?.destroy()
    }
  })

  // --- Navigation ---

  function navigate(path) {
    const href = pageHref(slug, path)
    if (location.pathname + location.search !== href) history.pushState(null, '', href)
    urlPage = stripMd(path)
    drawer = false
    hits = null
    query = ''
    loadPage()
  }

  function toggle(key) {
    const next = new Set(open)
    next.has(key) ? next.delete(key) : next.add(key)
    setOpen(next)
  }

  // Ziele in Markdown wie in der Wiki-Ansicht: relative Pfade, Seiten des Wikis ("/kapitel/seite")
  // und Anhänge aus LeafWiki ("/assets/...").
  function resolve(url, kind) {
    return resolveSiteLink(slug, page?.file ?? '', url, kind, files)
  }

  function contentClick(e) {
    const a = e.target.closest?.('a[href]')
    if (!a) return
    const href = a.getAttribute('href')
    const base = pageHref(slug, '')
    if (href === base || href.startsWith(base + '/') || href.startsWith(base + '#')) {
      e.preventDefault()
      const [pathPart, hash] = href.split('#')
      navigate(siteLocation(pathPart).page)
      if (hash) tick().then(() => document.getElementById(decodeURIComponent(hash))?.scrollIntoView())
    } else if (/^https?:/i.test(href)) {
      a.setAttribute('target', '_blank')
      a.setAttribute('rel', 'noopener noreferrer')
    }
  }

  // --- Inhaltsverzeichnis ---

  let spy
  function buildToc() {
    spy?.destroy()
    spy = null
    toc = []
    if (!contentEl) return
    enhanceMarkdown(contentEl, { copy: t('md.copy'), copied: t('md.copied') })
    const list = collectToc(contentEl)
    toc = list
    activeId = list[0]?.id ?? ''
    // Die Seite scrollt im Fenster; die Lesekante liegt unter dem klebenden Kopf.
    const els = () => list.map((e) => document.getElementById(e.id)).filter(Boolean)
    spy = createScrollSpy(null, els, (id) => (activeId = id), 110)
  }

  // --- Suche ---

  function onSearch() {
    clearTimeout(searchTimer)
    if (!query.trim()) {
      hits = null
      return
    }
    searchTimer = setTimeout(async () => {
      try {
        hits = await siteSearch(slug, query)
      } catch {
        hits = []
      }
    }, 250)
  }

  // --- Kennwort ---

  async function unlock(e) {
    e.preventDefault()
    pwError = ''
    try {
      await unlockSite(slug, password)
      password = ''
      await loadInfo()
    } catch (err) {
      pwError = err.status === 429 ? t('error.too_many_attempts') : t('share.wrongPassword')
    }
  }
</script>

{#if phase === 'loading'}
  <p class="centered dim">{t('app.loading')}</p>
{:else if phase === 'password'}
  <form class="gate card" onsubmit={unlock}>
    <Icon name="lock" size={32} />
    <h1>{lockTitle || t('share.protected')}</h1>
    <p class="dim">{t('site.passwordText')}</p>
    {#if pwError}<p class="error">{pwError}</p>{/if}
    <!-- svelte-ignore a11y_autofocus -->
    <input type="password" bind:value={password} autocomplete="current-password" autofocus required />
    <button class="accent">{t('share.open')}</button>
  </form>
{:else if phase === 'login'}
  <div class="gate card">
    <Icon name="users" size={32} />
    <h1>{lockTitle || t('site.loginTitle')}</h1>
    <p class="dim">{t('site.loginText')}</p>
    <a class="button accent" href="/">{t('login.submit')}</a>
  </div>
{:else if phase === 'missing' || phase === 'error'}
  <div class="gate card">
    <Icon name="close" size={32} />
    <h1>{phase === 'missing' ? t('site.notFound') : t('share.error')}</h1>
    <p class="dim">{phase === 'missing' ? t('site.notFoundText') : t('share.errorHint')}</p>
  </div>
{:else if info}
  <header class="top site-header">
    <button class="burger" onclick={() => (drawer = !drawer)} aria-label={t('site.menu')}><Icon name="menu" /></button>
    <a class="brand site-brand" href={pageHref(slug, '')} onclick={(e) => { e.preventDefault(); navigate('') }}>
      {#if info.logo}<img src={assetUrl(slug, info.logo)} alt="" />{:else if instanceLogo}<img src={logoUrl(instanceLogo)} alt="" />{/if}
      <span class="names">
        <strong>{info.title}</strong>
        {#if info.subtitle}<span class="dim sub">{info.subtitle}</span>{/if}
      </span>
    </a>
    <label class="search site-search">
      <Icon name="search" size={18} />
      <input type="search" placeholder={t('site.search')} bind:value={query} oninput={onSearch} />
    </label>
    {#if info.canEdit && info.wikiId && page}
      <a class="edit" href={editRoute(info.wikiId, page.file)} title={t('site.edit')}><Icon name="pen" size={18} /><span>{t('site.edit')}</span></a>
    {/if}
    {#if hits}
      <div class="hits card">
        {#each hits as h (h.path)}
          <a href={pageHref(slug, h.path)} onclick={(e) => { e.preventDefault(); navigate(h.path) }}>
            <strong>{h.title}</strong>
            {#if h.snippet}<span class="dim snippet">{#each snippetParts(h.snippet) as part}{#if part.mark}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</span>{/if}
          </a>
        {:else}
          <p class="dim">{t('files.noResults')}</p>
        {/each}
      </div>
    {/if}
  </header>

  <div class="docs site-body" style="{panelStyle('site-nav')}; {panelStyle('site-toc')}">
    <aside class="nav site-nav" class:open={drawer}>
      <Resizer name="site-nav" side="left" label={t('panel.resize')} />
      <div class="scroll">
        <ul class="tree" role="tree">
          {#if home}
            <li class="homerow">
              <a class="homebtn" class:active={!!page && currentPath === ''} href={pageHref(slug, '')} onclick={(e) => { e.preventDefault(); navigate('') }}>
                <Icon name="home" size={14} /><span>{home.title}</span>
              </a>
            </li>
          {/if}
          {#each tree as n (n.path)}
            <WikiTreeNode node={n} current={currentPath} {open} ontoggle={toggle} onselect={(x) => navigate(x.page)} hrefFor={(x) => pageHref(slug, x.page)} />
          {/each}
        </ul>
      </div>
    </aside>
    {#if drawer}
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div class="scrim" role="presentation" onclick={() => (drawer = false)}></div>
    {/if}
    <main class="article-col site-content">
      {#if pageMissing}
        <h1>{t('site.notFound')}</h1>
        <p class="dim">{t('site.notFoundText')}</p>
      {:else if page}
        {#if trail.length}
          <nav class="crumbs site-crumbs" aria-label="breadcrumb">
            <a href={pageHref(slug, '')} onclick={(e) => { e.preventDefault(); navigate('') }}>{info.title}</a>
            {#each trail as c, i (c.path)}
              <span class="sep">/</span>
              {#if c.page && i < trail.length - 1}
                <a href={pageHref(slug, c.page)} onclick={(e) => { e.preventDefault(); navigate(c.page) }}>{c.title}</a>
              {:else}
                <span class:here={i === trail.length - 1}>{c.title}</span>
              {/if}
            {/each}
          </nav>
        {/if}
        {#if toc.length > 1}<Toc entries={toc} active={activeId} compact onjump={(id) => spy?.lock(id)} />{/if}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <article class="md md-content site-article" bind:this={contentEl} role="presentation" onclick={contentClick}>{@html html}</article>
        <nav class="pager site-pager">
          {#if page.prev}<a href={pageHref(slug, page.prev.path)} onclick={(e) => { e.preventDefault(); navigate(page.prev.path) }}><span class="dim small">{t('site.previous')}</span>{page.prev.title}</a>{:else}<span></span>{/if}
          {#if page.next}<a class="right" href={pageHref(slug, page.next.path)} onclick={(e) => { e.preventDefault(); navigate(page.next.path) }}><span class="dim small">{t('site.next')}</span>{page.next.title}</a>{/if}
        </nav>
      {/if}
    </main>
    <aside class="toc-col site-toc"><Resizer name="site-toc" side="right" label={t('panel.resize')} /><div class="scroll">{#if toc.length > 1}<Toc entries={toc} active={activeId} onjump={(id) => spy?.lock(id)} />{/if}</div></aside>
  </div>
{/if}

<style>
  :global(body) {
    font-size: 16px;
  }

  .centered {
    text-align: center;
    padding: 60px 16px;
  }

  .gate {
    max-width: 420px;
    margin: 12vh auto 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 28px 24px;
    text-align: center;
  }

  .gate :global(svg) {
    color: var(--accent);
  }

  .gate h1 {
    margin: 6px 0 0;
    font-size: 1.3rem;
  }

  .gate input {
    margin: 6px 0;
  }

  .gate button.accent,
  .button.accent {
    width: 100%;
    padding: 10px 16px;
    border-radius: 8px;
    background: var(--accent);
    color: var(--accent-text);
    font-weight: 600;
    text-align: center;
    text-decoration: none;
  }

  /* Kopf */
  .top {
    position: sticky;
    top: 0;
    z-index: 20;
    display: flex;
    align-items: center;
    gap: 14px;
    height: 64px;
    padding: 0 20px;
    background: color-mix(in srgb, var(--bg) 92%, transparent);
    backdrop-filter: blur(6px);
    border-bottom: 1px solid var(--border);
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
    color: var(--text);
    text-decoration: none;
  }

  .brand img {
    width: 36px;
    height: 36px;
    object-fit: contain;
    border-radius: 6px;
  }

  .names {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .names strong {
    font-size: 1.1rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sub {
    font-size: 0.82rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .search {
    margin: 0 0 0 auto;
    display: flex;
    align-items: center;
    gap: 6px;
    width: min(300px, 40vw);
    padding: 0 10px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--input);
    color: var(--text-dim);
  }

  .search input {
    /* Feld im Rahmen der Chips: keine feste Höhe der Felder (theme.css). */
    height: auto;
    margin: 0;
    padding: 8px 0;
    border: none;
    background: none;
  }

  .hits {
    position: absolute;
    top: 58px;
    right: 20px;
    width: min(440px, calc(100vw - 32px));
    max-height: 60vh;
    overflow: auto;
    padding: 6px;
    box-shadow: var(--shadow);
  }

  .hits a {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding: 8px 10px;
    border-radius: 8px;
    color: var(--text);
    text-decoration: none;
  }

  .hits a:hover {
    background: var(--surface-2);
  }

  .snippet {
    font-size: 0.85rem;
  }

  mark {
    background: none;
    color: var(--accent);
    font-weight: 600;
  }

  /* Bearbeiten: nur angemeldet mit Schreibrecht, öffnet die Seite in der Wiki-Ansicht. */
  .edit {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex: none;
    padding: 7px 12px;
    border: 1px solid var(--border);
    border-radius: 8px;
    color: var(--text);
    font-size: 0.9rem;
    text-decoration: none;
  }

  .edit:hover {
    border-color: var(--accent);
    color: var(--accent);
  }

  /* Seitenbaum: Zeilen wie in der Wiki-Ansicht (WikiTreeNode), Startseite darüber. */
  .tree {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .homebtn {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 30px;
    padding: 4px 8px;
    border-radius: 6px;
    color: var(--text);
    font-size: 0.92rem;
    text-decoration: none;
  }

  .homebtn:hover {
    background: var(--surface-2);
  }

  .homebtn.active {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  /* Brotkrumen wie in der Wiki-Ansicht. */
  .crumbs {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    margin-bottom: 18px;
    font-size: 0.82rem;
  }

  .crumbs a {
    color: var(--accent);
    text-decoration: none;
  }

  .crumbs .here,
  .crumbs .sep {
    color: var(--text-dim);
  }

  .burger {
    display: none;
    padding: 6px;
    border: none;
    background: none;
    color: var(--text);
  }

  /* Dokumentation */
  .docs {
    display: grid;
    /* Seitenbaum und Inhaltsverzeichnis sind in der Breite verstellbar (Griff an der Kante),
       jeweils höchstens ein Viertel des Fensters. */
    grid-template-columns: min(var(--panel-site-nav, 270px), 25vw) minmax(0, 1fr) min(var(--panel-site-toc, 220px), 25vw);
    gap: 32px;
    max-width: calc(1380px + var(--panel-site-nav, 270px) + var(--panel-site-toc, 220px) - 490px);
    margin: 0 auto;
    padding: 0 20px;
  }

  /* Gerollt wird jeweils innen (.scroll), damit der Griff an der Kante beim Rollen stehen bleibt. */
  .nav {
    position: sticky;
    top: 64px;
    align-self: start;
  }

  .nav .scroll {
    max-height: calc(100dvh - 64px);
    overflow-y: auto;
    padding: 20px 10px 20px 0;
  }

  .toc-col {
    position: sticky;
    top: 64px;
    align-self: start;
  }

  .toc-col .scroll {
    max-height: calc(100dvh - 64px);
    overflow-y: auto;
    padding: 28px 0 28px 10px;
  }

  /* Auf breiten Bildschirmen steht das Inhaltsverzeichnis rechts; der aufklappbare Kasten über
     der Seite erscheint erst, wenn die rechte Spalte wegfällt. */
  .article-col :global(.toc.compact) {
    display: none;
  }

  .article-col {
    min-width: 0;
    max-width: 760px;
    padding: 28px 0 80px;
  }

  .scrim {
    display: none;
  }

  /* Text: Darstellung in lib/markdown.css (md-content); hier nur der Abstand unter der festen
     Kopfleiste beim Springen zu Überschriften. */
  .md :global(:is(h1, h2, h3)) {
    scroll-margin-top: 80px;
  }

  .pager {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    margin-top: 48px;
    padding-top: 18px;
    border-top: 1px solid var(--border);
  }

  .pager a {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-width: 48%;
    padding: 10px 14px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    color: var(--text);
    text-decoration: none;
  }

  .pager a:hover {
    border-color: var(--accent);
  }

  .pager a.right {
    margin-left: auto;
    text-align: right;
  }

  .small {
    font-size: 0.8rem;
  }

  @media (max-width: 1100px) {
    .docs {
      grid-template-columns: min(var(--panel-site-nav, 270px), 30vw) minmax(0, 1fr);
    }

    .docs > .toc-col {
      display: none;
    }

    .article-col :global(.toc.compact) {
      display: block;
    }
  }

  @media (max-width: 800px) {
    .top {
      padding: 0 12px;
      gap: 8px;
    }

    .burger {
      display: inline-flex;
    }

    .sub {
      display: none;
    }

    .search {
      width: 42vw;
    }

    .edit span {
      display: none;
    }

    .docs {
      grid-template-columns: minmax(0, 1fr);
      padding: 0 16px;
    }

    .nav {
      position: fixed;
      inset: 64px auto 0 0;
      z-index: 30;
      width: min(300px, 85vw);
      padding: 16px 12px;
      background: var(--surface);
      box-shadow: var(--shadow);
      transform: translateX(-105%);
      transition: transform 0.18s ease;
    }

    .nav.open {
      transform: none;
    }

    .nav .scroll {
      max-height: 100%;
      padding: 0;
    }

    .nav :global(.resizer) {
      display: none;
    }

    .scrim {
      display: block;
      position: fixed;
      inset: 64px 0 0 0;
      z-index: 29;
      background: rgb(0 0 0 / 0.4);
    }
  }
</style>
