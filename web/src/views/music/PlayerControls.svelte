<script>
  // Bedienung des Players, gemeinsam für Leiste, Volldarstellung und Miniplayer. parts wählt,
  // was erscheint: "transport" (zurück, abspielen, weiter), "stop", "modes" (Zufall,
  // Wiederholen), "volume".
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { player, togglePlay, next, previous, stop, toggleShuffle, cycleRepeat, setVolume, toggleMute } from '../../lib/player.svelte.js'
  import { rangeFill } from '../../lib/range.js'

  let { parts = ['transport'], big = false } = $props()
  const has = (p) => parts.includes(p)
</script>

<div class="ctl" class:big>
  {#if has('modes')}
    <button class="ib" class:on={player.shuffle} title={t('music.shuffle')} aria-label={t('music.shuffle')} aria-pressed={player.shuffle} onclick={toggleShuffle}><Icon name="shuffle" size={18} /></button>
    <button class="ib" class:on={player.repeat !== 'off'} title={t('music.repeat.' + player.repeat)} aria-label={t('music.repeat.' + player.repeat)} onclick={cycleRepeat}>
      <Icon name={player.repeat === 'one' ? 'repeat-one' : 'repeat'} size={18} />
    </button>
  {/if}
  {#if has('transport')}
    <button class="ib" title={t('music.previous')} aria-label={t('music.previous')} onclick={previous}><Icon name="skip-back" size={big ? 22 : 18} /></button>
    {#if has('stop')}
      <button class="ib" title={t('music.stop')} aria-label={t('music.stop')} onclick={stop}><Icon name="stop" size={big ? 20 : 16} /></button>
    {/if}
    <button class="ib play" title={player.playing ? t('music.pause') : t('music.play')} aria-label={player.playing ? t('music.pause') : t('music.play')} onclick={togglePlay}>
      <Icon name={player.playing ? 'pause' : 'play'} size={big ? 26 : 20} />
    </button>
    <button class="ib" title={t('music.next')} aria-label={t('music.next')} onclick={next}><Icon name="skip-forward" size={big ? 22 : 18} /></button>
  {/if}
  {#if has('volume')}
    <span class="vol">
      <button class="ib" title={player.muted ? t('music.unmute') : t('music.mute')} aria-label={player.muted ? t('music.unmute') : t('music.mute')} onclick={toggleMute}>
        <Icon name={player.muted || player.volume === 0 ? 'volume-x' : 'volume'} size={18} />
      </button>
      <input type="range" min="0" max="1" step="0.01" value={player.muted ? 0 : player.volume} style:--pct-n={player.muted ? 0 : rangeFill(player.volume, 0, 1)} oninput={(e) => setVolume(Number(e.currentTarget.value))} aria-label={t('music.volume')} />
    </span>
  {/if}
</div>

<style>
  .ctl {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .ib {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    padding: 0;
    border: none;
    border-radius: 50%;
    background: none;
    color: var(--text);
  }

  .ib:hover {
    background: var(--surface-2);
  }

  .ib.on {
    color: var(--accent);
  }

  .ib.play {
    width: 40px;
    height: 40px;
    background: var(--accent);
    color: var(--accent-text);
  }

  .big .ib {
    width: 44px;
    height: 44px;
  }

  .big .ib.play {
    width: 56px;
    height: 56px;
  }

  .vol {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }

  .vol input {
    width: 96px;
    accent-color: var(--accent);
  }
</style>
