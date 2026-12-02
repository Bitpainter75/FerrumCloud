<script>
  // Das eine Suchfeld, ganz oben in der Bereichsleiste (auf dem Handy oben in der Schublade hinter
  // dem Menü). In einem Bereich mit eigener Liste sucht es dort (useSectionSearch), in der Ablage
  // beim Tippen über alles; auf anderen Seiten führt Enter mit dem Suchwort in die Ablage.
  // onsubmit: nach Enter (die Schublade schließt sich dann). primary: dieses Feld bekommt bei "/"
  // den Fokus vor dem Feld der Schublade (Suchfeld in der Kopfleiste der Übersicht).
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.js'
  import { navigate, route } from '../lib/router.svelte.js'
  import { globalSearch, submitSearch } from '../lib/searchstore.svelte.js'
  import { hasSection } from '../lib/navstate.svelte.js'

  let { onsubmit = null, primary = false } = $props()

  let onFiles = $derived(route.current.view === 'home' || (route.current.view === 'module' && route.current.id === 'files'))

  let section = $derived(globalSearch.section)
  let placeholder = $derived(section ? section.label() : t('files.searchHint'))

  function oninput() {
    if (section) section.onquery(globalSearch.query)
    else if (onFiles) submitSearch(globalSearch.query)
  }

  function onkeydown(e) {
    if (e.key === 'Enter' && section) {
      onsubmit?.()
    } else if (e.key === 'Escape' && section && globalSearch.query) {
      e.preventDefault()
      globalSearch.query = ''
      section.onquery('')
    } else if (e.key === 'Enter' && !onFiles && globalSearch.query.trim()) {
      e.preventDefault()
      // Ohne Ablage (Bereiche je Konto) sucht die Übersicht über alles, sonst gibt es kein Ziel.
      if (hasSection('files')) {
        navigate('/')
        submitSearch(globalSearch.query)
      } else if (hasSection('overview') && route.current.view !== 'overview') {
        navigate('/overview')
      }
      onsubmit?.()
    } else if (e.key === 'Enter' && onFiles) {
      onsubmit?.()
    } else if (e.key === 'Escape' && globalSearch.query) {
      e.preventDefault()
      globalSearch.query = ''
      if (onFiles) submitSearch('')
    }
  }
</script>

<label class="gsearch">
  <Icon name="search" size={16} />
  <input type="search" data-global-search data-search-primary={primary || undefined} {placeholder} aria-label={placeholder} bind:value={globalSearch.query} {oninput} {onkeydown} />
  <kbd>/</kbd>
</label>

<style>
  .gsearch {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    height: 38px;
    margin: 0;
    padding: 0 8px 0 12px;
    box-sizing: border-box;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg);
    color: var(--text-dim);
  }

  .gsearch:focus-within {
    border-color: var(--accent);
  }

  input {
    flex: 1;
    min-width: 0;
    height: 100%;
    margin: 0;
    padding: 0;
    border: none;
    background: none;
    color: var(--text);
    font-size: 0.9rem;
  }

  input:focus {
    outline: none;
  }

  kbd {
    padding: 0 6px;
    border: 1px solid var(--border);
    border-radius: 4px;
    font-family: var(--font-mono);
    font-size: 0.72rem;
  }

  @media (max-width: 900px) {
    kbd {
      display: none;
    }
  }
</style>
