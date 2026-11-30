import { describe, it, expect } from 'vitest'
import { defaultPort, emptyMailbox, formFrom, formErrors, mailState, mailErrorText } from './mail.js'

describe('mail', () => {
  it('knows the usual ports', () => {
    expect(defaultPort('tls')).toBe(993)
    expect(defaultPort('starttls')).toBe(143)
  })

  it('builds a form without the password', () => {
    const f = formFrom({ id: 3, name: 'Privat', host: 'imap.example.org', hasPassword: true, after: 'seen' })
    expect(f.name).toBe('Privat')
    expect(f.after).toBe('seen')
    expect(f.password).toBe('')
    expect(f.folder).toBe('Consume')
    // Ohne gespeicherten SMTP-Port der übliche statt 0.
    expect(f.smtpPort).toBe(587)
    expect(formFrom({ smtpTls: 'starttls', smtpPort: 0 }).smtpPort).toBe(587)
    expect(formFrom({ smtpTls: 'tls', smtpPort: 2525 }).smtpPort).toBe(2525)
    expect(emptyMailbox().smtpPort).toBe(587)
  })

  it('checks the form', () => {
    const f = { ...emptyMailbox(), host: 'imap.example.org', username: 'anna', password: 'x' }
    expect(formErrors(f, true)).toEqual([])
    expect(formErrors({ ...f, password: '' }, true)).toEqual(['password'])
    expect(formErrors({ ...f, password: '' }, false)).toEqual([])
    expect(formErrors({ ...f, host: 'bad host' }, true)).toContain('host')
    expect(formErrors({ ...f, port: 0 }, true)).toContain('port')
    expect(formErrors({ ...f, moveFolder: 'Consume' }, true)).toContain('moveFolder')
    expect(formErrors({ ...f, after: 'seen', moveFolder: '' }, true)).toEqual([])
    // Nur Mail-Client, ohne Abruf: kein Abruf-Ordner nötig.
    expect(formErrors({ ...f, enabled: false, folder: '', moveFolder: '' }, true)).toEqual([])
    expect(formErrors({ ...f, enabled: true, folder: '' }, true)).toContain('folder')
  })

  it('sums up the state', () => {
    expect(mailState({ enabled: false })).toBe('off')
    expect(mailState({ enabled: true, lastError: 'login failed' })).toBe('error')
    expect(mailState({ enabled: true, lastOk: 5 })).toBe('ok')
    expect(mailState({ enabled: true })).toBe('new')
  })
})

describe('mailErrorText', () => {
  const tr = (k) => 'T:' + k
  it('translates the uniform connection error and keeps other messages', () => {
    expect(mailErrorText('mail_connect_failed', tr)).toBe('T:error.mail_connect_failed')
    expect(mailErrorText('login failed: bad password', tr)).toBe('login failed: bad password')
    expect(mailErrorText('', tr)).toBe('')
  })
})
