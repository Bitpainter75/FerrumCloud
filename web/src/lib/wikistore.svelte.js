// Liste der markierten Wikis für die linke Leiste. Wer ein Wiki markiert oder entfernt, ruft
// refreshWikis auf; die Leiste zeichnet sich dann neu.
import { listWikis } from './wiki.js'

export const wikiData = $state({ list: [], loaded: false })

export async function refreshWikis() {
  try {
    wikiData.list = await listWikis()
  } catch {
    wikiData.list = []
  }
  wikiData.loaded = true
}
