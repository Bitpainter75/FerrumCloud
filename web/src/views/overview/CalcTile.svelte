<script>
  // Kachel Taschenrechner: rechnet nur im Browser mit dem eigenen Parser aus lib/calc.js. Eingabe
  // per Tastatur (Enter rechnet, Esc löscht) oder Tastenfeld; das Ergebnis erscheint schon beim
  // Tippen. Verlauf der letzten zehn Rechnungen je Browser, ein Klick übernimmt das Ergebnis.
  import { onMount, tick } from 'svelte'
  import Tile from './Tile.svelte'
  import Icon from '../Icon.svelte'
  import { t, currentLanguage } from '../../lib/i18n.js'
  import { evaluate, formatNumber, inputNumber, loadHistory, pushHistory, saveHistory } from '../../lib/calc.js'

  let expr = $state('')
  let history = $state([])
  let inputEl = $state()
  let lang = $derived(currentLanguage())
  let decimal = $derived((1.5).toLocaleString(lang).includes(',') ? ',' : '.')
  let result = $derived(evaluate(expr))

  onMount(() => {
    history = loadHistory()
  })

  const keys = [
    { label: 'C', action: 'clear', cls: 'fn' },
    { label: '(', text: '(', cls: 'fn' },
    { label: ')', text: ')', cls: 'fn' },
    { label: '', action: 'back', cls: 'fn', icon: 'backspace' },
    { label: '7', text: '7' },
    { label: '8', text: '8' },
    { label: '9', text: '9' },
    { label: '÷', text: '/', cls: 'op' },
    { label: '4', text: '4' },
    { label: '5', text: '5' },
    { label: '6', text: '6' },
    { label: '×', text: '*', cls: 'op' },
    { label: '1', text: '1' },
    { label: '2', text: '2' },
    { label: '3', text: '3' },
    { label: '-', text: '-', cls: 'op' },
    { label: '0', text: '0' },
    { label: 'dec', text: 'dec' },
    { label: '%', text: '%', cls: 'op' },
    { label: '+', text: '+', cls: 'op' },
    { label: '^', text: '^', cls: 'op' },
    { label: '=', action: 'equals', cls: 'eq' },
  ]

  async function insert(text) {
    const el = inputEl
    const start = el?.selectionStart ?? expr.length
    const end = el?.selectionEnd ?? expr.length
    expr = expr.slice(0, start) + text + expr.slice(end)
    await tick()
    el?.focus()
    el?.setSelectionRange(start + text.length, start + text.length)
  }

  async function back() {
    const el = inputEl
    let start = el?.selectionStart ?? expr.length
    let end = el?.selectionEnd ?? expr.length
    if (start === end) start = Math.max(0, start - 1)
    expr = expr.slice(0, start) + expr.slice(end)
    await tick()
    el?.focus()
    el?.setSelectionRange(start, start)
  }

  function clear() {
    expr = ''
    inputEl?.focus()
  }

  function equals() {
    if (result.value === undefined) return
    history = pushHistory(history, expr, result.value)
    saveHistory(history)
    expr = inputNumber(result.value, lang)
    inputEl?.focus()
  }

  function press(k) {
    if (k.action === 'clear') clear()
    else if (k.action === 'back') back()
    else if (k.action === 'equals') equals()
    else insert(k.text === 'dec' ? decimal : k.text)
  }

  function onkey(e) {
    if (e.key === 'Enter' || e.key === '=') {
      e.preventDefault()
      equals()
    } else if (e.key === 'Escape' && expr) {
      e.preventDefault()
      e.stopPropagation()
      clear()
    }
  }

  function useEntry(entry) {
    expr = inputNumber(entry.value, lang)
    inputEl?.focus()
  }

  function clearHistory() {
    history = []
    saveHistory(history)
  }
</script>

<Tile icon="calculator" title={t('overview.calc.title')}>
  <div class="calc">
    <input
      bind:this={inputEl}
      bind:value={expr}
      class="expr"
      type="text"
      inputmode="decimal"
      autocomplete="off"
      spellcheck="false"
      maxlength="200"
      placeholder={t('calc.placeholder')}
      aria-label={t('overview.calc.title')}
      onkeydown={onkey}
    />
    <div class="result" class:err={result.error && result.error !== 'empty'} aria-live="polite">
      {#if result.value !== undefined}
        = {formatNumber(result.value, lang)}
      {:else if result.error && result.error !== 'empty'}
        {t('calc.error.' + result.error)}
      {:else}
        &nbsp;
      {/if}
    </div>
    <div class="pad">
      {#each keys as k (k.label + (k.text || k.action))}
        <button
          class="key {k.cls || ''}"
          onclick={() => press(k)}
          title={k.action === 'clear' ? t('calc.clear') : k.action === 'back' ? t('calc.back') : k.action === 'equals' ? t('calc.equals') : undefined}
          aria-label={k.action === 'back' ? t('calc.back') : undefined}
        >
          {#if k.icon}<Icon name="backspace" size={18} />{:else if k.text === 'dec'}{decimal}{:else}{k.label}{/if}
        </button>
      {/each}
    </div>
    {#if history.length}
      <div class="hist-head">
        <span class="dim small">{t('calc.history')}</span>
        <button class="link small" onclick={clearHistory}>{t('calc.clearHistory')}</button>
      </div>
      <ul class="ov-list hist">
        {#each history as h, i (i + h.expr)}
          <li>
            <button class="ov-row" onclick={() => useEntry(h)} title={t('calc.useResult')}>
              <span class="ov-main"><span class="ov-name hexpr">{h.expr}</span></span>
              <span class="hval">= {formatNumber(h.value, lang)}</span>
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</Tile>

<style>
  .calc {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .expr {
    width: 100%;
    font-size: 1.1rem;
    font-variant-numeric: tabular-nums;
    text-align: right;
  }

  .result {
    min-height: 1.6em;
    padding: 0 4px;
    font-size: 1.35rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    text-align: right;
    overflow-wrap: anywhere;
  }

  .result.err {
    color: var(--text-dim);
    font-size: 0.95rem;
    font-weight: 400;
  }

  .pad {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 6px;
  }

  .key {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-height: 40px;
    padding: 0;
    font-size: 1.05rem;
    font-variant-numeric: tabular-nums;
  }

  .key.fn {
    color: var(--text-dim);
  }

  .key.op {
    color: var(--accent);
    font-weight: 600;
  }

  .key.eq {
    grid-column: span 3;
    border-color: var(--accent);
    background: var(--accent);
    color: var(--accent-text);
    font-weight: 700;
  }

  .hist-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-top: 4px;
  }

  .link {
    padding: 2px 4px;
    border: none;
    background: none;
    color: var(--accent);
  }

  .small {
    font-size: 0.8rem;
  }

  .hist .ov-row {
    min-height: 32px;
    padding: 3px 8px;
  }

  .hexpr {
    color: var(--text-dim);
    font-size: 0.85rem;
  }

  .hval {
    flex: none;
    font-variant-numeric: tabular-nums;
  }
</style>
