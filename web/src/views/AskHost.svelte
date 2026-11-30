<script>
  // Zeigt die offene Rückfrage aus lib/ask.svelte.js an.
  import Dialog from './files/Dialog.svelte'
  import { asking, answer } from '../lib/ask.svelte.js'
  import { t } from '../lib/i18n.js'

  let value = $state('')
  let req = $derived(asking.current)

  $effect(() => {
    if (req?.kind === 'text') value = req.initial ?? ''
  })

  function cancel() {
    answer(req?.kind === 'text' ? null : false)
  }

  function submit(e) {
    e.preventDefault()
    answer(req.kind === 'text' ? value : true)
  }
</script>

{#if req}
  <Dialog title={req.kind === 'text' ? req.message : t('ask.title')} onclose={cancel}>
    <form id="ask-form" onsubmit={submit}>
      {#if req.kind !== 'text'}<p class="msg">{req.message}</p>{/if}
      {#if req.kind === 'text'}
        <!-- svelte-ignore a11y_autofocus -->
        <input type={req.password ? 'password' : 'text'} bind:value autofocus />
      {/if}
    </form>
    {#snippet actions()}
      <button type="button" onclick={cancel}>{t('files.cancel')}</button>
      <!-- svelte-ignore a11y_autofocus -->
      <button class="accent" class:danger={req.danger} form="ask-form" autofocus={req.kind !== 'text'}>{req.okLabel || t('files.ok')}</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  .msg {
    margin: 0 0 12px;
    white-space: pre-line;
  }

  .danger {
    background: var(--danger);
    border-color: var(--danger);
    color: #fff;
  }
</style>
