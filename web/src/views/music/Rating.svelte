<script>
  // Sterne (1 bis 5) und wahlweise ein Herz. Ein Klick auf den gesetzten Stern nimmt die Sterne
  // wieder weg. Ohne onrate bzw. onfav nur Anzeige.
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'

  let { rating = 0, favorite = false, onrate = null, onfav = null, heart = true, size = 14 } = $props()

  let hover = $state(0)
  let shown = $derived(hover || rating || 0)
</script>

<span class="rating" class:ro={!onrate} role="group" aria-label={t('music.rating')}>
  {#if heart}
    <button
      class="heart"
      class:on={favorite}
      disabled={!onfav}
      title={favorite ? t('music.unfavorite') : t('music.favorite')}
      aria-label={favorite ? t('music.unfavorite') : t('music.favorite')}
      aria-pressed={favorite}
      onclick={(e) => { e.stopPropagation(); onfav?.(!favorite) }}
    ><Icon name="heart" weight={favorite ? 'fill' : 'regular'} {size} /></button>
  {/if}
  {#each [1, 2, 3, 4, 5] as n (n)}
    <button
      class="star"
      class:on={n <= shown}
      disabled={!onrate}
      title={t('music.stars', { n })}
      aria-label={t('music.stars', { n })}
      onmouseenter={() => onrate && (hover = n)}
      onmouseleave={() => (hover = 0)}
      onclick={(e) => { e.stopPropagation(); onrate?.(n === rating ? 0 : n) }}
    ><Icon name="star" weight={n <= shown ? 'fill' : 'regular'} {size} /></button>
  {/each}
</span>

<style>
  .rating {
    display: inline-flex;
    align-items: center;
    gap: 1px;
    white-space: nowrap;
  }

  button {
    display: inline-flex;
    padding: 1px;
    border: none;
    background: none;
    color: var(--text-dim);
    opacity: 0.45;
    cursor: pointer;
  }

  button:disabled {
    cursor: default;
  }

  .ro button:not(.on) {
    opacity: 0.2;
  }

  button.on {
    color: var(--accent);
    opacity: 1;
  }

  .heart {
    margin-right: 4px;
  }
</style>
