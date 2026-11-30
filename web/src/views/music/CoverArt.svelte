<script>
  // Cover eines Albums (Ordner) über /api/m/music/cover, mit track auch eines Lyrion-Titels (über
  // den Server von FerrumCloud weitergereicht); ohne Cover ein Platzhalter.
  import Icon from '../Icon.svelte'
  import { coverUrl } from '../../lib/music.js'
  import { lyrionCoverUrl } from '../../lib/lyrion.js'

  let { area, dir, size = 256, alt = '', track = null } = $props()
  let failed = $state('')
  let src = $derived(track && track.source === 'lyrion' ? lyrionCoverUrl(track.server, track.coverId, size) : area ? coverUrl(area, dir, size) : '')
</script>

<span class="cover">
  {#if src && failed !== src}
    <img {src} {alt} loading="lazy" draggable="false" onerror={() => (failed = src)} />
  {:else}
    <span class="ph"><Icon name="music" size={Math.max(18, Math.round(size / 6))} /></span>
  {/if}
</span>

<style>
  .cover {
    display: block;
    width: 100%;
    height: 100%;
    overflow: hidden;
    border-radius: inherit;
    background: var(--surface-2);
  }

  img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .ph {
    display: flex;
    width: 100%;
    height: 100%;
    align-items: center;
    justify-content: center;
    color: var(--text-dim);
  }
</style>
