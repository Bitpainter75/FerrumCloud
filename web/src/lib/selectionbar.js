// Welche Beschriftungen der Aktionsleiste bleiben: labelCutoff sucht die höchste Wichtigkeit
// (Zahl), bis zu der alle Beschriftungen passen. tryLimit(n) blendet alle Beschriftungen mit
// höherer Zahl aus und meldet, ob die Leiste dann passt. Passt nichts, bleibt 0 (alle aus).
export function labelCutoff(prios, tryLimit) {
  const levels = [...new Set(prios)].sort((a, b) => b - a)
  for (const limit of levels) {
    if (tryLimit(limit)) return limit
  }
  return 0
}
