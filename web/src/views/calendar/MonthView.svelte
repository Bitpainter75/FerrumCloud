<script>
  import { longpress } from '../files/press.js'
  // Monatsraster: sechs Wochen, je Tag Geburtstage, ganztägige Termine und Termine mit Uhrzeit.
  // Ein Klick auf einen leeren Tag legt einen Termin an, ein Klick auf die Zahl öffnet den Tag.
  import { t, currentLanguage } from '../../lib/i18n.js'
  import { toDateKey, sameDay, parseTime, weekdayName } from '../../lib/calendar.js'

  let { weeks, month, data, colors, onopen, oncreate, onday, onbirthday, oncontext } = $props()

  const maxShown = 3
  let lang = $derived(currentLanguage())
  const today = new Date()
  const time = (it) => parseTime(it.start, false)?.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' })

  function entries(d) {
    const e = data.get(toDateKey(d)) || { allDay: [], timed: [], birthdays: [] }
    return [
      ...e.birthdays.map((b) => ({ type: 'bday', b })),
      ...e.allDay.map((it) => ({ type: 'all', it })),
      ...e.timed.map((it) => ({ type: 'timed', it })),
    ]
  }
</script>

<div class="month">
  <div class="wds">
    {#each ['MO', 'TU', 'WE', 'TH', 'FR', 'SA', 'SU'] as c (c)}<div class:weekend={c === 'SA' || c === 'SU'}>{weekdayName(c, lang)}</div>{/each}
  </div>
  <div class="grid">
    {#each weeks as week (toDateKey(week[0]))}
      {#each week as d (toDateKey(d))}
        {@const list = entries(d)}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div class="cell" class:other={d.getMonth() !== month} class:weekend={d.getDay() === 0 || d.getDay() === 6} class:today={sameDay(d, today)} role="presentation" onclick={(e) => e.target === e.currentTarget && oncreate?.(toDateKey(d), 9, 0, false)}>
          <button class="num" onclick={() => onday?.(d)}>{d.getDate()}</button>
          {#each list.slice(0, maxShown) as en, i (i)}
            {#if en.type === 'bday'}
              <button class="item bday" onclick={() => onbirthday?.(en.b)}>{en.b.name}{en.b.age ? ` (${en.b.age})` : ''}</button>
            {:else if en.type === 'all'}
              <button class="item bar" class:done={en.it.completed} style="--ev:{colors[en.it.calendarId] || 'var(--accent)'}" onclick={() => onopen?.(en.it)} oncontextmenu={(e) => oncontext?.(e, en.it)} use:longpress={(e) => oncontext?.(e, en.it)}>
                {#if en.it.kind === 'todo'}<span class="box" class:checked={en.it.completed}></span>{/if}{en.it.summary || t('calendar.untitled')}
              </button>
            {:else}
              <button class="item" style="--ev:{colors[en.it.calendarId] || 'var(--accent)'}" onclick={() => onopen?.(en.it)} oncontextmenu={(e) => oncontext?.(e, en.it)} use:longpress={(e) => oncontext?.(e, en.it)}>
                <span class="dot"></span><span class="tm">{time(en.it)}</span>{en.it.summary || t('calendar.untitled')}
              </button>
            {/if}
          {/each}
          {#if list.length > maxShown}
            <button class="more" onclick={() => onday?.(d)}>{t('calendar.more', { n: list.length - maxShown })}</button>
          {/if}
        </div>
      {/each}
    {/each}
  </div>
</div>

<style>
  .month {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }

  .wds {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    border-bottom: 1px solid var(--border);
  }

  .wds .weekend {
    background: var(--weekend-bg);
  }

  .wds div {
    padding: 6px;
    color: var(--text-dim);
    font-size: 0.8rem;
    text-align: center;
  }

  .grid {
    display: grid;
    flex: 1;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    grid-auto-rows: minmax(96px, 1fr);
    overflow: auto;
  }

  .cell {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
    padding: 4px;
    border-right: 1px solid var(--border);
    border-bottom: 1px solid var(--border);
    cursor: cell;
  }

  .cell.weekend {
    background: var(--weekend-bg);
  }

  .cell.other {
    background: color-mix(in srgb, var(--surface-2) 40%, transparent);
  }

  .cell.other .num {
    color: var(--text-dim);
  }

  .num {
    align-self: flex-end;
    min-width: 26px;
    padding: 0 6px;
    border: none;
    border-radius: 999px;
    background: none;
    color: var(--text);
    font-size: 0.85rem;
  }

  .cell.today .num {
    background: var(--accent);
    color: var(--accent-text);
    font-weight: 600;
  }

  .item {
    display: flex;
    align-items: center;
    gap: 4px;
    overflow: hidden;
    padding: 1px 4px;
    border: none;
    border-radius: 4px;
    background: none;
    color: var(--text);
    font-size: 0.75rem;
    text-align: left;
    white-space: nowrap;
  }

  .item:hover {
    background: var(--surface-2);
  }

  .item.bar {
    background: color-mix(in srgb, var(--ev) 25%, transparent);
  }

  .item.bday {
    background: color-mix(in srgb, #f03b88 25%, transparent);
  }

  .item.done {
    opacity: 0.6;
    text-decoration: line-through;
  }

  .dot {
    flex: none;
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--ev);
  }

  .tm {
    color: var(--text-dim);
  }

  .box {
    flex: none;
    width: 9px;
    height: 9px;
    border: 1.5px solid currentColor;
    border-radius: 2px;
  }

  .box.checked {
    background: currentColor;
  }

  .more {
    align-self: flex-start;
    padding: 0 4px;
    border: none;
    background: none;
    color: var(--text-dim);
    font-size: 0.75rem;
  }

  @media (max-width: 720px) {
    .grid {
      grid-auto-rows: minmax(64px, 1fr);
    }

    .item .tm {
      display: none;
    }
  }
</style>
