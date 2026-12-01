<script>
  // Eingabe für Schlagworte: gesetzte als Chips, getippt wird dahinter. Komma oder Enter nimmt
  // das Getippte auf, Rücktaste im leeren Feld entfernt das letzte; darunter Vorschläge aus den
  // vorhandenen Schlagworten.
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { splitTags, addTag, tagSuggestions } from '../../lib/bookmarks.js'
  import { floating } from '../../lib/floating.js'

  let { value = $bindable([]), all = [], id = '' } = $props()

  let typed = $state('')
  let focused = $state(false)
  let input = $state()
  let box = $state(null)
  let suggestions = $derived(focused ? tagSuggestions(all, typed, value) : [])

  function oninput() {
    const { tags, rest } = splitTags(typed, value)
    if (tags.length) {
      value = [...value, ...tags]
      typed = rest
    }
  }

  function commit() {
    const next = addTag(value, typed)
    if (next !== value) value = next
    typed = ''
  }

  function onkeydown(e) {
    if (e.key === 'Enter') {
      if (!typed.trim()) return
      e.preventDefault()
      commit()
    } else if (e.key === 'Backspace' && !typed && value.length) {
      value = value.slice(0, -1)
    }
  }

  function pick(name) {
    value = addTag(value, name)
    typed = ''
    input?.focus()
  }

  function remove(tag) {
    value = value.filter((x) => x !== tag)
  }

  // Beim Verlassen nimmt das Feld auf, was noch getippt ist; kurz warten, damit ein Klick auf
  // einen Vorschlag vorher ankommt.
  function onblur() {
    setTimeout(() => {
      focused = false
      if (typed.trim()) commit()
    }, 150)
  }
</script>

<div class="tags-input">
  <div class="box" bind:this={box}>
    {#each value as tag (tag)}
      <span class="chip">{tag}<button type="button" aria-label={t('bookmarks.removeTag')} onclick={() => remove(tag)}><Icon name="close" size={12} /></button></span>
    {/each}
    <input
      {id}
      bind:this={input}
      bind:value={typed}
      placeholder={value.length ? '' : t('bookmarks.tagsHint')}
      autocomplete="off"
      {oninput}
      {onkeydown}
      onfocus={() => (focused = true)}
      {onblur}
    />
  </div>
  {#if suggestions.length}
    <!-- Am Ende der Seite (lib/floating.js), damit kein Dialog mit overflow die Liste abschneidet. -->
    <div class="sugg card" use:floating={box}>
      {#each suggestions as s (s.name)}
        <button type="button" onmousedown={(e) => e.preventDefault()} onclick={() => pick(s.name)}>
          <Icon name="tag" size={14} /><span>{s.name}</span><span class="n">{s.count}</span>
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .tags-input {
    position: relative;
  }

  .box {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    min-height: 42px;
    padding: 5px 8px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
  }

  .box:focus-within {
    border-color: var(--accent);
  }

  .box input {
    /* Feld im Rahmen der Chips: keine feste Höhe der Felder (theme.css). */
    height: auto;
    flex: 1;
    min-width: 120px;
    margin: 0;
    /* Knapp, damit das Feld auf dem Handy (16 px Schrift) nicht über die Höhe der Felder wächst. */
    padding: 2px 4px;
    border: none;
    background: none;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 2px 4px 2px 10px;
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
    font-size: 0.85rem;
    font-weight: 600;
  }

  .chip button {
    display: inline-flex;
    padding: 3px;
    border: none;
    border-radius: 50%;
    background: none;
    color: inherit;
  }

  /* Lage, Breite und Höhe setzt lib/floating.js. */
  .sugg {
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    padding: 4px;
    box-shadow: var(--shadow);
  }

  .sugg button {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 7px 10px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .sugg button:hover {
    background: var(--surface-2);
  }

  .sugg .n {
    margin-left: auto;
    color: var(--text-dim);
    font-size: 0.78rem;
  }
</style>
