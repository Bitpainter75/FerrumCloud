<script>
  // Kachel Beobachten: ungesehene Änderungen und Fehler in Zahlen, darunter die Beobachtungen,
  // ungesehene und fehlerhafte zuerst. Ein Klick öffnet die Beobachtung.
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { getSummary, listWatches, watchPath, watchState } from '../../lib/watch.js'
  import { relativeTime } from '../../lib/backup.js'
  import { sortWatchesForTile } from '../../lib/overview.js'

  let { version = 0 } = $props()

  let summary = $state(null)
  let watches = $state([])
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())
  let shown = $derived(sortWatchesForTile(watches).slice(0, 6))

  async function load() {
    try {
      const [s, ws] = await Promise.all([getSummary(), listWatches()])
      summary = s
      watches = ws || []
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

  const dot = (w) => (w.unseen ? 'unseen' : { error: 'error', ok: 'ok' }[watchState(w)] || 'idle')
</script>

<Tile icon="eye" title={t('overview.watch.title')} href={watchPath()} {loading} {error} badge={summary?.unseen ? String(summary.unseen) : ''}>
  {#if watches.length === 0}
    <p class="ov-empty">{t('overview.watch.none')}</p>
  {:else}
    <div class="ov-stats">
      <span>{t('overview.watch.unseen', { n: summary?.unseen || 0 })}</span>
      {#if summary?.errors}<span class="ov-err">{t('overview.watch.errors', { n: summary.errors })}</span>{/if}
    </div>
    <ul class="ov-list">
      {#each shown as w (w.id)}
        <li>
          <button class="ov-row" onclick={() => navigate(watchPath(w.id))}>
            <Icon name={w.kind === 'release' ? 'tag' : 'globe'} size={18} />
            <span class="ov-main">
              <span class="ov-name">{w.name}</span>
              {#if w.lastError}
                <span class="ov-sub ov-err">{w.lastError}</span>
              {:else}
                <span class="ov-sub">{w.current || ''}</span>
              {/if}
            </span>
            <span class="ov-side">{w.lastChange ? relativeTime(w.lastChange, lang) : ''}</span>
            <span class="ov-dot {dot(w)}" title={w.unseen ? t('watch.unseen') : t('watch.state.' + watchState(w))}></span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</Tile>
