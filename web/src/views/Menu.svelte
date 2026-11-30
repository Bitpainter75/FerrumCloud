<script>
  // Aufklappmenü an einem Knopf. Schließt beim Klick daneben, mit ESC und nach der Auswahl.
  // Einträge: { icon, label, action, active, danger }, { divider: true } oder { section: 'Titel' }.
  import Icon from './Icon.svelte'

  let { items, trigger, align = 'left', header = '', label = '' } = $props()
  let open = $state(false)
  let root
  let menuEl = $state(null)
  // Ausrichtung nach dem Öffnen: ragt das Menü über einen Rand des Fensters, klappt es zur anderen
  // Seite bzw. nach oben (etwa beim runden Knopf unten rechts auf dem Handy).
  let flipX = $state(false)
  let flipY = $state(false)

  $effect(() => {
    if (!open || !menuEl) return
    flipX = false
    flipY = false
    requestAnimationFrame(() => {
      if (!menuEl) return
      const r = menuEl.getBoundingClientRect()
      const w = window.innerWidth
      const h = window.innerHeight
      if (r.right > w - 4 || r.left < 4) flipX = true
      if (r.bottom > h - 4 && r.top - r.height > 0) flipY = true
    })
  })

  function onwindowclick(e) {
    if (open && root && !root.contains(e.target)) open = false
  }

  function onkey(e) {
    if (e.key === 'Escape') open = false
  }

  function choose(it) {
    open = false
    it.action?.()
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={onkey} />

<div class="menu-root" bind:this={root}>
  <button class="trigger" aria-haspopup="menu" aria-expanded={open} aria-label={label || header} onclick={() => (open = !open)}>
    {@render trigger()}
  </button>
  {#if open}
    <div class="menu card" class:right={(align === 'right') !== flipX} class:up={flipY} role="menu" bind:this={menuEl}>
      {#if header}<div class="header">{header}</div>{/if}
      {#each items as it, i (i)}
        {#if it.divider}
          <div class="divider"></div>
        {:else if it.section}
          <div class="section">{it.section}</div>
        {:else}
          <button class="item" class:active={it.active} class:danger={it.danger} role="menuitem" onclick={() => choose(it)}>
            {#if it.icon}<Icon name={it.icon} size={18} />{/if}
            <span>{it.label}</span>
            {#if it.active}<span class="check"><Icon name="check" size={16} /></span>{/if}
          </button>
        {/if}
      {/each}
    </div>
  {/if}
</div>

<style>
  .menu-root {
    position: relative;
    display: inline-flex;
  }

  .trigger {
    display: inline-flex;
    padding: 0;
    border: none;
    background: none;
    color: inherit;
  }

  .menu {
    position: absolute;
    top: calc(100% + 6px);
    left: 0;
    z-index: 60;
    min-width: 200px;
    padding: 6px;
    box-shadow: var(--shadow);
  }

  .menu.right {
    left: auto;
    right: 0;
  }

  .menu.up {
    top: auto;
    bottom: calc(100% + 6px);
  }

  /* Nie breiter als das Fenster. */
  .menu {
    max-width: calc(100vw - 16px);
    max-height: calc(100vh - 16px);
    overflow: auto;
  }

  .header {
    padding: 6px 10px 8px;
    color: var(--text-dim);
    font-size: 0.85rem;
    border-bottom: 1px solid var(--border);
    margin-bottom: 4px;
  }

  .item {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 9px 10px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
    text-align: left;
    white-space: nowrap;
  }

  .item:hover {
    background: var(--surface-2);
  }

  .item.active {
    color: var(--accent);
  }

  .item.danger {
    color: var(--danger);
  }

  .check {
    margin-left: auto;
    display: inline-flex;
  }

  .section {
    padding: 8px 10px 4px;
    color: var(--text-dim);
    font-size: 0.78rem;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .divider {
    height: 1px;
    margin: 4px 0;
    background: var(--border);
  }
</style>
