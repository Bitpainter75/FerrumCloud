<script>
  // Kachel Wetter: aktuelles Wetter und die nächsten fünf Tage für den Ort des Kontos. Die Daten
  // holt der Server bei Open-Meteo (CC BY 4.0, deshalb die Quellenangabe unten). Ohne Netz ein
  // ruhiger Hinweis statt des Inhalts.
  import { onMount, untrack } from 'svelte'
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import WeatherDialog from './WeatherDialog.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { getWeather, weatherIcon, weatherTextKey, temp, windDirection, upcomingDays, todayOf, placeLabel } from '../../lib/widgets.js'
  import { widgets, ensureWidgetConfig } from '../../lib/widgetstore.svelte.js'

  let { version = 0 } = $props()

  let data = $state(null)
  let loading = $state(true)
  let error = $state('')
  let editing = $state(false)
  let lang = $derived(currentLanguage())

  let cur = $derived(data?.current)
  let today = $derived(todayOf(data))
  let days = $derived(upcomingDays(data, 5))
  // Ort aus den Einstellungen: ändert er sich im Dialog, wird neu geladen.
  let placeKey = $derived(widgets.config?.weather ? widgets.config.weather.lat + ',' + widgets.config.weather.lon : '')

  async function load() {
    try {
      data = await getWeather()
      error = ''
    } catch (err) {
      error = errorText(err)
    } finally {
      loading = false
    }
  }

  // Erst laden, wenn die Einstellungen da sind; danach bei jedem Neuladen der Übersicht und
  // wenn sich der Ort ändert (der Server hält die Vorhersage 30 Minuten).
  $effect(() => {
    version
    placeKey
    if (widgets.config) untrack(load)
  })

  onMount(() => {
    ensureWidgetConfig().catch((err) => {
      error = errorText(err)
      loading = false
    })
  })

  function dayName(date) {
    const d = new Date(date + 'T12:00:00')
    return Number.isNaN(d.getTime()) ? date : d.toLocaleDateString(lang, { weekday: 'short' })
  }

  const num = (v, digits = 0) => (v === null || v === undefined ? '' : Number(v).toLocaleString(lang, { maximumFractionDigits: digits }))
</script>

<Tile icon="cloud-sun" title={data?.place ? data.place.name : t('overview.weather.title')} {loading} {error} onsettings={() => (editing = true)}>
  {#if !data?.place}
    <div class="none">
      <p class="ov-empty">{t('weather.noPlace')}</p>
      <button onclick={() => (editing = true)}><Icon name="map-pin" size={16} /> {t('weather.choosePlace')}</button>
    </div>
  {:else}
    <div class="now" title={placeLabel(data.place)}>
      <span class="big-icon"><Icon name={weatherIcon(cur?.code, cur?.isDay)} size={52} /></span>
      <div class="now-main">
        <span class="temp">{temp(cur?.temperature)}</span>
        <span class="cond">{t(weatherTextKey(cur?.code))}</span>
      </div>
      <div class="now-side dim">
        {#if cur?.apparent !== null && cur?.apparent !== undefined}<span><Icon name="thermometer" size={14} /> {t('weather.feels', { t: temp(cur.apparent) })}</span>{/if}
        {#if cur?.wind !== null && cur?.wind !== undefined}
          <span><Icon name="wind" size={14} /> {t('weather.wind', { v: num(cur.wind), dir: windDirection(cur.windDir) ? t('weather.dir.' + windDirection(cur.windDir)) : '' })}</span>
        {/if}
        {#if cur?.precipitation !== null && cur?.precipitation !== undefined}<span><Icon name="drop" size={14} /> {t('weather.precip', { v: num(cur.precipitation, 1) })}</span>{/if}
      </div>
    </div>
    {#if today && (today.min !== null || today.max !== null)}
      <p class="today dim">{t('weather.today', { min: temp(today.min), max: temp(today.max) })}{#if today.precipProb}{', '}{t('weather.rainProb', { v: num(today.precipProb) })}{/if}</p>
    {/if}
    {#if days.length}
      <ul class="days">
        {#each days as d (d.date)}
          <li title={t(weatherTextKey(d.code))}>
            <span class="dn">{dayName(d.date)}</span>
            <Icon name={weatherIcon(d.code, true)} size={24} />
            <span class="mm"><strong>{temp(d.max)}</strong> <span class="dim">{temp(d.min)}</span></span>
            <span class="pp" class:wet={d.precipProb >= 50}>
              {#if d.precipProb !== null && d.precipProb !== undefined}<Icon name="drop" size={12} />{num(d.precipProb)} %{/if}
            </span>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}
  <p class="attr"><a href="https://open-meteo.com/" target="_blank" rel="noopener noreferrer">{t('weather.attribution')}</a></p>
</Tile>

{#if editing}
  <WeatherDialog onclose={() => (editing = false)} />
{/if}

<style>
  .none {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
    padding: 0 8px;
  }

  .none p {
    margin: 0;
  }

  .none button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .now {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 0 8px;
  }

  .big-icon {
    display: inline-flex;
    color: var(--accent);
  }

  .now-main {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .temp {
    font-size: 2.2rem;
    font-weight: 600;
    line-height: 1.1;
  }

  .cond {
    font-size: 0.9rem;
  }

  .now-side {
    display: flex;
    flex-direction: column;
    gap: 2px;
    margin-left: auto;
    font-size: 0.82rem;
    text-align: right;
  }

  .now-side span {
    display: inline-flex;
    align-items: center;
    justify-content: flex-end;
    gap: 4px;
  }

  .today {
    margin: 6px 8px 0;
    font-size: 0.85rem;
  }

  .days {
    display: grid;
    grid-template-columns: repeat(5, minmax(0, 1fr));
    gap: 4px;
    margin: 10px 0 0;
    padding: 8px 0 0;
    border-top: 1px solid var(--border);
    list-style: none;
  }

  .days li {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    min-width: 0;
    font-size: 0.82rem;
  }

  .dn {
    color: var(--text-dim);
  }

  .mm {
    white-space: nowrap;
  }

  .pp {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    min-height: 1em;
    color: var(--text-dim);
    font-size: 0.75rem;
  }

  .pp.wet {
    color: var(--accent);
  }

  .attr {
    margin: 10px 8px 0;
    font-size: 0.72rem;
  }

  .attr a {
    color: var(--text-dim);
  }

  @media (max-width: 380px) {
    .now-side {
      display: none;
    }
  }
</style>
