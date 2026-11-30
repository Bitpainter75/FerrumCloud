<script>
  // Ein Ordner im Baum der Lesezeichen, mit seinen Unterordnern. Klick öffnet, der Pfeil klappt
  // auf; Rechtsklick oder langes Drücken öffnet das Menü. Mit der Maus lassen sich Ordner ziehen
  // und Lesezeichen wie Ordner darauf ablegen.
  import Icon from '../Icon.svelte'
  import FolderNode from './FolderNode.svelte'
  import { longpress } from '../files/press.js'
  import { finePointer } from '../files/dnd.js'
  import { startDrag, endDrag } from './dnd.js'

  // expanded: Menge offener Ordner (SvelteSet); drop: { accepts(e, id), drop(e, id) }.
  let { node, depth = 0, current, expanded, ontoggle, onselect, oncontext, drop } = $props()

  let open = $derived(expanded.has(node.id))
  let over = $state(false)

  function dragover(e) {
    if (!drop.accepts(e, node.id)) return
    e.preventDefault()
    e.stopPropagation()
    e.dataTransfer.dropEffect = 'move'
    over = true
  }

  function ondrop(e) {
    if (!over) return
    e.preventDefault()
    e.stopPropagation()
    over = false
    drop.drop(e, node.id)
  }
</script>

<div
  class="node"
  class:here={current === node.id}
  class:over
  style:padding-left={12 + depth * 16 + 'px'}
  role="treeitem"
  aria-selected={current === node.id}
  aria-expanded={node.children.length ? open : undefined}
  tabindex="0"
  draggable={finePointer()}
  ondragstart={(e) => startDrag(e, { folder: node.id })}
  ondragend={endDrag}
  ondragover={dragover}
  ondragleave={() => (over = false)}
  ondrop={ondrop}
  onclick={() => onselect(node.id)}
  onkeydown={(e) => e.key === 'Enter' && onselect(node.id)}
  oncontextmenu={(e) => { e.preventDefault(); oncontext(e, node) }}
  use:longpress={(e) => oncontext(null, node)}
>
  <button
    class="arrow"
    class:hidden={!node.children.length}
    tabindex="-1"
    aria-label={open ? 'collapse' : 'expand'}
    onclick={(e) => { e.stopPropagation(); ontoggle(node.id) }}
  >
    <Icon name={open ? 'chevron-down' : 'chevron-right'} size={14} />
  </button>
  <Icon name="folder" size={18} />
  <span class="name">{node.name}</span>
  {#if node.count}<span class="count">{node.count}</span>{/if}
</div>

{#if open}
  {#each node.children as child (child.id)}
    <FolderNode node={child} depth={depth + 1} {current} {expanded} {ontoggle} {onselect} {oncontext} {drop} />
  {/each}
{/if}

<style>
  .node {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 7px 12px;
    border-radius: 999px;
    color: var(--text);
    cursor: pointer;
    user-select: none;
  }

  .node:hover {
    background: var(--surface-2);
  }

  .node.here {
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
  }

  .node.over {
    outline: 1px dashed var(--accent);
    background: var(--accent-soft);
  }

  .arrow {
    display: inline-flex;
    padding: 2px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .arrow.hidden {
    visibility: hidden;
  }

  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .count {
    color: var(--text-dim);
    font-size: 0.78rem;
    font-weight: 400;
  }
</style>
