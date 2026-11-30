<script>
  // Fortschritt des laufenden Titels, ziehbar. thin zeigt nur eine dünne Linie (Miniplayer).
  import { t } from '../../lib/i18n.js'
  import { formatTime } from '../../lib/music.js'
  import { player, seek } from '../../lib/player.svelte.js'
  import { rangeFill } from '../../lib/range.js'

  let { thin = false, times = true } = $props()

  // Während des Ziehens zeigt der Regler den gezogenen Wert, gesprungen wird beim Loslassen.
  let dragging = $state(false)
  let dragValue = $state(0)
  let value = $derived(dragging ? dragValue : player.position)
  let max = $derived(player.duration || 0)
</script>

{#if thin}
  <span class="thin" aria-hidden="true"><span style:width={max ? Math.min(100, (100 * player.position) / max) + '%' : '0'}></span></span>
{:else}
  <div class="prog">
    {#if times}<span class="time">{formatTime(value)}</span>{/if}
    <input
      type="range"
      min="0"
      max={max || 1}
      step="0.5"
      {value}
      disabled={!max}
      style:--pct-n={rangeFill(value, 0, max || 1)}
      aria-label={t('music.position')}
      oninput={(e) => {
        dragging = true
        dragValue = Number(e.currentTarget.value)
      }}
      onchange={(e) => {
        dragging = false
        seek(Number(e.currentTarget.value))
      }}
    />
    {#if times}<span class="time">{formatTime(max)}</span>{/if}
  </div>
{/if}

<style>
  .prog {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
  }

  .prog input {
    flex: 1;
    min-width: 0;
    accent-color: var(--accent);
  }

  .time {
    font-size: 0.78rem;
    color: var(--text-dim);
    font-variant-numeric: tabular-nums;
    min-width: 38px;
    text-align: center;
  }

  .thin {
    display: block;
    height: 3px;
    border-radius: 2px;
    background: var(--surface-2);
    overflow: hidden;
  }

  .thin span {
    display: block;
    height: 100%;
    background: var(--accent);
  }
</style>
