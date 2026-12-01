<script>
  // "Wiedergabe auf": dieser Browser oder ein Lyrion-Gerät. Die Geräte aller eigenen
  // Lyrion-Server werden beim Öffnen frisch abgefragt. Mit einem Gerät steuert die Player-Leiste
  // dieses Gerät (lib/lyrionremote.svelte.js).
  import Icon from '../Icon.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { player } from '../../lib/player.svelte.js'
  import { getServers, getPlayers } from '../../lib/lyrion.js'
  import { useDevice, useBrowser, remoteState } from '../../lib/lyrionremote.svelte.js'

  // down: Menü klappt nach unten auf (Werkzeugleiste oben); labeled: Name immer neben dem Knopf.
  let { down = false, labeled = false } = $props()

  let open = $state(false)
  let loading = $state(false)
  let groups = $state([]) // [{server, players, error}]

  async function toggle() {
    open = !open
    if (!open) return
    loading = true
    try {
      const servers = await getServers()
      groups = await Promise.all(
        (servers || []).map(async (s) => {
          try {
            return { server: s, players: (await getPlayers(s.id)) || [], error: '' }
          } catch (err) {
            return { server: s, players: [], error: errorText(err) }
          }
        }),
      )
    } catch {
      groups = []
    } finally {
      loading = false
    }
  }

  function pick(server, p) {
    open = false
    if (!server) useBrowser()
    else useDevice(server.id, p.id, p.name)
  }

  let label = $derived(player.remote ? player.remote.name || t('lyrion.device') : t('lyrion.thisBrowser'))
</script>

<span class="dp" class:down class:labeled>
  {#if labeled}
    <!-- In einer Werkzeuggruppe: Symbol und Name sind ein Knopf über die ganze Höhe; der Name
         fällt weg, wenn die Leiste zu eng wird (.lbl, PageBar), statt abgeschnitten zu werden. -->
    <button class="wide" class:on={!!player.remote} class:err={!!remoteState.error} title={remoteState.error ? errorText({ code: remoteState.error }) : t('lyrion.playOn', { name: label })} aria-label={t('lyrion.playOn', { name: label })} aria-expanded={open} onclick={toggle}>
      <Icon name="devices" size={18} /><span class="lbl" class:local={!player.remote}>{label}</span>
    </button>
  {:else}
    <button class="ib" class:on={!!player.remote} class:err={!!remoteState.error} title={t('lyrion.playOn', { name: label })} aria-label={t('lyrion.playOn', { name: label })} aria-expanded={open} onclick={toggle}>
      <Icon name="devices" size={18} />
    </button>
    {#if player.remote}<span class="name small" title={remoteState.error ? errorText({ code: remoteState.error }) : label}>{label}</span>{/if}
  {/if}
  {#if open}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <div class="scrim" role="presentation" onclick={() => (open = false)}></div>
    <div class="menu card" role="menu">
      <div class="head dim small">{t('lyrion.playOnTitle')}</div>
      <button class="opt" class:sel={!player.remote} role="menuitem" onclick={() => pick(null)}><Icon name="music" size={16} /><span>{t('lyrion.thisBrowser')}</span></button>
      {#if loading}
        <p class="dim small pad">{t('app.loading')}</p>
      {:else}
        {#each groups as g (g.server.id)}
          <div class="head dim small">{g.server.name}</div>
          {#if g.error}<p class="error small pad">{g.error}</p>{/if}
          {#each g.players as p (p.id)}
            <button class="opt" class:sel={player.remote?.server === g.server.id && player.remote?.playerId === p.id} role="menuitem" onclick={() => pick(g.server, p)}>
              <Icon name="volume" size={16} /><span>{p.name}</span>{#if !p.connected}<span class="dim small">{' '}{t('lyrion.offline')}</span>{/if}
            </button>
          {:else}
            {#if !g.error}<p class="dim small pad">{t('lyrion.noPlayers')}</p>{/if}
          {/each}
        {/each}
      {/if}
    </div>
  {/if}
</span>

<style>
  .dp {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }

  /* Als Zelle einer Werkzeuggruppe (.tool-group): volle Höhe, Abstand wie die übrigen Knöpfe. */
  .dp.labeled {
    align-self: stretch;
  }

  .wide {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    height: 100%;
    padding: 0 12px;
    border: none;
    border-radius: 0;
    background: none;
    color: var(--text);
    white-space: nowrap;
    cursor: pointer;
  }

  .wide:hover {
    background: var(--surface-2);
  }

  .wide.on {
    color: var(--accent);
  }

  .wide.err {
    color: var(--danger);
  }

  .wide .local {
    color: var(--text-dim);
  }

  /* Wie die Beschriftungen der übrigen Werkzeuge erst ab 1100 px (lib/theme.css). */
  @media (max-width: 1100px) {
    .wide .lbl {
      display: none;
    }
  }

  .ib {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    padding: 0;
    border: none;
    border-radius: 50%;
    background: none;
    color: var(--text);
  }

  .ib:hover {
    background: var(--surface-2);
  }

  .ib.on {
    color: var(--accent);
  }

  .ib.err {
    color: var(--danger);
  }

  .name {
    max-width: 120px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--accent);
  }

  .name.local {
    color: var(--text-dim);
  }

  .scrim {
    position: fixed;
    inset: 0;
    z-index: 70;
  }

  .menu {
    position: absolute;
    right: 0;
    bottom: calc(100% + 8px);
    z-index: 71;
    display: flex;
    flex-direction: column;
    min-width: 240px;
    max-height: 60vh;
    overflow: auto;
    padding: 6px;
    box-shadow: var(--shadow);
  }

  .down .menu,
  :global(.full) .menu {
    top: calc(100% + 8px);
    bottom: auto;
  }

  .head {
    margin: 8px 8px 2px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .opt {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .opt:hover {
    background: var(--surface-2);
  }

  .opt.sel {
    color: var(--accent);
    font-weight: 600;
  }

  .pad {
    margin: 4px 10px;
  }
</style>
