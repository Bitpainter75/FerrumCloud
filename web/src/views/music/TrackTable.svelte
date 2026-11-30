<script>
  // Titel als Tabelle für die Kategorien der Musik-Seite: Titel, Interpret, Album, Jahr, Dauer,
  // Wiedergaben, Bewertung. Ein Klick auf einen Spaltenkopf sortiert (onsort; der Server sortiert),
  // ein Klick auf den Titel spielt die Liste ab dieser Zeile.
  import Icon from '../Icon.svelte'
  import Rating from './Rating.svelte'
  import { t } from '../../lib/i18n.js'
  import { formatTime, trackKey } from '../../lib/music.js'
  import { tracks } from '../../lib/player.svelte.js'

  let { items = [], total = 0, sort = '', order = 'asc', onsort = null, onplay, onqueue, onrate, onmore = null, compact = false } = $props()

  const cols = [
    { key: 'title', label: 'music.col.title' },
    { key: 'artist', label: 'music.col.artist' },
    { key: 'album', label: 'music.col.album' },
    { key: 'year', label: 'music.col.year' },
    { key: 'duration', label: 'music.col.duration' },
    { key: 'plays', label: 'music.col.plays' },
    { key: 'rating', label: 'music.col.rating' },
  ]

  // Angaben aus dem Speicher des Players gehen vor (eben bewertet oder gezählt); nur lesen.
  const live = (tr) => tracks[trackKey(tr)] || tr
</script>

<div class="table" class:compact>
  <div class="head">
    {#each cols as c (c.key)}
      <button class={'c ' + c.key} class:on={sort === c.key} disabled={!onsort} onclick={() => onsort?.(c.key)}>
        <span>{t(c.label)}</span>
        {#if sort === c.key}<Icon name={order === 'desc' ? 'chevron-down' : 'chevron-up'} size={12} />{/if}
      </button>
    {/each}
    <span class="c act"></span>
  </div>
  {#each items as raw, i (raw.area + ':' + raw.path)}
    {@const tr = live(raw)}
    <div class="row">
      <button class="c title" onclick={() => onplay?.(i)} title={tr.path}>{tr.title || tr.name}</button>
      <span class="c artist">{tr.artist || ''}</span>
      <span class="c album">{tr.album || ''}</span>
      <span class="c year dim">{tr.year || ''}</span>
      <span class="c duration dim">{tr.duration ? formatTime(tr.duration) : ''}</span>
      <span class="c plays dim">{tr.plays || ''}</span>
      <span class="c rating"><Rating rating={tr.rating || 0} favorite={!!tr.favorite} onrate={(n) => onrate?.(tr, { rating: n })} onfav={(v) => onrate?.(tr, { favorite: v })} /></span>
      <span class="c act"><button class="ib" title={t('music.addQueue')} aria-label={t('music.addQueue')} onclick={() => onqueue?.(tr)}><Icon name="plus" size={14} /></button></span>
    </div>
  {:else}
    <p class="dim empty">{t('music.noTracks')}</p>
  {/each}
  {#if onmore && items.length < total}
    <button class="more" onclick={onmore}>{t('music.more', { n: total - items.length })}</button>
  {/if}
</div>

<style>
  .table {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .head,
  .row {
    display: grid;
    grid-template-columns: minmax(140px, 2fr) minmax(90px, 1.3fr) minmax(90px, 1.3fr) 52px 56px 44px 132px 28px;
    align-items: center;
    gap: 8px;
    padding: 2px 8px;
  }

  .head {
    border-bottom: 1px solid var(--border);
    font-size: 0.8rem;
    color: var(--text-dim);
  }

  .head .c {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 6px 0;
    border: none;
    background: none;
    color: inherit;
    font: inherit;
    text-align: left;
    cursor: pointer;
  }

  .head .c.on {
    color: var(--accent);
  }

  .row {
    border-radius: 8px;
  }

  .row:hover {
    background: var(--surface-2);
  }

  .c {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .row .title {
    padding: 7px 0;
    border: none;
    background: none;
    color: var(--text);
    font: inherit;
    text-align: left;
  }

  .year,
  .duration,
  .plays {
    font-variant-numeric: tabular-nums;
    text-align: right;
  }

  .head .year,
  .head .duration,
  .head .plays {
    justify-content: flex-end;
  }

  .ib {
    display: inline-flex;
    padding: 4px;
    border: none;
    background: none;
    color: var(--text-dim);
  }

  .empty {
    padding: 12px 8px;
  }

  .more {
    align-self: center;
    margin-top: 10px;
  }

  /* Schmal: Album, Jahr und Wiedergaben weg. */
  @media (max-width: 900px) {
    .head,
    .row {
      grid-template-columns: minmax(120px, 2fr) minmax(80px, 1fr) 56px 120px 28px;
    }

    .album,
    .year,
    .plays {
      display: none;
    }
  }

  .compact .head,
  .compact .row {
    grid-template-columns: minmax(140px, 2fr) minmax(90px, 1.3fr) 56px 44px 132px 28px;
  }

  .compact .album,
  .compact .year {
    display: none;
  }
</style>
