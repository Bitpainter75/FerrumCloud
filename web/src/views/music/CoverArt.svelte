<script>
  import { imgready } from '../../lib/imgready.js'
  // Cover eines Albums (Ordner) über /api/m/music/cover, mit track auch eines Lyrion-Titels (über
  // den Server von FerrumCloud weitergereicht); ohne Cover ein Platzhalter.
  // size ist die Kante für die Anzeige (128 klein in Leisten, 256 Raster, 512 groß); geladen wird
  // per srcset die Kante, die zur gemessenen Breite und Pixeldichte passt (lib/srcset.js).
  // sizes: Schätzung der Breite für Browser ohne sizes="auto".
  import Icon from '../Icon.svelte'
  import { coverUrl } from '../../lib/music.js'
  import { lyrionCoverUrl } from '../../lib/lyrion.js'
  import { srcsetOf, sizesOf, edgeMax } from '../../lib/srcset.js'
  import { offline } from '../../lib/offlinestore.svelte.js'

  let { area, dir, size = 256, alt = '', track = null, sizes = '' } = $props()
  let failed = $state('')
  let urlFor = $derived(track && track.source === 'lyrion' ? (e) => lyrionCoverUrl(track.server, track.coverId, e) : area ? (e) => coverUrl(area, dir, e) : null)
  let src = $derived(urlFor ? urlFor(size) : '')
  let srcset = $derived(urlFor ? srcsetOf(urlFor, { min: size <= 128 ? 128 : 256, max: Math.min(edgeMax(offline.active), size <= 128 ? 512 : 1024) }) : '')
  let sizesAttr = $derived(sizesOf(sizes || (size <= 128 ? '48px' : size <= 256 ? '(max-width: 600px) 50vw, 200px' : '(max-width: 900px) 78vw, 400px')))
</script>

<span class="cover">
  {#if src && failed !== src}
    <img use:imgready {src} {srcset} sizes={sizesAttr} {alt} loading="lazy" draggable="false" onerror={() => (failed = src)} />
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
