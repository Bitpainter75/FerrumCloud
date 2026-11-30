<script>
  // Kachel Zuletzt geändert: die neuesten Dateien aus allen Bereichen, die das Konto lesen darf,
  // darunter der Speicherplatz. Ein Klick öffnet die Datei im Betrachter der Ablage.
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import { get } from '../../lib/api.js'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { formatBytes } from '../../lib/format.js'
  import { relativeTime } from '../../lib/backup.js'
  import { getRecent, fileRoute, usedShare, diskLevel } from '../../lib/overview.js'
  import { iconFor } from '../files/icons.js'
  import { modulePath } from '../../lib/routes.js'

  let { version = 0 } = $props()

  let files = $state([])
  let usage = $state(null)
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())

  async function load() {
    try {
      const [r, u] = await Promise.all([getRecent(8), get('/m/files/usage').catch(() => null)])
      files = r || []
      usage = u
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

<Tile icon="clock" title={t('overview.recent.title')} href={modulePath('files')} {loading} {error}>
  {#if files.length === 0}
    <p class="ov-empty">{t('overview.recent.none')}</p>
  {:else}
    <ul class="ov-list">
      {#each files as f (f.area + ':' + f.path)}
        <li>
          <button class="ov-row" onclick={() => navigate(fileRoute(f.area, f.path))}>
            <Icon name={iconFor(f.name)} size={18} />
            <span class="ov-main">
              <span class="ov-name">{f.name}</span>
              <span class="ov-sub">{[f.areaName, f.path.includes('/') ? f.path.slice(0, f.path.lastIndexOf('/')) : ''].filter(Boolean).join(' / ')}</span>
            </span>
            <span class="ov-side">{relativeTime(f.modified, lang)}</span>
          </button>
        </li>
      {/each}
    </ul>
  {/if}
  {#if usage && usage.total > 0}
    <div class="storage">
      <div class="ov-bar"><span class={diskLevel(usage.total, usage.free)} style:width={usedShare(usage.total, usage.free) + '%'}></span></div>
      <div class="ov-sub">{t('files.storageUsed', { used: formatBytes(usage.total - usage.free), total: formatBytes(usage.total) })}</div>
      <div class="ov-sub">{t('files.storageMine', { used: formatBytes(usage.used) })}</div>
    </div>
  {/if}
</Tile>

<style>
  .storage {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin: 12px 8px 0;
    padding-top: 12px;
    border-top: 1px solid var(--border);
  }
</style>
