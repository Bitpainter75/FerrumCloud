<script>
  // Audio konvertieren wie in FerrumKix (ConverterPanel): oben Zurück, Titel und Zahl der Titel,
  // darunter die Liste nach Ordner gruppiert (Haken, Nummer in der Gruppe und Titel, darunter die
  // Angaben zur Datei, rechts der Stand), darunter der Block mit Zielformat, MP3-Qualität (CBR
  // oder VBR und Bitrate), Ausgabe und Modus samt "Konvertierung starten"; die Statuszeile
  // erscheint erst, wenn es etwas zu melden gibt. Während eines Laufs verschwindet der Block,
  // Zurück wird zu Abbrechen. Vorgaben aus den Tag-Einstellungen (Audio-Konverter).
  // Der Lauf geschieht auf dem Server und geht weiter, wenn die Seite verlassen wird (Hinweis am
  // Ende); job öffnet einen laufenden oder fertigen Auftrag wieder. Fertige Dateien kommen wie in
  // FerrumKix gleich in die Warteschlange, wenn der Lauf auf dieser Seite endet.
  import { onMount, onDestroy, untrack, tick } from 'svelte'
  import Icon from '../Icon.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { langState as lang } from '../../lib/lang.svelte.js'
  import { getAlbumAt, getTrack, startConversion, getConversion, cancelConversion, trackFromFile, jobOutputs, storageTracks } from '../../lib/music.js'
  import { enqueue } from '../../lib/player.svelte.js'
  import {
    getTagPrefs,
    defaultTagPrefs,
    convBitrates,
    convFormats,
    convModes,
    convertGroups,
    formatText,
    displayTitle,
    sameFormatInSourceFolder,
    convertCheck,
    convStatus,
    fileNameOf,
  } from '../../lib/musickix.js'
  import { openTagPrefs } from '../../lib/musicactions.svelte.js'

  let { items = null, area = 0, dir = '', file = '', jobId = 0, onback } = $props()

  let rows = $state([]) // {track, on}
  let format = $state('mp3')
  let bitrate = $state(192)
  let vbr = $state(false)
  let mode = $state('single')
  let target = $state(null) // {area, dir, label}
  let areas = $state([])
  let picking = $state(false)
  let status = $state('')
  let job = $state(null)
  let loaded = $state(false)
  let watchOwn = false // der Lauf wurde hier gestartet: am Ende in die Warteschlange
  let timer = null
  let listEl = $state(null)

  onMount(async () => {
    try {
      const p = await getTagPrefs().catch(() => null)
      const prefs = { ...defaultTagPrefs, ...(p?.prefs || {}) }
      format = prefs.convFormat
      bitrate = prefs.convBitrate
      vbr = prefs.convVbr
      mode = prefs.convMode
      areas = await get('/m/files/areas').catch(() => [])
      const id = untrack(() => jobId)
      if (id) {
        await attach(id)
      } else {
        let list = untrack(() => items)
        const a = untrack(() => area)
        // Ohne Auswahl und ohne Ort (etwa nach einem Neuladen) gibt es nichts zu laden.
        if (!list && a && untrack(() => file)) list = [await getTrack(a, untrack(() => file)).catch(() => trackFromFile(a, untrack(() => file)))]
        else if (!list && a) list = (await getAlbumAt(a, untrack(() => dir))).tracks || []
        // Nur Titel der Ablage; Lyrion-Titel und leere Einträge fallen weg.
        rows = storageTracks(list).map((x) => ({ track: x, on: true }))
        // Bei Dateien liegt der Ordner der Dateien als Ziel nahe.
        const firstTrack = rows[0]?.track
        if (firstTrack) setTarget(firstTrack.area, firstTrack.path.split('/').slice(0, -1).join('/'))
      }
    } catch (err) {
      status = errorText(err)
    } finally {
      loaded = true
    }
  })

  onDestroy(() => clearTimeout(timer))

  function setTarget(a, d) {
    const here = areas.find((x) => x.id === a)
    target = { area: a, dir: d || '', label: (here?.name || '') + (d ? ' / ' + d : '') }
  }

  // Einen Auftrag wieder anzeigen (aus dem Hinweis oder nach einem Neuladen der Seite).
  async function attach(id) {
    const j = await getConversion(id)
    job = j
    format = j.format
    bitrate = j.bitrate
    vbr = j.vbr
    mode = j.mode
    setTarget(j.area, j.dir)
    rows = j.items.map((it) => ({ track: trackFromFile(it.area, it.path), on: true }))
    if (running) poll()
    else status = finalStatus(j)
  }

  let groups = $derived(convertGroups(rows.map((r) => r.track)))
  let rowOf = $derived(new Map(rows.map((r) => [r.track.area + ':' + r.track.path, r])))
  let checked = $derived(rows.filter((r) => r.on))
  let running = $derived(!!job && !job.finished)
  let itemOf = $derived(new Map((job?.items || []).map((it) => [it.area + ':' + it.path, it])))

  // Stand einer Zeile: aus dem Auftrag, sonst "Wartet" (ohne Haken leer).
  function rowStatus(r) {
    const it = itemOf.get(r.track.area + ':' + r.track.path)
    if (job && it) return convStatus(it, job.mode)
    return r.on && !job ? t('conv.waiting') : ''
  }

  // Statuszeile während des Laufs wie in FerrumKix.
  function progressText(j) {
    const list = j.items
    if (j.mode === 'all') return t('conv.mergingAll')
    if (j.mode === 'folder') {
      const dirs = [...new Set(list.map((it) => it.area + ':' + it.path.split('/').slice(0, -1).join('/')))]
      const cur = list.find((it) => it.status === 'running')
      if (!cur) return ''
      const i = dirs.indexOf(cur.area + ':' + cur.path.split('/').slice(0, -1).join('/'))
      return t('conv.folderOf', { i: i + 1, n: dirs.length })
    }
    const i = list.findIndex((it) => it.status === 'running')
    if (i < 0) return ''
    const tr = rowOf.get(list[i].area + ':' + list[i].path)?.track
    const title = (tr?.title || '').trim() || fileNameOf(list[i].path).replace(/\.[^.]+$/, '')
    return t('conv.trackOf', { i: i + 1, n: list.length, title })
  }

  function finalStatus(j) {
    if (j.status === 'canceled') return t('conv.canceledAll')
    if (j.status === 'failed') return [errorText({ code: j.error }), j.detail].filter(Boolean).join(': ')
    return t('conv.finished')
  }

  async function poll() {
    clearTimeout(timer)
    try {
      job = await getConversion(job.id)
    } catch (err) {
      status = errorText(err)
      return
    }
    if (!job.finished) {
      status = progressText(job) || status
      await tick()
      listEl?.querySelector('.trow.playing')?.scrollIntoView({ block: 'nearest' })
      timer = setTimeout(poll, 1000)
      return
    }
    status = finalStatus(job)
    if (watchOwn) {
      // Was fertig ist, kommt gleich in die Warteschlange, auch nach Abbruch oder Fehler.
      const out = jobOutputs(job)
      if (out.length) enqueue(out.map((p) => trackFromFile(job.area, p)))
      watchOwn = false
    }
  }

  async function start() {
    if (!checked.length) return (status = t('conv.noneChecked'))
    if (!target) return (status = t('conv.noTarget'))
    const chosen = checked.map((r) => r.track)
    if (sameFormatInSourceFolder(chosen, target.area, target.dir, format)) return (status = t('error.same_format_same_folder'))
    const body = {
      items: chosen.map((x) => ({ area: x.area, path: x.path })),
      format,
      bitrate,
      vbr,
      mode,
      area: target.area,
      dir: target.dir,
    }
    try {
      job = null
      const check = await convertCheck(body)
      const existing = check.existing || []
      if (existing.length) {
        const ok = await askConfirm(t('conv.existMsg', { n: existing.length }), {
          title: t('conv.existTitle'),
          details: existing.slice(0, 8).map(fileNameOf).join('\n'),
          okLabel: t('conv.overwriteAll'),
          cancelLabel: t('files.cancel'),
        })
        if (!ok) return
        body.overwrite = true
      }
      job = await startConversion(body)
      watchOwn = true
      status = ''
      poll()
    } catch (err) {
      status = errorText(err)
    }
  }

  async function cancel() {
    if (!job) return
    status = t('conv.canceling')
    await cancelConversion(job.id).catch(() => {})
    poll()
  }

  function back() {
    if (running) cancel()
    else onback?.()
  }

  let countText = $derived(checked.length === rows.length ? t('conv.count', { n: rows.length }) : t('conv.countOf', { n: checked.length, total: rows.length }))
</script>

<div class="conv">
  <div class="head">
    {#if running}
      <button onclick={cancel}>{t('files.cancel')}</button>
    {:else}
      <button class="ib" title={t('tags.back')} aria-label={t('tags.back')} onclick={back}><Icon name="chevron-left" size={18} /></button>
    {/if}
    <h2 class="grow">{t('conv.title')}</h2>
    <span class="secondary">{countText}</span>
    <button class="ib" title={t('tagprefs.title')} aria-label={t('tagprefs.title')} onclick={() => openTagPrefs()}><Icon name="settings" size={18} /></button>
  </div>

  <div class="list" bind:this={listEl}>
    {#if !loaded}<p class="dim pad">{t('music.loading')}</p>{:else if !rows.length && !job}<p class="dim pad">{t('conv.nothing')}</p>{/if}
    {#each groups as g (g.key)}
      <div class="grow-row">
        <span class="gt">{g.title}</span>
        <span>{t('conv.count', { n: g.items.length })}</span>
      </div>
      {#each g.items as tr, i (tr.area + ':' + tr.path)}
        {@const r = rowOf.get(tr.area + ':' + tr.path)}
        {@const it = itemOf.get(tr.area + ':' + tr.path)}
        <div class="trow" class:playing={it?.status === 'running'}>
          <input type="checkbox" bind:checked={r.on} disabled={running} title={t('conv.include')} aria-label={t('conv.include')} />
          <div class="tt">
            <div class="name">{i + 1}. {displayTitle(tr)}</div>
            <div class="muted">{formatText(tr, lang.current)}</div>
          </div>
          <span class="secondary">{rowStatus(r)}</span>
        </div>
      {/each}
    {/each}
  </div>

  {#if !running}
    <div class="settings card">
      <div class="line">
        <span class="sh">{t('conv.format')}</span>
        <div class="opts" role="radiogroup" aria-label={t('conv.format')}>
          {#each convFormats as f (f)}
            <label><input type="radio" name="conv-format" value={f} bind:group={format} disabled={running} /> {t('conv.fmt.' + f)}</label>
          {/each}
        </div>
      </div>
      <div class="line">
        <span class="sh">{t('conv.mp3Quality')}</span>
        <div class="opts">
          <label><input type="radio" name="conv-vbr" value={false} bind:group={vbr} disabled={running} /> CBR</label>
          <label><input type="radio" name="conv-vbr" value={true} bind:group={vbr} disabled={running} /> VBR</label>
        </div>
        <div class="opts rates">
          {#each convBitrates as b (b)}
            <label><input type="radio" name="conv-rate" value={b} bind:group={bitrate} disabled={running} /> {b}</label>
          {/each}
        </div>
      </div>
      <div class="line grid3">
        <span class="sh">{t('conv.output')}</span>
        <input readonly value={target ? target.label || '/' : ''} placeholder={t('conv.pickTarget')} aria-label={t('conv.output')} />
        <button disabled={!areas.length || running} onclick={() => (picking = true)} title={t('conv.targetTitle')}>...</button>
      </div>
      <div class="line grid3">
        <span></span>
        <select bind:value={mode} disabled={running} aria-label={t('conv.mode')}>
          {#each convModes as m (m)}<option value={m}>{t('conv.mode.' + m)}</option>{/each}
        </select>
        <button class="primary" disabled={!checked.length || running} onclick={start}>{t('conv.start')}</button>
      </div>
    </div>
  {/if}

  {#if status || running}
    <div class="statusbar">
      <span class="grow">{status}</span>
      {#if running}<span class="bar" aria-hidden="true"><span></span></span>{/if}
    </div>
  {/if}
</div>

{#if picking}
  <MoveDialog
    {areas}
    startArea={target?.area}
    startPath={target?.dir || ''}
    title={t('conv.targetTitle')}
    confirmLabel={t('conv.here')}
    onconfirm={(a, d) => {
      picking = false
      setTarget(a, d)
    }}
    onclose={() => (picking = false)}
  />
{/if}

<style>
  .conv {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .head {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .head h2 {
    margin: 0;
    font-size: 1.25rem;
  }

  .grow {
    flex: 1;
    min-width: 0;
  }

  .secondary {
    color: var(--text-dim);
  }

  .muted {
    color: var(--text-dim);
    font-size: 0.85rem;
  }

  .pad {
    padding: 12px;
  }

  .list {
    max-height: calc(100dvh - 420px);
    min-height: 160px;
    overflow: auto;
    border: 1px solid var(--border);
    border-radius: 7px;
  }

  .grow-row {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding: 7px 16px 7px 12px;
    background: var(--surface-2);
    font-weight: 600;
  }

  .gt {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .trow {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: center;
    gap: 10px;
    padding: 5px 16px 5px 12px;
  }

  .trow.playing {
    background: color-mix(in srgb, var(--accent) 18%, transparent);
  }

  .trow.playing .name {
    color: var(--accent);
  }

  .tt .name,
  .tt .muted {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .settings {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 12px;
  }

  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
  }

  .sh {
    width: 108px;
    color: var(--text-dim);
    font-size: 0.8rem;
    font-weight: 600;
    text-transform: uppercase;
  }

  .opts {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .opts label {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .rates {
    margin-left: 14px;
    gap: 8px;
  }

  .grid3 {
    display: grid;
    grid-template-columns: 108px minmax(0, 1fr) auto;
    gap: 8px;
  }

  .grid3 select {
    justify-self: start;
    min-width: 260px;
    max-width: 100%;
  }

  @media (max-width: 600px) {
    .grid3 {
      grid-template-columns: minmax(0, 1fr) auto;
    }

    .grid3 > span {
      grid-column: 1 / -1;
    }

    .grid3 > span:empty {
      display: none;
    }

    .grid3 select {
      min-width: 0;
      width: 100%;
    }

    .list {
      max-height: none;
    }
  }

  .statusbar {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 7px 18px;
    border-radius: 7px;
    background: var(--surface-2);
    color: var(--text-dim);
  }

  .bar {
    position: relative;
    width: 130px;
    height: 5px;
    overflow: hidden;
    border-radius: 3px;
    background: var(--border);
  }

  .bar span {
    position: absolute;
    inset: 0 auto 0 0;
    width: 40%;
    border-radius: 3px;
    background: var(--accent);
    animation: slide 1.2s ease-in-out infinite;
  }

  @keyframes slide {
    from {
      left: -40%;
    }
    to {
      left: 100%;
    }
  }
</style>
