<script>
  // Konto löschen: was mit dem persönlichen Ordner geschieht. Vorgabe ist Behalten als
  // gemeinsamer Bereich "Ehemals <Name>", den nur Administratoren sehen. Endgültiges Löschen
  // verlangt, den Benutzernamen einzutippen.
  import Dialog from './files/Dialog.svelte'
  import { t } from '../lib/i18n.js'

  let { user, busy = false, onconfirm, onclose } = $props()
  let mode = $state('keep')
  let typed = $state('')

  let ok = $derived(mode === 'keep' || typed.trim() === user.username)

  function submit(e) {
    e.preventDefault()
    if (ok) onconfirm?.(mode)
  }
</script>

<Dialog title={t('accounts.deleteTitle', { name: user.username })} {onclose}>
  <form id="delete-user" onsubmit={submit}>
    <p>{t('accounts.deleteFilesQuestion')}</p>
    <label class="choice">
      <input type="radio" bind:group={mode} value="keep" />
      <span>
        <strong>{t('accounts.deleteKeep')}</strong>
        <span class="dim">{t('accounts.deleteKeepHint', { name: user.username })}</span>
      </span>
    </label>
    <label class="choice">
      <input type="radio" bind:group={mode} value="delete" />
      <span>
        <strong>{t('accounts.deleteFiles')}</strong>
        <span class="dim">{t('accounts.deleteFilesHint')}</span>
      </span>
    </label>
    {#if mode === 'delete'}
      <label>
        {t('accounts.deleteTypeName', { name: user.username })}
        <!-- svelte-ignore a11y_autofocus -->
        <input bind:value={typed} autocomplete="off" autofocus />
      </label>
    {/if}
  </form>
  {#snippet actions()}
    <button type="button" onclick={() => onclose?.()}>{t('files.cancel')}</button>
    <button class="accent danger" form="delete-user" disabled={!ok || busy}>{t('accounts.delete')}</button>
  {/snippet}
</Dialog>

<style>
  p {
    margin: 0 0 12px;
  }

  .choice {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 8px 0;
    color: var(--text);
  }

  .choice input {
    width: auto;
    margin: 4px 0 0;
  }

  .choice > span {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .danger {
    background: var(--danger);
    border-color: var(--danger);
    color: #fff;
  }
</style>
