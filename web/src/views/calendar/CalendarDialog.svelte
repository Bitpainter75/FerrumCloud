<script>
  // Einen Kalender anlegen oder bearbeiten: Name, Farbe, Art, Freigaben an andere Konten (lesen
  // oder schreiben), Import und Export als .ics, löschen. Freigaben und Löschen nur für den
  // Besitzer; ein geteilter Kalender zeigt nur Besitzer und Export.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { get } from '../../lib/api.js'
  import { t, errorText } from '../../lib/i18n.js'
  import { askConfirm } from '../../lib/ask.svelte.js'
  import { accentColors } from '../../lib/theme.js'
  import { createCalendar, updateCalendar, deleteCalendar, setShares, exportUrl, importCalendar } from '../../lib/calendar.js'

  let { calendar = null, me, onclose, onsaved } = $props()

  // Anfangswerte einmal aus dem Kalender; danach eigene Felder.
  const init = untrack(() => calendar)

  const isNew = !init
  const owner = isNew || init.level === 3
  let name = $state(init?.name || '')
  let color = $state(init?.color || accentColors[4])
  let kind = $state(init?.kind || 'both')
  let description = $state(init?.description || '')
  let shares = $state((init?.shares || []).map((s) => ({ ...s })))
  let users = $state([])
  let addUser = $state('')
  let error = $state('')
  let info = $state('')
  let busy = $state(false)
  let fileInput = $state(null)

  onMount(async () => {
    if (!owner || isNew) return
    const p = await get('/m/files/principals').catch(() => ({ users: [] }))
    users = (p.users || []).filter((u) => u.id !== me.id)
  })

  let addable = $derived(users.filter((u) => !shares.some((s) => s.userId === u.id)))

  async function save(e) {
    e.preventDefault()
    busy = true
    error = ''
    try {
      if (isNew) {
        await createCalendar({ name, color, kind, description })
      } else if (owner) {
        await updateCalendar(calendar.id, { name, color, kind, description })
        await setShares(calendar.id, shares.map((s) => ({ userId: s.userId, level: Number(s.level) })))
      }
      onsaved?.()
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  function add() {
    const u = users.find((x) => x.id === Number(addUser))
    if (!u) return
    shares = [...shares, { userId: u.id, name: u.name, level: 1 }]
    addUser = ''
  }

  async function remove() {
    if (!(await askConfirm(t('calendar.deleteCalendarConfirm', { name: calendar.name }), { danger: true }))) return
    busy = true
    try {
      await deleteCalendar(calendar.id)
      onsaved?.()
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  async function onfile(e) {
    const file = e.currentTarget.files?.[0]
    e.currentTarget.value = ''
    if (!file) return
    busy = true
    error = ''
    try {
      const res = await importCalendar(calendar.id, file)
      info = t('calendar.imported', { n: res.imported, skipped: res.skipped, failed: res.failed })
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={isNew ? t('calendar.newCalendar') : calendar.name} {onclose} wide>
  <form id="cal-form" onsubmit={save}>
    {#if owner}
      <label for="cal-name">{t('calendar.name')}</label>
      <input id="cal-name" bind:value={name} required maxlength="100" />

      <span class="label">{t('calendar.color')}</span>
      <div class="colors">
        {#each accentColors as c (c)}
          <button type="button" class="swatch" class:on={color.toLowerCase() === c.toLowerCase()} style="background:{c}" onclick={() => (color = c)} aria-label={c}></button>
        {/each}
      </div>

      <label for="cal-kind">{t('calendar.kind')}</label>
      <select id="cal-kind" bind:value={kind}>
        <option value="both">{t('calendar.kindBoth')}</option>
        <option value="event">{t('calendar.kindEvent')}</option>
        <option value="todo">{t('calendar.kindTodo')}</option>
      </select>

      <label for="cal-desc">{t('calendar.description')}</label>
      <input id="cal-desc" bind:value={description} />

      {#if !isNew}
        <span class="label">{t('calendar.shares')}</span>
        <p class="dim small">{t('calendar.sharesHint')}</p>
        {#each shares as s, i (s.userId)}
          <div class="share">
            <span class="grow">{s.name}</span>
            <select bind:value={s.level} aria-label={t('calendar.shareLevel')}>
              <option value={1}>{t('calendar.levelRead')}</option>
              <option value={2}>{t('calendar.levelWrite')}</option>
            </select>
            <button type="button" class="icon" onclick={() => (shares = shares.filter((_, j) => j !== i))} aria-label={t('calendar.remove')}><Icon name="close" size={16} /></button>
          </div>
        {/each}
        {#if addable.length}
          <div class="share">
            <select bind:value={addUser} class="grow" aria-label={t('calendar.addShare')}>
              <option value="">{t('calendar.addShare')}</option>
              {#each addable as u (u.id)}<option value={u.id}>{u.name}</option>{/each}
            </select>
            <button type="button" onclick={add} disabled={!addUser}>{t('calendar.add')}</button>
          </div>
        {/if}
      {/if}
    {:else}
      <p>{t('calendar.sharedBy', { name: calendar.ownerName })}</p>
      <p class="dim">{calendar.level >= 2 ? t('calendar.levelWrite') : t('calendar.levelRead')}</p>
    {/if}
  </form>

  {#if !isNew}
    <div class="io">
      <a class="button" href={exportUrl(calendar.id)} download><Icon name="download" size={16} /> {t('calendar.export')}</a>
      {#if calendar.level >= 2}
        <button type="button" onclick={() => fileInput?.click()} disabled={busy}><Icon name="upload" size={16} /> {t('calendar.import')}</button>
        <input type="file" accept=".ics,text/calendar" hidden bind:this={fileInput} onchange={onfile} />
      {/if}
    </div>
  {/if}
  {#if info}<p class="dim">{info}</p>{/if}
  {#if error}<p class="error">{error}</p>{/if}

  {#snippet actions()}
    {#if !isNew && owner}
      <button class="left danger-text" type="button" onclick={remove} disabled={busy}><Icon name="trash" size={16} /> {t('calendar.deleteCalendar')}</button>
    {/if}
    <button type="button" onclick={onclose}>{owner ? t('calendar.cancel') : t('calendar.close')}</button>
    {#if owner}<button class="accent" type="submit" form="cal-form" disabled={busy}>{t('calendar.save')}</button>{/if}
  {/snippet}
</Dialog>

<style>
  form {
    display: flex;
    flex-direction: column;
  }

  label,
  .label {
    margin: 12px 0 4px;
    color: var(--text-dim);
    font-size: 0.9rem;
  }

  label:first-child {
    margin-top: 0;
  }

  form > input,
  form > select {
    margin: 0;
  }

  .colors {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .swatch {
    width: 28px;
    height: 28px;
    padding: 0;
    border: 2px solid transparent;
    border-radius: 50%;
  }

  .swatch.on {
    border-color: var(--text);
  }

  .share {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 6px;
  }

  .share select {
    width: auto;
  }

  .grow {
    flex: 1;
    min-width: 0;
  }

  .share select.grow {
    width: 100%;
  }

  .icon {
    display: inline-flex;
    padding: 6px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .small {
    margin: 0 0 4px;
    font-size: 0.85rem;
  }

  .io {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 16px;
  }

  .button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 9px 16px;
    border: 1px solid var(--border);
    border-radius: 8px;
    color: var(--text);
    text-decoration: none;
  }

  .left {
    margin-right: auto;
  }
</style>
