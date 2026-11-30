<script>
  // Inhaltsverzeichnis einer Seite aus ihren Überschriften (h2, h3). Die Überschrift, die gerade
  // oben im Bild ist, wird hervorgehoben. Auf dem Handy als aufklappbarer Kasten über der Seite.
  import { t } from '../lib/i18n.js'

  // onjump: wird vor dem Sprung mit der id gerufen; die Seite hält damit die angeklickte
  // Überschrift aktiv, bis das Scrollen endet (lib/scrollspy.js).
  let { entries, active, compact = false, onjump = null } = $props()

  function jump(e, id) {
    e.preventDefault()
    const el = document.getElementById(id)
    if (!el) return
    onjump?.(id)
    el.scrollIntoView({ behavior: 'smooth', block: 'start' })
    history.replaceState(history.state, '', '#' + id)
  }
</script>

{#if entries.length > 1}
  {#if compact}
    <details class="toc compact card">
      <summary>{t('site.toc')}</summary>
      <ul>
        {#each entries as e (e.id)}
          <li class:sub={e.level === 3}><a href={'#' + e.id} onclick={(ev) => jump(ev, e.id)}>{e.text}</a></li>
        {/each}
      </ul>
    </details>
  {:else}
    <nav class="toc">
      <div class="head">{t('site.toc')}</div>
      <ul>
        {#each entries as e (e.id)}
          <li class:sub={e.level === 3} class:active={active === e.id}><a href={'#' + e.id} onclick={(ev) => jump(ev, e.id)}>{e.text}</a></li>
        {/each}
      </ul>
    </nav>
  {/if}
{/if}

<style>
  .toc ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }

  .head {
    margin-bottom: 8px;
    color: var(--text-dim);
    font-size: 0.78rem;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  li {
    border-left: 2px solid var(--border);
  }

  li.active {
    border-left-color: var(--accent);
  }

  li.active a {
    color: var(--accent);
  }

  li.sub a {
    padding-left: 22px;
  }

  a {
    display: block;
    padding: 4px 10px;
    color: var(--text-dim);
    text-decoration: none;
    font-size: 0.88rem;
    line-height: 1.35;
  }

  a:hover {
    color: var(--text);
  }

  .compact {
    margin-bottom: 18px;
    padding: 10px 14px;
  }

  .compact summary {
    cursor: pointer;
    font-weight: 600;
  }

  .compact ul {
    margin-top: 8px;
  }
</style>
