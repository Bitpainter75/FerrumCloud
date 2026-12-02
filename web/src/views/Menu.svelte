<script>
  // Aufklappmenü an einem Knopf. Schließt beim Klick daneben, mit ESC und nach der Auswahl.
  // Einträge: { icon, label, action, active, danger, disabled, hint }, { divider: true } oder
  // { section: 'Titel' }. hint ist eine kleine Zeile unter der Beschriftung (etwa warum ein Eintrag
  // gerade nicht geht).
  import Icon from './Icon.svelte'

  let { items, trigger, align = 'left', header = '', label = '' } = $props()
  let open = $state(false)
  let root
  let menuEl = $state(null)
  // Das aufgeklappte Menü hängt am Ende der Seite (portal) und liegt fest über allem: so schneidet
  // kein Rand mit overflow (Werkzeugleisten, Listen, Dialoge) es ab. Die Lage rechnet place() aus
  // dem Knopf: darunter, bei Platzmangel darüber, nie über den Rand des Fensters.
  let pos = $state(null)

  function portal(node) {
    document.body.appendChild(node)
    return { destroy: () => node.remove() }
  }

  function place() {
    if (!open || !menuEl || !root) return
    const r = root.getBoundingClientRect()
    const m = menuEl.getBoundingClientRect()
    const w = window.innerWidth
    const h = window.innerHeight
    let left = align === 'right' ? r.right - m.width : r.left
    left = Math.max(8, Math.min(left, w - m.width - 8))
    let top = r.bottom + 6
    if (top + m.height > h - 8) {
      top = r.top - 6 - m.height >= 8 ? r.top - 6 - m.height : Math.max(8, h - m.height - 8)
    }
    pos = { top, left }
  }

  $effect(() => {
    if (!open || !menuEl) return
    pos = null
    requestAnimationFrame(place)
  })

  function onwindowclick(e) {
    if (open && root && !root.contains(e.target) && !menuEl?.contains(e.target)) open = false
  }

  function onkey(e) {
    if (e.key === 'Escape') open = false
  }

  function choose(it) {
    open = false
    it.action?.()
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={onkey} onresize={place} onscrollcapture={place} />

<div class="menu-root" bind:this={root}>
  <button class="trigger" aria-haspopup="menu" aria-expanded={open} aria-label={label || header} onclick={() => (open = !open)}>
    {@render trigger()}
  </button>
  {#if open}
    <div class="menu card" role="menu" bind:this={menuEl} use:portal style:top={pos ? pos.top + 'px' : '0'} style:left={pos ? pos.left + 'px' : '0'} style:visibility={pos ? 'visible' : 'hidden'}>
      {#if header}<div class="header">{header}</div>{/if}
      {#each items as it, i (i)}
        {#if it.divider}
          <div class="divider"></div>
        {:else if it.section}
          <div class="section">{it.section}</div>
        {:else}
          <button class="item" class:active={it.active} class:danger={it.danger} role="menuitem" disabled={it.disabled} onclick={() => choose(it)}>
            {#if it.icon}<Icon name={it.icon} size={18} />{/if}
            {#if it.hint}<span class="two-line"><span>{it.label}</span><small>{it.hint}</small></span>{:else}<span>{it.label}</span>{/if}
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
    position: fixed;
    z-index: 1000;
    min-width: 200px;
    padding: 6px;
    box-shadow: var(--shadow);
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

  .item:disabled {
    opacity: 0.6;
    cursor: default;
  }

  .item:disabled:hover {
    background: none;
  }

  .two-line {
    display: flex;
    flex-direction: column;
    white-space: normal;
    max-width: 280px;
  }

  .two-line small {
    color: var(--text-dim);
    font-size: 0.78rem;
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
