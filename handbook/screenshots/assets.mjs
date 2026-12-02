// Erzeugt alle Demo-Dateien selbst: Bilder und Cover mit ffmpeg, Musik als Sinustöne mit Tags,
// Rechnungen als PDF (WeasyPrint, sonst ein schlichtes PDF von Hand), E-Books als EPUB.
// Nichts davon stammt aus fremden Quellen oder aus echten Daten.
import { execFileSync } from 'node:child_process'
import fs from 'node:fs'
import path from 'node:path'

function ff(args) {
  execFileSync('ffmpeg', ['-hide_banner', '-loglevel', 'error', '-y', ...args], { stdio: ['ignore', 'ignore', 'inherit'] })
}

function has(cmd) {
  try {
    execFileSync('sh', ['-c', `command -v ${cmd}`], { stdio: 'ignore' })
    return true
  } catch {
    return false
  }
}

// Text für drawtext: Doppelpunkte und Anführungszeichen maskieren.
function dt(text) {
  return text.replace(/\\/g, '\\\\').replace(/:/g, '\\:').replace(/'/g, "\u2019")
}

// image schreibt ein Bild aus einem Farbverlauf, wahlweise mit Beschriftung.
export function image(file, { w = 1600, h = 1067, colors = ['0x1d3557', '0x457b9d', '0xa8dadc'], seed = 1, type = 'linear', text = '', size = 90 } = {}) {
  const c = colors.map((x, i) => `c${i}=${x}`).join(':')
  let vf = 'format=rgb24'
  if (text) vf += `,drawtext=font=Noto Sans:text='${dt(text)}':fontsize=${size}:fontcolor=white:x=(w-tw)/2:y=h*0.72:shadowcolor=black@0.45:shadowx=3:shadowy=3`
  ff(['-f', 'lavfi', '-i', `gradients=s=${w}x${h}:${c}:n=${colors.length}:seed=${seed}:type=${type}`, '-vf', vf, '-frames:v', '1', '-q:v', '3', file])
}

// scene zeichnet ein erfundenes Bild mit scene.py (Pillow); ohne Pillow ein Farbverlauf.
const sceneScript = new URL('./scene.py', import.meta.url).pathname
let pillow = null
export function scene(file, kind, seed, { w = 1600, h = 1067, text = '' } = {}) {
  if (pillow === null) {
    try {
      execFileSync('python3', ['-I', '-c', 'import PIL'], { stdio: 'ignore' })
      pillow = true
    } catch {
      pillow = false
    }
  }
  if (pillow) {
    execFileSync('python3', ['-I', sceneScript, file, kind, String(seed), String(w), String(h), text], { stdio: ['ignore', 'ignore', 'inherit'] })
    return
  }
  const palettes = { sea: ['0x78b4e6', '0x145a8c', '0xe6d2a0'], sunset: ['0x281e50', '0xfa783c', '0xffc86e'], mountains: ['0x6ea0dc', '0x3c506e', '0xf0f0f5'], garden: ['0x96c8f0', '0x3c823c', '0xfac832'], city: ['0x1e2850', '0xf08c5a', '0x19192a'], night: ['0x050a1e', '0x283c78', '0x0f1423'] }
  image(file, { w, h, colors: palettes[kind] || ['0x1d3557', '0x457b9d', '0xa8dadc'], seed, text, size: Math.round(Math.min(w, h) / 9) })
}

export function fractal(file, { w = 1600, h = 1067, t = 3 } = {}) {
  ff(['-f', 'lavfi', '-i', `mandelbrot=s=${w}x${h}:start_scale=1.5:end_scale=0.2:outer=normalized_iteration_count`, '-ss', String(t), '-frames:v', '1', '-q:v', '4', file])
}

// tone schreibt eine kurze Audiodatei (Akkord aus Sinustönen) mit Tags.
export function tone(file, { seconds = 30, freq = 440, tags = {} } = {}) {
  const meta = []
  for (const [k, v] of Object.entries(tags)) meta.push('-metadata', `${k}=${v}`)
  const src = `sine=frequency=${freq}:duration=${seconds},volume=0.25`
  const src2 = `sine=frequency=${Math.round(freq * 1.25)}:duration=${seconds},volume=0.15`
  const ext = path.extname(file)
  const codec = ext === '.flac' ? ['-c:a', 'flac'] : ext === '.ogg' ? ['-c:a', 'libvorbis', '-q:a', '3'] : ['-c:a', 'libmp3lame', '-b:a', '96k', '-id3v2_version', '3']
  ff(['-f', 'lavfi', '-i', src, '-f', 'lavfi', '-i', src2, '-filter_complex', 'amix=inputs=2:duration=shortest,afade=t=out:st=' + (seconds - 3) + ':d=3', ...codec, ...meta, file])
}

function esc(s) {
  return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

// Beschriftungen der Dokumente; die Sprache kommt aus demo.mjs (labels).
const pdfLabelsDe = { dateLabel: 'Datum', recipient: 'Familie Beispiel, Musterweg 5, 12345 Musterstadt', total: 'Gesamtbetrag', footer: 'Dieses Dokument ist ein erfundenes Beispiel.' }

// pdfDoc schreibt ein Dokument als PDF. Mit WeasyPrint schön gesetzt, sonst schlicht.
export function pdfDoc(file, { sender, address, title, date, lines = [], total = '', body = [], labels = pdfLabelsDe }) {
  const L = labels
  if (has('weasyprint')) {
    const rows = lines.map(([a, b]) => `<tr><td>${esc(a)}</td><td class="r">${esc(b)}</td></tr>`).join('')
    const html = `<!doctype html><meta charset="utf-8"><style>
      @page{size:A4;margin:22mm 20mm}
      body{font-family:"Noto Sans",sans-serif;font-size:10.5pt;color:#222}
      .head{display:flex;justify-content:space-between;border-bottom:3px solid #0f766e;padding-bottom:6mm;margin-bottom:10mm}
      .logo{font-size:20pt;font-weight:bold;color:#0f766e}
      .small{font-size:8.5pt;color:#666}
      h1{font-size:16pt;margin:12mm 0 4mm}
      table{width:100%;border-collapse:collapse;margin-top:6mm}
      td{padding:2.2mm 1mm;border-bottom:1px solid #ddd}
      .r{text-align:right}
      .sum td{font-weight:bold;border-top:2px solid #333;border-bottom:none}
      .foot{position:fixed;bottom:0;font-size:8pt;color:#777;border-top:1px solid #ccc;width:100%;padding-top:2mm}
    </style>
    <div class="head"><div><div class="logo">${esc(sender)}</div><div class="small">${esc(address)}</div></div>
    <div class="small r">${esc(L.dateLabel)}: ${esc(date)}</div></div>
    <div class="small">${esc(L.recipient)}</div>
    <h1>${esc(title)}</h1>
    ${body.map((p) => `<p>${esc(p)}</p>`).join('')}
    ${rows ? `<table>${rows}${total ? `<tr class="sum"><td>${esc(L.total)}</td><td class="r">${esc(total)}</td></tr>` : ''}</table>` : ''}
    <div class="foot">${esc(sender)} · ${esc(address)} · ${esc(L.footer)}</div>`
    const tmp = file + '.html'
    fs.writeFileSync(tmp, html)
    execFileSync('weasyprint', [tmp, file], { stdio: ['ignore', 'ignore', 'ignore'] })
    fs.rmSync(tmp)
    return
  }
  const text = [sender, address, '', title, L.dateLabel + ': ' + date, '', ...body, '', ...lines.map(([a, b]) => `${a}  ${b}`), total ? L.total + ' ' + total : '']
  fs.writeFileSync(file, simplePdf(text))
}

// simplePdf baut ein einseitiges PDF mit Helvetica, gut genug für Textsuche und Regeln.
export function simplePdf(lines) {
  const enc = (s) => s.replace(/[\\()]/g, '\\$&').replace(/[^\x20-\x7e]/g, (c) => ({ ä: 'ae', ö: 'oe', ü: 'ue', Ä: 'Ae', Ö: 'Oe', Ü: 'Ue', ß: 'ss', '€': 'EUR' })[c] || '?')
  let content = 'BT /F1 12 Tf 60 780 Td 16 TL\n'
  for (const l of lines) content += `(${enc(l)}) '\n`
  content += 'ET'
  const objs = [
    '<< /Type /Catalog /Pages 2 0 R >>',
    '<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
    '<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>',
    `<< /Length ${content.length} >>\nstream\n${content}\nendstream`,
    '<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>',
  ]
  let out = '%PDF-1.4\n'
  const offs = []
  objs.forEach((o, i) => {
    offs.push(out.length)
    out += `${i + 1} 0 obj\n${o}\nendobj\n`
  })
  const xref = out.length
  out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n` + offs.map((o) => String(o).padStart(10, '0') + ' 00000 n \n').join('')
  out += `trailer\n<< /Size ${objs.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`
  return Buffer.from(out, 'latin1')
}

// epub schreibt ein kleines EPUB 3 mit Cover, Inhaltsverzeichnis und Kapiteln.
export function epub(file, { title, author, lang = 'de', series = '', seriesIndex = 1, cover, chapters }, work) {
  const dir = fs.mkdtempSync(path.join(work, 'epub-'))
  const w = (p, s) => {
    fs.mkdirSync(path.dirname(path.join(dir, p)), { recursive: true })
    fs.writeFileSync(path.join(dir, p), s)
  }
  w('mimetype', 'application/epub+zip')
  w('META-INF/container.xml', `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
  fs.mkdirSync(path.join(dir, 'OEBPS'), { recursive: true })
  fs.copyFileSync(cover, path.join(dir, 'OEBPS/cover.jpg'))
  const items = chapters.map((c, i) => `<item id="c${i}" href="c${i}.xhtml" media-type="application/xhtml+xml"/>`).join('')
  const spine = chapters.map((c, i) => `<itemref idref="c${i}"/>`).join('')
  const seriesMeta = series ? `<meta name="calibre:series" content="${esc(series)}"/><meta name="calibre:series_index" content="${seriesIndex}"/>` : ''
  w('OEBPS/content.opf', `<?xml version="1.0" encoding="utf-8"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="id"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:identifier id="id">urn:uuid:demo-${Buffer.from(title).toString('hex').slice(0, 24)}</dc:identifier><dc:title>${esc(title)}</dc:title><dc:creator>${esc(author)}</dc:creator><dc:language>${lang}</dc:language><meta property="dcterms:modified">2026-01-01T00:00:00Z</meta><meta name="cover" content="cover"/>${seriesMeta}</metadata><manifest><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="cover" href="cover.jpg" media-type="image/jpeg" properties="cover-image"/>${items}</manifest><spine>${spine}</spine></package>`)
  w('OEBPS/nav.xhtml', `<?xml version="1.0" encoding="utf-8"?><html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><head><title>${esc(title)}</title></head><body><nav epub:type="toc"><ol>${chapters.map((c, i) => `<li><a href="c${i}.xhtml">${esc(c.title)}</a></li>`).join('')}</ol></nav></body></html>`)
  chapters.forEach((c, i) => {
    w(`OEBPS/c${i}.xhtml`, `<?xml version="1.0" encoding="utf-8"?><html xmlns="http://www.w3.org/1999/xhtml"><head><title>${esc(c.title)}</title></head><body><h1>${esc(c.title)}</h1>${c.paragraphs.map((p) => `<p>${esc(p)}</p>`).join('')}</body></html>`)
  })
  const abs = path.resolve(file)
  fs.rmSync(abs, { force: true })
  execFileSync('zip', ['-X0q', abs, 'mimetype'], { cwd: dir })
  execFileSync('zip', ['-Xr9q', abs, 'META-INF', 'OEBPS'], { cwd: dir })
  fs.rmSync(dir, { recursive: true, force: true })
}

// docx schreibt ein kleines Textdokument (DOCX) mit Titel, Überschrift, Absätzen, einer
// Aufzählung, einer Tabelle, einer Fußzeile mit Seitenzahl und einem Kommentar. lang bestimmt
// Sprache und Papierformat.
export function docx(file, { lang = 'de', title, intro, heading, bullets, tableHead, rows, closing, footer, comment }, work) {
  const dir = fs.mkdtempSync(path.join(work, 'docx-'))
  const w = (p, s) => {
    fs.mkdirSync(path.dirname(path.join(dir, p)), { recursive: true })
    fs.writeFileSync(path.join(dir, p), s)
  }
  const W = 'xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"'
  const R = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships'
  const head = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>\n'
  const run = (t, rpr = '') => `<w:r>${rpr ? `<w:rPr>${rpr}</w:rPr>` : ''}<w:t xml:space="preserve">${esc(t)}</w:t></w:r>`
  const para = (inner, ppr = '') => `<w:p>${ppr ? `<w:pPr>${ppr}</w:pPr>` : ''}${inner}</w:p>`
  const cell = (t, width, top) =>
    `<w:tc><w:tcPr><w:tcW w:w="${width}" w:type="dxa"/>${top ? '<w:shd w:val="clear" w:color="auto" w:fill="F3E2CC"/>' : ''}</w:tcPr>${para(run(t, top ? '<w:b/>' : ''), '<w:spacing w:after="0"/>')}</w:tc>`
  const widths = [1800, 7200]
  const table =
    '<w:tbl><w:tblPr><w:tblStyle w:val="TableGrid"/><w:tblW w:w="9000" w:type="dxa"/></w:tblPr><w:tblGrid>' +
    widths.map((x) => `<w:gridCol w:w="${x}"/>`).join('') +
    '</w:tblGrid>' +
    `<w:tr>${tableHead.map((h, i) => cell(h, widths[i], true)).join('')}</w:tr>` +
    rows.map((r) => `<w:tr>${r.map((c, i) => cell(c, widths[i])).join('')}</w:tr>`).join('') +
    '</w:tbl>'
  const page =
    lang === 'de'
      ? '<w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1417" w:right="1417" w:bottom="1134" w:left="1417" w:header="708" w:footer="708" w:gutter="0"/>'
      : '<w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/>'
  const body =
    para(run(title), '<w:pStyle w:val="Title"/>') +
    para('<w:commentRangeStart w:id="0"/>' + run(intro) + '<w:commentRangeEnd w:id="0"/><w:r><w:commentReference w:id="0"/></w:r>') +
    para(run(heading), '<w:pStyle w:val="Heading1"/>') +
    bullets.map((b) => para(run(b), '<w:pStyle w:val="ListParagraph"/><w:numPr><w:ilvl w:val="0"/><w:numId w:val="1"/></w:numPr>')).join('') +
    para('') +
    table +
    para('') +
    para(run(closing)) +
    `<w:sectPr><w:footerReference w:type="default" r:id="rId6"/>${page}</w:sectPr>`
  const types = [
    ['/word/document.xml', 'document.main'],
    ['/word/styles.xml', 'styles'],
    ['/word/numbering.xml', 'numbering'],
    ['/word/settings.xml', 'settings'],
    ['/word/footer1.xml', 'footer'],
    ['/word/comments.xml', 'comments'],
  ]
  w('[Content_Types].xml', head + '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>' +
    types.map(([p, t]) => `<Override PartName="${p}" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.${t}+xml"/>`).join('') + '</Types>')
  w('_rels/.rels', head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="${R}/officeDocument" Target="word/document.xml"/></Relationships>`)
  const rels = [['rId1', 'styles', 'styles.xml'], ['rId2', 'numbering', 'numbering.xml'], ['rId3', 'settings', 'settings.xml'], ['rId5', 'comments', 'comments.xml'], ['rId6', 'footer', 'footer1.xml']]
  w('word/_rels/document.xml.rels', head + '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">' +
    rels.map(([id, t, target]) => `<Relationship Id="${id}" Type="${R}/${t}" Target="${target}"/>`).join('') + '</Relationships>')
  w('word/document.xml', head + `<w:document ${W}><w:body>${body}</w:body></w:document>`)
  const langTag = lang === 'de' ? 'de-DE' : 'en-US'
  w('word/styles.xml', head + `<w:styles ${W}><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:cs="Calibri"/><w:sz w:val="23"/><w:szCs w:val="23"/><w:lang w:val="${langTag}"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="160" w:line="276" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>` +
    '<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/><w:qFormat/></w:style>' +
    '<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:spacing w:after="240"/></w:pPr><w:rPr><w:color w:val="B4600F"/><w:sz w:val="52"/><w:szCs w:val="52"/></w:rPr></w:style>' +
    '<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:qFormat/><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="120"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:color w:val="3A3A3A"/><w:sz w:val="30"/><w:szCs w:val="30"/></w:rPr></w:style>' +
    '<w:style w:type="paragraph" w:styleId="ListParagraph"><w:name w:val="List Paragraph"/><w:basedOn w:val="Normal"/><w:pPr><w:spacing w:after="60"/><w:ind w:left="720"/></w:pPr></w:style>' +
    '<w:style w:type="table" w:styleId="TableGrid"><w:name w:val="Table Grid"/><w:tblPr><w:tblBorders>' +
    ['top', 'left', 'bottom', 'right', 'insideH', 'insideV'].map((b) => `<w:${b} w:val="single" w:sz="4" w:space="0" w:color="BFBFBF"/>`).join('') +
    '</w:tblBorders><w:tblCellMar><w:top w:w="60" w:type="dxa"/><w:left w:w="108" w:type="dxa"/><w:bottom w:w="60" w:type="dxa"/><w:right w:w="108" w:type="dxa"/></w:tblCellMar></w:tblPr></w:style></w:styles>')
  w('word/numbering.xml', head + `<w:numbering ${W}><w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:start w:val="1"/><w:numFmt w:val="bullet"/><w:lvlText w:val="•"/><w:lvlJc w:val="left"/><w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr></w:lvl></w:abstractNum><w:num w:numId="1"><w:abstractNumId w:val="0"/></w:num></w:numbering>`)
  w('word/settings.xml', head + `<w:settings ${W}><w:defaultTabStop w:val="708"/></w:settings>`)
  const grey = '<w:color w:val="808080"/><w:sz w:val="18"/>'
  w('word/footer1.xml', head + `<w:ftr ${W}><w:p><w:pPr><w:jc w:val="center"/></w:pPr>${run(footer + ' ', grey)}<w:fldSimple w:instr=" PAGE "><w:r><w:rPr>${grey}</w:rPr><w:t>1</w:t></w:r></w:fldSimple></w:p></w:ftr>`)
  w('word/comments.xml', head + `<w:comments ${W}><w:comment w:id="0" w:author="${esc(comment.author)}" w:date="2026-11-28T09:30:00Z" w:initials="${esc(comment.author.slice(0, 1))}"><w:p><w:r><w:annotationRef/></w:r>${run(comment.text)}</w:p></w:comment></w:comments>`)
  const abs = path.resolve(file)
  fs.rmSync(abs, { force: true })
  execFileSync('zip', ['-X9q', '-nw', abs, '[Content_Types].xml', '_rels/.rels', 'word/document.xml', 'word/_rels/document.xml.rels', 'word/styles.xml', 'word/numbering.xml', 'word/settings.xml', 'word/footer1.xml', 'word/comments.xml'], { cwd: dir })
  fs.rmSync(dir, { recursive: true, force: true })
}

// xlsx schreibt eine kleine Tabelle (XLSX): Kopfzeile fett mit Fläche, Monate mit Zahlen, je
// Zeile eine Formel für den Rest und eine Summenzeile; Zahlen mit zwei Stellen und Eurozeichen.
export function xlsx(file, { title, sheet, head, months, total }, work) {
  const dir = fs.mkdtempSync(path.join(work, 'xlsx-'))
  const w = (p, s) => {
    fs.mkdirSync(path.dirname(path.join(dir, p)), { recursive: true })
    fs.writeFileSync(path.join(dir, p), s)
  }
  const strings = []
  const si = (t) => {
    let i = strings.indexOf(t)
    if (i < 0) i = strings.push(t) - 1
    return i
  }
  const income = [3200, 3200, 3350, 3200, 3200, 3400]
  const food = [540, 495, 610, 560, 520, 585]
  const cols = 'ABCDEF'
  const str = (r, c, t, s = 0) => `<c r="${cols[c]}${r}" t="s"${s ? ` s="${s}"` : ''}><v>${si(t)}</v></c>`
  const num = (r, c, v, s = 2) => `<c r="${cols[c]}${r}" s="${s}"><v>${v}</v></c>`
  const fml = (r, c, f, v, s = 2) => `<c r="${cols[c]}${r}" s="${s}"><f>${f}</f><v>${v}</v></c>`
  let rows = `<row r="1">${head.map((h, c) => str(1, c, h, 1)).join('')}</row>`
  const sums = [0, 0, 0, 0, 0]
  months.forEach((m, i) => {
    const r = i + 2
    const vals = [income[i], 1150, food[i], 92]
    const rest = vals[0] - vals[1] - vals[2] - vals[3]
    vals.concat(rest).forEach((v, k) => (sums[k] += v))
    rows += `<row r="${r}">${str(r, 0, m)}${vals.map((v, k) => num(r, k + 1, v)).join('')}${fml(r, 5, `B${r}-C${r}-D${r}-E${r}`, rest)}</row>`
  })
  const last = months.length + 1
  const tr = last + 1
  rows += `<row r="${tr}">${str(tr, 0, total, 1)}${sums.map((v, k) => fml(tr, k + 1, `SUM(${cols[k + 1]}2:${cols[k + 1]}${last})`, v, 3)).join('')}</row>`
  const NS = 'http://schemas.openxmlformats.org/spreadsheetml/2006/main'
  const R = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships'
  const head0 = '<?xml version="1.0" encoding="UTF-8" standalone="yes"?>\n'
  w('[Content_Types].xml', head0 + '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/><Override PartName="/xl/sharedStrings.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/></Types>')
  w('_rels/.rels', head0 + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="${R}/officeDocument" Target="xl/workbook.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/></Relationships>`)
  w('docProps/core.xml', head0 + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>${esc(title)}</dc:title></cp:coreProperties>`)
  w('xl/workbook.xml', head0 + `<workbook xmlns="${NS}" xmlns:r="${R}"><sheets><sheet name="${esc(sheet)}" sheetId="1" r:id="rId1"/></sheets><calcPr calcId="191029"/></workbook>`)
  w('xl/_rels/workbook.xml.rels', head0 + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="${R}/worksheet" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Type="${R}/styles" Target="styles.xml"/><Relationship Id="rId3" Type="${R}/sharedStrings" Target="sharedStrings.xml"/></Relationships>`)
  w('xl/styles.xml', head0 + `<styleSheet xmlns="${NS}"><numFmts count="1"><numFmt numFmtId="164" formatCode="#,##0.00\\ &quot;€&quot;"/></numFmts><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FFF3E2CC"/></patternFill></fill></fills><borders count="1"><border/></borders><cellStyleXfs count="1"><xf/></cellStyleXfs><cellXfs count="4"><xf/><xf fontId="1" fillId="2" applyFont="1" applyFill="1"/><xf numFmtId="164" applyNumberFormat="1"/><xf numFmtId="164" fontId="1" applyNumberFormat="1" applyFont="1"/></cellXfs></styleSheet>`)
  w('xl/worksheets/sheet1.xml', head0 + `<worksheet xmlns="${NS}"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="1" width="18" customWidth="1"/><col min="2" max="6" width="15" customWidth="1"/></cols><sheetData>${rows}</sheetData></worksheet>`)
  w('xl/sharedStrings.xml', head0 + `<sst xmlns="${NS}" count="${strings.length}" uniqueCount="${strings.length}">${strings.map((t) => `<si><t>${esc(t)}</t></si>`).join('')}</sst>`)
  const abs = path.resolve(file)
  fs.rmSync(abs, { force: true })
  execFileSync('zip', ['-X9q', '-nw', abs, '[Content_Types].xml', '_rels/.rels', 'docProps/core.xml', 'xl/workbook.xml', 'xl/_rels/workbook.xml.rels', 'xl/styles.xml', 'xl/worksheets/sheet1.xml', 'xl/sharedStrings.xml'], { cwd: dir })
}
