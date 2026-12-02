// Projekte, auf denen FerrumCloud aufbaut, für die Seite "Über FerrumCloud". Aufgebaut wie die Seite
// Technologie in FerrumPix: je Projekt Name, Zweck (Textschlüssel about.purpose.<id>), Lizenz,
// Projektseite und Lizenztext. Versionen der Go-Module liefert der Server aus dem laufenden
// Programm, die der Oberfläche stammen aus package.json; so veraltet die Liste nicht.
import pkg from '../../package.json'

const spdx = (id) => `https://spdx.org/licenses/${id}.html`

function npmVersion(name) {
  const v = pkg.dependencies?.[name] || pkg.devDependencies?.[name] || ''
  return v.replace(/^[\^~]/, '')
}

// Server: Schlüssel ist der Modulpfad aus dem Programm.
export const serverProjects = [
  { id: 'go', name: 'Go', module: '', license: 'BSD-3-Clause', url: 'https://go.dev' },
  { id: 'sqlite', name: 'SQLite', module: '', license: 'blessing', licenseName: 'Public Domain', url: 'https://sqlite.org', licenseUrl: 'https://sqlite.org/copyright.html' },
  { id: 'modernc-sqlite', name: 'modernc.org/sqlite', module: 'modernc.org/sqlite', license: 'BSD-3-Clause', url: 'https://gitlab.com/cznic/sqlite' },
  { id: 'modernc-libc', name: 'modernc.org/libc', module: 'modernc.org/libc', license: 'BSD-3-Clause', url: 'https://gitlab.com/cznic/libc' },
  { id: 'x-crypto', name: 'golang.org/x/crypto', module: 'golang.org/x/crypto', license: 'BSD-3-Clause', url: 'https://pkg.go.dev/golang.org/x/crypto' },
  { id: 'x-image', name: 'golang.org/x/image', module: 'golang.org/x/image', license: 'BSD-3-Clause', url: 'https://pkg.go.dev/golang.org/x/image' },
  { id: 'go-imap', name: 'go-imap', module: 'github.com/emersion/go-imap/v2', license: 'MIT', url: 'https://github.com/emersion/go-imap' },
  { id: 'go-message', name: 'go-message', module: 'github.com/emersion/go-message', license: 'MIT', url: 'https://github.com/emersion/go-message' },
  { id: 'cascadia', name: 'cascadia', module: 'github.com/andybalholm/cascadia', license: 'BSD-2-Clause', url: 'https://github.com/andybalholm/cascadia' },
  { id: 'x-net', name: 'golang.org/x/net', module: 'golang.org/x/net', license: 'BSD-3-Clause', url: 'https://pkg.go.dev/golang.org/x/net' },
  { id: 'fsnotify', name: 'fsnotify', module: 'github.com/fsnotify/fsnotify', license: 'BSD-3-Clause', url: 'https://github.com/fsnotify/fsnotify' },
  { id: 'qr', name: 'rsc.io/qr', module: 'rsc.io/qr', license: 'BSD-3-Clause', url: 'https://github.com/rsc/qr' },
  { id: 'go-webdav', name: 'go-webdav', module: 'github.com/emersion/go-webdav', license: 'MIT', url: 'https://github.com/emersion/go-webdav' },
  { id: 'go-vcard', name: 'go-vcard', module: 'github.com/emersion/go-vcard', license: 'MIT', url: 'https://github.com/emersion/go-vcard' },
  { id: 'go-ical', name: 'go-ical', module: 'github.com/emersion/go-ical', license: 'MIT', url: 'https://github.com/emersion/go-ical' },
  { id: 'rrule-go', name: 'rrule-go', module: 'github.com/teambition/rrule-go', license: 'MIT', url: 'https://github.com/teambition/rrule-go' },
  { id: 'pkg-sftp', name: 'sftp', module: 'github.com/pkg/sftp', license: 'BSD-2-Clause', url: 'https://github.com/pkg/sftp' },
  { id: 'kr-fs', name: 'kr/fs', module: 'github.com/kr/fs', license: 'BSD-3-Clause', url: 'https://github.com/kr/fs' },
  { id: 'dhowden-tag', name: 'tag', module: 'github.com/dhowden/tag', license: 'BSD-2-Clause', url: 'https://github.com/dhowden/tag' },
  { id: 'bluemonday', name: 'bluemonday', module: 'github.com/microcosm-cc/bluemonday', license: 'BSD-3-Clause', url: 'https://github.com/microcosm-cc/bluemonday' },
  { id: 'douceur', name: 'douceur', module: 'github.com/aymerick/douceur', license: 'MIT', url: 'https://github.com/aymerick/douceur' },
  { id: 'gorilla-css', name: 'gorilla/css', module: 'github.com/gorilla/css', license: 'BSD-3-Clause', url: 'https://github.com/gorilla/css' },
  { id: 'x-text', name: 'golang.org/x/text', module: 'golang.org/x/text', license: 'BSD-3-Clause', url: 'https://pkg.go.dev/golang.org/x/text' },
]

// Oberfläche: Schlüssel ist der Paketname in package.json.
export const webProjects = [
  { id: 'svelte', name: 'Svelte', package: 'svelte', license: 'MIT', url: 'https://svelte.dev' },
  { id: 'marked', name: 'marked', package: 'marked', license: 'MIT', url: 'https://marked.js.org' },
  { id: 'dompurify', name: 'DOMPurify', package: 'dompurify', license: 'Apache-2.0', licenseName: 'Apache-2.0 / MPL-2.0', url: 'https://github.com/cure53/DOMPurify' },
  { id: 'codemirror', name: 'CodeMirror', package: 'codemirror', license: 'MIT', url: 'https://codemirror.net' },
  { id: 'lezer', name: 'Lezer', package: '@lezer/highlight', license: 'MIT', url: 'https://lezer.codemirror.net' },
  { id: 'diff', name: 'jsdiff', package: 'diff', license: 'BSD-3-Clause', url: 'https://github.com/kpdecker/jsdiff' },
  { id: 'phosphor', name: 'Phosphor Icons', package: '@phosphor-icons/core', license: 'MIT', url: 'https://github.com/phosphor-icons/core' },
  { id: 'plex', name: 'IBM Plex Sans und Mono', package: '@fontsource/ibm-plex-sans', license: 'OFL-1.1', url: 'https://github.com/IBM/plex' },
  // Eingebettet unter web/vendor/foliate-js mit festem Stand statt über npm (dort gibt es nur
  // eine Fremdkopie); version steht deshalb hier.
  { id: 'foliate', name: 'foliate-js', version: '78914ae', license: 'MIT', url: 'https://github.com/johnfactotum/foliate-js' },
  { id: 'zipjs', name: 'zip.js', version: '2.7', license: 'BSD-3-Clause', url: 'https://github.com/gildas-lormeau/zip.js' },
  { id: 'fflate', name: 'fflate', version: '0.8', license: 'MIT', url: 'https://github.com/101arrowz/fflate' },
  { id: 'jsqr', name: 'jsQR', package: 'jsqr', license: 'Apache-2.0', url: 'https://github.com/cozmo/jsQR' },
  // Wortliste der Passphrasen im Generator des Passwort-Tresors (web/src/lib/wordlist.js).
  { id: 'eff-wordlist', name: 'EFF Short Wordlist 1', version: '2016', license: 'CC-BY-3.0', licenseName: 'CC BY 3.0 US', url: 'https://www.eff.org/dice', licenseUrl: 'https://creativecommons.org/licenses/by/3.0/us/' },
  // Tabelleneditor (nur auf der Seite des Office-Editors geladen).
  { id: 'ironcalc', name: 'IronCalc', package: '@ironcalc/workbook', license: 'MIT', licenseName: 'MIT / Apache-2.0', url: 'https://github.com/ironcalc/IronCalc', licenseUrl: 'https://github.com/ironcalc/IronCalc/blob/main/LICENSE-MIT' },
  { id: 'superdoc', name: 'SuperDoc', package: 'superdoc', license: 'AGPL-3.0', url: 'https://github.com/superdoc-dev/superdoc', licenseUrl: 'https://github.com/superdoc-dev/superdoc/blob/main/LICENSE' },
  { id: 'vue', name: 'Vue', version: '3.5', license: 'MIT', url: 'https://vuejs.org', licenseUrl: 'https://github.com/vuejs/core/blob/main/LICENSE' },
  { id: 'react', name: 'React', package: 'react', license: 'MIT', url: 'https://react.dev' },
  { id: 'react-dom', name: 'React DOM', package: 'react-dom', license: 'MIT', url: 'https://react.dev' },
  { id: 'i18next', name: 'i18next', package: 'i18next', license: 'MIT', url: 'https://www.i18next.com' },
  { id: 'react-i18next', name: 'react-i18next', package: 'react-i18next', license: 'MIT', url: 'https://react.i18next.com' },
  { id: 'lucide', name: 'Lucide', package: 'lucide-react', license: 'ISC', url: 'https://lucide.dev' },
  { id: 'react-colorful', name: 'react-colorful', version: '5.8', license: 'MIT', url: 'https://github.com/omgovich/react-colorful' },
  { id: 'vite', name: 'Vite', package: 'vite', license: 'MIT', url: 'https://vite.dev', buildOnly: true },
]

// Externe Programme, die FerrumCloud aufruft (im Container-Abbild enthalten). tool ist der Name,
// unter dem der Server nachsieht, ob es vorhanden ist.
export const toolProjects = [
  { id: 'poppler', name: 'Poppler', tool: 'pdftotext', license: 'GPL-2.0-or-later', url: 'https://poppler.freedesktop.org' },
  { id: 'ocrmypdf', name: 'OCRmyPDF', tool: 'ocrmypdf', license: 'MPL-2.0', url: 'https://ocrmypdf.readthedocs.io' },
  { id: 'tesseract', name: 'Tesseract OCR', tool: 'tesseract', license: 'Apache-2.0', url: 'https://github.com/tesseract-ocr/tesseract' },
  { id: 'ghostscript', name: 'Ghostscript', tool: 'gs', license: 'AGPL-3.0-or-later', url: 'https://www.ghostscript.com' },
  { id: 'weasyprint', name: 'WeasyPrint', tool: 'weasyprint', license: 'BSD-3-Clause', url: 'https://weasyprint.org' },
  { id: 'borg', name: 'BorgBackup', tool: 'borg', license: 'BSD-3-Clause', url: 'https://www.borgbackup.org' },
  { id: 'qpdf', name: 'qpdf', tool: 'qpdf', license: 'Apache-2.0', url: 'https://qpdf.sourceforge.io' },
  { id: 'pikepdf', name: 'pikepdf', tool: 'pikepdf', license: 'MPL-2.0', url: 'https://github.com/pikepdf/pikepdf' },
  { id: 'ffmpeg', name: 'FFmpeg', tool: 'ffmpeg', license: 'GPL-2.0-or-later', url: 'https://ffmpeg.org' },
  { id: 'img2pdf', name: 'img2pdf', tool: 'pikepdf', license: 'LGPL-3.0-or-later', url: 'https://gitlab.mister-muffin.de/josch/img2pdf' },
  { id: 'libjpeg-turbo', name: 'libjpeg-turbo (jpegtran)', tool: 'jpegtran', license: 'BSD-3-Clause', licenseName: 'IJG, BSD-3-Clause, Zlib', url: 'https://libjpeg-turbo.org', licenseUrl: 'https://github.com/libjpeg-turbo/libjpeg-turbo/blob/main/LICENSE.md' },
  { id: 'libheif', name: 'libheif (heif-thumbnailer)', tool: 'heif-thumbnailer', license: 'LGPL-3.0-or-later', url: 'https://github.com/strukturag/libheif' },
  { id: 'rclone', name: 'rclone', tool: 'rclone', license: 'MIT', url: 'https://rclone.org' },
  { id: 'sheetconv', name: 'IronCalc (sheetconv)', tool: 'sheetconv', license: 'MIT', licenseName: 'MIT / Apache-2.0', url: 'https://github.com/ironcalc/IronCalc', licenseUrl: 'https://github.com/ironcalc/IronCalc/blob/main/LICENSE-MIT' },
  { id: 'openssh', name: 'OpenSSH', tool: 'ssh', license: 'SSH-OpenSSH', licenseName: 'BSD (OpenSSH)', url: 'https://www.openssh.com' },
]

// Dienste im Netz, deren Daten FerrumCloud anzeigt (nur der Server fragt dort an). license ist die
// Lizenz der Daten; die Kachel nennt die Quelle zusätzlich selbst.
export const serviceProjects = [
  { id: 'open-meteo', name: 'Open-Meteo', license: 'CC-BY-4.0', licenseName: 'CC BY 4.0 (Daten)', url: 'https://open-meteo.com', licenseUrl: 'https://creativecommons.org/licenses/by/4.0/' },
]

// withVersions ergänzt Versionen und Links: Go-Module aus der Antwort des Servers, Pakete der
// Oberfläche aus package.json, Programme mit "vorhanden" aus der Antwort des Servers.
export function withVersions(about) {
  const mods = new Map((about?.modules || []).map((m) => [m.path, m.version]))
  const tools = new Map((about?.tools || []).map((x) => [x.name, x.found]))
  const fill = (p, version, extra = {}) => ({
    ...p,
    version: version || '',
    licenseName: p.licenseName || p.license,
    licenseUrl: p.licenseUrl || spdx(p.license),
    ...extra,
  })
  return {
    server: serverProjects.map((p) => fill(p, p.id === 'go' ? (about?.go || '').replace(/^go/, '') : mods.get(p.module))),
    web: webProjects.map((p) => fill(p, p.version || npmVersion(p.package))),
    tools: toolProjects.map((p) => fill(p, '', { found: tools.get(p.tool) ?? false })),
    services: serviceProjects.map((p) => fill(p, '')),
  }
}
