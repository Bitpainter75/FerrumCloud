<script>
  // Seite "Bereiche" eines Kontos in der Kontenverwaltung (/m/accounts/sections/<id>, nur
  // Administratoren, auch für das eigene Konto): je Bereich ein Schalter, gespeichert sofort.
  // Abhängigkeiten sind sichtbar: ohne Ablage sind Dokumente, Wiki und Bücher ausgegraut. Daten
  // werden beim Abschalten nie gelöscht.
  import { onMount } from 'svelte'
  import { get, api } from '../lib/api.js'
  import { t, errorText } from '../lib/i18n.js'
  import { navigate } from '../lib/router.svelte.js'
  import { sections, sectionIcons, blockedBy, effectiveSections, toggleSection } from '../lib/sections.js'
  import { setSections } from '../lib/navstate.svelte.js'
  import PageBar from './PageBar.svelte'
  import Icon from './Icon.svelte'

  let { me, userId } = $props()

  let user = $state(null)
  let disabled = $state([])
  let error = $state('')
  let notice = $state('')
  let busy = $state(false)
  let loaded = $state(false)

  let enabled = $derived(effectiveSections(disabled))

  onMount(async () => {
    try {
      const [users, res] = await Promise.all([get('/m/accounts/users'), get(`/m/accounts/users/${userId}/sections`)])
      user = (users || []).find((u) => u.id === userId) || null
      disabled = res.disabled || []
    } catch (err) {
      error = errorText(err)
    } finally {
      loaded = true
    }
  })

  async function toggle(id) {
    if (busy) return
    const next = toggleSection(disabled, id)
    busy = true
    error = ''
    notice = ''
    try {
      const res = await api('PUT', `/m/accounts/users/${userId}/sections`, { disabled: next })
      disabled = res.disabled || []
      notice = t('sections.saved')
      // Das eigene Konto: Navigation sofort nachziehen.
      if (userId === me.id) {
        me.sections = res.enabled
        setSections(res.enabled)
      }
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }

  // hintOf: Hinweis unter einem Schalter (Abhängigkeit oder Folge des Abschaltens).
  function hintOf(id) {
    const need = blockedBy(disabled, id)
    if (need) return t('sections.needs', { section: t('sections.name.' + need) })
    if (id === 'music' && !enabled.includes('files') && enabled.includes('music')) return t('sections.musicLyrionOnly')
    if (id === 'mail' && disabled.includes('mail') && enabled.includes('docs')) return t('sections.mailboxesViaDocs')
    return t('sections.hint.' + id)
  }
</script>

<PageBar icon="layers" title={user ? t('sections.titleFor', { name: user.username }) : t('sections.title')} onback={() => navigate('/m/accounts')} backLabel={t('module.accounts')} />

{#if error}<p class="error">{error}</p>{/if}
{#if notice}<p class="notice">{notice}</p>{/if}

{#if loaded && !error}
  <div class="card intro">
    <p>{t('sections.intro')}</p>
    <p class="dim small">{t('sections.adminAlways')}</p>
  </div>
  <div class="card list">
    {#each sections as id (id)}
      {@const need = blockedBy(disabled, id)}
      {@const on = !disabled.includes(id)}
      <label class="row" class:blocked={!!need}>
        <span class="ico"><Icon name={sectionIcons[id]} size={20} /></span>
        <span class="text">
          <strong>{t('sections.name.' + id)}</strong>
          <span class="dim small">{hintOf(id)}</span>
        </span>
        <span class="state dim small">{enabled.includes(id) ? t('settings.on') : t('settings.off')}</span>
        <input type="checkbox" class="switch" checked={on} disabled={busy} onchange={() => toggle(id)} aria-label={t('sections.name.' + id)} />
      </label>
    {/each}
  </div>
{/if}

<style>
  .intro {
    padding: 14px 16px;
    margin-bottom: 12px;
  }

  .intro p {
    margin: 0 0 6px;
  }

  .list {
    padding: 4px 0;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 16px;
    border-bottom: 1px solid var(--border);
    cursor: pointer;
  }

  .row:last-child {
    border-bottom: none;
  }

  .row.blocked .ico,
  .row.blocked strong {
    opacity: 0.55;
  }

  .ico {
    display: grid;
    place-items: center;
    width: 32px;
    color: var(--accent);
  }

  .text {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  .state {
    white-space: nowrap;
  }

  .switch {
    width: 18px;
    height: 18px;
  }

  .notice {
    color: var(--accent);
  }
</style>
