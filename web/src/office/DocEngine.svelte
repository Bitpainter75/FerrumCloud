<script>
  // Editor für Textdokumente (DOCX) in der Office-Seite. Lädt die Datei so, wie sie ist, vom
  // Server und zeigt sie mit SuperDoc (superdoc.js, eigener Teil); gespeichert wird die Datei
  // selbst (Format raw). Schnittstelle zum Rahmen (OfficeApp.svelte) wie SheetEngine:
  //   Props: info, editable, lang, user, onready({etag}), onerror(err), ondirty()
  //   Methoden: content() liefert {body, format} zum Speichern, setEditable(v)
  import { onMount, onDestroy } from 'svelte'
  import { ApiError } from '../lib/api.js'
  import { t } from '../lib/i18n.js'
  import { loadOfficeFile, docToolbarTexts } from '../lib/office.js'

  let { info, editable = false, lang = 'en', user = null, onready, onerror, ondirty } = $props()

  let host = $state()
  let doc = null
  let mod = null
  let bytes = null

  function failure(err) {
    return err instanceof ApiError ? err : new ApiError(422, err?.message === 'doc_export_failed' ? 'doc_export_failed' : 'doc_load_failed')
  }

  async function mount(canEdit) {
    doc = await mod.mountDoc(host, {
      bytes,
      name: info.name,
      toolbar: '#doc-toolbar',
      editable: canEdit,
      user: { name: user?.username || 'FerrumCloud', email: '' },
      texts: docToolbarTexts(t),
      onchange: () => ondirty?.(),
    })
  }

  onMount(async () => {
    document.documentElement.classList.add('fnx-doc')
    try {
      let etag
      ;[{ bytes, etag }, mod] = await Promise.all([loadOfficeFile(info.area, info.path), import('./superdoc.js')])
      await mount(editable)
      // Probe: lässt sich die Datei überhaupt schreiben? Sonst lieber gleich sagen als nach
      // getaner Arbeit beim Speichern.
      if (info.canWrite || info.canCopy) await doc.exportDocx()
      onready?.({ etag })
    } catch (err) {
      onerror?.(failure(err))
    }
  })

  onDestroy(() => {
    document.documentElement.classList.remove('fnx-doc')
    doc?.destroy()
    doc = null
  })

  export async function content() {
    try {
      return { body: await doc.exportDocx(), format: 'raw' }
    } catch {
      throw new ApiError(422, 'doc_export_failed')
    }
  }

  // setEditable wechselt zwischen Lesen und Bearbeiten (etwa "Als Kopie bearbeiten"): der Editor
  // entsteht mit der anderen Rolle neu aus der geladenen Datei; nur lesend gab es keine Änderungen.
  export async function setEditable(v) {
    if (!doc) return
    doc.destroy()
    doc = null
    try {
      await mount(v)
    } catch (err) {
      onerror?.(failure(err))
    }
  }
</script>

<div class="doc-wrap">
  <div id="doc-toolbar" class="doc-toolbar"></div>
  <div class="doc-host" bind:this={host}></div>
</div>

<style>
  .doc-wrap {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    background: var(--bg);
  }
  .doc-toolbar {
    flex: none;
    border-bottom: 1px solid var(--border);
    background: var(--surface);
  }
  .doc-toolbar:empty {
    display: none;
  }
  .doc-host {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 16px 0;
  }
  /* Seiten mittig auf der Fläche wie in einem Textprogramm. */
  .doc-host :global(.superdoc) {
    justify-content: center;
  }
  /* Farben und Schrift der App für die Bedienelemente des Editors; die Seiten selbst bleiben
     weiß wie Papier, die Schriften des Dokuments wie in der Datei. Auf html, weil der Editor
     Menüs und Hinweise auch außerhalb seines Rahmens zeigt. */
  :global(html.fnx-doc) {
    --sd-ui-font-family: var(--font-sans);
    --sd-ui-text: var(--text);
    --sd-ui-text-muted: var(--text-dim);
    --sd-ui-bg: var(--surface);
    --sd-ui-surface-bg: var(--surface);
    --sd-ui-border: var(--border);
    --sd-ui-action: var(--accent);
    --sd-ui-action-hover: var(--accent);
    --sd-ui-action-text: var(--accent-text);
    --sd-ui-hover-bg: var(--surface-2);
    --sd-ui-active-bg: var(--accent-soft);
    --sd-ui-toolbar-bg: var(--surface);
    --sd-ui-toolbar-button-text: var(--text);
    --sd-ui-toolbar-button-hover-bg: var(--surface-2);
    --sd-ui-toolbar-button-active-bg: var(--accent-soft);
    --sd-ui-dropdown-bg: var(--surface);
    --sd-ui-dropdown-text: var(--text);
    --sd-ui-dropdown-hover-bg: var(--surface-2);
    --sd-ui-dropdown-hover-text: var(--text);
    --sd-ui-dropdown-active-bg: var(--accent-soft);
    --sd-ui-dropdown-selected-text: var(--accent);
    --sd-ui-dropdown-border: var(--border);
    --sd-ui-menu-bg: var(--surface);
    --sd-ui-menu-text: var(--text);
    --sd-ui-menu-text-muted: var(--text-dim);
    --sd-ui-menu-border: var(--border);
    --sd-ui-menu-item-hover-bg: var(--surface-2);
    --sd-ui-menu-item-active-bg: var(--accent-soft);
    --sd-ui-menu-item-active-text: var(--accent);
    --sd-ui-tooltip-bg: var(--surface-2);
    --sd-ui-tooltip-text: var(--text);
    --sd-ui-comments-card-bg: var(--surface);
    --sd-ui-comments-card-active-bg: var(--surface-2);
    --sd-ui-comments-card-active-border: var(--accent);
    --sd-ui-comments-body-text: var(--text);
    --sd-ui-comments-timestamp-text: var(--text-dim);
    --sd-ui-comments-input-bg: var(--input);
    --sd-ui-comments-input-border: var(--border);
    --sd-ui-radius: 8px;
    --sd-layout-page-bg: #fff;
  }
</style>
