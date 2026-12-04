<script>
  // Name eines Interpreten oder Albums als Link (lib/artistlink.js liefert die Adresse): per
  // Tastatur erreichbar, unterstrichen bei Hover und Fokus. Der Klick führt innerhalb der App und
  // geht nicht an die Kachel oder Zeile darunter (kein Öffnen, kein Abspielen); mit Strg oder
  // mittlerer Taste öffnet der Browser einen neuen Reiter. Ohne Adresse nur Text.
  // onnav läuft vor dem Wechsel (etwa Volldarstellung zuklappen).
  import { navigate } from '../../lib/router.svelte.js'
  import { followLink } from '../../lib/artistlink.js'

  let { href = '', text = '', title = '', onnav = null, class: cls = '' } = $props()

  function click(e) {
    e.stopPropagation()
    if (!followLink(e)) return
    e.preventDefault()
    onnav?.()
    navigate(href)
  }
</script>

{#if href}
  <!-- Tasten und Zeiger nicht an die Liste darunter geben (Enter öffnet hier den Link). -->
  <a class={'mlink ' + cls} {href} title={title || text} onclick={click} onkeydown={(e) => e.key === 'Enter' && e.stopPropagation()} onpointerdown={(e) => e.stopPropagation()} ondblclick={(e) => e.stopPropagation()} draggable="false">{text}</a>
{:else if text}
  <span class={cls}>{text}</span>
{/if}

<style>
  .mlink {
    color: inherit;
    text-decoration: none;
    cursor: pointer;
    border-radius: 3px;
  }

  .mlink:hover,
  .mlink:focus-visible {
    text-decoration: underline;
    text-underline-offset: 2px;
  }

  .mlink:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 1px;
  }
</style>
