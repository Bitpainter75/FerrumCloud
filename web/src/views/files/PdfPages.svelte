<script>
  // PDF als Seitenbilder (vom Server über pdftoppm gezeichnet), für Browser, die keine PDF im
  // Rahmen anzeigen: Chrome auf Android gar nicht, Safari auf dem iPhone nur die erste Seite.
  // Die Seiten laden erst, wenn sie ins Bild rollen. Über "Öffnen" geht die Datei an das
  // PDF-Programm des Geräts.
  import { onMount } from 'svelte'
  import Icon from '../Icon.svelte'
  import { t } from '../../lib/i18n.js'
  import { get } from '../../lib/api.js'
  import { pdfInfo, pdfPageUrl } from '../../lib/pdf.js'

  // Ohne Bereich und Pfad (Dokumente über ihre Nummer) kommen Seiten und Angaben über
  // pageUrl(seite, kante) und loadInfo() (Adresse der Angaben).
  let { area = 0, path = '', mtime = 0, src, pageUrl = null, loadInfo = null } = $props()

  const urlOf = (n) => (pageUrl ? pageUrl(n, 1600) : pdfPageUrl(area, path, n, 1600, mtime))

  let pages = $state(0)
  let sizes = $state([])
  let failed = $state(false)

  onMount(async () => {
    try {
      const info = loadInfo ? await get(loadInfo().replace(/^\/api/, '')) : await pdfInfo(area, path)
      pages = info.pages || 0
      sizes = info.sizes || []
    } catch {
      failed = true
    }
  })

  // Platz je Seite vorab reservieren, damit beim Nachladen nichts springt (Seitenverhältnis aus
  // den Angaben, sonst A4 hoch).
  function ratio(i) {
    const s = sizes[i]
    return s && s.w && s.h ? `${s.w} / ${s.h}` : '210 / 297'
  }
</script>

<div class="pdfpages">
  <div class="bar">
    <span class="dim small">{pages ? t('pdf.pagesCount', { n: pages }) : ''}</span>
    <a class="open" href={src} target="_blank" rel="noopener"><Icon name="file" size={16} /> {t('pdf.openExternal')}</a>
  </div>
  {#if failed}
    <p class="dim">{t('files.previewFailed')}</p>
  {:else}
    {#each Array.from({ length: pages }, (_, i) => i + 1) as n (n)}
      <img src={urlOf(n)} alt={t('pdf.pageN', { n })} loading="lazy" style:aspect-ratio={ratio(n - 1)} />
    {/each}
  {/if}
</div>

<style>
  .pdfpages {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    width: 100%;
    height: 100%;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
  }

  .bar {
    position: sticky;
    top: 0;
    z-index: 1;
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    padding: 6px 4px;
    background: var(--bg);
  }

  .open {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    margin-left: auto;
  }

  img {
    display: block;
    width: 100%;
    max-width: 900px;
    height: auto;
    background: #fff;
    border-radius: 4px;
  }
</style>
