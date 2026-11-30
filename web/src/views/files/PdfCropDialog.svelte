<script>
  // Zuschnitt einer Seite: große Vorschau so, wie die Seite im Editor gedreht ist, mit vier
  // ziehbaren Kanten (Maus und Finger). "Weiße Ränder entfernen" holt einen Vorschlag vom Server.
  // Gespeichert wird der Zuschnitt in Anteilen der Seite ohne die Drehung aus dem Editor
  // (toUnrotated), so wie ihn der Server erwartet.
  import { onMount } from 'svelte'
  import Dialog from './Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { toUnrotated, fromUnrotated } from '../../lib/pdf.js'

  let { src, rotate = 0, crop = null, count = 1, onautocrop = null, onclose, onapply } = $props()

  const MIN = 0.02
  let canvas
  let box
  let rect = $state({ x0: 0, y0: 0, x1: 1, y1: 1 })
  let ready = $state(false)
  let error = $state('')
  let busy = $state(false)
  let all = $state(false)
  let drag = null

  onMount(() => {
    if (crop) rect = fromUnrotated(crop, rotate)
    const img = new Image()
    img.onload = () => {
      // Seite gedreht auf die Leinwand zeichnen; die Kanten liegen als DOM darüber.
      const turned = rotate === 90 || rotate === 270
      canvas.width = turned ? img.naturalHeight : img.naturalWidth
      canvas.height = turned ? img.naturalWidth : img.naturalHeight
      const ctx = canvas.getContext('2d')
      ctx.translate(canvas.width / 2, canvas.height / 2)
      ctx.rotate((rotate * Math.PI) / 180)
      ctx.drawImage(img, -img.naturalWidth / 2, -img.naturalHeight / 2)
      ready = true
    }
    img.onerror = () => (error = t('pdf.cropNoPreview'))
    img.src = src
  })

  function start(e, edge) {
    e.preventDefault()
    drag = edge
    e.currentTarget.setPointerCapture?.(e.pointerId)
  }

  function move(e) {
    if (!drag || !box) return
    const b = box.getBoundingClientRect()
    const u = Math.min(1, Math.max(0, (e.clientX - b.left) / b.width))
    const v = Math.min(1, Math.max(0, (e.clientY - b.top) / b.height))
    const r = { ...rect }
    if (drag.includes('l')) r.x0 = Math.min(u, r.x1 - MIN)
    if (drag.includes('r')) r.x1 = Math.max(u, r.x0 + MIN)
    if (drag.includes('t')) r.y0 = Math.min(v, r.y1 - MIN)
    if (drag.includes('b')) r.y1 = Math.max(v, r.y0 + MIN)
    rect = r
  }

  function end() {
    drag = null
  }

  async function auto() {
    if (!onautocrop) return
    busy = true
    error = ''
    try {
      const c = await onautocrop()
      if (c) rect = fromUnrotated(c, rotate)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  function apply() {
    onapply?.(toUnrotated(rect, rotate), all)
  }

  const pct = (v) => (v * 100).toFixed(2) + '%'
</script>

<Dialog title={t('pdf.cropTitle')} {onclose} wide>
  <div class="stage">
    <div class="box" bind:this={box} onpointermove={move} onpointerup={end} onpointercancel={end} role="presentation">
      <canvas bind:this={canvas} class:hidden={!ready}></canvas>
      {#if ready}
        <div class="shade" style="left:0;top:0;right:0;height:{pct(rect.y0)}"></div>
        <div class="shade" style="left:0;bottom:0;right:0;height:{pct(1 - rect.y1)}"></div>
        <div class="shade" style="left:0;top:{pct(rect.y0)};width:{pct(rect.x0)};height:{pct(rect.y1 - rect.y0)}"></div>
        <div class="shade" style="right:0;top:{pct(rect.y0)};width:{pct(1 - rect.x1)};height:{pct(rect.y1 - rect.y0)}"></div>
        <div class="frame" style="left:{pct(rect.x0)};top:{pct(rect.y0)};width:{pct(rect.x1 - rect.x0)};height:{pct(rect.y1 - rect.y0)}">
          <button class="edge l" aria-label={t('pdf.cropLeft')} onpointerdown={(e) => start(e, 'l')}></button>
          <button class="edge r" aria-label={t('pdf.cropRight')} onpointerdown={(e) => start(e, 'r')}></button>
          <button class="edge t" aria-label={t('pdf.cropTop')} onpointerdown={(e) => start(e, 't')}></button>
          <button class="edge b" aria-label={t('pdf.cropBottom')} onpointerdown={(e) => start(e, 'b')}></button>
          <button class="corner tl" aria-label={t('pdf.cropCorner')} onpointerdown={(e) => start(e, 'tl')}></button>
          <button class="corner tr" aria-label={t('pdf.cropCorner')} onpointerdown={(e) => start(e, 'tr')}></button>
          <button class="corner bl" aria-label={t('pdf.cropCorner')} onpointerdown={(e) => start(e, 'bl')}></button>
          <button class="corner br" aria-label={t('pdf.cropCorner')} onpointerdown={(e) => start(e, 'br')}></button>
        </div>
      {:else if !error}
        <p class="dim">{t('pdf.loading')}</p>
      {/if}
    </div>
  </div>
  <div class="opts">
    {#if onautocrop}<button onclick={auto} disabled={busy}><Icon name="scissors" size={16} /> {t('pdf.cropAuto')}</button>{/if}
    <button onclick={() => (rect = { x0: 0, y0: 0, x1: 1, y1: 1 })}>{t('pdf.cropReset')}</button>
    {#if count > 1}<label class="opt"><input type="checkbox" bind:checked={all} /> {t('pdf.cropAll', { n: count })}</label>{/if}
  </div>
  {#if error}<p class="error">{error}</p>{/if}

  {#snippet actions()}
    <button onclick={onclose}>{t('pdf.cancel')}</button>
    <button class="accent" onclick={apply} disabled={!ready}>{t('pdf.cropApply')}</button>
  {/snippet}
</Dialog>

<style>
  .stage {
    display: grid;
    place-items: center;
    padding: 8px;
    background: var(--surface-2);
    border-radius: var(--radius);
  }

  .box {
    position: relative;
    max-width: 100%;
    touch-action: none;
    user-select: none;
  }

  canvas {
    display: block;
    max-width: 100%;
    max-height: 62vh;
    background: #fff;
  }

  .hidden {
    display: none;
  }

  .shade {
    position: absolute;
    background: rgb(0 0 0 / 0.55);
    pointer-events: none;
  }

  .frame {
    position: absolute;
    outline: 2px solid var(--accent);
  }

  .edge,
  .corner {
    position: absolute;
    padding: 0;
    border: none;
    background: transparent;
  }

  .edge.l,
  .edge.r {
    top: 0;
    bottom: 0;
    width: 18px;
    cursor: ew-resize;
  }

  .edge.l {
    left: -9px;
  }

  .edge.r {
    right: -9px;
  }

  .edge.t,
  .edge.b {
    left: 0;
    right: 0;
    height: 18px;
    cursor: ns-resize;
  }

  .edge.t {
    top: -9px;
  }

  .edge.b {
    bottom: -9px;
  }

  .corner {
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--accent);
  }

  .corner.tl {
    left: -9px;
    top: -9px;
    cursor: nwse-resize;
  }

  .corner.br {
    right: -9px;
    bottom: -9px;
    cursor: nwse-resize;
  }

  .corner.tr {
    right: -9px;
    top: -9px;
    cursor: nesw-resize;
  }

  .corner.bl {
    left: -9px;
    bottom: -9px;
    cursor: nesw-resize;
  }

  .opts {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 14px;
    margin-top: 12px;
  }

  .opts button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .opt {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin: 0;
  }
</style>
