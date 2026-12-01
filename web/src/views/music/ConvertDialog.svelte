<script>
  // Umwandeln wie in FerrumKix: Liste der Titel nach Ordner gruppiert mit Häkchen (ohne Haken
  // bleibt ein Titel außen vor), Zielformat (MP3, FLAC, Ogg Vorbis, Opus), MP3 mit CBR oder VBR und
  // Bitrate, Zielordner in der Ablage, Modus (ein Ergebnis je Titel, Gesamtauswahl zusammenführen,
  // je Ordner zusammenführen), Dateiname nach Muster. Vorgaben aus den Einstellungen des Kontos.
  // Vor dem Start fragt der Dialog einmal, ob vorhandene Dateien überschrieben werden sollen
  // (die alten kommen in den Papierkorb), sonst entsteht wie bisher "Name (2)". Der Auftrag läuft
  // auf dem Server; Fortschritt und Abbruch zeigt die Liste "Umwandlungen".
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { startConversion, folderTracks, convertExt } from '../../lib/music.js'
  import { getTagPrefs, defaultTagPrefs, convBitrates, convQuality, convFileExample, validKixPattern, convertGroups, convertCheck } from '../../lib/musickix.js'
  import { openTagPrefs } from '../../lib/musicactions.svelte.js'

  // items: Titel [{area, path, name, title, artist, ...}]; ohne items die Musik im Ordner area/dir.
  let { items = null, area, dir = '', onclose, onstarted } = $props()

  let tracks = $state((untrack(() => items) || []).map((x) => ({ ...x, on: true })))
  let format = $state(defaultTagPrefs.convFormat)
  let bitrate = $state(defaultTagPrefs.convBitrate)
  let vbr = $state(defaultTagPrefs.convVbr)
  let mode = $state(defaultTagPrefs.convMode)
  let pattern = $state(defaultTagPrefs.convPattern)
  let pad = $state(defaultTagPrefs.convPadTrack)
  let target = $state(null) // {area, dir, label}
  let areas = $state([])
  let picking = $state(false)
  let error = $state('')
  let busy = $state(false)

  onMount(async () => {
    try {
      const p = await getTagPrefs().catch(() => null)
      if (p?.prefs) {
        format = p.prefs.convFormat
        bitrate = p.prefs.convBitrate
        vbr = p.prefs.convVbr
        mode = p.prefs.convMode
        pattern = p.prefs.convPattern
        pad = p.prefs.convPadTrack
      }
      areas = await get('/m/files/areas').catch(() => [])
      const a = untrack(() => area)
      const d = untrack(() => dir)
      const here = areas.find((x) => x.id === a)
      // Wie FerrumKix: der Ordner der Dateien liegt als Ziel nahe.
      target = { area: a, dir: d, label: (here?.name || '') + (d ? ' / ' + d : '') }
      if (!tracks.length) tracks = (await folderTracks(a, d)).map((x) => ({ ...x, on: true }))
    } catch (err) {
      error = errorText(err)
    }
  })

  let chosen = $derived(tracks.filter((x) => x.on))
  let groups = $derived(convertGroups(tracks))
  let ext = $derived(convertExt[format] || '')
  let sample = $derived(chosen[0] || tracks[0] || {})
  let example = $derived(
    validKixPattern(pattern)
      ? mode === 'single'
        ? convFileExample(pattern, { ...sample, track: sample.track || 1 }, ext, { total: groups.find((g) => g.items.includes(sample))?.items.length || 0, pad })
        : (sample.album || (sample.path || '').split('/').slice(-2, -1)[0] || 'Merged') + ext
      : '',
  )

  // Wie FerrumKix: dasselbe Format in den Ordner der Quelle träfe die Quelle (der Server lehnt es
  // ebenso ab); Zusammenführen ergibt eine neue Datei.
  let sameFolder = $derived(
    !!target && mode === 'single' && chosen.some((x) => x.area === target.area && x.path.split('/').slice(0, -1).join('/') === (target.dir || '') && x.path.toLowerCase().endsWith(ext)),
  )

  function pickTarget(a, d) {
    picking = false
    const here = areas.find((x) => x.id === a)
    target = { area: a, dir: d, label: (here?.name || '') + (d ? ' / ' + d : '') }
  }

  function toggleGroup(g) {
    const on = !g.items.every((x) => x.on)
    for (const x of g.items) x.on = on
  }

  async function start() {
    busy = true
    error = ''
    try {
      const body = {
        items: chosen.map((x) => ({ area: x.area, path: x.path })),
        format,
        quality: convQuality(format, bitrate, vbr),
        area: target.area,
        dir: target.dir,
        pattern: pattern.trim(),
        mode,
        padTrack: pad,
      }
      const check = await convertCheck(body)
      if (check.existing?.length) {
        const list = check.existing.slice(0, 8).map((p) => p.split('/').pop()).join(', ')
        if (!(await askConfirm(t('convert.overwriteAsk', { n: check.existing.length, list }), { okLabel: t('convert.overwriteAll'), danger: true }))) return
        body.overwrite = true
      }
      await startConversion(body)
      onstarted?.()
      onclose()
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('convert.title')} wide {onclose}>
  <div class="qhead">
    <span class="dim small">{chosen.length === tracks.length ? t('convert.count', { n: tracks.length }) : t('convert.countOf', { n: chosen.length, total: tracks.length })}</span>
    <span class="grow"></span>
    <button class="ib" title={t('tagprefs.title')} aria-label={t('tagprefs.title')} onclick={() => openTagPrefs('convert')}><Icon name="settings" size={16} /></button>
  </div>
  <div class="queue">
    {#each groups as g (g.key)}
      <label class="ghead"><input type="checkbox" checked={g.items.every((x) => x.on)} onchange={() => toggleGroup(g)} /> <strong>{g.title}</strong> <span class="dim small">{t('music.tracksCount', { n: g.items.length })}</span></label>
      {#each g.items as tr, i (tr.area + ':' + tr.path)}
        <label class="trow" class:off={!tr.on}><input type="checkbox" bind:checked={tr.on} title={t('convert.include')} /> <span class="no dim">{i + 1}</span> <span class="tt">{tr.title || tr.name || tr.path.split('/').pop()}</span>{#if tr.artist}<span class="dim small">{' '}{tr.artist}</span>{/if}</label>
      {/each}
    {/each}
  </div>
  <div class="grid">
    <span class="lbl">{t('convert.format')}</span>
    <div class="formats" role="radiogroup" aria-label={t('convert.format')}>
      {#each ['mp3', 'flac', 'ogg', 'opus'] as f (f)}
        <label class="radio"><input type="radio" name="conv-format" value={f} bind:group={format} /> {t('convert.fmt.' + f)}</label>
      {/each}
    </div>
    {#if format !== 'flac'}
      <span class="lbl">{format === 'mp3' ? t('convert.mp3Quality') : t('convert.quality')}</span>
      <div class="formats">
        {#if format === 'mp3'}
          <label class="radio"><input type="radio" name="conv-vbr" value={false} bind:group={vbr} /> CBR</label>
          <label class="radio"><input type="radio" name="conv-vbr" value={true} bind:group={vbr} /> VBR</label>
          <span class="sep"></span>
        {/if}
        {#each convBitrates as b (b)}
          <label class="radio"><input type="radio" name="conv-rate" value={b} bind:group={bitrate} /> {b}</label>
        {/each}
        <span class="dim small">{t('convert.qualityHint.' + format, { q: convQuality(format, bitrate, vbr).toUpperCase() })}</span>
      </div>
    {:else}
      <span class="lbl">{t('convert.quality')}</span>
      <span class="dim small">{t('convert.flacLevel', { n: 8 })}</span>
    {/if}
    <span class="lbl">{t('convert.target')}</span>
    <div class="target">
      <strong class="grow">{target ? target.label || '/' : ''}</strong>
      <button disabled={!areas.length} onclick={() => (picking = true)}><Icon name="folder" size={14} /> {t('convert.pick')}</button>
    </div>
    <label class="lbl" for="conv-mode">{t('convert.mode')}</label>
    <select id="conv-mode" bind:value={mode}>
      {#each ['single', 'all', 'folder'] as m (m)}<option value={m}>{t('convert.mode.' + m)}</option>{/each}
    </select>
    {#if mode === 'single'}
      <label class="lbl" for="conv-pattern">{t('convert.pattern')}</label>
      <div>
        <input id="conv-pattern" class="wide" bind:value={pattern} spellcheck="false" />
        <p class="dim small">{t('convert.placeholders')}</p>
        {#if example}
          <p class="small">{t('convert.example')}: <code>{example}</code></p>
        {:else}
          <p class="error small">{t('error.invalid_pattern')}</p>
        {/if}
      </div>
    {:else}
      <span class="lbl">{t('convert.pattern')}</span>
      <p class="small">{t('convert.mergeName')}: <code>{example}</code></p>
    {/if}
  </div>
  {#if sameFolder}<p class="error small">{t('error.same_format_same_folder')}</p>{/if}
  {#if format === 'flac'}<p class="dim small">{t('convert.lossyHint')}</p>{/if}
  <p class="dim small">{t('convert.conflictHint')}</p>
  {#if error}<p class="error">{error}</p>{/if}
  <div class="btns">
    <span class="grow"></span>
    <button onclick={onclose}>{t('tags.cancel')}</button>
    <button class="primary" disabled={busy || !chosen.length || !target || !example || sameFolder} onclick={start}>{t('convert.start')}</button>
  </div>
</Dialog>

{#if picking}
  <MoveDialog
    {areas}
    startArea={target?.area}
    startPath={target?.dir || ''}
    title={t('convert.pick')}
    confirmLabel={t('convert.here')}
    onconfirm={pickTarget}
    onclose={() => (picking = false)}
  />
{/if}

<style>
  .grid {
    display: grid;
    grid-template-columns: max-content minmax(0, 1fr);
    align-items: center;
    gap: 10px 14px;
    margin: 10px 0;
  }

  @media (max-width: 600px) {
    .grid {
      grid-template-columns: 1fr;
    }
  }

  .lbl {
    color: var(--text-dim);
    font-size: 0.85rem;
  }

  .formats {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .qhead {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .queue {
    display: flex;
    flex-direction: column;
    max-height: 240px;
    overflow: auto;
    margin: 6px 0;
    padding: 4px 8px;
    border: 1px solid var(--border);
    border-radius: 8px;
  }

  .ghead,
  .trow,
  .radio {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .ghead {
    margin-top: 4px;
    padding: 4px 0;
    border-bottom: 1px solid var(--border);
  }

  .trow {
    padding: 2px 0 2px 18px;
  }

  .trow.off {
    opacity: 0.55;
  }

  .no {
    min-width: 1.6em;
    text-align: right;
  }

  .tt {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sep {
    width: 10px;
  }

  .ib {
    padding: 4px 6px;
  }


  .target {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .grow {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .wide {
    width: 100%;
  }

  p {
    margin: 4px 0;
  }

  code {
    overflow-wrap: anywhere;
  }

  .btns {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 10px;
  }
</style>
