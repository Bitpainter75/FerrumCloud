<script>
  // Warteschlange, nach Album gruppiert (Kopf mit Cover, Zahl, Dauer, einklappbar). Der laufende
  // Titel ist hervorgehoben und bleibt im Blick. Umsortieren per Ziehen (Maus) oder Pfeilknöpfen,
  // abwählen statt entfernen, entfernen, leeren, als Liste speichern.
  import Icon from '../Icon.svelte'
  import CoverArt from './CoverArt.svelte'
  import { t, errorText } from '../../lib/i18n.js'
  import { askText, askConfirm } from '../../lib/ask.svelte.js'
  import { groupQueue, formatTime, createPlaylist } from '../../lib/music.js'
  import { player, infoOf, playIndex, moveQueue, toggleEnabled, removeAt, clearQueue } from '../../lib/player.svelte.js'

  let { compact = false } = $props()

  let collapsed = $state({})
  let dragFrom = $state(-1)
  let dropAt = $state(-1)
  let message = $state('')
  let listEl = $state(null)

  let groups = $derived(groupQueue(player.queue, infoOf))

  // Laufenden Titel im Blick halten.
  $effect(() => {
    const i = player.index
    if (!listEl || i < 0) return
    const el = listEl.querySelector(`[data-qi="${i}"]`)
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  function toggleGroup(key) {
    collapsed = { ...collapsed, [key]: !collapsed[key] }
  }

  async function saveAsList() {
    const name = await askText(t('music.saveQueueName'), '')
    if (!name) return
    try {
      // Lyrion-Titel kennen Wiedergabelisten nicht.
      await createPlaylist(name, player.queue.filter((q) => q.source !== 'lyrion'))
      message = t('music.savedList', { name })
    } catch (err) {
      message = errorText(err)
    }
  }

  async function clearAll() {
    if (await askConfirm(t('music.clearQueueConfirm'))) clearQueue()
  }

  function drop(i) {
    if (dragFrom >= 0 && dragFrom !== i) moveQueue(dragFrom, dragFrom < i ? i - 1 : i)
    dragFrom = -1
    dropAt = -1
  }
</script>

<div class="queue" class:compact>
  <div class="qhead">
    <strong>{t('music.queue')}</strong>
    <span class="dim small">{t('music.tracksCount', { n: player.queue.length })}</span>
    <span class="grow"></span>
    <button class="plain small" onclick={saveAsList} disabled={!player.queue.length}>{t('music.saveQueue')}</button>
    <button class="plain small" onclick={clearAll} disabled={!player.queue.length}>{t('music.clearQueue')}</button>
  </div>
  {#if message}<p class="dim small msg">{message}</p>{/if}
  <div class="qlist" bind:this={listEl}>
    {#each groups as g (g.key)}
      <div class="group">
        <button class="ghead" onclick={() => toggleGroup(g.key)} aria-expanded={!collapsed[g.key]}>
          <span class="gcover"><CoverArt area={g.area} dir={g.dir} track={g.cover} size={128} /></span>
          <span class="gtext">
            <strong>{g.title}</strong>
            <span class="dim small">{g.artist}{g.artist ? ' · ' : ''}{t('music.tracksCount', { n: g.items.length })}{g.duration ? ' · ' + formatTime(g.duration) : ''}</span>
          </span>
          <Icon name={collapsed[g.key] ? 'chevron-right' : 'chevron-down'} size={16} />
        </button>
        {#if !collapsed[g.key]}
          {#each g.items as i, k (player.queue[i].area + ':' + player.queue[i].path + ':' + i)}
            {@const q = player.queue[i]}
            {@const info = infoOf(q)}
            {#if g.discs[k]}<div class="disc dim small">{t('music.discN', { n: g.discs[k] })}</div>{/if}
            <div
              class="row"
              class:current={i === player.index}
              class:off={q.enabled === false}
              class:drop={dropAt === i}
              data-qi={i}
              role="listitem"
              draggable="true"
              ondragstart={(e) => {
                dragFrom = i
                e.dataTransfer?.setData('text/plain', String(i))
              }}
              ondragover={(e) => {
                if (dragFrom < 0) return
                e.preventDefault()
                dropAt = i
              }}
              ondragleave={() => dropAt === i && (dropAt = -1)}
              ondrop={(e) => {
                e.preventDefault()
                drop(i)
              }}
              ondragend={() => ((dragFrom = -1), (dropAt = -1))}
            >
              <input type="checkbox" checked={q.enabled !== false} onchange={() => toggleEnabled(i)} aria-label={t('music.enabled')} title={t('music.enabledHint')} />
              <button class="title" ondblclick={() => playIndex(i)} onclick={() => compact && playIndex(i)} title={info.path}>
                {#if i === player.index}<Icon name={player.playing ? 'play' : 'pause'} size={12} />{/if}
                <span class="tt">{info.track ? info.track + '. ' : ''}{info.title || info.name}</span>
                {#if info.artist && info.artist !== g.artist}<span class="dim small"> {info.artist}</span>{/if}
              </button>
              <span class="dur dim small">{info.duration ? formatTime(info.duration) : ''}</span>
              <span class="acts">
                <button class="ib" title={t('music.play')} aria-label={t('music.play')} onclick={() => playIndex(i)}><Icon name="play" size={14} /></button>
                <button class="ib" title={t('music.moveUp')} aria-label={t('music.moveUp')} disabled={i === 0} onclick={() => moveQueue(i, i - 1)}><Icon name="chevron-up" size={14} /></button>
                <button class="ib" title={t('music.moveDown')} aria-label={t('music.moveDown')} disabled={i === player.queue.length - 1} onclick={() => moveQueue(i, i + 1)}><Icon name="chevron-down" size={14} /></button>
                <button class="ib" title={t('music.remove')} aria-label={t('music.remove')} onclick={() => removeAt(i)}><Icon name="close" size={14} /></button>
              </span>
            </div>
          {/each}
        {/if}
      </div>
    {:else}
      <p class="dim empty">{t('music.queueEmpty')}</p>
    {/each}
  </div>
</div>

<style>
  .queue {
    display: flex;
    flex-direction: column;
    min-height: 0;
    height: 100%;
  }

  .qhead {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 4px;
  }

  .grow {
    flex: 1;
  }

  .msg {
    margin: 0 4px 6px;
  }

  .qlist {
    flex: 1;
    min-height: 0;
    overflow: auto;
  }

  .disc {
    padding: 6px 10px 2px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .group + .group {
    margin-top: 8px;
  }

  .ghead {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 6px;
    border: none;
    border-radius: 8px;
    background: none;
    color: var(--text);
    text-align: left;
  }

  .ghead:hover {
    background: var(--surface-2);
  }

  .gcover {
    flex: none;
    width: 40px;
    height: 40px;
    border-radius: 6px;
    overflow: hidden;
  }

  .gtext {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-width: 0;
  }

  .gtext strong,
  .gtext span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 2px 6px 2px 12px;
    border-radius: 6px;
    border-top: 2px solid transparent;
  }

  .row:hover {
    background: var(--surface-2);
  }

  .row.drop {
    border-top-color: var(--accent);
  }

  .row.current {
    background: var(--accent-soft);
  }

  .row.current .tt {
    color: var(--accent);
    font-weight: 600;
  }

  .row.off .title {
    opacity: 0.45;
    text-decoration: line-through;
  }

  .row input {
    margin: 0;
  }

  .title {
    display: flex;
    align-items: center;
    gap: 4px;
    flex: 1;
    min-width: 0;
    padding: 6px 0;
    border: none;
    background: none;
    color: var(--text);
    text-align: left;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .tt {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .dur {
    font-variant-numeric: tabular-nums;
  }

  .acts {
    display: inline-flex;
    opacity: 0;
  }

  .row:hover .acts,
  .row:focus-within .acts,
  .compact .acts {
    opacity: 1;
  }

  .ib {
    display: inline-flex;
    padding: 4px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .ib:disabled {
    opacity: 0.3;
  }

  .empty {
    padding: 12px;
  }

  @media (hover: none) {
    .acts {
      opacity: 1;
    }
  }
</style>
