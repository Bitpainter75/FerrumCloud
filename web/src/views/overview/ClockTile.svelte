<script>
  // Kachel Uhr und Datum: Uhrzeit, Wochentag, Datum, Kalenderwoche nach ISO 8601 und auf Wunsch
  // eine zweite Zeitzone. Die Uhr läuft nur, solange die Seite sichtbar ist.
  import { onMount } from 'svelte'
  import Tile from './Tile.svelte'
  import ClockDialog from './ClockDialog.svelte'
  import { t, currentLanguage } from '../../lib/i18n.js'
  import { isoWeek, zoneCity, zoneOffsetMinutes, offsetText, validZone } from '../../lib/clock.js'
  import { widgets, ensureWidgetConfig } from '../../lib/widgetstore.svelte.js'

  let now = $state(new Date())
  let editing = $state(false)
  let lang = $derived(currentLanguage())

  let zone = $derived(widgets.config?.secondZone && validZone(widgets.config.secondZone) ? widgets.config.secondZone : '')
  let zoneName = $derived(widgets.config?.secondLabel || zoneCity(zone))
  let week = $derived(isoWeek(now))

  onMount(() => {
    ensureWidgetConfig().catch(() => {})
    let timer = null
    // Auf die nächste volle Sekunde ausrichten, damit die Sekunden gleichmäßig springen.
    function schedule() {
      clearTimeout(timer)
      if (document.visibilityState !== 'visible') return
      timer = setTimeout(() => {
        now = new Date()
        schedule()
      }, 1000 - (Date.now() % 1000) + 5)
    }
    function onvis() {
      now = new Date()
      schedule()
    }
    schedule()
    document.addEventListener('visibilitychange', onvis)
    return () => {
      clearTimeout(timer)
      document.removeEventListener('visibilitychange', onvis)
    }
  })

  function time(d, opts = {}) {
    return d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit', ...opts })
  }
</script>

<Tile icon="clock" title={t('overview.clock.title')} onsettings={() => (editing = true)}>
  <div class="clock">
    <div class="time" aria-live="off">
      <span class="hm">{time(now)}</span><span class="sec">{String(now.getSeconds()).padStart(2, '0')}</span>
    </div>
    <div class="date">
      <span>{now.toLocaleDateString(lang, { weekday: 'long' })}</span>
      <span class="dim">{now.toLocaleDateString(lang, { day: 'numeric', month: 'long', year: 'numeric' })}</span>
      <span class="week" title={t('clock.weekLong', { n: week.week })}>{t('clock.week', { n: week.week })}</span>
    </div>
    {#if zone}
      <div class="second">
        <span class="ov-name">{zoneName}</span>
        <span class="zt">{time(now, { timeZone: zone })}</span>
        <span class="dim small">
          {now.toLocaleDateString(lang, { timeZone: zone, weekday: 'short' })}{' '}{offsetText(zoneOffsetMinutes(zone, now))}
        </span>
      </div>
    {/if}
  </div>
</Tile>

{#if editing}
  <ClockDialog onclose={() => (editing = false)} />
{/if}

<style>
  .clock {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 2px 8px 4px;
  }

  .time {
    display: flex;
    align-items: baseline;
    gap: 6px;
    font-variant-numeric: tabular-nums;
  }

  .hm {
    font-size: 2.6rem;
    font-weight: 600;
    line-height: 1.1;
  }

  .sec {
    color: var(--text-dim);
    font-size: 1.1rem;
  }

  .date {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 10px;
  }

  .week {
    padding: 0 8px;
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 0.8rem;
    font-weight: 700;
    line-height: 20px;
  }

  .second {
    display: flex;
    align-items: baseline;
    gap: 10px;
    margin-top: 4px;
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }

  .second .ov-name {
    flex: 1;
    min-width: 0;
  }

  .zt {
    font-size: 1.2rem;
    font-variant-numeric: tabular-nums;
  }

  .small {
    font-size: 0.82rem;
  }
</style>
