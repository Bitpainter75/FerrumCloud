<script>
  // Schlagworte als farbige Chips. Unbekannte Nummern (etwa private Schlagworte anderer) fehlen.
  import { docData } from '../../lib/docstore.svelte.js'
  import { textOn } from '../../lib/docs.js'
  import { t } from '../../lib/i18n.js'

  let { ids = [], small = false, onremove = null } = $props()

  let tags = $derived(ids.map((id) => docData.tags.find((x) => x.id === id)).filter(Boolean))
</script>

{#each tags as tag (tag.id)}
  <span class="chip" class:small style:background={tag.color} style:color={textOn(tag.color)} title={tag.private ? t('docs.privateTag', { name: tag.name }) : tag.name}>
    {tag.name}
    {#if onremove}<button class="x" aria-label="remove" onclick={(e) => { e.stopPropagation(); onremove(tag.id) }}>x</button>{/if}
  </span>
{/each}

<style>
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 9px;
    border-radius: 999px;
    font-size: 0.8rem;
    font-weight: 600;
    line-height: 1.5;
    white-space: nowrap;
  }

  .chip.small {
    padding: 0 7px;
    font-size: 0.74rem;
  }

  .x {
    padding: 0 2px;
    border: none;
    background: none;
    color: inherit;
    font-size: 0.8rem;
    line-height: 1;
    opacity: 0.8;
  }
</style>
