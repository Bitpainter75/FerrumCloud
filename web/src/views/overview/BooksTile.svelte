<script>
  // Kachel Weiterlesen: angefangene Bücher, zuletzt gelesene zuerst, mit Fortschritt. Ein Klick
  // öffnet das Buch im Leser der Ablage.
  import Tile from './Tile.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { relativeTime } from '../../lib/backup.js'
  import { fileRoute } from '../../lib/overview.js'
  import { getLibrary, percent, booksPath } from '../../lib/books.js'

  let { version = 0 } = $props()

  let books = $state([])
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())

  async function load() {
    try {
      const res = await getLibrary({ status: 'reading', sort: 'read' })
      books = (res.items || []).slice(0, 6)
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
</script>

<Tile icon="book" title={t('overview.books.title')} href={booksPath} {loading} {error}>
  {#if books.length === 0}
    <p class="ov-empty">{t('overview.books.none')}</p>
  {:else}
    <ul class="ov-list">
      {#each books as b (b.areaId + ':' + b.path)}
        <li>
          <button class="ov-row" onclick={() => navigate(fileRoute(b.areaId, b.path))}>
            <span class="pct">{percent(b.fraction)} %</span>
            <span class="ov-main">
              <span class="ov-name">{b.title}</span>
              <span class="ov-sub">{b.author}</span>
            </span>
            <span class="ov-side">{relativeTime(b.lastRead, lang)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</Tile>

<style>
  .pct {
    min-width: 40px;
    color: var(--accent);
    font-variant-numeric: tabular-nums;
    font-size: 0.85rem;
  }
</style>
