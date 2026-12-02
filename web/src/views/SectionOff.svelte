<script>
  // Ruhiger Hinweis statt einer Seite, wenn ein Bereich für das Konto abgeschaltet ist (Bereiche
  // je Konto, lib/sections.js), oder wenn gar kein Bereich freigeschaltet ist (section leer).
  // Kontomenü, Abmelden und die Seiten des Kontos bleiben über den Rahmen erreichbar.
  import AppFrame from './AppFrame.svelte'
  import Icon from './Icon.svelte'
  import { t } from '../lib/i18n.js'
  import { navigate } from '../lib/router.svelte.js'
  import { accountPath } from '../lib/account.js'

  // section: der abgeschaltete Bereich ('' heißt: nichts ist freigeschaltet); start: Adresse der
  // Startseite des Kontos ('' wenn es keine gibt).
  let { me, onLogout, section = '', start = '' } = $props()

  function go(e, path) {
    e.preventDefault()
    navigate(path)
  }
</script>

<AppFrame {me} {onLogout}>
  <div class="off card">
    <Icon name="lock" size={28} />
    {#if section}
      <h2>{t('sections.offTitle')}</h2>
      <p class="dim">{t('sections.offText', { section: t('sections.name.' + section) })}</p>
    {:else}
      <h2>{t('sections.noneTitle')}</h2>
      <p class="dim">{t('sections.noneText')}</p>
    {/if}
    <div class="links">
      {#if section && start}<a href={start} onclick={(e) => go(e, start)}>{t('sections.toStart')}</a>{/if}
      <a href={accountPath('appearance')} onclick={(e) => go(e, accountPath('appearance'))}>{t('account.title')}</a>
    </div>
  </div>
</AppFrame>

<style>
  .off {
    max-width: 520px;
    margin: 48px auto;
    padding: 28px 24px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    text-align: center;
    color: var(--text-dim);
  }

  .off h2 {
    margin: 4px 0 0;
    font-size: 1.1rem;
    color: var(--text);
  }

  .off p {
    margin: 0;
  }

  .links {
    display: flex;
    gap: 18px;
    margin-top: 8px;
  }
</style>
