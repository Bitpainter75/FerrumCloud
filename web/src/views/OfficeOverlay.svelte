<script>
  // Office-Editor als Ebene über der App (lib/officehost.svelte.js): ein Rahmen mit der Seite
  // /office/edit. Die App mit dem Player läuft darunter weiter. Die Zurück-Taste schließt die
  // Ebene über die Office-Seite (die bei ungespeicherten Änderungen nachfragt).
  import { onMount } from 'svelte'
  import { officeLayer, registerOfficeHost } from '../lib/officehost.svelte.js'
  import { officeMsg } from '../lib/officemsg.js'
  import { createBackLayer } from '../lib/backlayer.js'

  let frame = $state()

  const layer = createBackLayer(() => {
    frame?.contentWindow?.postMessage({ type: 'fnx-office-request-close' }, location.origin)
  })

  function close() {
    layer.close()
    officeLayer.src = ''
  }

  function onmessage(e) {
    if (!frame || e.source !== frame.contentWindow) return
    const type = officeMsg(e, location.origin)
    if (type === 'fnx-office-close') close()
    else if (type === 'fnx-office-saved') window.dispatchEvent(new CustomEvent('fnx-files-changed'))
    else if (type === 'fnx-office-stay') layer.open()
  }

  $effect(() => {
    if (officeLayer.src) layer.open()
  })

  onMount(() => {
    const off = registerOfficeHost()
    return () => {
      layer.dispose()
      off()
    }
  })
</script>

<svelte:window {onmessage} />

{#if officeLayer.src}
  <iframe bind:this={frame} class="office-layer" src={officeLayer.src} title="Office"></iframe>
{/if}

<style>
  .office-layer {
    position: fixed;
    inset: 0;
    width: 100%;
    height: 100%;
    border: 0;
    z-index: 75;
    background: var(--bg);
  }
</style>
