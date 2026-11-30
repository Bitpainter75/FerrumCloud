<script>
  // Umwandeln: Format und Qualität, Zielordner in der Ablage, Namensmuster mit Beispiel. Der
  // Auftrag läuft auf dem Server in einer Warteschlange; Fortschritt und Abbruch zeigt die Liste
  // "Umwandlungen". Vorhandene Dateien werden nie überschrieben ("Name (2)").
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import MoveDialog from '../files/MoveDialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { getConvertFormats, startConversion, folderTracks, patternExample, validPattern, convertExt } from '../../lib/music.js'

  // items: Titel [{area, path, name, title, artist, ...}]; ohne items die Musik im Ordner area/dir.
  let { items = null, area, dir = '', onclose, onstarted } = $props()

  const KEY = 'fnx-music-convert'
  let tracks = $state(untrack(() => items) || [])
  let formats = $state([])
  let format = $state('mp3')
  let quality = $state('')
  let pattern = $state('{track} {title}')
  let target = $state(null) // {area, dir, label}
  let areas = $state([])
  let picking = $state(false)
  let error = $state('')
  let busy = $state(false)

  onMount(async () => {
    try {
      const saved = JSON.parse(localStorage.getItem(KEY) || 'null')
      if (saved) {
        format = saved.format || format
        quality = saved.quality || ''
        pattern = saved.pattern || pattern
      }
    } catch {
      // ohne gemerkte Wahl
    }
    try {
      const res = await getConvertFormats()
      formats = res.formats || []
      if (!formats.some((f) => f.id === format)) format = formats[0]?.id || 'mp3'
      const f = formats.find((x) => x.id === format)
      if (f && !f.quality.includes(quality)) quality = f.default
      areas = await get('/m/files/areas').catch(() => [])
      const a = untrack(() => area)
      const d = untrack(() => dir)
      const here = areas.find((x) => x.id === a)
      target = { area: a, dir: d, label: (here?.name || '') + (d ? ' / ' + d : '') }
      if (!tracks.length) tracks = await folderTracks(a, d)
    } catch (err) {
      error = errorText(err)
    }
  })

  function pickFormat(id) {
    format = id
    quality = formats.find((f) => f.id === id)?.default || ''
  }

  function qualityLabel(id, q) {
    if (id === 'mp3') return q.startsWith('cbr') ? t('convert.cbr', { n: q.slice(3) }) : t('convert.vbr', { q: q.toUpperCase() })
    if (id === 'flac') return t('convert.flacLevel', { n: q })
    if (id === 'ogg') return t('convert.oggQuality', { n: q })
    return t('convert.kbit', { n: q })
  }

  let current = $derived(formats.find((f) => f.id === format))
  let sample = $derived(tracks[0] || {})
  let example = $derived(validPattern(pattern) ? patternExample(pattern, sample, convertExt[format] || '') : '')

  function chosen(a, d) {
    picking = false
    const here = areas.find((x) => x.id === a)
    target = { area: a, dir: d, label: (here?.name || '') + (d ? ' / ' + d : '') }
  }

  async function start() {
    busy = true
    error = ''
    try {
      await startConversion({
        items: tracks.map((x) => ({ area: x.area, path: x.path })),
        format,
        quality,
        area: target.area,
        dir: target.dir,
        pattern: pattern.trim(),
      })
      try {
        localStorage.setItem(KEY, JSON.stringify({ format, quality, pattern: pattern.trim() }))
      } catch {
        // nicht gemerkt
      }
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
  <p class="dim small">{t('convert.count', { n: tracks.length })}</p>
  <div class="grid">
    <span class="lbl">{t('convert.format')}</span>
    <div class="formats" role="radiogroup" aria-label={t('convert.format')}>
      {#each formats as f (f.id)}
        <button role="radio" aria-checked={format === f.id} class:sel={format === f.id} onclick={() => pickFormat(f.id)}>{t('convert.fmt.' + f.id)}</button>
      {/each}
    </div>
    <label class="lbl" for="conv-quality">{t('convert.quality')}</label>
    <select id="conv-quality" bind:value={quality}>
      {#each current?.quality || [] as q (q)}<option value={q}>{qualityLabel(format, q)}</option>{/each}
    </select>
    <span class="lbl">{t('convert.target')}</span>
    <div class="target">
      <strong class="grow">{target ? target.label || '/' : ''}</strong>
      <button disabled={!areas.length} onclick={() => (picking = true)}><Icon name="folder" size={14} /> {t('convert.pick')}</button>
    </div>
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
  </div>
  {#if format === 'flac'}<p class="dim small">{t('convert.lossyHint')}</p>{/if}
  <p class="dim small">{t('convert.conflictHint')}</p>
  {#if error}<p class="error">{error}</p>{/if}
  <div class="btns">
    <span class="grow"></span>
    <button onclick={onclose}>{t('tags.cancel')}</button>
    <button class="primary" disabled={busy || !tracks.length || !target || !example} onclick={start}>{t('convert.start')}</button>
  </div>
</Dialog>

{#if picking}
  <MoveDialog
    {areas}
    startArea={target?.area}
    startPath={target?.dir || ''}
    title={t('convert.pick')}
    confirmLabel={t('convert.here')}
    onconfirm={chosen}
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

  .formats .sel {
    border-color: var(--accent);
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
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
