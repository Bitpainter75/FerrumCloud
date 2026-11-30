import { describe, it, expect } from 'vitest'
import { themes, normalizeTheme, normalizeAccent, normalizeStrength, withStrength, textOnAccent, appearanceOf, accentColors } from './theme.js'

describe('themes', () => {
  it('offers the themes of FerrumPix and falls back to dark', () => {
    expect(themes).toEqual(['dark', 'light', 'gray-dark', 'gray-light', 'blue-gray'])
    expect(normalizeTheme('blue-gray')).toBe('blue-gray')
    expect(normalizeTheme('gray-light')).toBe('gray-light')
    expect(normalizeTheme('pink')).toBe('dark')
    expect(normalizeTheme(null)).toBe('dark')
  })
})

describe('accent', () => {
  it('knows the nine colors of FerrumPix', () => {
    expect(accentColors).toHaveLength(9)
    expect(accentColors[0]).toBe('#F08A1A')
    expect(normalizeAccent('#3b82f6')).toBe('#3B82F6')
    expect(normalizeAccent('#123456')).toBe('')
    expect(normalizeStrength(50)).toBe(50)
    expect(normalizeStrength(60)).toBe(100)
  })

  it('mixes towards a gray of the same brightness like FerrumPix', () => {
    expect(withStrength('#F08A1A', 100)).toBe('#F08A1A')
    // Luminanz von #F08A1A: 0.299*240 + 0.587*138 + 0.114*26 = 155.7, gerundet 156.
    expect(withStrength('#F08A1A', 0)).toBe('#9C9C9C')
    const half = withStrength('#F08A1A', 50)
    // Je Kanal 156 + (Farbe - 156) * 0.5: 198, 147, 91.
    expect(half).toBe('#C6935B')
  })

  it('picks readable text on the accent', () => {
    expect(textOnAccent('#FACC15')).toBe('#0B0E11')
    expect(textOnAccent('#0F766E')).toBe('#FFFFFF')
  })

  it('reads the appearance of an account with installation defaults', () => {
    expect(appearanceOf({ theme: '', accent: '', accentStrength: 100 })).toEqual({ theme: 'dark', accent: '', strength: 100 })
    expect(appearanceOf({ theme: 'light', accent: '#22C55E', accentStrength: 25 })).toEqual({ theme: 'light', accent: '#22C55E', strength: 25 })
    expect(appearanceOf(null, 'gray-dark').theme).toBe('gray-dark')
    // Standard-Akzentfarbe der Installation gilt nur ohne eigene Wahl.
    expect(appearanceOf({ accent: '' }, 'dark', '#3B82F6').accent).toBe('#3B82F6')
    expect(appearanceOf({ accent: '#22C55E' }, 'dark', '#3B82F6').accent).toBe('#22C55E')
    expect(appearanceOf(null, 'dark', 'quatsch').accent).toBe('')
  })
})
