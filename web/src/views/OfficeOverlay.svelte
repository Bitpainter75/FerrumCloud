<script>
  // Office-Editor als Ebene über der App (lib/officehost.svelte.js): ein Rahmen mit der Seite
  // /office/edit. Die App mit dem Player läuft darunter weiter; Symbolleiste links, Statusleiste
  // und Player (auf dem Handy untere Leiste und Player) bleiben sichtbar und bedienbar. Die
  // Zurück-Taste und ein Wechsel des Abschnitts schließen die Ebene über die Office-Seite (die bei
  // ungespeicherten Änderungen nachfragt).
  import { onMount } from 'svelte'
  import { officeLayer, registerOfficeHost } from '../lib/officehost.svelte.js'
  import { officeMsg } from '../lib/officemsg.js'
  import { createBackLayer } from '../lib/backlayer.js'
  import { route } from '../lib/router.svelte.js'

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

  const here = () => location.pathname + location.search
  let openedAt = ''

  $effect(() => {
    if (officeLayer.src) {
      openedAt = here()
      layer.open()
    }
  })

  // Anderer Abschnitt über die Symbolleiste: Editor schließen (mit Rückfrage bei Änderungen).
  $effect(() => {
    route.current
    if (officeLayer.src && openedAt && here() !== openedAt) {
      openedAt = here()
      frame?.contentWindow?.postMessage({ type: 'fnx-office-request-close' }, location.origin)
    }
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
    top: 0;
    left: var(--rail);
    right: 0;
    bottom: var(--foot-offset);
    width: calc(100% - var(--rail));
    height: calc(100% - var(--foot-offset));
    border: 0;
    z-index: 55;
    background: var(--bg);
  }

  /* Handy: volle Breite; unter Schublade (45) und deren Abdeckung (44), damit "Mehr" darüber
     aufgeht. */
  @media (max-width: 900px) {
    .office-layer {
      left: 0;
      width: 100%;
      z-index: 42;
    }
  }
</style>
