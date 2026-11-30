<script>
  // Kalender: links die Kalender (ein- und ausblenden, bearbeiten, teilen) samt Geburtstagen, oben
  // Ansicht und Zeitraum, in der Mitte Monat, Woche, Tag, Agenda oder Aufgaben. Adressen wie
  // /calendar?event=5&at=2026-12-01 öffnen einen Termin (Links aus Erinnerungen),
  // /calendar?doc=<bereich>:<pfad> legt einen Termin zu einem Dokument an.
  import { onMount } from 'svelte'
  import AppFrame from '../AppFrame.svelte'
  import Icon from '../Icon.svelte'
  import Menu from '../Menu.svelte'
  import MonthView from '../calendar/MonthView.svelte'
  import WeekView from '../calendar/WeekView.svelte'
  import AgendaView from '../calendar/AgendaView.svelte'
  import TasksView from '../calendar/TasksView.svelte'
  import EventDialog from '../calendar/EventDialog.svelte'
  import CalendarDialog from '../calendar/CalendarDialog.svelte'
  import SetupDialog from '../calendar/SetupDialog.svelte'
  import ContextMenu from '../files/ContextMenu.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { modulePath } from '../../lib/routes.js'
  import {
    getCalendars,
    setHidden,
    getEvents,
    getObject,
    updateObject,
    documentDraft,
    viewRange,
    shiftAnchor,
    monthGrid,
    byDay,
    addDays,
    toDateKey,
    fromDateKey,
    toRFC3339,
    emptyItem,
    writableCalendars,
    parseCalendarQuery,
    calendarPath,
    modes,
  } from '../../lib/calendar.js'

  let { me, onLogout, query = '' } = $props()

  const modeKey = 'fnx-calendar-mode'
  function storedMode() {
    try {
      const m = localStorage.getItem(modeKey)
      if (modes.includes(m)) return m
    } catch {
      // ohne Speicher: Vorgabe
    }
    return typeof window !== 'undefined' && window.innerWidth < 720 ? 'agenda' : 'week'
  }

  let drawer = $state(false)
  let mode = $state(storedMode())
  let anchor = $state(new Date())
  let calendars = $state([])
  let birthdaysInfo = $state({ available: false, hidden: false })
  let items = $state([])
  let birthdays = $state([])
  let error = $state('')
  let loading = $state(false)
  let version = $state(0)
  let editing = $state(null) // Item für den Dialog
  let startDelete = $state(false) // Dialog gleich mit dem Löschen öffnen (Kontextmenü)
  let ctx = $state(null) // Kontextmenü eines Termins
  let calDialog = $state(null) // 'new' oder ein Kalender
  let setup = $state(false)
  let lang = $derived(currentLanguage())

  let colors = $derived(Object.fromEntries(calendars.map((c) => [c.id, c.color || 'var(--accent)'])))
  let range = $derived(viewRange(mode === 'tasks' ? 'agenda' : mode, anchor))
  let days = $derived.by(() => {
    const out = []
    for (let d = range.from; d < range.to; d = addDays(d, 1)) out.push(d)
    return out
  })
  let data = $derived(byDay(items, birthdays, days))
  let weeks = $derived(monthGrid(anchor.getFullYear(), anchor.getMonth()))
  let canCreate = $derived(writableCalendars(calendars, 'event').length > 0)

  let title = $derived.by(() => {
    if (mode === 'month') return anchor.toLocaleDateString(lang, { month: 'long', year: 'numeric' })
    if (mode === 'day') return anchor.toLocaleDateString(lang, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })
    if (mode === 'tasks') return t('calendar.mode.tasks')
    const last = addDays(range.to, -1)
    return `${range.from.toLocaleDateString(lang, { day: 'numeric', month: 'short' })} - ${last.toLocaleDateString(lang, { day: 'numeric', month: 'short', year: 'numeric' })}`
  })

  async function loadCalendars() {
    try {
      const res = await getCalendars()
      calendars = res.calendars || []
      birthdaysInfo = res.birthdays || { available: false }
    } catch (err) {
      error = errorText(err)
    }
  }

  let run = 0
  async function loadRange() {
    if (mode === 'tasks') return
    const n = ++run
    loading = true
    try {
      const res = await getEvents(range.from, range.to)
      if (n !== run) return
      items = res.items || []
      birthdays = res.birthdays || []
      error = ''
    } catch (err) {
      if (n === run) error = errorText(err)
    } finally {
      if (n === run) loading = false
    }
  }

  $effect(() => {
    range
    mode
    version
    loadRange()
  })

  onMount(loadCalendars)

  // Adresse auswerten: Termin öffnen, Termin zu einem Dokument anlegen, Tag und Ansicht.
  let handled = ''
  $effect(() => {
    if (query === handled) return
    handled = query
    const q = parseCalendarQuery(query)
    if (q.mode) setMode(q.mode)
    if (q.at) anchor = fromDateKey(q.at)
    if (q.event) openById(q.event, q.recurrence)
    else if (q.doc) createFromDoc(q.doc)
  })

  function setMode(m) {
    mode = m
    try {
      localStorage.setItem(modeKey, m)
    } catch {
      // nicht gemerkt
    }
  }

  function step(dir) {
    anchor = shiftAnchor(mode, anchor, dir)
  }

  function today() {
    anchor = new Date()
  }

  function refresh() {
    version++
  }

  async function openById(id, recurrence = 0) {
    try {
      const it = await getObject(id, recurrence)
      editing = it
    } catch (err) {
      error = errorText(err)
    }
  }

  function openItem(it) {
    startDelete = false
    openById(it.id, it.recurring ? it.recurrence : 0)
  }

  // Kontextmenü am Termin (Rechtsklick, langes Drücken): Bearbeiten und Löschen. Löschen läuft
  // über den Dialog, damit bei Wiederholungen die Wahl des Umfangs kommt. Nur in Kalendern mit
  // Schreibrecht; Geburtstage haben keins.
  function contextItem(e, it) {
    if (!it?.id) return
    e.preventDefault?.()
    const p = e.touches?.[0] || e.changedTouches?.[0] || e
    const canWrite = writableCalendars(calendars, it.kind === 'todo' ? 'todo' : 'event').some((c) => c.id === it.calendarId)
    const items = [{ icon: 'edit', label: canWrite ? t('calendar.ctxEdit') : t('calendar.ctxOpen'), action: () => openItem(it) }]
    if (canWrite) items.push({ icon: 'trash', label: t('calendar.delete'), danger: true, action: () => deleteItem(it) })
    ctx = { x: p.clientX, y: p.clientY, title: it.summary || t('calendar.untitled'), items }
  }

  async function deleteItem(it) {
    startDelete = true
    await openById(it.id, it.recurring ? it.recurrence : 0)
  }

  function defaultCalendar(kind) {
    const list = writableCalendars(calendars, kind)
    return (list.find((c) => c.level === 3 && !c.hidden) || list[0])?.id || 0
  }

  function create(dateKey, hour = 9, minute = 0, allDay = false, kind = 'event') {
    const cal = defaultCalendar(kind)
    if (!cal) return
    const it = emptyItem(cal, dateKey, hour, kind)
    if (kind === 'event') {
      const s = fromDateKey(dateKey)
      s.setHours(hour, minute, 0, 0)
      it.start = allDay ? dateKey : toRFC3339(s)
      it.end = allDay ? dateKey : toRFC3339(new Date(s.getTime() + 3600000))
      it.allDay = allDay
    }
    editing = it
  }

  async function createFromDoc(doc) {
    try {
      const draft = await documentDraft(doc.area, doc.path)
      if (!calendars.length) await loadCalendars()
      const cal = defaultCalendar('event')
      if (!cal) return
      const it = emptyItem(cal, draft.date, 9)
      it.summary = draft.summary
      it.allDay = true
      it.start = draft.date
      it.end = draft.date
      it.alarms = [1440]
      it.doc = draft.doc
      anchor = fromDateKey(draft.date)
      editing = it
    } catch (err) {
      error = errorText(err)
    }
  }

  async function move(it, times) {
    try {
      const full = await getObject(it.id, it.recurring ? it.recurrence : 0)
      await updateObject(it.id, {
        ...full,
        start: toRFC3339(times.start),
        end: toRFC3339(times.end),
        scope: it.recurring ? 'this' : 'all',
      })
    } catch (err) {
      error = err.code === 'conflict' ? t('calendar.conflict') : errorText(err)
    }
    refresh()
  }

  async function toggleCalendar(c) {
    try {
      await setHidden(c.id, !c.hidden)
      await loadCalendars()
      refresh()
    } catch (err) {
      error = errorText(err)
    }
  }

  async function toggleBirthdays() {
    try {
      await setHidden(0, !birthdaysInfo.hidden)
      await loadCalendars()
      refresh()
    } catch (err) {
      error = errorText(err)
    }
  }

  function saved() {
    editing = null
    // Die Adresse vom Öffnen eines Termins nicht erneut auswerten.
    if (query) navigate(calendarPath)
    refresh()
  }

  function closeEditor() {
    editing = null
    if (query) navigate(calendarPath)
  }

  function showDay(d) {
    anchor = d
    setMode('day')
  }

  function go(path) {
    drawer = false
    navigate(path)
  }

  let newItems = $derived([
    { icon: 'clock', label: t('calendar.newEvent'), action: () => create(toDateKey(anchor), 9) },
    { icon: 'checklist', label: t('calendar.newTask'), action: () => create('', 9, 0, true, 'todo') },
  ])
</script>

<AppFrame {me} {onLogout} bind:drawer>
  {#snippet sidebar()}
    <nav class="side">
      <div class="section">{t('calendar.calendars')}</div>
      {#each calendars as c (c.id)}
        <div class="cal">
          <label class="vis" title={c.hidden ? t('calendar.show') : t('calendar.hide')}>
            <input type="checkbox" checked={!c.hidden} onchange={() => toggleCalendar(c)} style="accent-color:{c.color}" />
            <span class="name">{c.name}</span>
            {#if c.level < 3}<span class="owner dim">{c.ownerName}</span>{/if}
          </label>
          <button class="icon" onclick={() => (calDialog = c)} title={t('calendar.editCalendar')}><Icon name="settings" size={16} /></button>
        </div>
      {/each}
      {#if birthdaysInfo.available}
        <div class="cal">
          <label class="vis">
            <input type="checkbox" checked={!birthdaysInfo.hidden} onchange={toggleBirthdays} style="accent-color:#F03B88" />
            <span class="name">{t('calendar.birthdays')}</span>
          </label>
          <Icon name="cake" size={16} />
        </div>
      {/if}
      <button class="item small" onclick={() => (calDialog = 'new')}><Icon name="plus" size={16} /><span>{t('calendar.newCalendar')}</span></button>
      <button class="item small" onclick={() => (setup = true)}><Icon name="devices" size={16} /><span>{t('calendar.setup')}</span></button>
    </nav>
  {/snippet}

  {#snippet toolbar()}
    <h1 class="title">{title}</h1>
    <span class="tools">
      {#if mode !== 'tasks'}
        <button class="nav" onclick={() => step(-1)} title={t('calendar.previous')} aria-label={t('calendar.previous')}><Icon name="chevron-left" size={18} /></button>
        <button onclick={today}>{t('calendar.today')}</button>
        <button class="nav" onclick={() => step(1)} title={t('calendar.next')} aria-label={t('calendar.next')}><Icon name="chevron-right" size={18} /></button>
      {/if}
      <select value={mode} onchange={(e) => setMode(e.currentTarget.value)} aria-label={t('calendar.view')}>
        {#each modes as m (m)}<option value={m}>{t('calendar.mode.' + m)}</option>{/each}
      </select>
      {#if canCreate}
        <Menu items={newItems} align="right">
          {#snippet trigger()}<span class="new accent" data-write><Icon name="plus" size={18} /><span class="lbl">{t('calendar.new')}</span></span>{/snippet}
        </Menu>
      {/if}
    </span>
  {/snippet}

  {#if error}<p class="error">{error}</p>{/if}
  <div class="board card" class:busy={loading}>
    {#if mode === 'month'}
      <MonthView {weeks} month={anchor.getMonth()} {data} {colors} onopen={openItem} oncontext={contextItem} oncreate={create} onday={showDay} onbirthday={() => navigate('/contacts')} />
    {:else if mode === 'week' || mode === 'day'}
      <WeekView {days} {data} {colors} onopen={openItem} oncontext={contextItem} oncreate={create} onmove={move} onbirthday={() => navigate('/contacts')} />
    {:else if mode === 'agenda'}
      <AgendaView {days} {data} {colors} {calendars} onopen={openItem} oncontext={contextItem} onbirthday={() => navigate('/contacts')} />
    {:else}
      <TasksView {calendars} {colors} {version} onopen={(it) => openById(it.id)} />
    {/if}
  </div>
</AppFrame>

{#if editing}
  <EventDialog item={editing} {calendars} {startDelete} onclose={() => ((startDelete = false), closeEditor())} onsaved={(...a) => ((startDelete = false), saved(...a))} />
{/if}
{#if ctx}
  <ContextMenu x={ctx.x} y={ctx.y} title={ctx.title} items={ctx.items} onclose={() => (ctx = null)} />
{/if}
{#if calDialog}
  <CalendarDialog calendar={calDialog === 'new' ? null : calDialog} {me} onclose={() => (calDialog = null)} onsaved={() => ((calDialog = null), loadCalendars(), refresh())} />
{/if}
{#if setup}
  <SetupDialog {me} birthdays={birthdaysInfo} onclose={() => (setup = false)} />
{/if}

<style>
  .side {
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .section {
    margin: 14px 12px 4px;
    color: var(--text-dim);
    font-size: 0.75rem;
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }

  .item {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    border: none;
    border-radius: 999px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .item:hover {
    background: var(--surface-2);
  }

  .item.small {
    color: var(--text-dim);
    font-size: 0.9rem;
  }

  .cal {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 2px 8px 2px 12px;
    border-radius: 999px;
  }

  .cal:hover {
    background: var(--surface-2);
  }

  .vis {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 8px;
    min-width: 0;
    margin: 0;
    padding: 6px 0;
    color: var(--text);
    cursor: pointer;
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .owner {
    font-size: 0.75rem;
  }

  .icon {
    display: inline-flex;
    padding: 6px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .title {
    overflow: hidden;
    margin: 0;
    font-size: 1.2rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tools {
    display: flex;
    flex: none;
    align-items: center;
    gap: 6px;
    margin-left: auto;
  }

  .tools select {
    width: auto;
  }

  .nav {
    display: inline-flex;
    padding: 8px;
  }

  .new {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 8px 14px;
    border-radius: 8px;
    background: var(--accent);
    color: var(--accent-text);
    font-weight: 600;
    cursor: pointer;
  }

  .board {
    display: flex;
    flex-direction: column;
    height: calc(100dvh - var(--topbar, 56px) - 24px);
    min-height: 420px;
    overflow: hidden;
    padding: 0;
  }

  .board.busy {
    opacity: 0.85;
  }

  @media (max-width: 720px) {
    .lbl {
      display: none;
    }

    .title {
      font-size: 1rem;
    }

    .new {
      padding: 8px;
    }
  }
</style>
