<script>
  // Editor für Tabellen (XLSX) in der Office-Seite. Lädt die Tabelle im internen Format vom
  // Server und zeigt sie mit IronCalc (ironcalc.js, eigener Teil). Schnittstelle zum Rahmen
  // (OfficeApp.svelte), gleich für jede Art:
  //   Props: info, editable, lang, onready({etag}), onerror(err), ondirty()
  //   Methoden: content() liefert {body, format} zum Speichern, setEditable(v)
  import { onMount, onDestroy } from 'svelte'
  import { loadSheet, sheetLocale, sheetLanguage, themeVariables } from '../lib/office.js'

  let { info, editable = false, lang = 'en', onready, onerror, ondirty } = $props()

  let host = $state()
  let sheet = null
  let poll = null

  function checkDirty() {
    if (sheet?.changed()) ondirty?.()
  }

  onMount(async () => {
    try {
      const [{ bytes, etag }, mod] = await Promise.all([loadSheet(info.area, info.path, sheetLocale(lang)), import('./ironcalc.js')])
      const css = getComputedStyle(document.documentElement)
      sheet = await mod.mountSheet(host, {
        bytes,
        editable,
        locale: sheetLocale(lang),
        language: sheetLanguage(lang),
        theme: themeVariables((n) => css.getPropertyValue(n)),
      })
      onready?.({ etag })
      // IronCalc meldet Änderungen nicht von selbst: kurz nach jeder Eingabe und regelmäßig
      // nachsehen.
      poll = setInterval(checkDirty, 700)
    } catch (err) {
      onerror?.(err)
    }
  })

  onDestroy(() => {
    clearInterval(poll)
    sheet?.destroy()
    sheet = null
  })

  export function content() {
    checkDirty()
    return { body: sheet.bytes(), format: 'ironcalc' }
  }

  export function setEditable(v) {
    sheet?.setEditable(v)
  }
</script>

<div class="sheet-host" bind:this={host} onkeyup={checkDirty} onpointerup={() => setTimeout(checkDirty, 50)} role="presentation"></div>

<style>
  .sheet-host {
    position: relative;
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    background: var(--surface);
  }
  .sheet-host :global(.ic-widget) {
    flex: 1;
    min-height: 0;
  }
</style>
