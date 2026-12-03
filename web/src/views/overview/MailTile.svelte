<script>
  // Kachel Neueste Mails: die neuesten Mails aus den Posteingängen aller Postfächer, ungelesene
  // fett. Ein Klick öffnet die Mail im Mail-Client.
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { getLatestMails, getMessage, mailPath, mailOpenPath, latestRequest } from '../../lib/mailclient.js'
  import { mailCache, pickNewToPrefetch, prefetchMessages, prefetchAllowed } from '../../lib/mailcache.js'
  import { offline } from '../../lib/offlinestore.svelte.js'

  let { version = 0 } = $props()

  let items = $state([])
  let failed = $state(0)
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())

  async function load() {
    try {
      const res = await getLatestMails(8)
      items = res.items || []
      failed = (res.failed || []).length
      error = ''
      prefetchNew()
    } catch (err) {
      error = errorText(err)
    } finally {
      loading = false
    }
  }

  // Die neuesten ungelesenen Mails vorab in den Speicher des Mail-Clients (ohne markSeen,
  // niedrige Priorität; nur bei sichtbarer Seite, nicht offline, nicht mit Datensparen).
  const newReq = latestRequest()
  function prefetchNew() {
    const ok = prefetchAllowed({
      offline: offline.active,
      saveData: !!globalThis.navigator?.connection?.saveData,
      visible: document.visibilityState === 'visible',
    })
    if (!ok) return
    const list = pickNewToPrefetch(items, mailCache)
    if (!list.length) return
    const tok = newReq.begin()
    prefetchMessages(list, mailCache, {
      signal: tok.signal,
      fetchOne: (e, signal) => getMessage(e.account, e.folder, e.uid, { signal, priority: 'low', prefetch: true }),
      keep: () => newReq.current(tok),
    }).catch(() => {})
  }
  $effect(() => () => newReq.cancel())

  $effect(() => {
    version
    load()
  })

  // Neue Mails sofort: meldet der Server eine Änderung im Posteingang, lädt die Kachel nach.
  $effect(() => {
    const on = () => load()
    window.addEventListener('fnx-mail-changed', on)
    return () => window.removeEventListener('fnx-mail-changed', on)
  })

  function when(sec) {
    if (!sec) return ''
    const d = new Date(sec * 1000)
    const today = new Date()
    return d.toDateString() === today.toDateString()
      ? d.toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit' })
      : d.toLocaleDateString(lang, { day: '2-digit', month: '2-digit' })
  }
</script>

<Tile icon="mail" title={t('overview.mail.title')} href={mailPath} {loading} {error}>
  {#if items.length === 0}
    <p class="ov-empty">{failed ? t('overview.mail.failed') : t('overview.mail.none')}</p>
  {:else}
    <ul class="ov-list">
      {#each items as m (m.account + ':' + m.uid)}
        <li>
          <button class="ov-row" class:unread={!m.seen} onclick={() => navigate(mailOpenPath(m.account, 'INBOX', m.uid))}>
            <span class="ov-main">
              <span class="ov-name">{m.fromName || m.fromAddr || t('mailclient.noSender')}</span>
              <span class="ov-sub">{m.subject || t('mailclient.noSubject')}</span>
            </span>
            <span class="ov-side">
              {when(m.date)}
              {#if m.attachment}<br /><Icon name="paperclip" size={12} />{/if}
            </span>
          </button>
        </li>
      {/each}
    </ul>
    {#if failed}<p class="ov-empty small">{t('overview.mail.someFailed')}</p>{/if}
  {/if}
</Tile>

<style>
  .unread .ov-name {
    font-weight: 700;
  }

  .unread .ov-name::before {
    content: '';
    display: inline-block;
    width: 7px;
    height: 7px;
    margin-right: 6px;
    border-radius: 50%;
    background: var(--accent);
    vertical-align: middle;
  }

  .small {
    font-size: 0.8rem;
  }
</style>
