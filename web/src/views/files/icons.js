// Symbol je Dateiart.
import { fileKind } from '../../lib/files.js'

const icons = {
  image: 'image',
  video: 'video',
  audio: 'audio',
  pdf: 'file-text',
  markdown: 'file-text',
  text: 'file-text',
  archive: 'archive',
  book: 'book',
}

export function iconFor(name) {
  return icons[fileKind(name)] ?? 'file'
}
