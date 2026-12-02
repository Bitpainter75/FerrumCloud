// Umwandlung mit x2t (WebAssembly) für den Euro-Office-Editor, in einem eigenen Worker, damit
// der Speicher von x2t (einige hundert MB) nach getaner Arbeit mit dem Worker wieder frei wird.
// Klassischer Worker (importScripts), weil x2t.js ein Skript im Stil von Emscripten ist. Er
// liegt mit x2t.js im Ordner x2t der Editor-Dateien (prepare.sh kopiert ihn dorthin); der Rahmen
// (host.js) startet ihn aus einer blob:-Adresse und setzt davor self.FNX_X2T_BASE, die Adresse
// dieses Ordners.
//
// Nachrichten: {id, fileName, outputFormat, data, media, fonts, pdfData, type} hin,
// {id, data, media} bzw. {id, error} zurück.
//   fileName:     Name mit Endung der Eingabe (doc.xlsx, document.bin)
//   outputFormat: Endung des Ergebnisses (bin, xlsx, docx, pptx, odt, ods, odp, pdf)
//   media:        Bilder des Dokuments {Name: Uint8Array}, beim Speichern
//   fonts:        Schriften {Dateiname: Uint8Array} für PDF
// Ablauf wie in CryptPad (www/common/outer/x2t.js): ODF über das passende Office-Format.

let ready = null
let x2t = null

// load lädt x2t. Die WebAssembly-Datei holt der Worker selbst (wasmBinary): x2t sucht sie sonst
// neben dem eigenen Skript, und das ist bei einem Worker aus blob: keine brauchbare Adresse.
function load() {
  if (!ready) ready = start()
  return ready
}

async function start() {
  const base = self.FNX_X2T_BASE || ''
  const res = await fetch(base + 'x2t.wasm')
  if (!res.ok) throw new Error('x2t_wasm_' + res.status)
  const wasm = await res.arrayBuffer()
  await new Promise((resolve, reject) => {
    self.Module = {
      wasmBinary: wasm,
      print: () => {},
      printErr: () => {},
      onRuntimeInitialized: () => {
        x2t = self.Module
        for (const d of ['/working', '/working/media', '/working/fonts', '/working/themes']) {
          try {
            x2t.FS.mkdir(d)
          } catch {
            // vorhanden
          }
        }
        resolve()
      },
      onAbort: (e) => reject(new Error('x2t_abort: ' + e)),
    }
    try {
      importScripts(base + 'x2t.js')
    } catch (e) {
      reject(e)
    }
  })
}

function clearDir(dir) {
  for (const f of x2t.FS.readdir(dir)) {
    if (f === '.' || f === '..') continue
    const p = dir + '/' + f
    if (x2t.FS.isDir(x2t.FS.stat(p).mode)) {
      clearDir(p)
      x2t.FS.rmdir(p)
    } else {
      x2t.FS.unlink(p)
    }
  }
}

function esc(s) {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

// convertOnce: eine Umwandlung von /working/<from> nach /working/<from>.<to>.
function convertOnce(from, to, extra = '') {
  const out = '/working/' + from + '.' + to
  const params =
    '<?xml version="1.0" encoding="utf-8"?>' +
    '<TaskQueueDataConvert xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema">' +
    '<m_sFileFrom>/working/' + esc(from) + '</m_sFileFrom>' +
    '<m_sThemeDir>/working/themes</m_sThemeDir>' +
    '<m_sFileTo>' + esc(out) + '</m_sFileTo>' +
    extra +
    '<m_bIsNoBase64>false</m_bIsNoBase64>' +
    '</TaskQueueDataConvert>'
  x2t.FS.writeFile('/working/params.xml', params)
  const code = x2t.ccall('main1', 'number', ['string'], ['/working/params.xml'])
  let data
  try {
    data = x2t.FS.readFile(out)
  } catch {
    throw new Error('x2t_failed: ' + code)
  }
  return { name: from + '.' + to, data }
}

// Zwischenschritte: ODF und alte Formate liest x2t im Browser nur über das passende Office-Format
// (direkt nach bin scheitert etwa DOC mit Fehler 88); ODF schreibt es ebenso.
const viaOOXML = { odt: 'docx', ods: 'xlsx', odp: 'pptx', doc: 'docx', rtf: 'docx', xls: 'xlsx', ppt: 'pptx', csv: 'xlsx' }
const binTarget = { doc: 'docx', sheet: 'xlsx', slide: 'pptx' }

function convert(msg) {
  clearDir('/working/media')
  clearDir('/working/fonts')
  for (const f of x2t.FS.readdir('/working')) {
    if (f === '.' || f === '..' || f === 'media' || f === 'fonts' || f === 'themes') continue
    x2t.FS.unlink('/working/' + f)
  }
  const ext = msg.fileName.split('.').pop().toLowerCase()
  for (const [name, bytes] of Object.entries(msg.media || {})) {
    x2t.FS.writeFile('/working/media/' + name, bytes)
  }
  let extra = ''
  // CSV: Zeichensatz und Trennzeichen (Nummern wie in x2t, siehe host.js); gilt für den Schritt,
  // der CSV liest oder schreibt.
  let csvExtra = ''
  if (msg.csv && Number.isInteger(msg.csv.encoding) && Number.isInteger(msg.csv.delimiter)) {
    csvExtra = '<m_nCsvTxtEncoding>' + msg.csv.encoding + '</m_nCsvTxtEncoding><m_nCsvDelimiter>' + msg.csv.delimiter + '</m_nCsvDelimiter>'
  }
  if (msg.fonts) {
    for (const [name, bytes] of Object.entries(msg.fonts)) x2t.FS.writeFile('/working/fonts/' + name, bytes)
    extra += '<m_sFontDir>/working/fonts/</m_sFontDir>'
  }
  if (msg.pdfData) {
    // PDF aus dem Editor: Dokument (bin) und die vom Editor gezeichneten Seiten (pdf.bin).
    x2t.FS.writeFile('/working/pdf.bin', msg.pdfData)
  }
  x2t.FS.writeFile('/working/' + msg.fileName, msg.data)
  let name = msg.fileName
  const to = msg.outputFormat
  // Öffnen: ODF und alte Formate erst nach OOXML.
  if (to === 'bin' && viaOOXML[ext]) name = convertOnce(name, viaOOXML[ext], ext === 'csv' ? csvExtra : '').name
  // Speichern: bin erst nach OOXML, dann (falls nötig) weiter.
  if (ext === 'bin' && to !== 'pdf') {
    const mid = binTarget[msg.type]
    if (mid && mid !== to) name = convertOnce(name, mid).name
  }
  const res = convertOnce(name, to, extra + (to === 'csv' ? csvExtra : ''))
  const media = {}
  if (to === 'bin') {
    for (const f of x2t.FS.readdir('/working/media')) {
      if (f === '.' || f === '..') continue
      media[f] = x2t.FS.readFile('/working/media/' + f)
    }
  }
  return { data: res.data, media }
}

self.onmessage = async (ev) => {
  const msg = ev.data
  try {
    await load()
    const out = convert(msg)
    const transfer = [out.data.buffer, ...Object.values(out.media).map((m) => m.buffer)]
    self.postMessage({ id: msg.id, ...out }, transfer)
  } catch (e) {
    self.postMessage({ id: msg.id, error: String(e?.message || e) })
  }
}
