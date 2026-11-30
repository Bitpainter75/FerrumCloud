<script>
  // Kachel Backup (nur Administratoren): je Plan Zustand, letzter und nächster Lauf und das Alter
  // des neuesten Archivs. Ein Klick führt in die Übersicht des Abschnitts Backup.
  import Tile from './Tile.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'
  import { getOverview, planState, dotClass, relativeTime, backupPath } from '../../lib/backup.js'
  import { newestArchiveOf } from '../../lib/overview.js'

  let { version = 0 } = $props()

  let data = $state(null)
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())

  async function load() {
    try {
      data = await getOverview()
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

<Tile icon="backup" title={t('overview.backup.title')} href={backupPath('')} {loading} {error}>
  {#if data && !data.borgFound}
    <p class="ov-empty ov-err">{t('overview.backup.noBorg')}</p>
  {/if}
  {#if !data?.plans?.length}
    <p class="ov-empty">{t('overview.backup.none')}</p>
  {:else}
    <ul class="ov-list">
      {#each data.plans as p (p.id)}
        {@const st = planState(p, data.recentRuns)}
        {@const newest = newestArchiveOf(p, data.repositories)}
        <li>
          <button class="ov-row" onclick={() => navigate(backupPath(''))}>
            <span class="ov-dot {dotClass(st)}" title={t('backup.state.' + st)}></span>
            <span class="ov-main">
              <span class="ov-name">{p.name}</span>
              <span class="ov-sub">
                {#if p.running}{t('overview.backup.running')}
                {:else if p.lastRun}{t('overview.backup.last', { when: relativeTime(p.lastRun, lang) })}
                {:else}{t('overview.backup.never')}{/if}
                {#if newest} / {t('overview.backup.newest', { when: relativeTime(newest, lang) })}{/if}
              </span>
              {#if st === 'error' && p.lastError}<span class="ov-sub ov-err">{p.lastError}</span>{/if}
            </span>
            {#if p.enabled && p.nextRun}<span class="ov-side">{t('overview.backup.next', { when: relativeTime(p.nextRun, lang) })}</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</Tile>
