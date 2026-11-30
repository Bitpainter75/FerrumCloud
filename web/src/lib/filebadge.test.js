import { describe, it, expect } from 'vitest'
import { badgeFor } from './filebadge.js'

describe('badgeFor', () => {
  it('kennzeichnet Ordner', () => {
    expect(badgeFor({ name: 'Bilder.alt', isDir: true })).toEqual({ label: 'DIR', tone: 'dir' })
  })

  it('nimmt die Endung groß und färbt nach Art', () => {
    expect(badgeFor({ name: 'Rechnung.pdf' })).toEqual({ label: 'PDF', tone: 'doc' })
    expect(badgeFor({ name: 'notiz.txt' })).toEqual({ label: 'TXT', tone: 'doc' })
    expect(badgeFor({ name: 'Seite.md' })).toEqual({ label: 'MD', tone: 'note' })
    expect(badgeFor({ name: 'foto.JPEG' })).toEqual({ label: 'JPEG', tone: 'image' })
    expect(badgeFor({ name: 'lied.flac' })).toEqual({ label: 'FLAC', tone: 'audio' })
    expect(badgeFor({ name: 'film.mp4' })).toEqual({ label: 'MP4', tone: 'video' })
    expect(badgeFor({ name: 'paket.tar.gz' })).toEqual({ label: 'GZ', tone: 'archive' })
    expect(badgeFor({ name: 'buch.epub' })).toEqual({ label: 'EPUB', tone: 'doc' })
  })

  it('kürzt lange Endungen auf vier Zeichen', () => {
    expect(badgeFor({ name: 'notes.markdown' })).toEqual({ label: 'MARK', tone: 'note' })
    expect(badgeFor({ name: 'tabelle.xlsx' })).toEqual({ label: 'XLSX', tone: 'other' })
  })

  it('zeigt FILE ohne Endung', () => {
    expect(badgeFor({ name: 'README' }).label).toBe('FILE')
    expect(badgeFor({ name: '.bashrc' }).label).toBe('FILE')
    expect(badgeFor({ name: 'ende.' }).label).toBe('FILE')
    expect(badgeFor(null).label).toBe('FILE')
  })
})
