<script>
  // Auswahl der Ordner eines Postfachs, die dieses Gerät offline hält (Vorgabe der Posteingang).
  // Die Auswahl liegt je Gerät, Konto und Postfach im Browser; Abwählen entfernt die Mails des
  // Ordners sofort aus dem Speicher, Anwählen holt sie im Hintergrund.
  import { untrack } from 'svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { listFolders } from '../../lib/mailclient.js'
  import { offline, setMailFolders, mailOfflineFolders } from '../../lib/offlinestore.svelte.js'

  let { mailbox } = $props()

  let folders = $state(null)
  // Die Auswahl gilt für dieses eine Postfach; die Komponente entsteht je Postfach neu.
  let chosen = $state(untrack(() => mailOfflineFolders(mailbox.id)))
  let error = $state('')
  let busy = $state(false)

  async function toggleOpen(e) {
    if (!e.currentTarget.open || folders) return
    try {
      folders = await listFolders(mailbox.id)
    } catch (err) {
      error = errorText(err)
    }
  }

  function depth(f) {
    return f.delim ? f.path.split(f.delim).length - 1 : 0
  }

  function label(f) {
    return f.special ? t('mailclient.folder.' + f.special) : f.name
  }

  async function toggle(path, on) {
    const next = on ? [...chosen.filter((p) => p !== path), path] : chosen.filter((p) => p !== path)
    chosen = next
    busy = true
    error = ''
    try {
      await setMailFolders(mailbox.id, mailbox.name, next)
      if (offline.error) error = offline.error
    } finally {
      busy = false
    }
  }
</script>

<details class="offline" ontoggle={toggleOpen}>
  <summary>{t('mail.offline.title')}: {chosen.length ? t('mail.offline.count', { n: chosen.length }) : t('mail.offline.off')}</summary>
  <p class="dim small">{t('mail.offline.hint')}</p>
  {#if error}<p class="error small">{error}</p>{/if}
  {#if !folders}
    {#if !error}<p class="dim small">{t('app.loading')}</p>{/if}
  {:else}
    <ul>
      {#each folders.filter((f) => !f.noSelect) as f (f.path)}
        <li style={'padding-left:' + depth(f) * 18 + 'px'}>
          <label class="check">
            <input type="checkbox" checked={chosen.includes(f.path)} disabled={busy || !!offline.job || offline.active} onchange={(e) => toggle(f.path, e.currentTarget.checked)} />
            {label(f)}
          </label>
        </li>
      {/each}
    </ul>
  {/if}
</details>

<style>
  .offline {
    margin: 0 0 8px 18px;
    font-size: 0.88rem;
  }

  summary {
    cursor: pointer;
    color: var(--text-dim);
  }

  ul {
    list-style: none;
    margin: 4px 0 0;
    padding: 0;
    max-height: 260px;
    overflow: auto;
  }

  .check {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 2px 0;
    color: var(--text);
  }

  .check input {
    width: auto;
    margin: 0;
  }

  .small {
    font-size: 0.82rem;
  }
</style>
