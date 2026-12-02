import { describe, it, expect } from 'vitest'
import { officeKindOf, officePath, parseOfficeQuery, withExt, copyName, sheetLocale, sheetLanguage, editState, sortReasons, themeVariables, saveOffice, loadSheet, loadOfficeFile, docToolbarTexts, docToolbarIds, officeIcon, officeExt, reasonKeys } from './office.js'
import de from './locales/de.js'
import en from './locales/en.js'
import { menuKeys } from './filemenu.js'
import { classify, shellAssets } from './offlinecore.js'

describe('office', () => {
  it('knows the kinds by extension', () => {
    expect(officeKindOf('Budget.xlsx')).toBe('sheet')
    expect(officeKindOf('BUDGET.XLSX')).toBe('sheet')
    expect(officeKindOf('a.xls')).toBe('')
    expect(officeKindOf('a.ods')).toBe('')
    expect(officeKindOf('xlsx')).toBe('')
    expect(officeKindOf('Brief.docx')).toBe('doc')
    expect(officeKindOf('Brief.DOCX')).toBe('doc')
    expect(officeKindOf('Brief.doc')).toBe('')
    expect(officeKindOf('Brief.odt')).toBe('')
    expect(officeExt.doc).toBe('.docx')
    expect(officeIcon.doc).toBe('file-text')
  })

  it('labels the document toolbar in every language', () => {
    for (const dict of [de, en]) {
      const texts = docToolbarTexts((k) => dict[k])
      for (const id of docToolbarIds) expect(texts[id], id).toBeTruthy()
    }
    expect(docToolbarTexts((k) => de[k]).bold).toBe('Fett')
  })

  it('has a text for every reason', () => {
    for (const k of reasonKeys) {
      expect(de['office.reason.' + k], k).toBeTruthy()
      expect(en['office.reason.' + k], k).toBeTruthy()
    }
  })

  it('loads a document as it is, with the etag from the header', async () => {
    let url = ''
    const fetchImpl = async (u) => {
      url = u
      return new Response(new Uint8Array([80, 75, 3, 4]), { headers: { ETag: '"abc"' } })
    }
    const res = await loadOfficeFile(2, 'Brief.docx', fetchImpl)
    expect(url).toBe('/api/m/files/office/file?area=2&path=Brief.docx')
    expect(res.etag).toBe('abc')
    expect([...res.bytes]).toEqual([80, 75, 3, 4])
    await expect(loadOfficeFile(2, 'x.docx', async () => new Response(JSON.stringify({ error: 'not_found' }), { status: 404 }))).rejects.toMatchObject({ code: 'not_found' })
  })

  it('builds and reads the address of the editor page', () => {
    const p = officePath(3, 'Haushalt/Budget 2026.xlsx')
    expect(p.startsWith('/office/edit?')).toBe(true)
    expect(parseOfficeQuery(p.split('?')[1])).toEqual({ area: 3, path: 'Haushalt/Budget 2026.xlsx' })
    expect(parseOfficeQuery('area=0&path=a.xlsx')).toBeNull()
    expect(parseOfficeQuery('area=1')).toBeNull()
    expect(parseOfficeQuery('area=1&path=../a.xlsx')).toBeNull()
  })

  it('names new files and copies', () => {
    expect(withExt('Budget', '.xlsx')).toBe('Budget.xlsx')
    expect(withExt(' Budget.XLSX ', '.xlsx')).toBe('Budget.XLSX')
    expect(withExt('', '.xlsx')).toBe('')
    expect(copyName('Bericht.xlsx', 'Kopie')).toBe('Bericht (Kopie).xlsx')
    expect(copyName('Bericht', 'Copy')).toBe('Bericht (Copy)')
  })

  it('maps the language to locale and editor language', () => {
    expect(sheetLocale('de')).toBe('de')
    expect(sheetLocale('fr')).toBe('en')
    expect(sheetLanguage('de')).toBe('de-DE')
    expect(sheetLanguage('en')).toBe('en-US')
  })

  it('decides how a file opens', () => {
    const ok = { available: true, canWrite: true, blockers: [], losses: ['print'] }
    expect(editState(ok)).toBe('edit')
    expect(editState({ ...ok, canWrite: false })).toBe('readonly')
    expect(editState({ ...ok, blockers: ['charts'] })).toBe('protected')
    expect(editState({ ...ok, canWrite: false, blockers: ['charts'] })).toBe('protected')
    expect(editState({ ...ok, available: false })).toBe('unavailable')
    expect(editState(null)).toBe('unavailable')
  })

  it('sorts reasons in a fixed order', () => {
    expect(sortReasons(['print', 'charts', 'zzz', 'comments'])).toEqual(['charts', 'comments', 'print', 'zzz'])
  })

  it('passes accent and font to the editor', () => {
    const vars = { '--accent': ' #3B82F6', '--font-sans': 'IBM Plex Sans' }
    const v = themeVariables((n) => vars[n])
    expect(v['--palette-primary-main']).toBe('#3B82F6')
    expect(v['--palette-sheet-outline-background-color']).toBe('#3B82F626')
    expect(v['--typography-font-family']).toBe('IBM Plex Sans')
    // Fehlt eine Farbe, gilt die Vorgabe, ohne Hex keine Fläche mit Deckkraft.
    expect(themeVariables(() => '')['--palette-primary-main']).toBe('#f08a1a')
    expect(themeVariables((n) => (n === '--accent' ? 'rgb(1 2 3)' : ''))['--palette-sheet-outline-background-color']).toBeUndefined()
  })

  it('saves with etag and reports conflicts with the current etag', async () => {
    const calls = []
    const fetchImpl = async (url, init) => {
      calls.push({ url, init })
      return { ok: false, status: 409, json: async () => ({ error: 'conflict', etag: 'neu' }) }
    }
    await expect(saveOffice(1, 'a.xlsx', { body: new Uint8Array([1]), format: 'ironcalc', etag: 'alt' }, fetchImpl)).rejects.toMatchObject({ code: 'conflict', etag: 'neu', status: 409 })
    expect(calls[0].url).toContain('etag=alt')
    expect(calls[0].url).toContain('mode=replace')
    expect(calls[0].init.method).toBe('PUT')
    expect(calls[0].init.headers['X-FerrumNix']).toBe('1')
  })

  it('saves a copy without etag but with a name', async () => {
    let url = ''
    const fetchImpl = async (u) => {
      url = u
      return { ok: true, status: 200, json: async () => ({ path: 'a (Kopie).xlsx' }) }
    }
    const res = await saveOffice(1, 'a.xlsx', { body: new Uint8Array([1]), format: 'ironcalc', mode: 'copy', name: 'a (Kopie).xlsx' }, fetchImpl)
    expect(res.path).toBe('a (Kopie).xlsx')
    expect(url).not.toContain('etag=')
    expect(url).toContain('mode=copy')
  })

  it('loads the sheet with the etag from the header', async () => {
    const fetchImpl = async () => ({ ok: true, status: 200, headers: new Map([['ETag', '"abc"']]), arrayBuffer: async () => new Uint8Array([7, 8]).buffer })
    const r = await loadSheet(1, 'a.xlsx', 'de', fetchImpl)
    expect(r.etag).toBe('abc')
    expect([...r.bytes]).toEqual([7, 8])
  })
})

describe('office entry points', () => {
  const base = { multi: false, isDir: false, canWrite: true, canManage: true, sharesEnabled: true, offline: true, wiki: '' }
  it('offers the editor for single office files, also read only', () => {
    expect(menuKeys({ ...base, office: true })).toContain('office')
    expect(menuKeys({ ...base, office: true, canWrite: false })).toContain('office')
    expect(menuKeys({ ...base, office: true, multi: true })).not.toContain('office')
    expect(menuKeys({ ...base, office: false })).not.toContain('office')
  })

  it('keeps the editor page and its parts out of the offline shell', () => {
    const O = 'https://cloud.example.org'
    expect(classify('GET', O + '/office/edit?area=1&path=a.xlsx', 'navigate', O)).toBe('pass')
    expect(classify('GET', O + '/officex', 'navigate', O)).toBe('navigate')
    const list = shellAssets(['assets/main-a.js', 'assets/ironcalc-b.js', 'assets/wasm_bg-c.wasm'], new Set(['assets/ironcalc-b.js']))
    expect(list).toContain('/assets/main-a.js')
    expect(list).not.toContain('/assets/ironcalc-b.js')
    expect(list).not.toContain('/assets/wasm_bg-c.wasm')
  })
})
