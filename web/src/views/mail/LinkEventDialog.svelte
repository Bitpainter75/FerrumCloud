<script>
  // Mail mit einem vorhandenen Termin verknüpfen: Termine der letzten 30 und der nächsten 180
  // Tage, Suche über Titel und Ort; ein Klick hängt den Verweis an.
  import { onMount, untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { getEvents, linkMail, linkCandidates, formatRange, parseTime, addDays } from '../../lib/calendar.js'
  import { listnav } from '../../lib/listnav.js'

  // link: {account, messageId, subject}
  let { link, onclose, onlinked } = $props()
  const target = untrack(() => link)

  let items = $state([])
  let q = $state('')
  let error = $state('')
  let loading = $state(true)
  let busy = $state(false)
  let lang = $derived(currentLanguage())
  let list = $derived(linkCandidates(items, q))

  onMount(async () => {
    try {
      const now = new Date()
      const res = await getEvents(addDays(now, -30), addDays(now, 180))
      items = res.items || []
    } catch (err) {
      error = errorText(err)
    } finally {
      loading = false
    }
  })

  async function pick(it) {
    busy = true
    error = ''
    try {
      await linkMail(it.id, target)
      onlinked?.(it)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  function day(it) {
    const s = parseTime(it.start, it.allDay)
    return s ? s.toLocaleDateString(lang, { weekday: 'short', day: 'numeric', month: 'short', year: 'numeric' }) : ''
  }
</script>

<Dialog title={t('mailclient.linkEvent')} {onclose} wide>
  <p class="dim small">{t('mailclient.linkEventHint', { subject: target.subject || target.messageId })}</p>
  <input class="search" type="search" placeholder={t('mailclient.linkEventSearch')} bind:value={q} />
  {#if error}<p class="error">{error}</p>{/if}
  {#if loading}
    <p class="dim">{t('app.loading')}</p>
  {:else if !list.length}
    <p class="dim">{t('mailclient.linkEventNone')}</p>
  {:else}
    <ul class="events" use:listnav={{ activate: false }}>
      {#each list as it (it.id)}
        <li>
          <button type="button" data-nav disabled={busy} onclick={() => pick(it)}>
            <Icon name="calendar" size={16} />
            <span class="grow"><strong>{it.summary || t('calendar.untitled')}</strong>{#if it.location}<span class="dim">{' '}{it.location}</span>{/if}</span>
            <span class="dim small">{day(it)} {it.allDay ? '' : formatRange(it, lang)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</Dialog>

<style>
  .search {
    margin: 8px 0 10px;
  }

  .events {
    list-style: none;
    margin: 0;
    padding: 0;
    max-height: 55vh;
    overflow: auto;
  }

  .events button {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 8px 10px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .events button:hover {
    background: var(--surface-2);
  }

  .grow {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .small {
    font-size: 0.85rem;
  }
</style>
