<script>
  // Eingabe mehrerer Adressen als Chips (An, Kopie, Blindkopie). Komma, Semikolon, Enter und
  // Verlassen des Felds machen aus dem Getippten Chips; ungültige Teile bleiben rot im Feld
  // stehen. Vorschläge kommen aus den zuletzt verwendeten Empfängern des Kontos, aus allen
  // lesbaren Adressbüchern und aus den Absendern empfangener Mails; eine Gruppe setzt alle
  // Adressen ihrer Mitglieder ein.
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { floating } from '../../lib/floating.js'
  import { parseAddresses, formatAddress, addUnique, suggestRecipients, expandSuggestion, suggestionKey } from '../../lib/mailclient.js'

  // stacked: Beschriftung über dem Feld (Formulare wie der Termin-Dialog) statt links daneben.
  let { label, list = $bindable([]), id, autofocus = false, stacked = false } = $props()

  let text = $state('')
  let bad = $state(false)
  let suggestions = $state([])
  let active = $state(-1)
  let timer
  let chips = $state(null)

  function commit() {
    if (!text.trim()) {
      bad = false
      return true
    }
    const r = parseAddresses(text)
    list = addUnique(list, r.list)
    text = r.bad.join(', ')
    bad = r.bad.length > 0
    suggestions = []
    return !bad
  }

  function remove(i) {
    list = list.filter((_, j) => j !== i)
  }

  function choose(a) {
    list = addUnique(list, expandSuggestion(a))
    text = ''
    bad = false
    suggestions = []
    active = -1
  }

  function oninput() {
    bad = false
    if (/[,;]\s*$/.test(text)) {
      commit()
      return
    }
    clearTimeout(timer)
    const q = text.trim()
    if (q.length < 2) {
      suggestions = []
      return
    }
    timer = setTimeout(async () => {
      try {
        const res = await suggestRecipients(q)
        const have = new Set(list.map((a) => a.addr.toLowerCase()))
        suggestions = res.filter((a) => a.group || !have.has((a.addr || '').toLowerCase())).slice(0, 15)
        active = -1
      } catch {
        suggestions = []
      }
    }, 200)
  }

  function onkeydown(e) {
    if (suggestions.length && (e.key === 'ArrowDown' || e.key === 'ArrowUp')) {
      e.preventDefault()
      active = (active + (e.key === 'ArrowDown' ? 1 : -1) + suggestions.length) % suggestions.length
      return
    }
    if (e.key === 'Enter' && !e.ctrlKey && !e.metaKey) {
      e.preventDefault()
      if (active >= 0 && suggestions[active]) choose(suggestions[active])
      else commit()
      return
    }
    if (e.key === 'Escape' && suggestions.length) {
      e.stopPropagation()
      suggestions = []
      return
    }
    if (e.key === 'Backspace' && !text && list.length) {
      list = list.slice(0, -1)
    }
  }

  function onpaste(e) {
    const pasted = e.clipboardData?.getData('text') || ''
    if (/[,;\n]/.test(pasted)) {
      e.preventDefault()
      text = (text + ' ' + pasted).trim()
      commit()
    }
  }

  // Beim Senden wird noch Getipptes übernommen: commit gibt false, wenn etwas ungültig blieb.
  export function flush() {
    return commit()
  }
</script>

<div class="addr" class:bad class:stacked>
  <label class="lbl" for={id}>{label}</label>
  <div class="chips" bind:this={chips}>
    {#each list as a, i (a.addr + i)}
      <span class="chip" title={formatAddress(a)}>
        <span class="chip-text">{a.name || a.addr}</span>
        <button type="button" class="x" onclick={() => remove(i)} aria-label={t('mailclient.removeAddress')}><Icon name="close" size={12} /></button>
      </span>
    {/each}
    <!-- svelte-ignore a11y_autofocus -->
    <input
      {id}
      type="text"
      bind:value={text}
      {oninput}
      {onkeydown}
      {onpaste}
      onblur={() => setTimeout(commit, 150)}
      autocomplete="off"
      spellcheck="false"
      {autofocus}
    />
  </div>
  {#if suggestions.length}
    <!-- Am Ende der Seite (lib/floating.js), damit kein Dialog mit overflow die Liste abschneidet. -->
    <ul class="sugg" role="listbox" use:floating={chips}>
      {#each suggestions as s, i (suggestionKey(s))}
        <li role="option" aria-selected={i === active}>
          <button type="button" class:on={i === active} onmousedown={(e) => { e.preventDefault(); choose(s) }}>
            {#if s.group}
              <Icon name="users" size={16} /><strong class="nm">{s.group}</strong><span class="dim">{t('mailclient.groupMembers', { n: s.members.length })}</span>
            {:else}
              <!-- Gleich breiter Platz für das Symbol, damit Namen untereinander fluchten. -->
              <span class="ic">{#if s.contact}<Icon name="contacts" size={16} />{/if}</span>
              {#if s.name}<strong class="nm">{s.name}</strong><span class="dim">&lt;{s.addr}&gt;</span>{:else}<span class="nm">{s.addr}</span>{/if}
            {/if}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .addr {
    position: relative;
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 4px 0;
    border-bottom: 1px solid var(--border);
  }

  .lbl {
    flex: none;
    width: 64px;
    margin: 0;
    padding-top: 7px;
    color: var(--text-dim);
    font-size: 0.88rem;
  }

  .addr.stacked {
    flex-direction: column;
    align-items: stretch;
    gap: 4px;
    margin-top: 12px;
    padding: 0;
    border-bottom: none;
  }

  /* Handy: dieselbe schmale Beschriftung wie die übrigen Kopffelder des Schreibfensters. */
  @media (max-width: 900px) {
    .addr:not(.stacked) .lbl {
      width: 52px;
      padding-top: 9px;
    }
  }

  .stacked .lbl {
    width: auto;
    padding-top: 0;
    color: inherit;
    font-size: inherit;
  }

  /* Im Formular so hoch wie die übrigen Felder (theme.css); auf dem Handy mit 16 px Schrift
     darf das Feld darin dafür nicht höher werden. */
  .stacked .chips {
    align-content: center;
    align-items: center;
    min-height: var(--field-h);
    padding: 2px 8px;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--input);
  }

  .chips {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    gap: 4px;
    min-width: 0;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    max-width: 100%;
    padding: 2px 4px 2px 8px;
    border-radius: 999px;
    background: var(--surface-2);
    font-size: 0.88rem;
  }

  .chip-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .x {
    display: inline-flex;
    padding: 2px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  input {
    /* Feld im Rahmen der Chips: keine feste Höhe der Felder (theme.css). */
    height: auto;
    flex: 1;
    min-width: 120px;
    padding: 6px 4px;
    border: none;
    background: transparent;
  }

  .stacked input {
    padding: 4px;
  }

  .bad input {
    color: var(--danger, #e74c3c);
  }

  /* Lage, Breite und Höhe setzt lib/floating.js. */
  .sugg {
    overflow-y: auto;
    margin: 0;
    padding: 4px;
    list-style: none;
    border: 1px solid var(--border);
    border-radius: 8px;
    background: var(--surface);
    box-shadow: var(--shadow);
  }

  .sugg button {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-width: 0;
    padding: 7px 10px;
    border: none;
    border-radius: 6px;
    background: none;
    text-align: left;
    color: var(--text);
  }

  .sugg .ic {
    display: inline-flex;
    flex: none;
    width: 16px;
    color: var(--text-dim);
  }

  .sugg :global(svg) {
    flex: none;
  }

  .sugg .nm {
    overflow: hidden;
    flex: 0 1 auto;
    min-width: 0;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sugg .dim {
    overflow: hidden;
    flex: 1 1 0;
    min-width: 0;
    color: var(--text-dim);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sugg button.on,
  .sugg button:hover {
    background: var(--surface-2);
  }
</style>
