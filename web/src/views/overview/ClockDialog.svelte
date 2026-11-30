<script>
  // Einstellung der Uhr: zweite Zeitzone (IANA-Name, so wie der Browser sie kennt) und ein
  // frei wählbarer Name dafür.
  import { untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { timeZones, zoneCity } from '../../lib/clock.js'
  import { widgets, saveWidgetConfig } from '../../lib/widgetstore.svelte.js'

  let { onclose } = $props()

  const zones = timeZones()
  let zone = $state(untrack(() => widgets.config?.secondZone || ''))
  let label = $state(untrack(() => widgets.config?.secondLabel || ''))
  let filter = $state('')
  let busy = $state(false)
  let error = $state('')

  let shown = $derived.by(() => {
    const q = filter.trim().toLowerCase().replace(/\s+/g, '_')
    const list = q ? zones.filter((z) => z.toLowerCase().includes(q)) : zones
    // Die gewählte Zone bleibt sichtbar, auch wenn der Filter sie nicht trifft.
    return zone && !list.includes(zone) ? [zone, ...list] : list
  })

  async function save() {
    busy = true
    error = ''
    try {
      await saveWidgetConfig({ secondZone: zone, secondLabel: zone ? label.trim() : '' })
      onclose?.()
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('clock.settingsTitle')} {onclose}>
  <label class="field">
    <span>{t('clock.zoneFilter')}</span>
    <input type="search" bind:value={filter} placeholder="Europe/London" />
  </label>
  <label class="field">
    <span>{t('clock.secondZone')}</span>
    <select bind:value={zone} size="8">
      <option value="">{t('clock.none')}</option>
      {#each shown as z (z)}<option value={z}>{z.replace(/_/g, ' ')}</option>{/each}
    </select>
  </label>
  <label class="field">
    <span>{t('clock.label')}</span>
    <input type="text" bind:value={label} maxlength="60" placeholder={zone ? zoneCity(zone) : ''} disabled={!zone} />
  </label>
  {#if error}<p class="error">{error}</p>{/if}
  {#snippet actions()}
    <button onclick={() => onclose?.()} disabled={busy}>{t('widgets.cancel')}</button>
    <button class="accent" onclick={save} disabled={busy}>{t('widgets.save')}</button>
  {/snippet}
</Dialog>

<style>
  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    margin: 0 0 12px;
  }

  .field span {
    color: var(--text-dim);
    font-size: 0.85rem;
  }
</style>
