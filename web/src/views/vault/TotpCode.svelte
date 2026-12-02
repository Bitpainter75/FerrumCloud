<script>
  // Einmalcode eines Eintrags mit Ablauf: in der Liste klein, in der Detailleiste groß mit
  // Knopf zum Kopieren. Berechnet im Browser (lib/totp.js), jede Sekunde neu.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import { totpCode, formatCode } from '../../lib/totp.js'
  import { t } from '../../lib/i18n.js'

  let { totp, compact = false, oncopy = null } = $props()

  let code = $state('')
  let remaining = $state(0)
  let period = $state(30)
  let failed = $state(false)

  async function tick() {
    if (!totp?.secret) return
    try {
      const r = await totpCode(totp)
      code = r.code
      remaining = r.remaining
      period = r.period
      failed = false
    } catch {
      failed = true
    }
  }

  onMount(() => {
    tick()
    const id = setInterval(tick, 1000)
    return () => clearInterval(id)
  })

  $effect(() => {
    totp
    tick()
  })

  let pct = $derived(period ? remaining / period : 0)
</script>

{#if failed}
  <span class="dim">{t('vault.totpInvalid')}</span>
{:else if compact}
  <span class="mini" class:low={remaining <= 5} title={t('vault.totpCode')}>
    <span class="mono">{formatCode(code)}</span>
    <svg viewBox="0 0 20 20" class="ring" aria-hidden="true">
      <circle cx="10" cy="10" r="8" class="bg" />
      <circle cx="10" cy="10" r="8" class="fg" style:stroke-dashoffset={50.27 * (1 - pct)} />
    </svg>
  </span>
{:else}
  <span class="big" class:low={remaining <= 5}>
    <button class="plain codebtn mono" onclick={() => oncopy?.(code)} title={t('vault.copy')}>{formatCode(code)}</button>
    <svg viewBox="0 0 20 20" class="ring" aria-hidden="true">
      <circle cx="10" cy="10" r="8" class="bg" />
      <circle cx="10" cy="10" r="8" class="fg" style:stroke-dashoffset={50.27 * (1 - pct)} />
    </svg>
    <span class="dim secs">{t('vault.totpSeconds', { n: remaining })}</span>
    {#if oncopy}<button class="icon-btn" onclick={() => oncopy?.(code)} title={t('vault.copy')} aria-label={t('vault.copy')}><Icon name="copy" size={18} /></button>{/if}
  </span>
{/if}

<style>
  .mini,
  .big {
    display: inline-flex;
    flex-wrap: nowrap;
    white-space: nowrap;
    align-items: center;
    gap: 6px;
  }

  .mono {
    font-family: var(--font-mono);
    letter-spacing: 0.04em;
  }

  .mini .mono {
    color: var(--accent);
    font-size: 0.85rem;
  }

  .codebtn {
    padding: 0;
    border: none;
    background: none;
    color: var(--accent);
    font-size: 1.5rem;
    font-weight: 600;
  }

  .ring {
    width: 16px;
    height: 16px;
    transform: rotate(-90deg);
  }

  .big .ring {
    width: 22px;
    height: 22px;
  }

  .ring circle {
    fill: none;
    stroke-width: 3;
  }

  .ring .bg {
    stroke: var(--border);
  }

  .ring .fg {
    stroke: var(--accent);
    stroke-dasharray: 50.27;
    transition: stroke-dashoffset 0.9s linear;
  }

  .low .fg {
    stroke: var(--danger, #e74c3c);
  }

  .low .mono {
    color: var(--danger, #e74c3c);
  }

  .secs {
    font-size: 0.85rem;
  }

  .icon-btn {
    display: inline-grid;
    place-items: center;
    padding: 6px;
    border: none;
    background: none;
    color: var(--text-dim);
    cursor: pointer;
  }

  .icon-btn:hover {
    color: var(--accent);
  }

  .plain {
    padding: 4px 0;
    border: none;
    background: none;
    color: var(--accent);
    cursor: pointer;
  }

  .plain:hover {
    text-decoration: underline;
  }
</style>
