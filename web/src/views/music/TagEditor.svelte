<script>
  // Tags eines Albums (Ordner) oder einer Datei bearbeiten: links das Cover (Datei, Ablage,
  // MusicBrainz, Ziehen), rechts Albumfelder und Titeltabelle, darunter Aufräumen und
  // Bewertungen. Geschrieben wird erst mit "Anwenden"; die Vorschau zeigt je Datei, was sich
  // ändert. Alte Fassungen legt der Server in den Papierkorb.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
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
    coverUrl,
    editorState,
    applySuggestions,
    tagRequest,
    tagDirty,
    albumTagFields,
  } from '../../lib/music.js'

  let { area, dir = '', path = '', onclose, ondone } = $props()

  const areaId = untrack(() => area)
  const folder = untrack(() => dir)
  const onlyPath = untrack(() => path)

  let view = $state(null)
  let ed = $state(null)
  let cleanup = $state([]) // gewählte Schlüssel
  let cover = $state(null) // neue Marke {token, width, height, size, type}
  let removeCover = $state(false)
  let coverFile = $state(false)
  let ratings = $state(false)
  let error = $state('')
  let message = $state('')
  let busy = $state(false)
  let preview = $state(null)
  let picking = $state(false)
  let areas = $state([])
  let mb = $state(null) // {album, artist, results, loading}
  let dragging = $state(false)
  let fileInput = $state(null)

  onMount(load)

  async function load() {
    error = ''
    try {
      const v = await getTagView(areaId, folder, onlyPath)
      view = v
      ed = editorState(v)
      cleanup = (v.cleanupKeys || []).filter((k) => k.default).map((k) => k.key)
      preview = null
    } catch (err) {
      error = errorText(err)
    }
  }

  function suggest() {
    const n = applySuggestions(ed, view.suggest)
    message = n ? t('tags.suggested', { n }) : t('tags.noSuggestions')
  }

  function toggleCleanup(key) {
    cleanup = cleanup.includes(key) ? cleanup.filter((k) => k !== key) : [...cleanup, key]
  }

  function body() {
    const c = cover ? { token: cover.token } : removeCover ? { remove: true } : null
    return tagRequest(view.area, view.dir, ed, { cleanup, cover: c, coverFile: !!cover && coverFile, ratings })
  }

  let dirty = $derived(ed ? tagDirty(ed, { cleanup, cover: cover || removeCover }) || ratings : false)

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
    if (dirty && !(await askConfirm(t('tags.discard'), { danger: true }))) return
    onclose()
  }

  // --- Cover ---

  async function takeCover(promise) {
    error = ''
    try {
      cover = await promise
      removeCover = false
      preview = null
    } catch (err) {
      error = errorText(err)
    }
  }

  function onfile(e) {
    const f = e.currentTarget.files?.[0]
    e.currentTarget.value = ''
    if (f) takeCover(uploadCover(f))
  }

  function ondrop(e) {
    e.preventDefault()
    dragging = false
    const f = [...(e.dataTransfer?.files || [])].find((x) => x.type.startsWith('image/'))
    if (f) takeCover(uploadCover(f))
  }

  async function startPick() {
    if (!areas.length) areas = await get('/m/files/areas').catch(() => [])
    picking = true
  }

  function picked(a, p) {
    picking = false
    takeCover(coverFromFile(a, p))
  }

  function openMB() {
    mb = { album: ed.album.album.value || '', artist: ed.album.albumArtist.value || ed.tracks[0]?.fields.artist.value || '', results: null, loading: false }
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
    await takeCover(coverFromMB(id))
    if (cover) mb = null
  }

  function hideBroken(e) {
    e.currentTarget.closest('.mbitem')?.classList.add('nocover')
  }

  // Bezeichnung eines Schlüssels in der Vorschau; fremde Tags heißen wie in der Datei.
  const known = { title: 'tags.titleField', artist: 'tags.artist', albumArtist: 'tags.albumArtist', album: 'tags.album', date: 'tags.date', genre: 'tags.genre', track: 'tags.track', disc: 'tags.disc', cover: 'tags.cover', rating: 'tags.rating' }
  function keyLabel(k) {
    return known[k] ? t(known[k]) : k
  }

  let currentSize = $derived(view && view.coverWidth ? `${view.coverWidth} x ${view.coverHeight} px, ${formatBytes(view.coverSize || 0)}` : '')
</script>

<Dialog title={onlyPath ? t('tags.titleFile') : t('tags.title')} large onclose={close}>
  {#if !view}
    {#if error}<p class="error">{error}</p>{:else}<p class="dim">{t('music.loading')}</p>{/if}
  {:else}
    {#if !view.writable}<p class="error small">{t('tags.readOnly')}</p>{/if}
    <div class="layout">
      <aside class="coverbox">
        <div
          class="drop"
          class:dragging
          role="button"
          tabindex="0"
          aria-label={t('tags.coverDrop')}
          ondragover={(e) => (e.preventDefault(), (dragging = true))}
          ondragleave={() => (dragging = false)}
          {ondrop}
          onclick={() => fileInput.click()}
          onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && fileInput.click()}
        >
          {#if cover}
            <img src={tagCoverUrl(cover.token)} alt={t('tags.newCover')} />
          {:else if removeCover}
            <span class="dim">{t('tags.coverRemoved')}</span>
          {:else}
            <img src={coverUrl(view.area, view.dir, 512)} alt={t('tags.currentCover')} onerror={(e) => (e.currentTarget.style.visibility = 'hidden')} />
          {/if}
        </div>
        <p class="dim small">
          {#if cover}{t('tags.newCover')}: {cover.width} x {cover.height} px, {formatBytes(cover.size)}{:else if currentSize}{t('tags.currentCover')}: {currentSize}{:else}{t('tags.coverDrop')}{/if}
        </p>
        <input type="file" accept="image/*" hidden bind:this={fileInput} onchange={onfile} />
        <div class="cbtns">
          <button onclick={() => fileInput.click()}><Icon name="upload" size={14} /> {t('tags.coverUpload')}</button>
          <button onclick={startPick}><Icon name="folder" size={14} /> {t('tags.coverFromFiles')}</button>
          <button onclick={openMB}><Icon name="search" size={14} /> {t('tags.coverSearch')}</button>
          {#if cover}
            <button onclick={() => (cover = null)}>{t('tags.coverUndo')}</button>
          {:else}
            <button class:on={removeCover} onclick={() => (removeCover = !removeCover)}><Icon name="trash" size={14} /> {t('tags.coverRemove')}</button>
          {/if}
        </div>
        {#if cover}
          <label class="check"><input type="checkbox" bind:checked={coverFile} /> {t('tags.coverFile', { name: cover.type === 'image/png' ? 'cover.png' : 'cover.jpg' })}</label>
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
          <button onclick={suggest}><Icon name="wand" size={14} /> {t('tags.suggest')}</button>
        </div>
        <div class="albumfields">
          {#each albumTagFields as f (f)}
            <label class:num={['disc', 'discTotal', 'trackTotal'].includes(f)}>
              <span class="small dim">{t('tags.' + f)}</span>
              <input bind:value={ed.album[f].value} placeholder={ed.album[f].mixed ? t('tags.mixed') : ''} inputmode={['disc', 'discTotal', 'trackTotal'].includes(f) ? 'numeric' : undefined} />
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
                  <td class="n"><input bind:value={tr.fields.track.value} inputmode="numeric" disabled={!tr.editable} aria-label={t('tags.track')} /></td>
                  <td><input bind:value={tr.fields.title.value} disabled={!tr.editable} aria-label={t('tags.titleField')} /></td>
                  <td><input bind:value={tr.fields.artist.value} disabled={!tr.editable} aria-label={t('tags.artist')} /></td>
                  <td class="fname dim small" title={tr.path}>{tr.name}{#if !tr.editable}{' '}({t('tags.notEditable')}){/if}{#if tr.lost.length}<span class="lost" title={tr.lost.join(', ')}>{' '}{t('tags.lostCount', { n: tr.lost.length })}</span>{/if}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>

        {#if ed.tracks.some((tr) => tr.lost.length)}<p class="lostnote small">{t('tags.lostHint')}</p>{/if}
        {#if view.cleanupKeys.length}
          <h3>{t('tags.cleanupSection')}</h3>
          <p class="dim small">{t('tags.cleanupHint')}</p>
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

  .drop.dragging {
    border-color: var(--accent);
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
