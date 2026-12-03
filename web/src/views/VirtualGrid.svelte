<script>
  // Raster oder Liste, die nur die sichtbaren Zeilen zeichnet (samt einigen davor und danach).
  // Für lange Listen wie die Alben der Musik (Zehntausende Kacheln): Platz für die übrigen Zeilen
  // halten Abstände oben und unten frei, die Bildlaufleiste stimmt also. Spalten wie
  // repeat(auto-fill, minmax(minWidth, 1fr)); ohne minWidth eine Spalte. Jeder Eintrag muss
  // genau ein Element zeichnen. Alle Zeilen gelten als gleich hoch: das höchste gezeichnete
  // Element bestimmt die Höhe aller Zeilen. Gerollt werden darf das Fenster oder ein Vorfahr
  // mit eigenem Rollbereich.
  import { untrack } from 'svelte'
  import { gridColumns, windowRows, scrollRoot } from '../lib/paging.js'

  let { items = [], key = (x, i) => i, minWidth = 0, gap = 0, rowGap = 0, overscan = 4, estimate = 220, class: cls = '', item } = $props()

  let el = $state()
  let width = $state(0)
  let rowH = $state(0) // gemessene Höhe einer Zeile samt rowGap
  let range = $state({ start: 0, end: 0 })

  let cols = $derived(gridColumns(width, minWidth, gap))
  let rows = $derived(Math.ceil(items.length / cols))
  let h = $derived(rowH || estimate + rowGap)
  let startRow = $derived(Math.min(range.start, rows))
  let endRow = $derived(Math.min(Math.max(range.end, startRow), rows))
  let first = $derived(startRow * cols)
  let slice = $derived(items.slice(first, Math.min(endRow * cols, items.length)))
  let padTop = $derived(startRow * h)
  let padBottom = $derived(Math.max(0, (rows - endRow) * h))

  let root = null
  let frame = 0

  function measure() {
    frame = 0
    if (!el) return
    const rootTop = root ? root.getBoundingClientRect().top : 0
    const viewport = root ? root.clientHeight : window.innerHeight
    const top = el.getBoundingClientRect().top - rootTop
    const next = windowRows({ top, viewport, rowHeight: h, rows, overscan })
    if (next.start !== range.start || next.end !== range.end) range = next
  }

  function schedule() {
    if (!frame) frame = requestAnimationFrame(measure)
  }

  $effect(() => {
    if (!el) return
    root = scrollRoot(el)
    const target = root || window
    target.addEventListener('scroll', schedule, { passive: true })
    window.addEventListener('resize', schedule)
    const ro = new ResizeObserver(() => {
      width = el.clientWidth
      schedule()
    })
    ro.observe(el)
    width = el.clientWidth
    schedule()
    return () => {
      target.removeEventListener('scroll', schedule)
      window.removeEventListener('resize', schedule)
      ro.disconnect()
      if (frame) cancelAnimationFrame(frame)
      frame = 0
    }
  })

  // Neue Einträge, andere Spaltenzahl oder Zeilenhöhe: Ausschnitt neu bestimmen.
  $effect(() => {
    items.length
    cols
    h
    untrack(schedule)
  })

  // Zeilenhöhe: das höchste gezeichnete Element (align-items: start, also seine eigene Höhe).
  // Andere Spaltenzahl oder Kachelgröße misst neu.
  let measuredFor = ''
  $effect(() => {
    slice
    const sig = cols + ':' + minWidth
    if (!el) return
    let hh = 0
    for (const c of el.children) hh = Math.max(hh, c.getBoundingClientRect().height)
    if (!hh) return
    hh += rowGap
    const cur = untrack(() => rowH)
    if (sig !== measuredFor) {
      measuredFor = sig
      if (Math.abs(hh - cur) > 0.5) rowH = hh
    } else if (hh > cur + 0.5) rowH = hh
  })
</script>

<div
  bind:this={el}
  class={'vgrid ' + cls}
  style="grid-template-columns: repeat({cols}, minmax(0, 1fr)); column-gap: {gap}px; row-gap: {rowGap}px; padding-top: {padTop}px; padding-bottom: {padBottom}px{rowH ? `; grid-auto-rows: ${rowH - rowGap}px` : ''}"
>
  {#each slice as it, i (key(it, first + i))}
    {@render item(it, first + i)}
  {/each}
</div>

<style>
  .vgrid {
    display: grid;
    align-items: start;
    min-width: 0;
  }
</style>
