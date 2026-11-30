// rangeFill: Füllstand eines Schiebereglers von 0 bis 1 (für die CSS-Variable --pct-n, die die
// Schiene bis zum Knopf einfärbt; siehe input[type='range'] in theme.css). Werte außerhalb werden
// begrenzt, ungültige ergeben 0.
export function rangeFill(value, min = 0, max = 100) {
  const v = Number(value)
  const lo = Number(min)
  const hi = Number(max)
  if (!Number.isFinite(v) || !Number.isFinite(lo) || !Number.isFinite(hi) || hi <= lo) return 0
  return Math.min(1, Math.max(0, (v - lo) / (hi - lo)))
}
