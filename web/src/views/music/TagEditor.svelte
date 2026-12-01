<script>
  // Tags eines Albums (Ordner), einer Auswahl von Titeln oder einer Datei bearbeiten, mit den
  // Einstellungen und dem Verhalten von FerrumKix: leere Felder sind beim Öffnen aus Ordner- und
  // Dateinamen vorbelegt, Album Artist und Album-Sortierung folgen Artist und Jahr, Tracknummern
  // stehen mit führenden Nullen da, Genre wird aus den Vorgaben vervollständigt, übrige Tags sind
  // zum Entfernen vorgemerkt, die Dateien werden nach dem Muster umbenannt. Links das Cover: Datei,
  // Ablage, MusicBrainz, Ziehen vom Rechner oder aus einem anderen Tab, Einfügen, Kontextmenü.
  // Geschrieben wird erst mit "Anwenden"; alte Fassungen legt der Server in den Papierkorb.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import ContextMenu from '../files/ContextMenu.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { formatBytes } from '../../lib/format.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import {
    getTagView,
    previewTags,
    applyTags,
    coverFromFile,
    coverFromMB,
    searchMB,
    mbThumbUrl,
    tagCoverUrl,
    uploadCover,
    editorState,
    applySuggestions,
    tagRequest,
    tagDirty,
    albumTagFields,
  } from '../../lib/music.js'
  import { getTagPrefs, defaultTagPrefs, applyFollowUps, completeGenre, formatTrackNo, coverFromUrl, coverOriginalUrl, imageSource, dataUrlToBlob } from '../../lib/musickix.js'
  import { openTagPrefs } from '../../lib/musicactions.svelte.js'

  let { area, dir = '', path = '', paths = null, onclose, ondone } = $props()

  const areaId = untrack(() => area)
  const folder = untrack(() => dir)
  const onlyPath = untrack(() => path)
  const onlyPaths = untrack(() => paths)

  let view = $state(null)
  let ed = $state(null)
  let prefs = $state({ ...defaultTagPrefs })
  let cleanup = $state([]) // gewählte Schlüssel
  let cover = $state(null) // neue Marke {token, width, height, size, type}
  let coverSource = $state('')
  let removeCover = $state(false)
  let coverFile = $state(false)
  let ratings = $state(false)
  let rename = $state(true)
  let error = $state('')
  let message = $state('')
  let busy = $state(false)
  let coverBusy = $state(false)
  let preview = $state(null)
  let picking = $state(false)
  let areas = $state([])
  let mb = $state(null) // {album, artist, results, loading}
  let dragging = $state(false)
  let fileInput = $state(null)
  let ctx = $state(null)
  let prefilled = $state(0)
  let shown = $state(null) // Maß des gezeigten Covers (auch eines Bilds im Ordner) {w, h}
  let baseline = '' // Stand nach dem Vorbelegen: nur eigene Änderungen fragen beim Schließen nach

  const snap = (s) => JSON.stringify([Object.values(s.album).map((f) => f.value), s.tracks.map((tr) => Object.values(tr.fields).map((f) => f.value))])

  onMount(load)

  async function load() {
    error = ''
    try {
      const [v, p] = await Promise.all([getTagView(areaId, folder, onlyPath, onlyPaths), getTagPrefs().catch(() => null)])
      if (p?.prefs) prefs = { ...defaultTagPrefs, ...p.prefs }
      view = v
      const s = editorState(v, { pad: prefs.padTrack })
      // Wie FerrumKix: was in den Dateien fehlt, ist beim Öffnen schon vorbelegt (Feld für Feld);
      // geschrieben wird es erst mit "Anwenden".
      prefilled = applySuggestions(s, padSuggest(v.suggest, s.tracks.length))
      applyFollowUps(s, prefs)
      ed = s
      baseline = snap(s)
      const keys = v.cleanupKeys || []
      cleanup = (prefs.removeOther ? keys : keys.filter((k) => k.default)).map((k) => k.key)
      rename = !!prefs.renameFiles
      preview = null
    } catch (err) {
      error = errorText(err)
    }
  }

  // Vorgeschlagene Nummern bekommen dieselben Nullen wie die übrigen.
  function padSuggest(sug, total) {
    if (!sug || !prefs.padTrack) return sug
    const tracks = {}
    for (const [k, v] of Object.entries(sug.tracks || {})) tracks[k] = v.track ? { ...v, track: formatTrackNo(v.track, total, true) } : v
    return { ...sug, tracks }
  }

  function suggest() {
    const n = applySuggestions(ed, padSuggest(view.suggest, ed.tracks.length))
    message = n ? t('tags.suggested', { n }) : t('tags.noSuggestions')
  }

  function toggleCleanup(key) {
    cleanup = cleanup.includes(key) ? cleanup.filter((k) => k !== key) : [...cleanup, key]
  }

  // Artist des Albums gilt für alle Titel; abhängige Felder ziehen sofort mit.
  function albumInput(f) {
    if (f === 'artist' && (!ed.album.artist.mixed || ed.album.artist.value !== '')) {
      for (const tr of ed.tracks) if (tr.editable) tr.fields.artist.value = ed.album.artist.value
    }
    if (f === 'artist' || f === 'date') applyFollowUps(ed, prefs)
  }

  // Genre: beim Tippen am Ende aus den Vorgaben ergänzen, der Rest steht markiert da.
  function genreInput(e) {
    const el = e.currentTarget
    if (e.inputType !== 'insertText' || el.selectionStart !== el.value.length) return
    const full = completeGenre(el.value, prefs.genres)
    if (!full) return
    const typed = el.value.length
    ed.album.genre.value = full
    el.value = full
    el.setSelectionRange(typed, full.length)
  }

  function padNumber(f) {
    if (!prefs.padTrack || !f.value.trim()) return
    const n = parseInt(f.value, 10)
    if (n > 0) f.value = formatTrackNo(n, ed.tracks.length, true)
  }

  function body() {
    const c = cover ? { token: cover.token } : removeCover ? { remove: true } : null
    return { ...tagRequest(view.area, view.dir, ed, { cleanup, cover: c, coverFile: !!cover && coverFile, ratings }), rename }
  }

  let dirty = $derived(ed ? tagDirty(ed, { cleanup, cover: cover || removeCover }) || ratings || rename : false)

  async function showPreview() {
    busy = true
    error = ''
    try {
      preview = (await previewTags(body())).files || []
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function apply() {
    busy = true
    error = ''
    try {
      const res = await applyTags(body())
      if (res.errors?.length) {
        error = res.errors.map((e) => `${e.path.split('/').pop()}: ${errorText({ code: e.error })}`).join('; ')
        ondone?.(res)
        await load()
        message = t('tags.applied', { n: res.written || 0 })
      } else {
        ondone?.(res)
        onclose()
      }
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function close() {
    if (ed && (snap(ed) !== baseline || cover || removeCover) && !(await askConfirm(t('tags.discard'), { danger: true }))) return
    onclose()
  }

  // --- Cover ---

  async function takeCover(promise, source = '') {
    error = ''
    coverBusy = true
    try {
      cover = await promise
      coverSource = source
      removeCover = false
      preview = null
    } catch (err) {
      error = t('tags.coverDropFailed') + ' ' + errorText(err)
    } finally {
      coverBusy = false
    }
  }

  function onfile(e) {
    const f = e.currentTarget.files?.[0]
    e.currentTarget.value = ''
    if (f) takeCover(uploadCover(f), f.name)
  }

  // Ein Bild vom Rechner, aus einem anderen Tab (Adresse holt der Server) oder als data:-Adresse.
  function takeSource(src) {
    if (!src) return false
    if (src.file) takeCover(uploadCover(src.file), src.file.name)
    else if (src.dataUrl) takeCover(uploadCover(dataUrlToBlob(src.dataUrl)), t('tags.coverPasted'))
    else if (src.url) takeCover(coverFromUrl(src.url), src.url.replace(/^https?:\/\//, '').split(/[/?#]/)[0])
    return true
  }

  function ondrop(e) {
    e.preventDefault()
    dragging = false
    const dt = e.dataTransfer
    if (!takeSource(imageSource(dt?.files, (type) => dt?.getData(type) || ''))) error = t('tags.coverDropFailed')
  }

  // Einfügen (Strg+V): ein Bild aus der Zwischenablage, auch eine kopierte Bildadresse. In
  // Textfeldern nur, wenn wirklich ein Bild darin liegt.
  function onpaste(e) {
    if (!view || picking || mb) return
    const cd = e.clipboardData
    const inField = /^(INPUT|TEXTAREA)$/.test(e.target?.tagName || '') || e.target?.isContentEditable
    const files = cd?.files
    const hasImage = [...(files || [])].some((f) => /^image\//.test(f.type))
    if (inField && !hasImage) return
    const src = imageSource(files, (type) => cd?.getData(type) || '')
    if (src) {
      e.preventDefault()
      takeSource(src)
    }
  }

  async function startPick() {
    if (!areas.length) areas = await get('/m/files/areas').catch(() => [])
    picking = true
  }

  function picked(a, p) {
    picking = false
    takeCover(coverFromFile(a, p), p.split('/').pop())
  }

  function openMB() {
    // Wie FerrumKix: gesucht wird nach dem Album Artist (bei Samplern führt MusicBrainz das Album
    // dort), sonst nach dem Artist.
    mb = { album: ed.album.album.value || '', artist: ed.album.albumArtist.value || ed.album.artist.value || ed.tracks[0]?.fields.artist.value || '', results: null, loading: false }
    if (mb.album.trim()) runMB()
  }

  async function runMB() {
    if (!mb.album.trim()) return
    mb.loading = true
    error = ''
    try {
      mb.results = (await searchMB(mb.album.trim(), mb.artist.trim())).releases || []
    } catch (err) {
      error = errorText(err)
    } finally {
      mb.loading = false
    }
  }

  async function chooseMB(id) {
    await takeCover(coverFromMB(id), 'MusicBrainz')
    if (cover) mb = null
  }

  function hideBroken(e) {
    e.currentTarget.closest('.mbitem')?.classList.add('nocover')
  }

  let saveHref = $derived(cover ? tagCoverUrl(cover.token) : view && !removeCover && (view.coverWidth || shown) ? coverOriginalUrl(view.area, view.dir) : '')

  // Cover speichern unter: das Bild, wie es vorliegt, als Download.
  function saveCover() {
    const link = document.createElement('a')
    link.href = saveHref
    link.download = ''
    document.body.appendChild(link)
    link.click()
    link.remove()
  }

  function coverMenu(e) {
    e?.preventDefault?.()
    ctx = {
      x: e ? e.clientX : null,
      y: e ? e.clientY : null,
      items: [
        { icon: 'upload', label: t('tags.coverUpload'), action: () => fileInput.click() },
        { icon: 'folder', label: t('tags.coverFromFiles'), action: startPick },
        { icon: 'search', label: t('tags.coverSearch'), action: openMB },
        { divider: true },
        ...(saveHref ? [{ icon: 'download', label: t('tags.coverSaveAs'), href: saveHref }] : []),
      ],
    }
  }

  // Bezeichnung eines Schlüssels in der Vorschau; fremde Tags heißen wie in der Datei.
  const known = { title: 'tags.titleField', artist: 'tags.artist', albumArtist: 'tags.albumArtist', album: 'tags.album', date: 'tags.date', genre: 'tags.genre', track: 'tags.track', disc: 'tags.disc', cover: 'tags.cover', rating: 'tags.rating', albumSort: 'tags.albumSort', file: 'tags.fileName' }
  function keyLabel(k) {
    return known[k] ? t(known[k]) : k
  }

  const numeric = ['discTotal', 'trackTotal']
  let currentSize = $derived(view && view.coverWidth ? `${view.coverWidth} x ${view.coverHeight} px, ${formatBytes(view.coverSize || 0)}` : shown ? `${shown.w} x ${shown.h} px` : '')
  // Wie FerrumKix: ein Bild unter der eingestellten Kantenlänge wird nicht vergrößert, das wird
  // vorher gesagt.
  let small = $derived(cover ? Math.max(cover.width, cover.height) < prefs.coverSize : view && view.coverWidth ? Math.max(view.coverWidth, view.coverHeight) < prefs.coverSize : shown ? Math.max(shown.w, shown.h) < prefs.coverSize : false)
</script>

<svelte:window {onpaste} />

<Dialog title={onlyPath ? t('tags.titleFile') : t('tags.title')} large onclose={close}>
  {#if !view}
    {#if error}<p class="error">{error}</p>{:else}<p class="dim">{t('music.loading')}</p>{/if}
  {:else}
    {#if !view.writable}<p class="error small">{t('tags.readOnly')}</p>{/if}
    <p class="dim small hint">{t('tags.selected', { n: view.tracks.length })}{prefilled ? ' ' + t('tags.prefilled', { n: prefilled }) : ''}</p>
    <div class="layout">
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <aside
        class="coverbox"
        class:dragging
        ondragover={(e) => (e.preventDefault(), (dragging = true))}
        ondragleave={(e) => !e.currentTarget.contains(e.relatedTarget) && (dragging = false)}
        {ondrop}
      >
        <div
          class="drop"
          role="button"
          tabindex="0"
          aria-label={t('tags.coverDrop')}
          onclick={() => fileInput.click()}
          oncontextmenu={coverMenu}
          onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && fileInput.click()}
        >
          {#if cover}
            <img src={tagCoverUrl(cover.token)} alt={t('tags.newCover')} />
          {:else if removeCover}
            <span class="dim">{t('tags.coverRemoved')}</span>
          {:else}
            <img src={coverOriginalUrl(view.area, view.dir)} alt={t('tags.currentCover')} onload={(e) => (shown = { w: e.currentTarget.naturalWidth, h: e.currentTarget.naturalHeight })} onerror={(e) => (e.currentTarget.style.visibility = 'hidden')} />
          {/if}
          <div class="overlay" aria-hidden="true"><Icon name="download" size={36} /><strong>{t('tags.dropHere')}</strong></div>
          {#if coverBusy}<div class="busy">{t('music.loading')}</div>{/if}
        </div>
        <p class="dim small">
          {#if cover}{t('tags.newCover')}{coverSource ? ' (' + coverSource + ')' : ''}: {cover.width} x {cover.height} px, {formatBytes(cover.size)}{:else if currentSize}{t('tags.currentCover')}: {currentSize}{:else}{t('tags.noCover')}{/if}
          {#if small}<span class="warn">{' '}{t('tags.coverSmall', { n: prefs.coverSize })}</span>{/if}
        </p>
        <p class="dim small">{t('tags.coverWritten', { n: prefs.coverSize, q: prefs.coverQuality })}</p>
        <input type="file" accept="image/*" hidden bind:this={fileInput} onchange={onfile} />
        <div class="cbtns">
          <button onclick={() => fileInput.click()}><Icon name="upload" size={14} /> {t('tags.coverUpload')}</button>
          <span class="dim small center">{t('tags.coverDropHint')}</span>
          <button onclick={startPick}><Icon name="folder" size={14} /> {t('tags.coverFromFiles')}</button>
          <button onclick={openMB}><Icon name="search" size={14} /> {t('tags.coverSearch')}</button>
          {#if saveHref}<button onclick={saveCover}><Icon name="download" size={14} /> {t('tags.coverSaveAs')}</button>{/if}
          {#if cover}
            <button onclick={() => (cover = null)}>{t('tags.coverUndo')}</button>
          {:else}
            <button class:on={removeCover} onclick={() => (removeCover = !removeCover)}><Icon name="trash" size={14} /> {t('tags.coverRemove')}</button>
          {/if}
        </div>
        {#if cover}
          <label class="check"><input type="checkbox" bind:checked={coverFile} /> {t('tags.coverFile', { name: 'cover.jpg' })}</label>
        {/if}
      </aside>

      <div class="main">
        {#if mb}
          <section class="mb card">
            <div class="mbform">
              <input bind:value={mb.album} placeholder={t('tags.album')} aria-label={t('tags.album')} onkeydown={(e) => e.key === 'Enter' && runMB()} />
              <input bind:value={mb.artist} placeholder={t('tags.albumArtist')} aria-label={t('tags.albumArtist')} onkeydown={(e) => e.key === 'Enter' && runMB()} />
              <button class="primary" disabled={mb.loading} onclick={runMB}>{t('tags.mbSearch')}</button>
              <button onclick={() => (mb = null)}>{t('tags.close')}</button>
            </div>
            <p class="dim small">{t('tags.mbHint')}</p>
            {#if mb.loading}<p class="dim">{t('music.loading')}</p>{/if}
            {#if mb.results}
              {#if !mb.results.length}<p class="dim">{t('tags.mbNone')}</p>{/if}
              <div class="mbgrid">
                {#each mb.results as r (r.id)}
                  <button class="mbitem" onclick={() => chooseMB(r.id)} title={t('tags.mbTake')}>
                    <img src={mbThumbUrl(r.id)} alt="" loading="lazy" onerror={hideBroken} />
                    <span class="nocovertext dim small">{t('tags.mbNoCover')}</span>
                    <strong class="small">{r.title}</strong>
                    <span class="dim small">{[r.artist, r.date, r.country, r.format, r.tracks ? t('music.tracksCount', { n: r.tracks }) : ''].filter(Boolean).join(' · ')}</span>
                  </button>
                {/each}
              </div>
            {/if}
          </section>
        {/if}

        <div class="fieldhead">
          <h3>{t('tags.albumSection')}</h3>
          <span class="grow"></span>
          <button onclick={suggest}><Icon name="wand" size={14} /> {t('tags.suggest')}</button>
          <button class="ib" title={t('tagprefs.title')} aria-label={t('tagprefs.title')} onclick={() => openTagPrefs('tags')}><Icon name="settings" size={16} /></button>
        </div>
        <datalist id="tag-genres">
          {#each prefs.genres as g (g)}<option value={g}></option>{/each}
        </datalist>
        <div class="albumfields">
          {#each albumTagFields as f (f)}
            <label class:num={numeric.includes(f)}>
              <span class="small dim">{t('tags.' + f)}{' '}{#if (f === 'albumArtist' && prefs.albumArtistFollows) || (f === 'albumSort' && prefs.albumSortFollows)}<span class="follow" title={t(f === 'albumArtist' ? 'tagprefs.albumArtistFollowsHint' : 'tagprefs.albumSortFollowsHint')}>{t(f === 'albumArtist' ? 'tags.followsArtist' : 'tags.followsYear')}</span>{/if}</span>
              {#if f === 'genre'}
                <input bind:value={ed.album.genre.value} placeholder={ed.album.genre.mixed ? t('tags.mixed') : ''} list="tag-genres" oninput={genreInput} autocomplete="off" />
              {:else}
                <input bind:value={ed.album[f].value} placeholder={ed.album[f].mixed ? t('tags.mixed') : ''} inputmode={numeric.includes(f) ? 'numeric' : undefined} oninput={() => albumInput(f)} />
              {/if}
            </label>
          {/each}
        </div>

        <h3>{t('tags.tracksSection')}</h3>
        <div class="tablewrap">
          <table class="tracks">
            <thead>
              <tr><th class="n">{t('tags.disc')}</th><th class="n">{t('tags.track')}</th><th>{t('tags.titleField')}</th><th>{t('tags.artist')}</th><th>{t('tags.file')}</th></tr>
            </thead>
            <tbody>
              {#each ed.tracks as tr (tr.path)}
                <tr class:disabled={!tr.editable}>
                  <td class="n"><input bind:value={tr.fields.disc.value} inputmode="numeric" disabled={!tr.editable} aria-label={t('tags.disc')} /></td>
                  <td class="n"><input bind:value={tr.fields.track.value} inputmode="numeric" disabled={!tr.editable} aria-label={t('tags.track')} onblur={() => padNumber(tr.fields.track)} /></td>
                  <td><input bind:value={tr.fields.title.value} disabled={!tr.editable} aria-label={t('tags.titleField')} /></td>
                  <td><input bind:value={tr.fields.artist.value} disabled={!tr.editable} aria-label={t('tags.artist')} /></td>
                  <td class="fname dim small" title={tr.path}>{tr.name}{#if !tr.editable}{' '}({t('tags.notEditable')}){/if}{#if tr.lost.length}<span class="lost" title={tr.lost.join(', ')}>{' '}{t('tags.lostCount', { n: tr.lost.length })}</span>{/if}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>

        <label class="check"><input type="checkbox" bind:checked={rename} /> {t('tags.renameFiles')} <code class="small">{prefs.namePattern}</code></label>

        {#if ed.tracks.some((tr) => tr.lost.length)}<p class="lostnote small">{t('tags.lostHint')}</p>{/if}
        {#if view.cleanupKeys.length}
          <h3>{t('tags.cleanupSection')}</h3>
          <p class="dim small">{prefs.removeOther ? t('tags.cleanupAllHint') : t('tags.cleanupHint')}</p>
          <div class="cleanup">
            {#each view.cleanupKeys as k (k.key)}
              <label class="check"><input type="checkbox" checked={cleanup.includes(k.key)} onchange={() => toggleCleanup(k.key)} /> {k.key} <span class="dim small">({k.count})</span></label>
            {/each}
          </div>
        {/if}

        {#if view.ratingsSupported}
          <label class="check ratings"><input type="checkbox" bind:checked={ratings} /> {t('tags.ratings')}</label>
          <p class="dim small">{t('tags.ratingsHint')}</p>
        {/if}

        {#if preview}
          <h3>{t('tags.preview')}</h3>
          <div class="preview">
            {#each preview as pf (pf.path)}
              <div class="pfile">
                <strong class="small">{pf.name}</strong>
                {#if pf.error}
                  <span class="error small">{errorText({ code: pf.error })}</span>
                {:else if !pf.changes.length}
                  <span class="dim small">{t('tags.noChanges')}</span>
                {:else}
                  <ul>
                    {#each pf.changes as c, i (i)}
                      <li class="small"><span class="key">{keyLabel(c.key)}</span>: <span class="old">{c.key === 'cover' && c.old === 'yes' ? t('tags.present') : c.old || t('tags.empty')}</span> <span class="dim">{t('tags.becomes')}</span> <span class="new">{c.new || (c.lost ? t('tags.lostByFormat') : t('tags.removed'))}</span></li>
                    {/each}
                  </ul>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </div>
    {#if message}<p class="dim">{message}</p>{/if}
    {#if error}<p class="error">{error}</p>{/if}
    <div class="btns">
      <span class="dim small grow">{t('tags.trashHint')}</span>
      <button onclick={close}>{t('tags.cancel')}</button>
      <button disabled={busy || !dirty} onclick={showPreview}>{t('tags.preview')}</button>
      <button class="primary" disabled={busy || !dirty || !view.writable} onclick={apply}>{busy ? t('tags.working') : t('tags.apply')}</button>
    </div>
  {/if}
</Dialog>

{#if ctx}
  <ContextMenu x={ctx.x} y={ctx.y} items={ctx.items} onclose={() => (ctx = null)} />
{/if}

{#if picking}
  <MoveDialog
    {areas}
    startArea={areaId}
    startPath={folder}
    title={t('tags.coverFromFiles')}
    pick={(n) => /\.(jpe?g|png|webp|gif|bmp)$/i.test(n)}
    onpick={picked}
    onclose={() => (picking = false)}
  />
{/if}

<style>
  .layout {
    display: grid;
    grid-template-columns: 240px minmax(0, 1fr);
    gap: 18px;
  }

  @media (max-width: 760px) {
    .layout {
      grid-template-columns: 1fr;
    }
  }

  .coverbox {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .drop {
    display: grid;
    place-items: center;
    aspect-ratio: 1;
    overflow: hidden;
    border: 2px dashed var(--border);
    border-radius: 8px;
    background: var(--surface-2);
    cursor: pointer;
  }

  .coverbox.dragging .drop,
  .coverbox:hover .drop {
    border-color: var(--accent);
  }

  .coverbox.dragging .drop {
    border-width: 3px;
  }

  .drop {
    position: relative;
  }

  /* Einladung zum Ablegen liegt nur während des Ziehens über dem Bild (wie in FerrumKix). */
  .overlay {
    position: absolute;
    inset: 0;
    display: none;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    background: color-mix(in srgb, var(--surface) 90%, transparent);
    color: var(--accent);
    pointer-events: none;
  }

  .coverbox.dragging .overlay {
    display: flex;
  }

  .busy {
    position: absolute;
    inset: auto 0 0 0;
    padding: 4px;
    background: color-mix(in srgb, var(--surface) 85%, transparent);
    text-align: center;
    font-size: 0.8rem;
  }

  .coverbox.dragging .cbtns .center,
  .coverbox:hover .cbtns .center {
    color: var(--accent);
  }

  .center {
    text-align: center;
  }

  .warn {
    color: var(--danger);
  }

  .follow {
    color: var(--accent);
    font-size: 0.75rem;
  }

  .hint {
    margin: 0 0 8px;
  }

  .ib {
    padding: 4px 6px;
  }

  .drop img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .cbtns {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .cbtns button {
    justify-content: flex-start;
  }

  button.on {
    border-color: var(--danger);
    color: var(--danger);
  }

  .main {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }

  h3 {
    margin: 10px 0 2px;
    font-size: 0.95rem;
  }

  .fieldhead {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .albumfields {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: 8px;
  }

  .albumfields label {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .albumfields input {
    width: 100%;
  }

  .tablewrap {
    max-height: 340px;
    overflow: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  th {
    position: sticky;
    top: 0;
    background: var(--surface);
    color: var(--text-dim);
    font-size: 0.8rem;
    font-weight: 600;
    text-align: left;
  }

  th,
  td {
    padding: 3px 4px;
  }

  td input {
    width: 100%;
  }

  .n {
    width: 64px;
  }

  .fname {
    max-width: 220px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  tr.disabled {
    opacity: 0.6;
  }

  .lost,
  .lostnote {
    color: var(--danger);
  }

  .cleanup {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 16px;
  }

  .check {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .mb {
    padding: 10px;
  }

  .mbform {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .mbform input {
    flex: 1;
    min-width: 140px;
  }

  .mbgrid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
    gap: 8px;
    max-height: 340px;
    margin-top: 8px;
    overflow: auto;
  }

  .mbitem {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    gap: 2px;
    padding: 6px;
    text-align: left;
  }

  .mbitem img {
    width: 100%;
    aspect-ratio: 1;
    object-fit: cover;
    border-radius: 4px;
    background: var(--surface-2);
  }

  .nocovertext {
    display: none;
  }

  :global(.mbitem.nocover) img {
    display: none;
  }

  :global(.mbitem.nocover) .nocovertext {
    display: grid;
    place-items: center;
    aspect-ratio: 1;
    border-radius: 4px;
    background: var(--surface-2);
  }

  .preview {
    display: flex;
    flex-direction: column;
    gap: 6px;
    max-height: 260px;
    overflow: auto;
  }

  .preview ul {
    margin: 2px 0;
    padding-left: 18px;
  }

  .old {
    text-decoration: line-through;
    opacity: 0.7;
  }

  .new {
    color: var(--accent);
  }

  .btns {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-top: 12px;
  }

  .grow {
    flex: 1;
    min-width: 0;
  }
</style>
