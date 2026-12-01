<script>
  // Einstellungen für Tags und Umwandeln je Konto, mit den Vorgaben von FerrumKix: Cover
  // (Kantenlänge, JPEG-Güte), Album Artist und Album-Sortierung folgen, übrige Tags entfernen,
  // Tracknummer auffüllen, Dateiname nach dem Taggen, Genre-Vorgaben; Standardformat, Bitrate, VBR,
  // Modus, Dateiname und Auffüllen beim Umwandeln.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { getTagPrefs, putTagPrefs, defaultTagPrefs, convBitrates, kixFileName, convFileExample, genresText, parseGenres, validKixPattern } from '../../lib/musickix.js'

  let { section = 'tags', onclose, onsaved } = $props()

  let tab = $state(untrack(() => section))
  let prefs = $state(null)
  let genres = $state('')
  let error = $state('')
  let busy = $state(false)

  // Beispiel wie in FerrumKix.
  const sample = { artist: 'Pink Floyd', albumArtist: 'Pink Floyd', album: 'The Dark Side of the Moon', title: 'Money', genre: 'Rock', date: '1973', track: 6, disc: 1, name: 'Money.flac' }

  onMount(async () => {
    try {
      const res = await getTagPrefs()
      prefs = { ...defaultTagPrefs, ...res.prefs }
      genres = genresText(prefs.genres)
    } catch (err) {
      error = errorText(err)
    }
  })

  function reset() {
    prefs = { ...defaultTagPrefs, genres: prefs.genres }
  }

  let tagExample = $derived(prefs ? (kixFileName(prefs.namePattern || defaultTagPrefs.namePattern, sample, { total: 10, pad: prefs.padTrack }) || '-') + '.mp3' : '')
  let convExt = $derived(prefs ? { mp3: '.mp3', flac: '.flac', ogg: '.ogg', opus: '.opus' }[prefs.convFormat] : '')
  let convExample = $derived(prefs ? convFileExample(prefs.convPattern || defaultTagPrefs.convPattern, sample, convExt, { total: 10, pad: prefs.convPadTrack }) : '')
  let valid = $derived(!!prefs && (!prefs.namePattern.trim() || validKixPattern(prefs.namePattern)) && (!prefs.convPattern.trim() || validKixPattern(prefs.convPattern)))

  async function save() {
    busy = true
    error = ''
    try {
      const res = await putTagPrefs({ ...prefs, coverSize: Number(prefs.coverSize) || 800, coverQuality: Number(prefs.coverQuality) || 95, genres: parseGenres(genres) })
      prefs = { ...defaultTagPrefs, ...res.prefs }
      onsaved?.(res.prefs)
      onclose()
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('tagprefs.title')} wide {onclose}>
  <div class="tabs" role="tablist">
    <button role="tab" aria-selected={tab === 'tags'} class:on={tab === 'tags'} onclick={() => (tab = 'tags')}>{t('tagprefs.tags')}</button>
    <button role="tab" aria-selected={tab === 'convert'} class:on={tab === 'convert'} onclick={() => (tab = 'convert')}>{t('tagprefs.convert')}</button>
  </div>
  {#if !prefs}
    {#if error}<p class="error">{error}</p>{:else}<p class="dim">{t('music.loading')}</p>{/if}
  {:else if tab === 'tags'}
    <div class="rows">
      <div class="row">
        <div><strong>{t('tagprefs.coverSize')}</strong><p class="dim small">{t('tagprefs.coverSizeHint')}</p></div>
        <input type="number" min="64" max="3000" step="100" bind:value={prefs.coverSize} aria-label={t('tagprefs.coverSize')} />
      </div>
      <div class="row">
        <div><strong>{t('tagprefs.coverQuality')}</strong><p class="dim small">{t('tagprefs.coverQualityHint')}</p></div>
        <input type="number" min="1" max="100" bind:value={prefs.coverQuality} aria-label={t('tagprefs.coverQuality')} />
      </div>
      {#each [['albumArtistFollows', 'tagprefs.albumArtistFollows'], ['albumSortFollows', 'tagprefs.albumSortFollows'], ['removeOther', 'tagprefs.removeOther'], ['padTrack', 'tagprefs.padTrack'], ['renameFiles', 'tagprefs.renameFiles']] as [k, l] (k)}
        <label class="row">
          <div><strong>{t(l)}</strong><p class="dim small">{t(l + 'Hint')}</p></div>
          <input type="checkbox" class="toggle" bind:checked={prefs[k]} />
        </label>
      {/each}
      <div class="col">
        <strong>{t('tagprefs.namePattern')}</strong>
        <p class="dim small">{t('tagprefs.namePatternHint')}</p>
        <input bind:value={prefs.namePattern} placeholder={defaultTagPrefs.namePattern} spellcheck="false" />
        {#if prefs.namePattern.trim() && !validKixPattern(prefs.namePattern)}<p class="error small">{t('error.invalid_pattern')}</p>{:else}<p class="dim small">{t('convert.example')}: <code>{tagExample}</code></p>{/if}
      </div>
      <div class="col">
        <strong>{t('tagprefs.genres')}</strong>
        <p class="dim small">{t('tagprefs.genresHint')}</p>
        <textarea rows="5" bind:value={genres} spellcheck="false"></textarea>
      </div>
    </div>
  {:else}
    <div class="rows">
      <div class="row">
        <strong>{t('tagprefs.convFormat')}</strong>
        <select bind:value={prefs.convFormat} aria-label={t('tagprefs.convFormat')}>
          {#each ['mp3', 'flac', 'ogg', 'opus'] as f (f)}<option value={f}>{t('convert.fmt.' + f)}</option>{/each}
        </select>
      </div>
      <div class="row">
        <strong>{t('tagprefs.convBitrate')}</strong>
        <select bind:value={prefs.convBitrate} aria-label={t('tagprefs.convBitrate')}>
          {#each convBitrates as b (b)}<option value={b}>{t('convert.kbit', { n: b })}</option>{/each}
        </select>
      </div>
      <label class="row">
        <strong>{t('tagprefs.convVbr')}</strong>
        <input type="checkbox" class="toggle" bind:checked={prefs.convVbr} />
      </label>
      <div class="row">
        <strong>{t('tagprefs.convMode')}</strong>
        <select bind:value={prefs.convMode} aria-label={t('tagprefs.convMode')}>
          {#each ['single', 'all', 'folder'] as m (m)}<option value={m}>{t('convert.mode.' + m)}</option>{/each}
        </select>
      </div>
      <div class="col">
        <strong>{t('tagprefs.convPattern')}</strong>
        <p class="dim small">{t('tagprefs.convPatternHint')}</p>
        <input bind:value={prefs.convPattern} placeholder={defaultTagPrefs.convPattern} spellcheck="false" />
        {#if prefs.convPattern.trim() && !validKixPattern(prefs.convPattern)}<p class="error small">{t('error.invalid_pattern')}</p>{:else}<p class="dim small">{t('convert.example')}: <code>{convExample}</code></p>{/if}
      </div>
      <label class="row">
        <div><strong>{t('tagprefs.padTrack')}</strong><p class="dim small">{t('tagprefs.convPadTrackHint')}</p></div>
        <input type="checkbox" class="toggle" bind:checked={prefs.convPadTrack} />
      </label>
    </div>
  {/if}
  {#if error && prefs}<p class="error">{error}</p>{/if}
  {#snippet actions()}
    <button onclick={reset} disabled={!prefs}>{t('tagprefs.reset')}</button>
    <span class="grow"></span>
    <button onclick={onclose}>{t('tags.cancel')}</button>
    <button class="primary" disabled={busy || !prefs || !valid} onclick={save}>{t('tagprefs.save')}</button>
  {/snippet}
</Dialog>

<style>
  .tabs {
    display: flex;
    gap: 6px;
    margin-bottom: 10px;
  }

  .tabs .on {
    border-color: var(--accent);
    color: var(--accent);
    font-weight: 600;
  }

  .rows {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
  }

  label.row {
    font-size: inherit;
    color: inherit;
    font-weight: inherit;
  }

  .row input[type='number'] {
    width: 110px;
  }

  .row select {
    min-width: 170px;
  }

  .col {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .col input,
  .col textarea {
    width: 100%;
  }

  p {
    margin: 2px 0 0;
  }

  code {
    overflow-wrap: anywhere;
  }

  .grow {
    flex: 1;
  }
</style>
