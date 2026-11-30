<script>
  // Symbol eines Lesezeichens: das geholte Bild, sonst (oder wenn es nicht lädt) der
  // Anfangsbuchstabe des Hosts in der Akzentfarbe.
  import { iconUrl, initialOf } from '../../lib/bookmarks.js'

  let { bookmark, size = 20 } = $props()
  let failed = $state(false)

  // Neues Lesezeichen oder neu geholtes Symbol: wieder versuchen.
  let src = $derived(bookmark?.id && bookmark.hasIcon ? iconUrl(bookmark) : '')
  $effect(() => {
    src
    failed = false
  })
</script>

{#if src && !failed}
  <img class="ico" {src} alt="" width={size} height={size} style:width={size + 'px'} style:height={size + 'px'} loading="lazy" onerror={() => (failed = true)} />
{:else}
  <span class="ph" style:width={size + 'px'} style:height={size + 'px'} style:font-size={Math.round(size * 0.55) + 'px'} aria-hidden="true">{initialOf(bookmark?.url)}</span>
{/if}

<style>
  .ico {
    flex: none;
    object-fit: contain;
    border-radius: 4px;
  }

  .ph {
    flex: none;
    display: inline-grid;
    place-items: center;
    border-radius: 22%;
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 700;
    line-height: 1;
  }
</style>
