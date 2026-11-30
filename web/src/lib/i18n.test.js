import { describe, it, expect, afterEach } from 'vitest'
import { t, pickLanguage, setLanguage, errorText, _messages, currentLanguage, browserLanguage, languages } from './i18n.js'

afterEach(() => setLanguage('en'))

describe('i18n', () => {
  it('picks the first known browser language', () => {
    expect(pickLanguage(['fr-FR', 'de-AT', 'en'])).toBe('de')
    expect(pickLanguage(['en-GB'])).toBe('en')
    expect(pickLanguage(['xx'])).toBe('en')
    expect(pickLanguage(undefined)).toBe('en')
  })

  it('translates and falls back to English, then to the key', () => {
    setLanguage('de')
    expect(t('login.title')).toBe('Anmelden')
    expect(t('does.not.exist')).toBe('does.not.exist')
    // Unbekannte Sprache oder leer: es gilt die Sprache des Browsers.
    setLanguage('xx')
    expect(currentLanguage()).toBe(browserLanguage())
    setLanguage('')
    expect(currentLanguage()).toBe(browserLanguage())
    setLanguage('en')
    expect(t('login.title')).toBe('Sign in')
  })

  it('prefers exact tags and knows every listed language', () => {
    expect(pickLanguage(['DE-at'])).toBe('de')
    for (const l of languages) {
      expect(pickLanguage([l.code])).toBe(l.code)
      expect(l.name.length).toBeGreaterThan(0)
    }
  })

  it('fills in parameters', () => {
    expect(t('system.every', { n: 60 })).toBe('every 60 min')
  })

  it('turns API errors into sentences', () => {
    expect(errorText({ code: 'invalid_code' })).toBe(_messages.en['error.invalid_code'])
    expect(errorText({ code: 'something_new' })).toBe(_messages.en['error.unknown'])
    expect(errorText(null)).toBe(_messages.en['error.unknown'])
  })

  it('has every English text in every other language', () => {
    const keys = Object.keys(_messages.en)
    for (const [lang, table] of Object.entries(_messages)) {
      const missing = keys.filter((k) => !(k in table))
      expect(missing, `missing in ${lang}`).toEqual([])
    }
  })
})
