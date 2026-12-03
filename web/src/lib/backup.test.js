import { describe, it, expect } from 'vitest'
import {
  pageOf,
  backupPath,
  relativeTime,
  weekdayName,
  scheduleText,
  planState,
  worstState,
  dotClass,
  runClass,
  urlError,
  joinRepoUrl,
  pruneErrors,
  timeValid,
  lines,
  emptyPlan,
  planForm,
  planBody,
  planErrors,
  repoErrors,
  minimalSelection,
  childName,
  listRuns,
  fmtDuration,
  runDuration,
  planIdsOfQuery,
  stepRows,
  stepDuration,
  archiveMemo,
  memoKey,
  remember,
  forgetRepo,
} from './backup.js'

const now = Date.UTC(2026, 10, 29, 12, 0, 0)
const sec = now / 1000

describe('backup routes', () => {
  it('splits the rest into page and query', () => {
    expect(pageOf('').page).toBe('')
    expect(pageOf('plans').page).toBe('plans')
    const p = pageOf('archives?repo=3')
    expect(p.page).toBe('archives')
    expect(p.query.get('repo')).toBe('3')
    expect(pageOf('quatsch').page).toBe('')
    const d = pageOf('archives/diff?repo=3&older=a')
    expect(d.page).toBe('archives')
    expect(d.sub).toBe('diff')
    expect(d.query.get('older')).toBe('a')
    expect(pageOf('plans').sub).toBe('')
    expect(backupPath('archives', 'repo=3')).toBe('/m/backup/archives?repo=3')
    expect(backupPath('')).toBe('/m/backup')
  })
})

describe('relative time and schedule', () => {
  it('shows short relative times', () => {
    expect(relativeTime(sec + 3 * 3600, 'de', now)).toBe('in 3 Std.')
    expect(relativeTime(sec - 2 * 86400, 'en', now)).toBe('2 days ago')
    expect(relativeTime(sec + 10, 'en', now)).toBe('this minute')
    expect(relativeTime(0, 'en', now)).toBe('')
  })

  it('names weekdays with Sunday as 0', () => {
    expect(weekdayName(0, 'en')).toBe('Sunday')
    expect(weekdayName(1, 'de')).toBe('Montag')
  })

  it('describes a schedule', () => {
    const t = (k, p) => k + (p ? JSON.stringify(p) : '')
    expect(scheduleText({ kind: 'manual' }, t, 'en')).toBe('backup.schedule.manualShort')
    expect(scheduleText({ kind: 'daily', time: '03:00' }, t, 'en')).toBe('backup.schedule.dailyAt{"time":"03:00"}')
    expect(scheduleText({ kind: 'weekly', time: '04:30', weekday: 6 }, t, 'en')).toBe('backup.schedule.weeklyAt{"day":"Saturday","time":"04:30"}')
  })

  it('builds the runs query', async () => {
    // Nur die Adresse prüfen, ohne Server.
    let url = ''
    const orig = globalThis.fetch
    globalThis.fetch = async (u) => {
      url = u
      return { ok: true, text: async () => '[]' }
    }
    try {
      await listRuns(4, 10)
    } finally {
      globalThis.fetch = orig
    }
    expect(url).toBe('/api/m/backup/runs?planId=4&limit=10')
  })
})

describe('plan state', () => {
  const daily = { id: 1, enabled: true, schedule: { kind: 'daily' } }

  it('knows running, off and never', () => {
    expect(planState({ ...daily, running: true }, [], now)).toBe('running')
    expect(planState({ ...daily, enabled: false, lastRun: sec }, [], now)).toBe('off')
    expect(planState(daily, [], now)).toBe('never')
  })

  it('reports errors and warnings from runs', () => {
    const p = { ...daily, lastRun: sec - 100, lastOk: sec - 100 }
    expect(planState(p, [], now)).toBe('ok')
    expect(planState(p, [{ planId: 1, startedAt: sec - 100, status: 'warning' }], now)).toBe('warning')
    expect(planState(p, [{ planId: 1, startedAt: sec - 100, status: 'failed' }, { planId: 1, startedAt: sec - 50, status: 'running' }], now)).toBe('error')
    expect(planState({ ...p, lastOk: sec - 5000, lastError: 'boom' }, [], now)).toBe('error')
  })

  it('warns when the last good backup is too old', () => {
    const p = { ...daily, lastRun: sec - 3 * 86400, lastOk: sec - 3 * 86400 }
    expect(planState(p, [], now)).toBe('warning')
    expect(planState({ ...p, schedule: { kind: 'manual' } }, [], now)).toBe('ok')
  })

  it('summarises the worst plan', () => {
    const ok = { ...daily, lastRun: sec, lastOk: sec }
    const never = { ...daily, id: 2 }
    const bad = { ...daily, id: 3, lastRun: sec, lastError: 'x' }
    expect(worstState([], [], now)).toBe('')
    expect(worstState([ok], [], now)).toBe('ok')
    expect(worstState([ok, never], [], now)).toBe('ok')
    expect(worstState([never, ok], [], now)).toBe('ok')
    expect(worstState([never], [], now)).toBe('never')
    expect(worstState([ok, never, bad], [], now)).toBe('error')
    expect(worstState([{ ...bad, enabled: false }], [], now)).toBe('')
  })

  it('maps states to colours', () => {
    expect(dotClass('ok')).toBe('ok')
    expect(dotClass('never')).toBe('idle')
    expect(dotClass('')).toBe('idle')
    expect(runClass('failed')).toBe('error')
  })
})

describe('validation', () => {
  it('checks repository addresses', () => {
    expect(urlError('ssh', 'ssh://u123@u123.your-storagebox.de:23/./backup/docs')).toBe('')
    expect(urlError('ssh', 'ssh://user@host/srv/borg')).toBe('')
    expect(urlError('ssh', 'user@host:/srv/borg')).toBe('ssh')
    expect(urlError('ssh', 'ssh://host:23/./x')).toBe('ssh')
    expect(urlError('ssh', 'ssh://u@h:99999/./x')).toBe('ssh')
    expect(urlError('ssh', 'ssh://u@h:23/./../x')).toBe('ssh')
    expect(urlError('local', '/mnt/backup/repo')).toBe('')
    expect(urlError('local', 'mnt/backup')).toBe('local')
    expect(urlError('local', '/mnt/../etc')).toBe('local')
    expect(urlError('ssh', '  ')).toBe('empty')
  })

  it('joins per-folder addresses', () => {
    expect(joinRepoUrl('ssh://u@h:23/./borg/', 'docs')).toBe('ssh://u@h:23/./borg/docs')
  })

  it('requires every prune value and keeps at least one archive', () => {
    expect(pruneErrors({ daily: 7, weekly: 4, monthly: 6, yearly: 0 })).toEqual([])
    expect(pruneErrors({ daily: '', weekly: 4, monthly: 6, yearly: 0 })).toEqual(['daily'])
    expect(pruneErrors({ daily: 1.5, weekly: -1, monthly: 6, yearly: 0 })).toEqual(['daily', 'weekly'])
    expect(pruneErrors({ daily: 0, weekly: 0, monthly: 0, yearly: 0 })).toEqual(['all'])
    expect(pruneErrors(emptyPlan().prune)).toEqual(['daily', 'weekly', 'monthly', 'yearly'])
  })

  it('checks times and lines', () => {
    expect(timeValid('03:00')).toBe(true)
    expect(timeValid('24:00')).toBe(false)
    expect(timeValid('3:00')).toBe(false)
    expect(lines(' a \n\n b\n')).toEqual(['a', 'b'])
  })

  it('validates a plan form', () => {
    const f = emptyPlan()
    expect(planErrors(f, true)).toEqual(['name', 'repositoryId', 'paths', 'prune.daily', 'prune.weekly', 'prune.monthly', 'prune.yearly'])
    f.name = 'NAS'
    f.repositoryId = 2
    f.selection.paths = '/volume1/docs\n/volume1/fotos'
    f.prune = { daily: 7, weekly: 4, monthly: 6, yearly: 1 }
    expect(planErrors(f, true)).toEqual([])
    f.mode = 'perFolder'
    f.selection.mode = 'whitelist'
    f.selection.root = 'relative'
    f.schedule.time = 'x'
    expect(planErrors(f, true)).toEqual(['baseUrl', 'sshKeyId', 'passphrase', 'root', 'names', 'time'])
    f.base = { kind: 'local', url: '/mnt/borg', sshKeyId: 0, passphrase: '' }
    f.selection.root = '/volume1'
    f.selection.names = 'docs'
    f.schedule.kind = 'manual'
    expect(planErrors(f, false)).toEqual([])
  })

  it('validates a repository form', () => {
    const f = { name: 'NAS', kind: 'ssh', url: 'ssh://u@h:23/./x', sshKeyId: 1, passphrase: '' }
    expect(repoErrors(f, true)).toEqual(['passphrase'])
    expect(repoErrors(f, false)).toEqual([])
    expect(repoErrors({ ...f, init: true, encryption: 'none' }, true)).toEqual([])
    expect(repoErrors({ name: '', kind: 'local', url: 'x', sshKeyId: 0, passphrase: 'p' }, true)).toEqual(['name', 'url'])
  })
})

describe('plan form round trip', () => {
  it('turns a server plan into a form and back', () => {
    const server = {
      id: 5,
      name: 'Storage Box',
      enabled: true,
      mode: 'perFolder',
      base: { kind: 'ssh', url: 'ssh://u@h:23/./borg', sshKeyId: 3 },
      selection: { mode: 'blacklist', paths: [], root: '/volume1', names: ['tmp', 'cache'], depth: 2 },
      excludes: ['*.tmp', '/volume1/@eaDir'],
      compression: 'lz4',
      archiveTemplate: '{folder}-{now}',
      schedule: { kind: 'weekly', time: '02:15', weekday: 0 },
      prune: { daily: 7, weekly: 4, monthly: 12, yearly: 2 },
    }
    const f = planForm(server)
    expect(f.selection.names).toBe('tmp\ncache')
    expect(f.base.passphrase).toBe('')
    const body = planBody(f)
    expect(body.base).toEqual({ kind: 'ssh', url: 'ssh://u@h:23/./borg', sshKeyId: 3 })
    expect(body.repositoryId).toBeUndefined()
    expect(body.selection).toEqual({ mode: 'blacklist', paths: [], root: '/volume1', names: ['tmp', 'cache'], depth: 2, ferrumnix: false })
    expect(body.excludes).toEqual(['*.tmp', '/volume1/@eaDir'])
    // Ältere Pläne ohne within und check: within 0, Prüfung monatlich.
    expect(body.prune).toEqual({ hourly: 0, daily: 7, weekly: 4, monthly: 12, yearly: 2, within: 0 })
    expect(body.schedule).toEqual({ kind: 'weekly', time: '02:15', weekday: 0, check: 'monthly', catchUp: false, skipPrune: false, skipCompact: false, testRestore: false })
    f.base.passphrase = 'geheim'
    expect(planBody(f).base.passphrase).toBe('geheim')
  })

  it('sends only the repository in single mode', () => {
    const f = emptyPlan()
    f.repositoryId = '4'
    f.selection.paths = '/a'
    const body = planBody(f)
    expect(body.repositoryId).toBe(4)
    expect(body.base).toBeUndefined()
    expect(body.selection.paths).toEqual(['/a'])
  })
})

describe('archive helpers', () => {
  it('drops paths below selected folders', () => {
    expect(minimalSelection(['a/b', 'a', 'c/d', 'c/de', 'a/b/c'])).toEqual(['a', 'c/d', 'c/de'])
  })

  it('names the last path part', () => {
    expect(childName('volume1/docs/x.pdf')).toBe('x.pdf')
    expect(childName('')).toBe('')
  })
})

describe('source paths', () => {
  it('rejects paths the server would not accept', () => {
    const f = emptyPlan()
    f.name = 'x'
    f.repositoryId = 1
    f.prune = { daily: 1, weekly: 0, monthly: 0, yearly: 0 }
    for (const bad of ['/', '/volume1/', '/a//b', '/a/./b', 'rel']) {
      f.selection.paths = bad
      expect(planErrors(f, false), bad).toEqual(['paths'])
    }
    f.selection.paths = '/volume1/docker'
    expect(planErrors(f, false)).toEqual([])
  })
})

describe('backup safety helpers', () => {
  it('allows a plan with only FerrumCloud itself and checks within', async () => {
    const { emptyPlan, planErrors, planBody, pruneErrors } = await import('./backup.js')
    const f = emptyPlan()
    f.name = 'FerrumNix'
    f.repositoryId = 2
    f.prune = { daily: 0, weekly: 0, monthly: 0, yearly: 0, within: '' }
    expect(planErrors(f, true)).toEqual(expect.arrayContaining(['paths', 'prune.all']))
    f.ferrumnix = true
    f.prune.within = 14
    expect(planErrors(f, true)).toEqual([])
    const body = planBody(f)
    expect(body.selection.ferrumnix).toBe(true)
    expect(body.selection.paths).toEqual([])
    expect(body.prune.within).toBe(14)
    expect(pruneErrors({ daily: 1, weekly: 0, monthly: 0, yearly: 0, within: -1 })).toEqual(['within'])
    expect(pruneErrors({ daily: 1, weekly: 0, monthly: 0, yearly: 0, within: 4000 })).toEqual(['within'])
  })

  it('splits repository addresses for the guide', async () => {
    const { sshParts, isStorageBox } = await import('./backup.js')
    expect(sshParts('ssh', 'ssh://u123@u123.your-storagebox.de:23/./borg/docs')).toEqual({
      user: 'u123', host: 'u123.your-storagebox.de', port: 23, path: './borg/docs',
    })
    expect(sshParts('ssh', 'ssh://me@nas/srv/borg').port).toBe(22)
    expect(sshParts('ssh', 'kaputt')).toBeNull()
    expect(sshParts('local', '/mnt/borg').path).toBe('/mnt/borg')
    expect(isStorageBox('u1.your-storagebox.de')).toBe(true)
    expect(isStorageBox('nas.local')).toBe(false)
  })

  it('builds guide commands without the passphrase', async () => {
    const { guideCommands } = await import('./backup.js')
    const c = guideCommands({ name: 'Ferrum Nix', kind: 'ssh', url: "ssh://u@h:23/./it's" }, '/data')
    expect(c.env).toContain("export BORG_REPO='ssh://u@h:23/./it'\\''s'")
    expect(c.env).toContain('BORG_RSH')
    expect(c.env).toContain('read -rs BORG_PASSPHRASE')
    expect(c.keyImport).toContain('Ferrum_Nix-borg-key.txt')
    expect(c.ferrumnix).toContain('cp -a ~/restore/data/. ')
    expect(c.ferrumnix).toContain('rm -f ferrumnix.db-wal ferrumnix.db-shm')
    const l = guideCommands({ name: 'x', kind: 'local', url: '/mnt/borg' }, '/srv/fnx/data/')
    expect(l.env).not.toContain('BORG_RSH')
    expect(l.ferrumnix).toContain('~/restore/srv/fnx/data/.')
  })

  it('counts only backups for the state of a plan', async () => {
    const { latestRun } = await import('./backup.js')
    const runs = [
      { planId: 1, kind: 'backup', status: 'ok', startedAt: 10 },
      { planId: 1, kind: 'check', status: 'failed', startedAt: 20 },
    ]
    expect(latestRun(1, runs).status).toBe('ok')
    expect(latestRun(1, runs, 'check').status).toBe('failed')
  })
})

import { addSourcePath } from './backup.js'

describe('addSourcePath', () => {
  it('appends a path as its own line without duplicates', () => {
    expect(addSourcePath('', '/nas/Fotos')).toBe('/nas/Fotos')
    expect(addSourcePath('/nas/A\n\n', '/nas/B')).toBe('/nas/A\n/nas/B')
    expect(addSourcePath('/nas/A\n/nas/B', '/nas/A')).toBe('/nas/A\n/nas/B')
  })
})

import { repoDefaultsForm, repoDefaultsBody, applyRepoDefaults, mergeExcludes, defaultExcludes, emptyPlan } from './backup.js'

describe('repository defaults for new plans', () => {
  it('starts a new repository with daily 30, the default exclusions and zlib', () => {
    const f = repoDefaultsForm(null)
    expect(f.prune).toEqual({ hourly: '', daily: '30', weekly: '0', monthly: '0', yearly: '0', within: '' })
    expect(f.excludes.split('\n')).toEqual(defaultExcludes)
    expect(f.compression).toBe('zlib')
    expect(repoDefaultsBody(f)).toEqual({ prune: { hourly: 0, daily: 30, weekly: 0, monthly: 0, yearly: 0, within: 0 }, excludes: defaultExcludes, compression: 'zlib' })
  })
  it('copies them into a new plan', () => {
    const f = emptyPlan()
    expect(f.compression).toBe('zlib')
    applyRepoDefaults(f, { defaults: { prune: { daily: 7, within: 3 }, excludes: ['sh:**/x'], compression: 'lz4' } })
    expect(f.prune).toEqual({ hourly: '', daily: '7', weekly: '0', monthly: '0', yearly: '0', within: '3' })
    expect(f.excludes).toBe('sh:**/x')
    expect(f.compression).toBe('lz4')
    // Ohne Vorgabe zum Ausdünnen bleibt das Formular leer.
    const g = emptyPlan()
    applyRepoDefaults(g, { defaults: { prune: {}, excludes: [], compression: 'zlib' } })
    expect(g.prune.daily).toBe('')
  })
  it('adds the default exclusions without duplicates', () => {
    const out = mergeExcludes('sh:**/.cache\n*.iso').split('\n')
    expect(out.filter((l) => l === 'sh:**/.cache')).toHaveLength(1)
    expect(out).toContain('*.iso')
    expect(out).toContain('sh:**/node_modules')
  })
})

describe('plan switches', () => {
  it('sends the switches and skips prune checks without pruning', () => {
    const f = emptyPlan()
    f.name = 'x'
    f.repositoryId = 1
    f.selection.paths = '/nas/a'
    f.schedule.skipPrune = true
    f.schedule.catchUp = true
    const body = planBody(f)
    expect(body.schedule).toMatchObject({ skipPrune: true, catchUp: true, skipCompact: false, testRestore: false })
    expect(planErrors(f, true).filter((k) => k.startsWith('prune'))).toEqual([])
    f.schedule.skipPrune = false
    expect(planErrors(f, true)).toContain('prune.daily')
  })
})

import { backupError } from './backup.js'

describe('backupError', () => {
  it('adds the message from borg', () => {
    const tr = (e) => (e.code === 'borg_failed' ? 'Borg meldet einen Fehler.' : 'x')
    expect(backupError({ code: 'borg_failed', data: { message: 'A repository already exists at ssh://h/./r.' } }, tr)).toBe('Borg meldet einen Fehler. (A repository already exists at ssh://h/./r.)')
    expect(backupError({ code: 'borg_failed' }, tr)).toBe('Borg meldet einen Fehler.')
  })
})

describe('backup plan panel helpers', () => {
  it('formats durations', () => {
    expect(fmtDuration(0)).toBe('0:00')
    expect(fmtDuration(65)).toBe('1:05')
    expect(fmtDuration(3725)).toBe('1:02:05')
    expect(fmtDuration(-3)).toBe('0:00')
    expect(fmtDuration('x')).toBe('0:00')
  })

  it('measures runs, running ones up to now', () => {
    expect(runDuration(null)).toBe(0)
    expect(runDuration({ startedAt: 100, finishedAt: 160 })).toBe(60)
    expect(runDuration({ startedAt: sec - 30, finishedAt: 0 }, now)).toBe(30)
  })

  it('reads plan and run from the query', () => {
    expect(planIdsOfQuery('plan=3&run=17')).toEqual({ plan: 3, run: 17 })
    expect(planIdsOfQuery(new URLSearchParams('run=5'))).toEqual({ plan: 0, run: 5 })
    expect(planIdsOfQuery('plan=-1&run=abc')).toEqual({ plan: 0, run: 0 })
    expect(planIdsOfQuery('')).toEqual({ plan: 0, run: 0 })
  })
})

import { hourlyPruneHint, hourlySteps } from './backup.js'

describe('hourly schedule', () => {
  const t = (k, v) => k + (v ? JSON.stringify(v) : '')
  const valid = () => {
    const f = emptyPlan()
    f.name = 'x'
    f.repositoryId = 1
    f.selection.paths = '/nas/a'
    f.prune.daily = '7'
    f.prune.weekly = '0'
    f.prune.monthly = '0'
    f.prune.yearly = '0'
    return f
  }
  it('describes the schedule', () => {
    expect(scheduleText({ kind: 'hourly', everyHours: 3 }, t, 'de')).toBe('backup.schedule.hourlyAll{"n":3}')
    expect(scheduleText({ kind: 'hourly', everyHours: 3, from: '07:00', to: '22:00' }, t, 'de')).toBe(
      'backup.schedule.hourlyWindow{"n":3,"from":"07:00","to":"22:00"}',
    )
    expect(hourlySteps).toHaveLength(12)
  })
  it('sends every hours and the window only for hourly', () => {
    const f = valid()
    f.schedule.kind = 'hourly'
    f.schedule.everyHours = '3'
    f.schedule.from = '22:00'
    f.schedule.to = '06:00'
    f.prune.hourly = '24'
    expect(planErrors(f, true)).toEqual([])
    const body = planBody(f)
    expect(body.schedule).toMatchObject({ kind: 'hourly', everyHours: 3, from: '22:00', to: '06:00' })
    expect(body.prune).toEqual({ hourly: 24, daily: 7, weekly: 0, monthly: 0, yearly: 0, within: 0 })
    f.schedule.kind = 'daily'
    const daily = planBody(f)
    expect(daily.schedule.everyHours).toBeUndefined()
    expect(daily.schedule.from).toBeUndefined()
  })
  it('reads hourly plans and fills defaults for older ones', () => {
    const f = planForm({ name: 'p', schedule: { kind: 'hourly', everyHours: 2, from: '07:00', to: '22:00' }, prune: { hourly: 12, daily: 7 } })
    expect(f.schedule).toMatchObject({ kind: 'hourly', everyHours: 2, from: '07:00', to: '22:00', time: '03:00' })
    expect(f.prune.hourly).toBe(12)
    const old = planForm({ name: 'p', schedule: { kind: 'daily', time: '04:00' }, prune: { daily: 7 } })
    expect(old.schedule).toMatchObject({ everyHours: 1, from: '', to: '', time: '04:00' })
    expect(old.prune.hourly).toBe('')
  })
  it('validates every hours and the window', () => {
    const f = valid()
    f.schedule.kind = 'hourly'
    f.schedule.time = ''
    expect(planErrors(f, true)).toEqual([])
    f.schedule.everyHours = 13
    f.schedule.from = '07:00'
    expect(planErrors(f, true)).toEqual(['everyHours', 'to'])
    f.schedule.everyHours = 0
    f.schedule.from = '25:00'
    f.schedule.to = '22:00'
    expect(planErrors(f, true)).toEqual(['everyHours', 'from'])
  })
  it('treats keep hourly as optional and counts it', () => {
    expect(pruneErrors({ daily: 0, weekly: 0, monthly: 0, yearly: 0, hourly: 24 })).toEqual([])
    expect(pruneErrors({ daily: 1, weekly: 0, monthly: 0, yearly: 0, hourly: '' })).toEqual([])
    expect(pruneErrors({ daily: 1, weekly: 0, monthly: 0, yearly: 0, hourly: -1 })).toEqual(['hourly'])
    expect(pruneErrors({ daily: 1, weekly: 0, monthly: 0, yearly: 0, hourly: 10001 })).toEqual(['hourly'])
    expect(pruneErrors({ daily: 0, weekly: 0, monthly: 0, yearly: 0, hourly: 0 })).toEqual(['all'])
  })
  it('hints when hourly runs keep only one archive per day', () => {
    const f = valid()
    expect(hourlyPruneHint(f)).toBe(false)
    f.schedule.kind = 'hourly'
    expect(hourlyPruneHint(f)).toBe(true)
    f.prune.hourly = '24'
    expect(hourlyPruneHint(f)).toBe(false)
    f.prune.hourly = ''
    f.schedule.skipPrune = true
    expect(hourlyPruneHint(f)).toBe(false)
  })
  it('allows two days without a backup like daily', () => {
    const plan = { id: 1, enabled: true, lastRun: sec - 3 * 86400, lastOk: sec - 3 * 86400, schedule: { kind: 'hourly', everyHours: 1 } }
    expect(planState(plan, [], now)).toBe('warning')
    expect(planState({ ...plan, lastRun: sec - 3600, lastOk: sec - 3600 }, [], now)).toBe('ok')
  })
  it('carries keep hourly in repository defaults', () => {
    const f = repoDefaultsForm({ defaults: { prune: { hourly: 24, daily: 7 }, excludes: [], compression: 'zlib' } })
    expect(f.prune.hourly).toBe('24')
    expect(repoDefaultsBody(f).prune.hourly).toBe(24)
    const g = emptyPlan()
    applyRepoDefaults(g, { defaults: { prune: { hourly: 48 }, excludes: [], compression: 'zlib' } })
    expect(g.prune).toMatchObject({ hourly: '48', daily: '0' })
  })
})

describe('stepRows', () => {
  it('computes step durations and marks the running one', () => {
    const run = { startedAt: 100, finishedAt: 0, steps: [{ step: 'create', repository: 'a', start: 100000, end: 160500 }, { step: 'prune', repository: 'a', start: 160500, end: 0 }] }
    const rows = stepRows(run, 170500)
    expect(rows.map((r) => [r.step, r.seconds, r.running, r.withRepo])).toEqual([
      ['create', 60.5, false, false],
      ['prune', 10, true, false],
    ])
  })
  it('ends open steps at the end of a finished run and flags several repositories', () => {
    const run = { startedAt: 100, finishedAt: 130, steps: [{ step: 'create', repository: 'a', start: 100000, end: 110000 }, { step: 'create', repository: 'b', start: 110000, end: 0 }] }
    const rows = stepRows(run, 999999)
    expect(rows[1]).toMatchObject({ seconds: 20, running: false, withRepo: true })
    expect(stepRows({})).toEqual([])
  })
  it('formats short steps', () => {
    expect(stepDuration(0.4)).toBe('< 0:01')
    expect(stepDuration(75)).toBe('1:15')
  })
})

describe('archiveMemo', () => {
  it('remembers per repository and forgets only that repository', () => {
    archiveMemo.clear()
    remember(memoKey(1), { archives: [] })
    remember(memoKey(1, 'a', 'x'), { entries: [] })
    remember(memoKey(12), { archives: [] })
    forgetRepo(1)
    expect(archiveMemo.has(memoKey(1))).toBe(false)
    expect(archiveMemo.has(memoKey(1, 'a', 'x'))).toBe(false)
    expect(archiveMemo.has(memoKey(12))).toBe(true)
  })

  it('keeps at most 200 entries, oldest out first', () => {
    archiveMemo.clear()
    for (let i = 0; i < 205; i++) remember(memoKey(3, 'a', String(i)), { entries: [] })
    expect(archiveMemo.size).toBe(200)
    expect(archiveMemo.has(memoKey(3, 'a', '0'))).toBe(false)
    expect(archiveMemo.has(memoKey(3, 'a', '204'))).toBe(true)
  })
})
