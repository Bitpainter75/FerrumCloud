// FerrumCloud: Wischen blättert, sobald der Finger insgesamt deutlich in eine Richtung gezogen
// wurde (mindestens 30 px bzw. 6 Prozent der Seite und mehr quer als längs). Sonst zählte nur
// die Geschwindigkeit der letzten Bewegung; hielt der Finger vor dem Loslassen kurz an, sprang
// die Seite zurück, solange nicht mehr als die halbe Seite gezogen war.
export const swipeVelocity = (state, vertical, size) => {
    const vx = state?.vx || 0, vy = state?.vy || 0
    if (!state || state.sx == null || state.x == null) return { vx, vy }
    const dx = state.sx - state.x, dy = state.sy - state.y
    const along = vertical ? dy : dx, across = vertical ? dx : dy
    const min = Math.max(30, (size || 0) * 0.06)
    if (Math.abs(along) < min || Math.abs(along) <= Math.abs(across)) return { vx, vy }
    const v = Math.sign(along) * 0.5
    return vertical ? { vx, vy: v } : { vx: v, vy }
}
