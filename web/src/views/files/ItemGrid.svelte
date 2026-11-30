<script>
  // Rasteransicht: oben die Ordner als Kacheln, darunter die Dateien als Karten mit Vorschau.
  // Jeder Eintrag hat oben links ein Auswahlkästchen; es erscheint bei Mausberührung, auf dem
  // Handy und sobald etwas ausgewählt ist. Ordner nehmen gezogene Einträge an (dnd).
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { hasThumb, thumbUrl } from '../../lib/files.js'
  import { srcsetOf, sizesOf } from '../../lib/srcset.js'
  import { iconFor } from './icons.js'
  import { longpress } from './press.js'

  // thumbFor(eintrag, kante): Adresse des Vorschaubilds, für Freigaben anders als in der Ablage.
  // ontoggle: Kästchen geklickt (ohne Kästchen, wenn nicht gesetzt).
  // dnd: { draggable, start(e, it), accepts(e, it), drop(e, it), end() } oder null.
  // onaux: Mittelklick auf einen Ordner (Reiter der Werkbank), sonst null.
  let {
    items,
    selected,
    onclick,
    ondblclick,
    oncontext,
    onlongpress,
    ontoggle = null,
    dnd = null,
    showPlace = false,
    onaux = null,
    thumbFor = (it, size = 256) => thumbUrl(it.area, it.path, size, it.mtime),
  } = $props()

  let folders = $derived(items.filter((i) => i.isDir))
  let files = $derived(items.filter((i) => !i.isDir))
  let selecting = $derived(selected.size > 0)
  // Vorschaubilder, die der Server nicht liefern konnte: Symbol statt kaputtem Bild. Der Schlüssel
  // enthält die Änderungszeit, damit eine geänderte Datei es neu versucht. Ein Fehler kann
  // vorübergehend sein (Datei wird gerade hochgeladen oder eingelesen, Server startet neu):
  // deshalb zweimal mit Abstand nachfragen, erst dann das Symbol.
  let failed = $state(new Set())
  let retry = $state(new Map())
  let dropKey = $state(null)

  const thumbKey = (it) => it.key + '@' + (it.mtime || 0)

  function fail(it) {
    const k = thumbKey(it)
    const n = retry.get(k) || 0
    if (n < 2) {
      setTimeout(() => (retry = new Map(retry).set(k, n + 1)), 2000 * (n + 1))
      return
    }
    failed = new Set(failed).add(k)
  }

  // Adresse mit Zähler: ein neuer Versuch braucht eine neue Adresse, sonst lädt das Bild nicht neu.
  function urlFor(it, size) {
    const n = retry.get(thumbKey(it)) || 0
    const url = thumbFor(it, size)
    return n ? url + (url.includes('?') ? '&' : '?') + 'r=' + n : url
  }

  const srcFor = (it) => urlFor(it, 256)
  // Höchstens 512: die Karten sind Vorschauen (bis etwa 400 Punkte breit), das Bild selbst öffnet
  // der Betrachter. 1024 je Foto würde bei großen Ordnern viel Rechenzeit und Zwischenspeicher
  // kosten; auf dem Handy (zwei Spalten mit dreifacher Dichte) reicht 512 für ein scharfes Bild.
  const srcsetFor = (it) => srcsetOf((e) => urlFor(it, e), { max: 512 })
  const cardSizes = sizesOf('(max-width: 720px) 50vw, 260px')

  function onkey(e, it) {
    if (e.key === 'Enter') ondblclick(it)
    else if (e.key === ' ' && ontoggle) {
      e.preventDefault()
      ontoggle(it)
    }
  }

  function toggle(e, it) {
    e.stopPropagation()
    ontoggle(it)
  }

  function dragover(e, it) {
    if (!dnd || !it.isDir || !dnd.accepts(e, it)) return
    e.preventDefault()
    e.stopPropagation()
    e.dataTransfer.dropEffect = e.ctrlKey || e.metaKey ? 'copy' : 'move'
    dropKey = it.key
  }

  function drop(e, it) {
    if (dropKey !== it.key) return
    e.preventDefault()
    e.stopPropagation()
    dropKey = null
    dnd.drop(e, it)
  }
</script>

{#snippet check(it)}
  {#if ontoggle}
    <input
      class="check"
      type="checkbox"
      checked={selected.has(it.key)}
      aria-label={t('select.item', { name: it.name })}
      onclick={(e) => toggle(e, it)}
      ondblclick={(e) => e.stopPropagation()}
    />
  {/if}
{/snippet}

{#if folders.length}
  <h3 class="head">{t('files.folders')}</h3>
  <div class="folders" class:selecting class:checks={!!ontoggle}>
    {#each folders as it (it.key)}
      <div
        class="folder"
        class:sel={selected.has(it.key)}
        class:drop={dropKey === it.key}
        role="button"
        tabindex="0"
        draggable={dnd?.draggable ?? false}
        onclick={(e) => onclick(e, it)}
        ondblclick={() => ondblclick(it)}
        onmousedown={(e) => onaux && e.button === 1 && e.preventDefault()}
        onauxclick={(e) => onaux && e.button === 1 && onaux(e, it)}
        oncontextmenu={(e) => oncontext(e, it)}
        onkeydown={(e) => onkey(e, it)}
        ondragstart={(e) => dnd?.start(e, it)}
        ondragend={() => dnd?.end()}
        ondragover={(e) => dragover(e, it)}
        ondragleave={() => dropKey === it.key && (dropKey = null)}
        ondrop={(e) => drop(e, it)}
        use:longpress={() => onlongpress(it)}
      >
        {@render check(it)}
        <span class="ico"><Icon name="folder" /></span>
        <span class="name">{it.name}</span>
      </div>
    {/each}
  </div>
{/if}

{#if files.length}
  {#if folders.length}<h3 class="head">{t('files.files')}</h3>{/if}
  <div class="cards" class:selecting class:checks={!!ontoggle}>
    {#each files as it (it.key)}
      <div
        class="card-item"
        class:sel={selected.has(it.key)}
        role="button"
        tabindex="0"
        draggable={dnd?.draggable ?? false}
        onclick={(e) => onclick(e, it)}
        ondblclick={() => ondblclick(it)}
        oncontextmenu={(e) => oncontext(e, it)}
        onkeydown={(e) => onkey(e, it)}
        ondragstart={(e) => dnd?.start(e, it)}
        ondragend={() => dnd?.end()}
        use:longpress={() => onlongpress(it)}
      >
        {@render check(it)}
        <span class="title">
          <span class="ico small"><Icon name={iconFor(it.name)} size={18} /></span>
          <span class="name">{it.name}</span>
        </span>
        <span class="preview">
          {#if hasThumb(it.name) && !failed.has(thumbKey(it))}
            <img src={srcFor(it)} srcset={srcsetFor(it)} sizes={cardSizes} alt="" loading="lazy" draggable="false" onerror={() => fail(it)} />
          {:else}
            <span class="big"><Icon name={iconFor(it.name)} size={48} /></span>
          {/if}
        </span>
        {#if showPlace}<span class="place dim">{it.place}</span>{/if}
      </div>
    {/each}
  </div>
{/if}

<style>
  .head {
    margin: 14px 2px 10px;
    font-size: 0.95rem;
    font-weight: 600;
  }

  .folders {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 12px;
  }

  .folder {
    position: relative;
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
    padding: 13px 16px;
    border: 1px solid transparent;
    border-radius: var(--radius);
    background: var(--surface-2);
    color: var(--text);
    text-align: left;
    user-select: none;
    cursor: default;
  }

  .folder:hover,
  .card-item:hover {
    background: var(--surface-3);
  }

  .sel,
  .sel:hover {
    border-color: var(--accent);
    background: var(--accent-soft);
  }

  .folder.drop {
    border-color: var(--accent);
    border-style: dashed;
    background: var(--accent-soft);
  }

  /* Das Kästchen: bei Mausberührung, während einer Auswahl und auf Geräten ohne Maus sichtbar. */
  .check {
    width: 18px;
    height: 18px;
    margin: 0;
    flex: none;
    accent-color: var(--accent);
    cursor: pointer;
    opacity: 0;
    transition: opacity 0.1s;
  }

  .folder:hover .check,
  .card-item:hover .check,
  .folder:focus-within .check,
  .card-item:focus-within .check,
  .selecting .check,
  .sel .check {
    opacity: 1;
  }

  @media (hover: none) {
    .check {
      opacity: 1;
    }
  }

  /* In der Ordnerkachel steht das Kästchen vor dem Symbol; erst sichtbar, verdrängt es nichts. */
  .folder .check {
    position: absolute;
    left: 8px;
    top: 50%;
    transform: translateY(-50%);
  }

  .checks .folder:hover .ico,
  .checks.selecting .folder .ico,
  .checks .folder.sel .ico {
    visibility: hidden;
  }

  @media (hover: none) {
    .checks .folder .ico {
      visibility: hidden;
    }
  }

  .card-item .check {
    position: absolute;
    left: 10px;
    top: 10px;
    z-index: 1;
  }

  .ico {
    display: inline-flex;
    flex: none;
    color: var(--accent);
  }

  .ico.small {
    color: var(--text-dim);
  }

  .name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .cards {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
    gap: 12px;
  }

  .card-item {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
    padding: 5px;
    border: 1px solid transparent;
    border-radius: var(--radius);
    background: var(--surface-2);
    color: var(--text);
    text-align: left;
    user-select: none;
    cursor: default;
  }

  .checks .card-item:hover .title .ico,
  .checks.selecting .card-item .title .ico,
  .checks .card-item.sel .title .ico {
    visibility: hidden;
  }

  @media (hover: none) {
    .checks .card-item .title .ico {
      visibility: hidden;
    }
  }

  .title {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    padding: 3px 5px 0;
  }

  .preview {
    display: grid;
    place-items: center;
    aspect-ratio: 4 / 3;
    overflow: hidden;
    border-radius: calc(var(--radius) - 4px);
    background: var(--surface);
  }

  .preview img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .big {
    display: inline-flex;
    color: var(--text-dim);
    opacity: 0.6;
  }

  .place {
    padding: 0 4px;
    font-size: 0.78rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  @media (max-width: 720px) {
    .folders {
      grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
      gap: 8px;
    }

    .cards {
      grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
      gap: 8px;
    }

    .folder {
      padding: 12px;
    }

    .folder .check {
      left: 12px;
    }

    .card-item {
      padding: 8px;
    }

    .card-item .check {
      left: 12px;
      top: 12px;
    }
  }
</style>
