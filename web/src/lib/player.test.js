import { describe, it, expect } from 'vitest'
import { player, loadState, stateBody, enqueue, moveQueue, toggleEnabled, removeAt, clearQueue, openFull, closeFull, goMini, goBar, setSaver } from './player.svelte.js'

describe('player state', () => {
  it('loads a remembered state without playing', async () => {
    clearQueue()
    await loadState(async () => ({
      queue: [
        { area: 1, path: 'A/1.mp3' },
        { area: 1, path: 'A/2.mp3', enabled: false },
      ],
      index: 1,
      position: 42.5,
      shuffle: false,
      repeat: 'all',
      replayGain: 'album',
      volume: 0.5,
    }))
    expect(player.queue.length).toBe(2)
    expect(player.queue[1].enabled).toBe(false)
    expect(player.index).toBe(1)
    expect(player.position).toBe(42.5)
    expect(player.playing).toBe(false)
    expect(player.started).toBe(false)
    expect(stateBody()).toMatchObject({ index: 1, repeat: 'all', replayGain: 'album', volume: 0.5 })
  })

  it('edits the queue and keeps the current entry', () => {
    const saved = []
    setSaver((b) => saved.push(b))
    clearQueue()
    enqueue([
      { area: 1, path: 'a.mp3' },
      { area: 1, path: 'b.mp3' },
      { area: 1, path: 'c.mp3' },
    ])
    expect(player.index).toBe(0)
    moveQueue(0, 2)
    expect(player.queue.map((q) => q.path)).toEqual(['b.mp3', 'c.mp3', 'a.mp3'])
    expect(player.index).toBe(2)
    toggleEnabled(0)
    expect(player.queue[0].enabled).toBe(false)
    removeAt(1)
    expect(player.queue.map((q) => q.path)).toEqual(['b.mp3', 'a.mp3'])
    expect(player.index).toBe(1)
    expect(saved.length).toBeGreaterThan(0)
    setSaver(null)
  })

  it('opens and closes the full view back into the previous mode', () => {
    goBar()
    openFull()
    expect(player.view).toBe('full')
    closeFull()
    expect(player.view).toBe('bar')
    goMini()
    openFull()
    closeFull()
    expect(player.view).toBe('mini')
    goBar()
  })
})
