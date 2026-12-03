<script>
  // Karte für eine Einladung in einer Mail (Etappe 3): Datum, Ort, Organisator und Teilnehmer,
  // bei einer Einladung Zusagen, Vielleicht und Absagen mit Wahl des Kalenders, bei einer
  // Antwort auf eine eigene Einladung "Im Termin übernehmen", bei einer Absage "Aus dem
  // Kalender entfernen". Ob die Mail einen vorhandenen Termin ändern darf, entscheidet der
  // Server (nur der Organisator, bei Antworten der antwortende Teilnehmer).
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { formatDateTime } from '../../lib/format.js'
  import { answerInvite, inviteKind, partstatKey, eventCalendars, inviteWhen, displayAddress } from '../../lib/mailclient.js'

  let { invite, account, folder, uid, onchanged } = $props()

  let calendars = $state([])
  let calendarId = $state(0)
  let busy = $state(false)
  let error = $state('')
  let note = $state('')

  let kind = $derived(inviteKind(invite))

  onMount(async () => {
    if (kind !== 'request' || invite.objectId) return
    try {
      calendars = eventCalendars(await get('/m/calendar/calendars'))
      calendarId = calendars[0]?.id || 0
    } catch {
      calendars = []
    }
  })

  async function act(action) {
    busy = true
    error = ''
    note = ''
    try {
      const res = await answerInvite(account, { folder, uid, action, calendarId: Number(calendarId) || 0 })
      if (res.warnings?.includes('reply_not_sent')) note = t('mailclient.invite.replyNotSent')
      else if (kind === 'request') note = t('mailclient.invite.answered')
      else note = t('mailclient.invite.applied')
      onchanged?.(res.invite)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  const fmt = (s) => formatDateTime(s)
</script>

<section class="invite">
  <div class="top">
    <Icon name="calendar" size={18} />
    <strong class="grow">
      {#if kind === 'reply'}{t('mailclient.invite.reply')}{:else if kind === 'cancel'}{t('mailclient.invite.cancel')}{:else}{t('mailclient.invite.request')}{/if}
    </strong>
    {#if invite.myStatus && kind === 'request'}<span class="pill">{t(partstatKey(invite.myStatus))}</span>{/if}
  </div>
  <div class="what">{invite.summary || t('mailclient.noSubject')}</div>
  <div class="facts">
    <div><span class="k">{t('mailclient.invite.when')}</span> {inviteWhen(invite, fmt)}{#if invite.recurring}{' '}<span class="dim">({t('mailclient.invite.recurring')})</span>{/if}</div>
    {#if invite.location}<div><span class="k">{t('mailclient.invite.where')}</span> {invite.location}</div>{/if}
    {#if invite.organizer?.email}<div><span class="k">{t('mailclient.invite.organizer')}</span> {displayAddress({ name: invite.organizer.name, addr: invite.organizer.email })}</div>{/if}
    {#if kind === 'reply' && invite.replier}
      <div><span class="k">{t('mailclient.invite.answer')}</span> {displayAddress({ name: invite.replier.name, addr: invite.replier.email })}: <strong>{t(partstatKey(invite.replier.status))}</strong></div>
    {:else if invite.attendees?.length}
      <div class="who">
        <span class="k">{t('mailclient.invite.attendees')}</span>
        {#each invite.attendees as a (a.email)}<span class="att" title={t(partstatKey(a.status))}>{a.name || a.email}<span class="st st-{(a.status || 'needs-action').toLowerCase()}"></span></span>{/each}
      </div>
    {/if}
  </div>

  {#if invite.outdated}<p class="dim small">{t('mailclient.invite.outdated')}</p>{/if}
  {#if !invite.canApply}
    <p class="warn small">{kind === 'reply' ? t('mailclient.invite.notApplicableReply') : t('mailclient.invite.notFromOrganizer')}</p>
  {:else}
    <div class="actions">
      {#if kind === 'request'}
        {#if !invite.objectId && calendars.length > 1}
          <select bind:value={calendarId} aria-label={t('mailclient.invite.calendar')}>
            {#each calendars as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
          </select>
        {/if}
        <button class="accent" disabled={busy} onclick={() => act('accept')}><Icon name="check" size={16} /> {t('mailclient.invite.accept')}</button>
        <button disabled={busy} onclick={() => act('tentative')}>{t('mailclient.invite.tentative')}</button>
        <button disabled={busy} onclick={() => act('decline')}><Icon name="close" size={16} /> {t('mailclient.invite.decline')}</button>
      {:else if kind === 'reply'}
        <button class="accent" disabled={busy} onclick={() => act('apply')}>{t('mailclient.invite.applyReply')}</button>
      {:else}
        <button disabled={busy} onclick={() => act('apply')}><Icon name="trash" size={16} /> {t('mailclient.invite.applyCancel')}</button>
      {/if}
    </div>
  {/if}
  {#if note}<p class="ok small">{note}</p>{/if}
  {#if error}<p class="error small">{error}</p>{/if}
</section>

<style>
  .invite {
    margin: 10px 16px 0;
    padding: 12px 14px;
    border: 1px solid var(--border);
    border-left: 3px solid var(--accent);
    border-radius: 8px;
    background: var(--surface-2);
  }

  .top {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .grow {
    flex: 1;
  }

  .pill {
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--accent-soft, var(--surface));
    font-size: 0.8rem;
  }

  .what {
    margin: 6px 0 4px;
    font-size: 1.05rem;
    font-weight: 600;
    overflow-wrap: anywhere;
  }

  .facts {
    display: flex;
    flex-direction: column;
    gap: 2px;
    font-size: 0.9rem;
  }

  .k {
    display: inline-block;
    min-width: 90px;
    color: var(--text-dim);
  }

  .who {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 8px;
    align-items: center;
  }

  .att {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .st {
    display: inline-block;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--text-dim);
  }

  .st-accepted {
    background: #22c55e;
  }

  .st-declined {
    background: #e74c3c;
  }

  .st-tentative {
    background: #facc15;
  }

  .actions {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
    margin-top: 10px;
  }

  .actions button {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .small {
    margin: 6px 0 0;
    font-size: 0.85rem;
  }

  .warn {
    color: var(--text-dim);
  }

  .ok {
    color: var(--accent-text, var(--text));
  }

  /* Auf dem Handy enger, damit für den Inhalt der Mail mehr Platz bleibt. */
  @media (max-width: 900px) {
    .invite {
      margin: 6px 10px 0;
      padding: 8px 10px;
    }

    .what {
      margin: 4px 0 2px;
      font-size: 0.98rem;
    }

    .facts {
      font-size: 0.85rem;
    }

    .k {
      min-width: 72px;
    }
  }
</style>
