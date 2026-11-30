import { describe, it, expect } from 'vitest'
import { labelCutoff } from './selectionbar.js'

describe('labelCutoff', () => {
  it('drops the least important labels first', () => {
    // Passt, sobald höchstens Wichtigkeit 3 beschriftet ist.
    expect(labelCutoff([1, 2, 3, 5, 6], (limit) => limit <= 3)).toBe(3)
    expect(labelCutoff([1, 2], () => true)).toBe(2)
    expect(labelCutoff([1, 2], () => false)).toBe(0)
  })
})
