<script>
  // Rahmen einer Kachel der Übersicht: Kopf mit Symbol, Titel und Weg zur Seite, darunter der
  // Inhalt. Solange nichts geladen ist, ein ruhiger Platzhalter; bei Fehler ein kurzer Hinweis
  // statt des Inhalts, damit eine Kachel nie die ganze Seite stört. Mit onsettings erscheint im
  // Kopf ein Zahnrad für die Einstellungen der Kachel.
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { navigate } from '../../lib/router.svelte.js'

  let { icon, title, href = '', loading = false, error = '', badge = '', onsettings = null, children } = $props()

  function go(e) {
    e.preventDefault()
    navigate(href)
  }
</script>

<section class="tile card">
  <header>
    <span class="ico"><Icon name={icon} size={18} /></span>
    <h2>{title}</h2>
    {#if badge}<span class="badge">{badge}</span>{/if}
    {#if onsettings}
      <button class="open gear" onclick={onsettings} title={t('overview.tileSettings')} aria-label={t('overview.tileSettings')}><Icon name="settings" size={17} /></button>
    {/if}
    {#if href}
      <a class="open" {href} onclick={go} title={t('overview.open')} aria-label={t('overview.open')}><Icon name="chevron-right" size={18} /></a>
    {/if}
  </header>
  <div class="body">
    {#if error}
      <p class="dim small hint"><Icon name="info" size={16} /> {error}</p>
    {:else if loading}
      <div class="placeholder"><span></span><span></span><span></span></div>
    {:else}
      {@render children?.()}
    {/if}
  </div>
</section>

<style>
  .tile {
    display: flex;
    flex-direction: column;
    min-width: 0;
    margin: 0;
    padding: 12px 14px 14px;
  }

  header {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 32px;
    margin-bottom: 8px;
  }

  .ico {
    display: inline-flex;
    color: var(--accent);
  }

  h2 {
    flex: 1;
    min-width: 0;
    margin: 0;
    font-size: 1rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .badge {
    min-width: 20px;
    padding: 0 7px;
    border-radius: 999px;
    background: var(--accent);
    color: var(--accent-text);
    font-size: 0.75rem;
    font-weight: 700;
    line-height: 20px;
    text-align: center;
  }

  .open {
    display: inline-flex;
    padding: 6px;
    border-radius: 8px;
    color: var(--text-dim);
  }

  .gear {
    border: none;
    background: none;
  }

  .open:hover {
    background: var(--surface-2);
    color: var(--text);
  }

  .body {
    flex: 1;
    min-width: 0;
  }

  .hint {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 4px 0;
  }

  .small {
    font-size: 0.85rem;
  }

  .placeholder {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 4px 0;
  }

  .placeholder span {
    height: 12px;
    border-radius: 6px;
    background: var(--surface-2);
  }

  .placeholder span:nth-child(2) {
    width: 80%;
  }

  .placeholder span:nth-child(3) {
    width: 60%;
  }
</style>
