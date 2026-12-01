import { describe, it, expect } from 'vitest'
import {
  deployPath,
  folderOf,
  targetFor,
  emptyForm,
  formOf,
  bodyOf,
  hostValid,
  remotePathValid,
  formErrors,
  connectionChanged,
  stateClass,
  messageText,
  intervalText,
  serverText,
  sourceText,
  changeCount,
} from './deploy.js'

const t = (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k)

describe('deploy', () => {
  it('builds and reads the page address with a folder', () => {
    expect(deployPath()).toBe('/m/deploy')
    const p = deployPath(3, 'Web/Seite')
    expect(p).toBe('/m/deploy?area=3&path=Web%2FSeite')
    expect(folderOf(p.slice('/m/deploy'.length))).toEqual({ area: 3, path: 'Web/Seite' })
    expect(folderOf('')).toBeNull()
    expect(folderOf('?path=x')).toBeNull()
  })

  it('finds the target of a folder', () => {
    const list = [{ id: 1, areaId: 3, path: 'Web' }]
    expect(targetFor(list, 3, 'Web').id).toBe(1)
    expect(targetFor(list, 3, 'Other')).toBeNull()
    expect(targetFor(null, 3, 'Web')).toBeNull()
  })

  it('turns forms into bodies', () => {
    const f = emptyForm(3, 'Web/Seite')
    expect(f.name).toBe('Seite')
    expect(f.excludes).toBe('.git/**\n.DS_Store')
    Object.assign(f, { host: ' example.com ', username: 'deploy', sshKeyId: '2', remotePath: '/var/www ', excludes: 'a\n\n b \n' })
    const b = bodyOf(f)
    expect(b).toMatchObject({ host: 'example.com', sshKeyId: 2, remotePath: '/var/www', excludes: ['a', 'b'], port: 22, intervalMinutes: 0 })
    const back = formOf({ ...b, id: 1, excludes: ['x', 'y'] })
    expect(back.excludes).toBe('x\ny')
    expect(back.hostKeyFingerprint).toBe('')
  })

  it('checks hosts and remote paths', () => {
    expect(hostValid('example.com')).toBe(true)
    expect(hostValid('192.168.1.5')).toBe(true)
    expect(hostValid('[2001:db8::1]')).toBe(true)
    expect(hostValid('-oProxyCommand=x')).toBe(false)
    expect(hostValid('a b')).toBe(false)
    expect(hostValid('')).toBe(false)
    expect(remotePathValid('/var/www/site')).toBe(true)
    expect(remotePathValid('/var/www/site/')).toBe(true)
    expect(remotePathValid('/')).toBe(false)
    expect(remotePathValid('var/www')).toBe(false)
    expect(remotePathValid('/var/../etc')).toBe(false)
    expect(remotePathValid('/var//www')).toBe(false)
    expect(remotePathValid('/var/www\n')).toBe(true)
    expect(remotePathValid('/var/w\nww')).toBe(false)
  })

  it('lists invalid fields', () => {
    expect(formErrors(emptyForm())).toEqual(['name', 'source', 'host', 'username', 'sshKeyId', 'remotePath'])
    const f = { ...emptyForm(1, 'Web'), host: 'h', username: 'u', sshKeyId: 1, remotePath: '/srv', port: 0 }
    expect(formErrors(f)).toEqual(['port'])
  })

  it('notices a changed connection', () => {
    const tg = { host: 'example.com', port: 22 }
    expect(connectionChanged(null, {})).toBe(true)
    expect(connectionChanged(tg, { host: 'example.com', port: '' })).toBe(false)
    expect(connectionChanged(tg, { host: 'example.com', port: 2222 })).toBe(true)
    expect(connectionChanged({ host: '::1', port: 22 }, { host: '[::1]', port: 22 })).toBe(false)
  })

  it('formats states and texts', () => {
    expect(stateClass('failed')).toBe('error')
    expect(stateClass('never')).toBe('idle')
    expect(messageText('source_missing', t)).toBe('deploy.msg.source_missing')
    expect(messageText('connection refused', t)).toBe('connection refused')
    expect(messageText('', t)).toBe('')
    expect(intervalText(0, t)).toBe('deploy.interval.manual')
    expect(intervalText(30, t)).toBe('deploy.interval.minutes:{"n":30}')
    expect(intervalText(180, t)).toBe('deploy.interval.hours:{"n":3}')
    expect(intervalText(1440, t)).toBe('deploy.interval.days:{"n":1}')
    expect(serverText({ username: 'u', host: 'h', port: 22, remotePath: '/w' })).toBe('u@h:/w')
    expect(serverText({ username: 'u', host: '::1', port: 2222, remotePath: '/w' })).toBe('u@[::1]:2222:/w')
    const areas = [{ id: 1, name: 'Web' }]
    expect(sourceText(areas, 1, 'Seite')).toBe('Web / Seite')
    expect(sourceText(areas, 1, '')).toBe('Web')
    expect(sourceText(areas, 2, 'x')).toBe('? / x')
    expect(changeCount({ total: 5 })).toBe(5)
    expect(changeCount({ new: ['a'], changed: [], deleted: ['b'] })).toBe(2)
    expect(changeCount(null)).toBe(0)
  })
})
