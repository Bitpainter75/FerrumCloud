import { describe, it, expect } from 'vitest'
import { withVersions, serverProjects, webProjects, toolProjects } from './about.js'

describe('about', () => {
  it('fills versions from the server and package.json', () => {
    const r = withVersions({
      go: 'go1.27.4',
      modules: [{ path: 'modernc.org/sqlite', version: 'v1.63.0' }],
      tools: [{ name: 'ocrmypdf', found: true }],
    })
    expect(r.server.find((p) => p.id === 'go').version).toBe('1.27.4')
    expect(r.server.find((p) => p.id === 'modernc-sqlite').version).toBe('v1.63.0')
    expect(r.web.find((p) => p.id === 'svelte').version).toMatch(/^\d+\./)
    expect(r.tools.find((p) => p.id === 'ocrmypdf').found).toBe(true)
    expect(r.tools.find((p) => p.id === 'poppler').found).toBe(false)
  })

  it('has a license and a link for every project', () => {
    const r = withVersions({})
    for (const p of [...r.server, ...r.web, ...r.tools, ...r.services]) {
      expect(p.licenseName).toBeTruthy()
      expect(p.licenseUrl).toMatch(/^https:\/\//)
      expect(p.url).toMatch(/^https:\/\//)
    }
    expect(r.services.find((p) => p.id === 'open-meteo').licenseName).toMatch(/CC BY 4\.0/)
    expect(serverProjects.length + webProjects.length + toolProjects.length).toBeGreaterThan(10)
  })
})
