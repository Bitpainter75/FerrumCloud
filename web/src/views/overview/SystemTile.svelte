<script>
  // Kachel System (nur Administratoren), bewusst schlicht: Version, freier Platz der Datenablage
  // und der eingebundenen Bereiche, fehlgeschlagene Jobs. Ein Klick führt zur Seite System.
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText, currentLanguage } from '../../lib/i18n.js'
  import { formatBytes } from '../../lib/format.js'
  import { relativeTime } from '../../lib/backup.js'
  import { getHealth, usedShare, diskLevel } from '../../lib/overview.js'
  import { modulePath } from '../../lib/routes.js'

  let { version = 0 } = $props()

  let data = $state(null)
  let loading = $state(true)
  let error = $state('')
  let lang = $derived(currentLanguage())

  async function load() {
    try {
      data = await getHealth()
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

<Tile icon="server" title={t('overview.system.title')} href={modulePath('system')} {loading} {error}>
  {#if data}
    <div class="ov-stats">
      <span>{t('overview.system.version')} <strong>{data.version || '?'}</strong></span>
      <span>{t('overview.system.jobs', { n: data.jobsTotal || 0 })}</span>
    </div>
    {#each data.disks || [] as d (d.areaId + ':' + d.label)}
      <div class="disk">
        <div class="head">
          <Icon name={d.areaId ? 'hdd' : 'folder'} size={16} />
          <span class="ov-name" title={d.path || ''}>{d.areaId ? d.label : [t('overview.system.dataDisk'), d.label].filter(Boolean).join(', ')}</span>
          <span class="ov-side">{d.total > 0 ? t('overview.system.free', { free: formatBytes(d.free), total: formatBytes(d.total) }) : t('overview.system.unknown')}</span>
        </div>
        {#if d.total > 0}
          <div class="ov-bar"><span class={diskLevel(d.total, d.free)} style:width={usedShare(d.total, d.free) + '%'}></span></div>
        {/if}
      </div>
    {/each}
    {#if data.failedJobs?.length}
      <h3 class="sub ov-err">{t('overview.system.failed', { n: data.failedJobs.length })}</h3>
      <ul class="ov-list">
        {#each data.failedJobs as j (j.name)}
          <li class="ov-row">
            <span class="ov-dot error"></span>
            <span class="ov-main"><span class="ov-name">{j.name}</span>{#if j.error}<span class="ov-sub">{j.error}</span>{/if}</span>
            <span class="ov-side">{relativeTime(j.at, lang)}</span>
          </li>
        {/each}
      </ul>
    {:else}
      <p class="ov-empty ok"><Icon name="check" size={16} /> {t('overview.system.allOk')}</p>
    {/if}
  {/if}
</Tile>

<style>
  .disk {
    display: flex;
    flex-direction: column;
    gap: 5px;
    margin: 0 8px 12px;
  }

  .head {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .head .ov-name {
    flex: 1;
    min-width: 0;
  }

  .sub {
    margin: 12px 8px 4px;
    font-size: 0.78rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .ok {
    display: flex;
    align-items: center;
    gap: 6px;
  }
</style>
