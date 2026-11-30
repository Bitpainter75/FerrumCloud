<script>
  // "In den Eingang": die Mail als PDF samt Anhängen in einen Eingang der Sicht Dokumente legen
  // (dieselbe Umwandlung wie der Mailabruf), wahlweise danach in einen IMAP-Ordner verschieben.
  import { onMount } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { mailToInbox } from '../../lib/mailclient.js'

  let { account, folder, uid, moveTargets = [], onclose, ondone } = $props()

  let inboxes = $state([])
  let inbox = $state(0)
  let moveTo = $state('')
  let busy = $state(false)
  let error = $state('')

  onMount(async () => {
    try {
      inboxes = await get('/m/files/docs/inboxes')
    } catch {
      inboxes = []
    }
  })

  async function submit(e) {
    e.preventDefault()
    busy = true
    error = ''
    try {
      const res = await mailToInbox(account, { folder, uid, inbox: Number(inbox), moveTo })
      ondone?.(res)
    } catch (err) {
      error = errorText(err)
    } finally {
      busy = false
    }
  }
</script>

<Dialog title={t('mailclient.toInbox')} {onclose}>
  <form id="to-inbox" onsubmit={submit}>
    <p class="dim">{t('mailclient.toInboxHint')}</p>
    <label>
      {t('mailclient.toInboxTarget')}
      <select bind:value={inbox}>
        <option value={0}>{t('mailclient.toInboxDefault')}</option>
        {#each inboxes as i (i.id)}<option value={i.id}>{i.name}{i.shared ? ' (' + i.areaName + ')' : ''}</option>{/each}
      </select>
    </label>
    <label>
      {t('mailclient.toInboxMove')}
      <select bind:value={moveTo}>
        <option value="">{t('mailclient.toInboxKeep')}</option>
        {#each moveTargets as f (f.path)}<option value={f.path}>{f.label}</option>{/each}
      </select>
    </label>
    {#if error}<p class="error">{error}</p>{/if}
  </form>
  {#snippet actions()}
    <button type="button" onclick={onclose}>{t('mailclient.cancel')}</button>
    <button class="accent" type="submit" form="to-inbox" disabled={busy}>{t('mailclient.toInboxGo')}</button>
  {/snippet}
</Dialog>

<style>
  label {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  select {
    width: 100%;
  }
</style>
