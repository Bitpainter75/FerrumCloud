<script>
  // Hinweis oben in der Seite, wenn Wiederherstellungscodes fehlen oder knapp werden. Für Konten
  // ohne Codes (aus der Zeit davor) lässt er sich in diesem Browser wegklicken; bei knappen oder
  // verbrauchten Codes nur für diese Sitzung.
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.js'
  import { recoveryHint } from '../lib/recovery.js'

  let { me, onopen } = $props()

  function storageFor(hint) {
    try {
      return hint === 'none' ? localStorage : sessionStorage
    } catch {
      return null
    }
  }

  let hint = $derived(recoveryHint(me))
  let key = $derived(`fnx-recovery-hint-${me?.id}-${hint}`)
  let dismissed = $state({})

  let hidden = $derived.by(() => {
    if (!hint || dismissed[key]) return true
    try {
      return storageFor(hint)?.getItem(key) === '1'
    } catch {
      return false
    }
  })

  function dismiss() {
    dismissed = { ...dismissed, [key]: true }
    try {
      storageFor(hint)?.setItem(key, '1')
    } catch {
      // Ohne Speicher gilt das Wegklicken nur bis zum Neuladen.
    }
  }
</script>

{#if !hidden}
  <div class="banner" role="status">
    <Icon name="key" />
    <span class="text">
      {#if hint === 'none'}{t('recovery.bannerNone')}
      {:else if hint === 'empty'}{t('recovery.bannerEmpty')}
      {:else}{t('recovery.bannerLow', { n: me.recoveryLeft })}{/if}
    </span>
    <button class="accent" onclick={onopen}>{t('recovery.bannerAction')}</button>
    <button class="icon-btn" onclick={dismiss} aria-label={t('recovery.dismiss')} title={t('recovery.dismiss')}><Icon name="close" size={16} /></button>
  </div>
{/if}

<style>
  .banner {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
    margin: var(--gap-edge, 12px) var(--gap-edge, 12px) 0;
    padding: 10px 14px;
    border-radius: 10px;
    background: var(--accent-soft, var(--surface-2));
    color: var(--text);
  }

  .banner > :global(svg) {
    flex: none;
    color: var(--accent);
  }

  .text {
    flex: 1 1 220px;
  }

  .icon-btn {
    border: none;
    background: none;
    padding: 6px;
    color: var(--text-dim);
    display: inline-flex;
  }
</style>
