<script>
  // Seite "Bereiche" unter Einstellungen (/m/areas, nur Administratoren): gemeinsame Bereiche und
  // Serverordner verwalten, Zugriff vergeben. Aktualisieren und "Alles neu einlesen" in der Leiste.
  import Icon from './Icon.svelte'
  import PageBar from './PageBar.svelte'
  import AreaAdminPanel from './files/AreaAdminPanel.svelte'
  import { t } from '../lib/i18n.js'

  let { me } = $props()
  let panel = $state()
</script>

<PageBar icon="layers" title={t('files.areas')}>
  {#snippet tools()}
    <button title={t('files.refresh')} onclick={() => panel?.load()}><Icon name="refresh" size={18} /></button>
    <button title={t('files.rescan')} data-write onclick={() => panel?.rescan()}><Icon name="search" size={18} /><span class="lbl">{t('files.rescan')}</span></button>
  {/snippet}
</PageBar>
{#if me?.isAdmin}
  <p class="dim">{t('files.areasHint')}</p>
  <AreaAdminPanel bind:this={panel} />
{:else}
  <p class="dim">{t('notfound')}</p>
{/if}
