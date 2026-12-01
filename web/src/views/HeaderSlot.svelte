<script>
  // Hülle für die Leiste über dem Inhalt einer Seite (Neu, Ort, Werkzeuge). Am Rechner ab 1100 px
  // wandert sie in die Kopfleiste (AppFrame zeigt sie dort, lib/headerbar.svelte.js) und steht hier
  // nicht; darunter bleibt sie an ihrem Platz. Die Stile reisen mit dem Snippet mit.
  import { setHeaderBar } from '../lib/headerbar.svelte.js'
  import { viewport } from '../lib/viewport.svelte.js'

  let { children } = $props()
  const owner = {}

  $effect(() => {
    setHeaderBar(owner, viewport.wide ? children : null)
    return () => setHeaderBar(owner, null)
  })
</script>

{#if !viewport.wide}{@render children?.()}{/if}
