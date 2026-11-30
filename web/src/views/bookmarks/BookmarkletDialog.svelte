<script>
  // Wege, von außen ein Lesezeichen anzulegen: am Desktop das Bookmarklet in der
  // Lesezeichenleiste, auf dem Handy "Teilen" an die installierte App.
  import Dialog from '../files/Dialog.svelte'
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { publicOrigin } from '../../lib/instance.svelte.js'
  import { bookmarkletCode } from '../../lib/bookmarks.js'

  let { onclose } = $props()

  let code = $derived(bookmarkletCode(publicOrigin()))
  let copied = $state(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(code)
      copied = true
      setTimeout(() => (copied = false), 2000)
    } catch {
      copied = false
    }
  }
</script>

<Dialog title={t('bookmarks.addFromOutside')} {onclose} wide>
  <h3><Icon name="globe" size={18} /> {t('bookmarks.bookmarkletTitle')}</h3>
  <ol>
    <li>{t('bookmarks.bookmarklet1')}</li>
    <li>{t('bookmarks.bookmarklet2')}</li>
    <li>{t('bookmarks.bookmarklet3')}</li>
  </ol>
  <div class="drag-row">
    <!-- Zum Ziehen in die Lesezeichenleiste; ein Klick hier soll nichts auslösen. -->
    <a class="bookmarklet" href={code} onclick={(e) => e.preventDefault()} title={t('bookmarks.bookmarkletDrag')}>
      <Icon name="bookmark" size={16} />{t('bookmarks.bookmarkletName')}
    </a>
    <button onclick={copy}><Icon name={copied ? 'check' : 'copy'} size={16} /> {copied ? t('bookmarks.copied') : t('bookmarks.copyCode')}</button>
  </div>
  <p class="dim small">{t('bookmarks.bookmarkletCopyHint')}</p>

  <h3><Icon name="share" size={18} /> {t('bookmarks.shareTitle')}</h3>
  <p>{t('bookmarks.shareHint')}</p>
  <p class="dim small">{t('bookmarks.shareInstall')}</p>

  {#snippet actions()}
    <button class="accent" onclick={onclose}>{t('bookmarks.close')}</button>
  {/snippet}
</Dialog>

<style>
  h3 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 4px 0 8px;
    font-size: 1rem;
  }

  h3:not(:first-child) {
    margin-top: 20px;
  }

  ol {
    margin: 0 0 12px;
    padding-left: 20px;
    line-height: 1.6;
  }

  .drag-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
  }

  .drag-row button {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .bookmarklet {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 9px 16px;
    border: 1px dashed var(--accent);
    border-radius: 999px;
    background: var(--accent-soft);
    color: var(--accent);
    font-weight: 600;
    text-decoration: none;
    cursor: grab;
  }

  .small {
    font-size: 0.82rem;
  }
</style>
