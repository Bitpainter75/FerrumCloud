<script>
  // Auswahl der Ordner eines Postfachs, die dieses Gerät offline hält (Vorgabe der Posteingang).
  // Die Auswahl liegt je Gerät, Konto und Postfach im Browser; Abwählen entfernt die Mails des
  // Ordners sofort aus dem Speicher, Anwählen holt sie im Hintergrund. Die Kästchen bleiben dabei
  // bedienbar: die Wahl gilt sofort, ein laufendes Laden wird mit der neuen Wahl neu begonnen.
  // Je Ordner steht, ob er gerade geladen wird ("n von m") bzw. wie viel Platz er belegt.
  import { untrack } from 'svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { formatBytes } from '../../lib/format.js'
  import { listFolders } from '../../lib/mailclient.js'
  import { itemId } from '../../lib/offlinecore.js'
  import { mailFolderStatus } from '../../lib/offlinerun.js'
  import { offline, setMailFolders, mailOfflineFolders } from '../../lib/offlinestore.svelte.js'

  let { mailbox } = $props()

  let folders = $state(null)
  // Die Auswahl gilt für dieses eine Postfach; die Komponente entsteht je Postfach neu.
  let chosen = $state(untrack(() => mailOfflineFolders(mailbox.id)))
  let error = $state('')

  const entryId = untrack(() => itemId({ kind: 'mail', accountId: mailbox.id }))
  let entry = $derived(offline.items.find((it) => it.id === entryId))
  let load = $derived(offline.mailLoad[mailbox.id])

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

  // toggle speichert die Wahl sofort und wartet nicht auf das Laden (läuft im Hintergrund).
  function toggle(path, on) {
    const next = on ? [...chosen.filter((p) => p !== path), path] : chosen.filter((p) => p !== path)
    chosen = next
    error = ''
    setMailFolders(mailbox.id, mailbox.name, next).then(
      (ok) => {
        if (!ok && offline.error) error = offline.error
      },
      (err) => (error = errorText(err)),
    )
  }

  function statusText(st) {
    if (st.state === 'loading') return st.total ? t('mail.offline.loadingCount', { done: st.done, total: st.total }) : t('mail.offline.loading')
    if (st.state === 'waiting') return t('mail.offline.waiting')
    if (st.state === 'stored') return formatBytes(st.size)
    return ''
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
        {@const st = mailFolderStatus(f.path, chosen, entry, load)}
        <li style={'padding-left:' + depth(f) * 18 + 'px'}>
          <label class="check">
            <input type="checkbox" checked={chosen.includes(f.path)} disabled={offline.active} onchange={(e) => toggle(f.path, e.currentTarget.checked)} />
            <span class="name">{label(f)}</span>
            {#if st.state === 'loading' || st.state === 'waiting'}
              <span class="status dim" role="status"><span class="spinner" aria-hidden="true"></span>{statusText(st)}</span>
            {:else if statusText(st)}
              <span class="status dim">{statusText(st)}</span>
            {/if}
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

  .name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-left: auto;
    padding-right: 6px;
    font-size: 0.8rem;
    white-space: nowrap;
  }

  .spinner {
    width: 11px;
    height: 11px;
    border: 2px solid var(--border);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.9s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .spinner {
      animation-duration: 3s;
    }
  }

  .small {
    font-size: 0.82rem;
  }
</style>
