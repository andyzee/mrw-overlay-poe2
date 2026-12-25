// An Affinity modifier of Pale Sovereign's Demand: its trade stat, the
// modifier tag it counts equipped items by, and its bonuses in the game's order.
export type Affinity = { stat: string; name: string; tag: string; bonuses: string[] | null }

// lines are the bonuses the query is about, by index.
export type AffinityHit = { affinity: Affinity; lines: number[] }

// affinityHits finds affinities by what they do: "stun threshold", "minion
// damage", or a tag. Each word has to be in one bonus, not spread over several.
// A query that is about the name alone is left to the plain stat list. The
// matcher (wordMatch.ts) is handed in.
export function affinityHits(matches: (text: string) => boolean, affinities: Affinity[]): AffinityHit[] {
  const hits: AffinityHit[] = []
  for (const affinity of affinities) {
    if (matches(`Grants ${affinity.name}`)) continue
    const bonuses = affinity.bonuses ?? []
    const where = (test: (line: string) => boolean) => bonuses.flatMap((line, i) => (test(line) ? [i] : []))
    const about = `${affinity.name} ${affinity.tag}`
    let lines = where(matches)
    if (!lines.length && !matches(about)) {
      // "greater stun threshold": part name, part bonus.
      lines = where((line) => matches(`${about} ${line}`))
      if (!lines.length) continue
    }
    hits.push({ affinity, lines })
  }
  return hits
}

// Only a Diamond carries them: another base, or another kind of item, is not
// offered affinities for the words they happen to share.
export function mayHaveAffinity(baseType: string | undefined, category: string | undefined): boolean {
  return (!baseType || baseType === 'Diamond') && (!category || category.startsWith('jewel'))
}

type Box = { left: number; top: number; right: number; bottom: number }

// placeTip puts a tip of w × h beside the line it explains: right of it, else
// left, else under or over it where the window is too narrow (Alt+E). It stays
// inside the window.
export function placeTip(line: Box, w: number, h: number, viewW: number, viewH: number, gap = 6): { x: number; y: number } {
  const clamp = (v: number, max: number) => Math.max(gap, Math.min(v, max - gap))
  const beside = clamp((line.top + line.bottom - h) / 2, viewH - h)
  if (line.right + gap + w + gap <= viewW) return { x: line.right + gap, y: beside }
  if (line.left - gap - w >= gap) return { x: line.left - gap - w, y: beside }
  const x = clamp((line.left + line.right - w) / 2, viewW - w)
  if (line.bottom + gap + h + gap <= viewH) return { x, y: line.bottom + gap }
  if (line.top - gap - h >= gap) return { x, y: line.top - gap - h }
  return { x, y: clamp(line.bottom + gap, viewH - h) }
}
