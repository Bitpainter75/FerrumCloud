<script>
  // Miniplayer: schmale Leiste wie in FerrumKix (Cover klein, Bedienung, Titel mit dünner
  // Fortschrittslinie, Zeit, Lautstärke). pip: läuft in einem eigenen Fenster (Document
  // Picture-in-Picture); sonst schwebt er verschiebbar in der Ecke der Seite (Ziehen am Cover).
  import Icon from '../Icon.svelte'
  import CoverArt from './CoverArt.svelte'
  import Progress from './Progress.svelte'
  import PlayerControls from './PlayerControls.svelte'
  import { t } from '../../lib/i18n.js'
  import { formatTime, albumDirOf } from '../../lib/music.js'
  import { player, currentTrack } from '../../lib/player.svelte.js'

  let { pip = false, onexpand, onclose, ondragstart = null } = $props()
  let cur = $derived(currentTrack())
</script>

<div class="mini" class:pip>
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <span class="cv" class:grab={!!ondragstart} onpointerdown={(e) => ondragstart?.(e)}>
    {#if cur}<CoverArt area={cur.area} dir={cur.source === 'lyrion' ? '' : albumDirOf(cur.path).dir} track={cur} size={128} />{/if}
  </span>
  <PlayerControls parts={['transport']} />
  <button class="who" onclick={() => onexpand?.()} title={t('music.expand')}>
    <span class="tt">{cur ? cur.title || cur.name : ''}</span>
    <span class="dim small tt">{cur ? cur.artist || '' : ''}</span>
    <Progress thin />
  </button>
  <span class="time dim small">{formatTime(player.position)}</span>
  <span class="volw"><PlayerControls parts={['volume']} /></span>
  <button class="ib" title={t('music.expand')} aria-label={t('music.expand')} onclick={() => onexpand?.()}><Icon name="expand" size={16} /></button>
  <button class="ib" title={t('music.miniClose')} aria-label={t('music.miniClose')} onclick={() => onclose?.()}><Icon name="close" size={16} /></button>
</div>

<style>
  .mini {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 64px;
    padding: 6px 8px;
    background: var(--surface);
    color: var(--text);
    border: 1px solid var(--border);
    border-radius: 12px;
    box-shadow: var(--shadow);
  }

  .mini.pip {
    height: 100vh;
    border: none;
    border-radius: 0;
    box-shadow: none;
  }

  .cv {
    flex: none;
    width: 48px;
    height: 48px;
    border-radius: 6px;
    overflow: hidden;
    touch-action: none;
  }

  .cv.grab {
    cursor: grab;
  }

  .who {
    display: flex;
    flex-direction: column;
    gap: 2px;
    flex: 1;
    min-width: 80px;
    padding: 2px 4px;
    border: none;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .tt {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .time {
    font-variant-numeric: tabular-nums;
  }

  .ib {
    display: inline-flex;
    padding: 6px;
    border: none;
    border-radius: 50%;
    background: none;
    color: var(--text-dim);
  }

  .ib:hover {
    background: var(--surface-2);
  }

  @media (max-width: 520px) {
    .volw,
    .time {
      display: none;
    }
  }
</style>
