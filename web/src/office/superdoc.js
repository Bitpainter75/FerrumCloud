// Textdokumente: bindet den DOCX-Editor (SuperDoc) in eine Seite ein. Nur über die öffentliche
// Schnittstelle des Pakets, ohne eigene Änderungen daran; diese Datei ist die einzige Stelle, die
// SuperDoc kennt. Geladen erst, wenn ein Textdokument geöffnet wird (eigener Teil im Bau).

import { SuperDoc } from 'superdoc'
import 'superdoc/style.css'

const docxType = 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'

// mountDoc zeigt ein Textdokument (bytes) in host, die Werkzeugleiste in toolbar (Element mit
// id). Rückgabe: Steuerung mit exportDocx() (aktueller Stand als DOCX-Bytes) und destroy(). Die
// Rolle (bearbeiten oder nur lesen) steht beim Anlegen fest. onchange meldet jede Änderung am Inhalt (auch Kommentare).
export function mountDoc(host, { bytes, name, toolbar, editable, user, texts, onchange }) {
  const original = new File([bytes], name || 'document.docx', { type: docxType })
  let sd = null
  let loaded = false
  const exceptions = []
  return new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error('doc_load_timeout')), 60000)
    sd = new SuperDoc({
      selector: host,
      toolbar,
      document: original,
      // Nur lesen: Rolle "viewer", dann bietet die Werkzeugleiste auch keinen Wechsel ins
      // Bearbeiten an.
      documentMode: editable ? 'editing' : 'viewing',
      role: editable ? 'editor' : 'viewer',
      user,
      // Keine Meldungen an den Hersteller und keine Dienste im Netz: die Seite darf ohnehin nur
      // den eigenen Server erreichen (Inhaltsrichtlinie), das hier sagt es ausdrücklich.
      telemetry: { enabled: false },
      modules: {
        // Ohne die Team-Funktionen (Modus Bearbeiten/Vorschlagen/Ansehen, Änderungen annehmen
        // oder ablehnen): FerrumCloud bearbeitet allein. Kommentare und nachverfolgte Änderungen
        // in einer Datei bleiben erhalten und sichtbar.
        toolbar: { texts, responsiveToContainer: true, excludeItems: ['documentMode', 'acceptTrackedChangeBySelection', 'rejectTrackedChangeOnSelection'] },
      },
      rulers: false,
      // Seite an die Breite anpassen, aber nie größer als 100 Prozent: auf dem Handy passt die
      // ganze Seite ins Bild, am Rechner bleibt sie in natürlicher Größe.
      zoom: { mode: 'fit-width', fitWidth: { max: 100, padding: 16 } },
      onReady: () => {
        clearTimeout(timer)
        loaded = true
        resolve(control)
      },
      onEditorUpdate: () => loaded && onchange?.(),
      // Nachverfolgte Änderungen erscheinen auch als Kommentar-Ereignis, schon beim Laden; sie
      // ändern das Dokument und melden sich darüber. Hier zählen nur echte Kommentare.
      onCommentsUpdate: (e) => loaded && !e?.comment?.trackedChange && onchange?.(),
      onException: (e) => {
        exceptions.push(e)
        if (!loaded) {
          clearTimeout(timer)
          reject(e?.error instanceof Error ? e.error : new Error('doc_load_failed'))
        }
      },
    })
    const control = {
      // exportDocx liefert den aktuellen Stand als DOCX. Scheitert das Schreiben, liefert
      // SuperDoc still die geöffnete Datei zurück; das wäre ein Speichern ohne die Änderungen,
      // deshalb gilt es hier als Fehler.
      async exportDocx() {
        const before = exceptions.length
        const blob = await sd.export({ exportType: ['docx'], triggerDownload: false, commentsType: 'external' })
        if (!blob || blob === original || exceptions.length > before) throw new Error('doc_export_failed')
        return new Uint8Array(await blob.arrayBuffer())
      },
      destroy() {
        try {
          sd.destroy()
        } catch {
          // schon weg
        }
      },
    }
  })
}
