<script>
  // Ort für das Wetter wählen: Suche über den Server (Ortssuche von Open-Meteo), Treffer
  // anklicken speichert. Der Browser fragt nie selbst beim Wetterdienst.
  import { untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { searchPlaces, placeLabel } from '../../lib/widgets.js'
  import { widgets, saveWidgetConfig } from '../../lib/widgetstore.svelte.js'

  let { onclose } = $props()

  let q = $state(untrack(() => widgets.config?.weather?.name || ''))
  let results = $state(null)
  let busy = $state(false)
  let error = $state('')
  let timer = null
  let seq = 0

  function oninput() {
    clearTimeout(timer)
    timer = setTimeout(search, 400)
  }

  async function search() {
    clearTimeout(timer)
    const term = q.trim()
    const mine = ++seq
    if (term.length < 2) {
      results = null
      return
    }
    busy = true
    try {
      const list = await searchPlaces(term, currentLanguage())
      if (mine !== seq) return
      results = list || []
      error = ''
    } catch (err) {
      if (mine === seq) error = errorText(err)
    } finally {
      if (mine === seq) busy = false
    }
  }

  async function choose(place) {
    error = ''
    try {
      await saveWidgetConfig({ weather: place })
      onclose?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function remove() {
    try {
      await saveWidgetConfig({ weather: null })
      onclose?.()
    } catch (err) {
      error = errorText(err)
    }
  }

  function onkey(e) {
    if (e.key === 'Enter') {
      e.preventDefault()
      search()
    }
  }
</script>

<Dialog title={t('weather.settingsTitle')} {onclose}>
  {#if widgets.config?.weather}
    <p class="small">{t('weather.current', { place: placeLabel(widgets.config.weather) })}</p>
  {/if}
  <div class="search">
    <input type="search" bind:value={q} {oninput} onkeydown={onkey} placeholder={t('weather.searchHint')} aria-label={t('weather.search')} />
    <button onclick={search} disabled={busy} title={t('weather.search')} aria-label={t('weather.search')}><Icon name="search" size={16} /></button>
  </div>
  {#if error}<p class="error">{error}</p>{/if}
  {#if results && results.length === 0 && !busy}
    <p class="dim">{t('weather.noResults')}</p>
  {:else if results}
    <ul class="ov-list">
      {#each results as p, i (i)}
        <li>
          <button class="ov-row" onclick={() => choose(p)}>
            <Icon name="map-pin" size={16} />
            <span class="ov-main">
              <span class="ov-name">{p.name}</span>
              <span class="ov-sub">{[p.admin, p.country].filter(Boolean).join(', ')}</span>
            </span>
            <span class="ov-side">{p.lat.toFixed(2)}, {p.lon.toFixed(2)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
  <p class="dim small hint">{t('weather.privacy')}</p>
  {#snippet actions()}
    {#if widgets.config?.weather}<button class="left" onclick={remove}>{t('weather.remove')}</button>{/if}
    <button onclick={() => onclose?.()}>{t('widgets.cancel')}</button>
  {/snippet}
</Dialog>

<style>
  .search {
    display: flex;
    gap: 6px;
  }

  .search input {
    flex: 1;
    min-width: 0;
  }

  .search button {
    display: inline-flex;
    align-items: center;
  }

  .small {
    font-size: 0.85rem;
  }

  .hint {
    margin-bottom: 0;
  }

  .left {
    margin-right: auto;
  }
</style>
