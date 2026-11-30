<script>
  // Ziele einer zentralen Zuweisung (nur Administratoren): alle Konten, Gruppen und einzelne
  // Konten, auch zusammen. Gespeichert wird über onsave(targets); ein Fehler bleibt im Dialog.
  import { untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { hasTargets, toggleId } from '../../lib/libroots.js'

  let { label, initial, users = [], groups = [], onsave, onclose } = $props()

  // Eigene Kopie des Anfangsstands, damit Abbrechen nichts verändert.
  let targets = $state(untrack(() => ({ all: !!initial?.all, groups: [...(initial?.groups || [])], users: [...(initial?.users || [])] })))
  let busy = $state(false)
  let error = $state('')

  async function save() {
    error = ''
    busy = true
    try {
      await onsave(targets)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('libroots.targetsTitle', { name: label })} wide {onclose}>
  <p class="dim small">{t('libroots.targetsHint')}</p>
  <label class="check strong">
    <input type="checkbox" bind:checked={targets.all} />
    {t('libroots.allUsers')}
  </label>
  {#if groups.length}
    <div class="dim small">{t('accounts.groups')}</div>
    <div class="members">
      {#each groups as g (g.id)}
        <label class="check">
          <input
            type="checkbox"
            checked={targets.groups.includes(g.id)}
            onchange={(e) => (targets.groups = toggleId(targets.groups, g.id, e.currentTarget.checked))}
          />{g.name}
        </label>
      {/each}
    </div>
  {/if}
  <div class="dim small">{t('accounts.users')}</div>
  <div class="members">
    {#each users as u (u.id)}
      <label class="check">
        <input
          type="checkbox"
          checked={targets.users.includes(u.id)}
          onchange={(e) => (targets.users = toggleId(targets.users, u.id, e.currentTarget.checked))}
        />{u.username}
      </label>
    {/each}
  </div>
  {#if !hasTargets(targets)}<p class="small warn">{t('libroots.nobody')}</p>{/if}
  {#if error}<p class="error">{error}</p>{/if}
  <div class="btns">
    <span class="grow"></span>
    <button onclick={onclose}>{t('libroots.cancel')}</button>
    <button class="primary" disabled={busy} onclick={save}>{t('libroots.save')}</button>
  </div>
</Dialog>

<style>
  .small {
    font-size: 0.85rem;
    margin-top: 6px;
  }

  .warn {
    color: var(--danger);
  }

  label.check {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--text);
    margin: 0;
    min-height: 32px;
  }

  label.check input {
    width: auto;
    margin: 0;
  }

  label.strong {
    margin: 10px 0;
    font-weight: 600;
  }

  .members {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 18px;
    margin: 6px 0 12px;
  }

  .btns {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 12px;
  }

  .grow {
    flex: 1;
  }
</style>
