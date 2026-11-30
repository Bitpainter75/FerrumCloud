<script>
  // Kachel Termine: die nächsten Termine und offenen Aufgaben der kommenden zwei Wochen, dazu
  // Geburtstage aus den Kontakten. Ein Klick öffnet den Termin im Kalender.
  import Tile from './Tile.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { getUpcoming, calendarPath, calendarLink, parseTime, formatRange, sameDay, addDays } from '../../lib/calendar.js'

  let { version = 0 } = $props()

  let events = $state([])
  let birthdays = $state([])
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())

  async function load() {
    try {
      const res = await getUpcoming(14)
      events = (res.events || []).slice(0, 6)
      birthdays = (res.birthdays || []).slice(0, 4)
      error = ''
    } catch (err) {
      error = errorText(err)
    } finally {
      loading = false
    }
  }

  $effect(() => {
    version
    load()
  })

  function dayText(value, allDay) {
    const d = parseTime(value, allDay)
    if (!d) return ''
    const now = new Date()
    if (sameDay(d, now)) return t('calendar.todayShort')
    if (sameDay(d, addDays(now, 1))) return t('calendar.tomorrow')
    return d.toLocaleDateString(lang, { weekday: 'short', day: 'numeric', month: 'short' })
  }
</script>

<Tile icon="calendar" title={t('overview.calendar.title')} href={calendarPath} {loading} {error}>
  {#if events.length === 0 && birthdays.length === 0}
    <p class="ov-empty">{t('overview.calendar.none')}</p>
  {:else}
    <ul class="ov-list">
      {#each birthdays as b (b.contactId + b.kind + b.date)}
        <li>
          <button class="ov-row" onclick={() => navigate(calendarLink({ at: b.date }))}>
            <span class="when bday">{dayText(b.date, true)}</span>
            <span class="ov-main">
              <span class="ov-name">{b.kind === 'anniversary' ? t('calendar.anniversaryOf', { name: b.name }) : t('calendar.birthdayOf', { name: b.name })}</span>
              {#if b.age}<span class="ov-sub">{t('calendar.turns', { n: b.age })}</span>{/if}
            </span>
          </button>
        </li>
      {/each}
      {#each events as e (e.id + ':' + e.recurrence)}
        <li>
          <button class="ov-row" onclick={() => navigate(calendarLink({ event: e.id, recurrence: e.recurring ? e.recurrence : 0, at: e.start.slice(0, 10) }))}>
            <span class="when">{dayText(e.start, e.allDay)}</span>
            <span class="ov-main">
              <span class="ov-name">{e.summary || t('calendar.untitled')}</span>
              <span class="ov-sub">{e.allDay ? t('calendar.allDayShort') : formatRange(e, lang)}{e.location ? ', ' + e.location : ''}</span>
            </span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</Tile>

<style>
  .when {
    min-width: 72px;
    color: var(--accent);
    font-size: 0.85rem;
  }

  .when.bday {
    color: #f03b88;
  }
</style>
