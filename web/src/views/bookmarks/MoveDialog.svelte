<script>
  // Ausgewählte Lesezeichen in einen Ordner verschieben (oder nach "Ohne Ordner").
  import { untrack } from 'svelte'
  import Dialog from '../files/Dialog.svelte'
  import FolderSelect from './FolderSelect.svelte'
  import { t } from '../../lib/i18n.js'

  let { count, folders, initial = 0, onclose, onmove, onfolder } = $props()
  let target = $state(untrack(() => initial))
  let error = $state('')
</script>

<Dialog title={t('bookmarks.moveTitle', { n: count })} {onclose}>
  <FolderSelect bind:value={target} {folders} oncreated={onfolder} onerror={(m) => (error = m)} />
  {#if error}<p class="error">{error}</p>{/if}
  {#snippet actions()}
    <button onclick={onclose}>{t('bookmarks.cancel')}</button>
    <button class="accent" onclick={() => onmove(Number(target) || 0)}>{t('bookmarks.move')}</button>
  {/snippet}
</Dialog>
