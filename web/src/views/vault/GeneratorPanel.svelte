<script>
  // Kennwortgenerator: Zeichen (Länge, Klassen, ähnliche Zeichen vermeiden) oder Passphrase aus
  // einer Wortliste. Die Einstellungen merkt sich der Browser (fnx-vault-gen). onuse übernimmt das
  // Ergebnis (im Dialog eines Eintrags), sonst Kopieren.
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { generate, defaultOptions, entropyBits } from '../../lib/passgen.js'
  import { copySecret } from '../../lib/vaultstore.svelte.js'
  import { rangeFill } from '../../lib/range.js'

  let { onuse = null } = $props()

  function loadOpts() {
    try {
      return { ...defaultOptions, ...JSON.parse(localStorage.getItem('fnx-vault-gen') || '{}') }
    } catch {
      return { ...defaultOptions }
    }
  }

  let o = $state(loadOpts())
  let value = $state('')
  let copied = $state(false)

  $effect(() => {
    const snap = JSON.stringify(o)
    try {
      localStorage.setItem('fnx-vault-gen', snap)
    } catch {
      // ohne Speicher gelten die Vorgaben
    }
    value = generate(JSON.parse(snap))
    copied = false
  })

  let bits = $derived(Math.round(entropyBits(o)))
  let level = $derived(bits < 50 ? 1 : bits < 70 ? 2 : bits < 90 ? 3 : 4)

  async function copy() {
    await copySecret(value)
    copied = true
  }
</script>

<div class="gen">
  <div class="result">
    <output class="mono" data-testid="generated">{value}</output>
    <button type="button" class="icon" onclick={() => (value = generate(o))} title={t('vault.regenerate')} aria-label={t('vault.regenerate')}><Icon name="refresh" size={18} /></button>
    <button type="button" class="icon" onclick={copy} title={t('vault.copy')} aria-label={t('vault.copy')}><Icon name={copied ? 'check' : 'copy'} size={18} /></button>
  </div>
  <div class="meter" data-level={level}><span style:width={level * 25 + '%'}></span></div>
  <p class="dim small">{t('vault.strengthBits', { n: bits })} · {t('vault.strength' + level)}</p>

  <div class="mode" role="radiogroup" aria-label={t('vault.genMode')}>
    <label><input type="radio" bind:group={o.mode} value="chars" /> {t('vault.genChars')}</label>
    <label><input type="radio" bind:group={o.mode} value="words" /> {t('vault.genWords')}</label>
  </div>

  {#if o.mode === 'words'}
    <label class="range">{t('vault.genWordCount', { n: o.words })}
      <input type="range" min="3" max="12" bind:value={o.words} style:--pct-n={rangeFill(o.words, 3, 12)} />
    </label>
    <label>{t('vault.genSeparator')}<input bind:value={o.separator} maxlength="3" class="sep" /></label>
    <label class="check"><input type="checkbox" bind:checked={o.capitalize} /> {t('vault.genCapitalize')}</label>
    <label class="check"><input type="checkbox" bind:checked={o.number} /> {t('vault.genNumber')}</label>
    <p class="dim small">{t('vault.genWordsSource')}</p>
  {:else}
    <label class="range">{t('vault.genLength', { n: o.length })}
      <input type="range" min="8" max="64" bind:value={o.length} style:--pct-n={rangeFill(o.length, 8, 64)} />
    </label>
    <label class="check"><input type="checkbox" bind:checked={o.upper} /> {t('vault.genUpper')}</label>
    <label class="check"><input type="checkbox" bind:checked={o.lower} /> {t('vault.genLower')}</label>
    <label class="check"><input type="checkbox" bind:checked={o.digits} /> {t('vault.genDigits')}</label>
    <label class="check"><input type="checkbox" bind:checked={o.symbols} /> {t('vault.genSymbols')}</label>
    <label class="check"><input type="checkbox" bind:checked={o.avoidSimilar} /> {t('vault.genAvoidSimilar')}</label>
  {/if}

  {#if onuse}
    <div class="page-actions"><button type="button" class="accent" onclick={() => onuse(value)}>{t('vault.genUse')}</button></div>
  {/if}
</div>

<style>
  .gen {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .result {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 10px 12px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
  }

  output {
    flex: 1;
    min-width: 0;
    font-family: var(--font-mono);
    font-size: 1.1rem;
    word-break: break-all;
  }

  .icon {
    display: inline-grid;
    place-items: center;
    padding: 6px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .icon:hover {
    color: var(--accent);
  }

  .meter {
    height: 6px;
    border-radius: 3px;
    background: var(--surface-2);
    overflow: hidden;
  }

  .meter span {
    display: block;
    height: 100%;
    background: var(--danger);
  }

  .meter[data-level='2'] span {
    background: #f0b21a;
  }

  .meter[data-level='3'] span,
  .meter[data-level='4'] span {
    background: var(--ok);
  }

  .mode {
    display: flex;
    gap: 16px;
  }

  .mode label,
  .check {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .small {
    margin: 0;
    font-size: 0.85rem;
  }

  .sep {
    width: 5em;
  }
</style>
