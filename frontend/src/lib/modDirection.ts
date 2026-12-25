// The words of a line that lowers something. The game has some of their own for
// a stat's negative side ("Require 2 fewer enemies to be Surrounded", "Minions
// Revive 40% slower"), where the trade site lists only the positive one.
const lowering = /\b(?:reduced|less|fewer|slower|shorter|lose|removes)\b|higher than actual value/i
const raising = /\b(?:increased|more|additional|faster|longer|gain|recover|grants)\b/i

// isNegativeSide tells whether a line shows its stat's value with the sign
// turned against the site's wording of that stat.
export function isNegativeSide(text: string, siteText: string): boolean {
  if (!siteText) return false
  if (lowering.test(text)) return !lowering.test(siteText)
  return raising.test(text) && lowering.test(siteText) && !raising.test(siteText)
}

// What a "reduced" or "less" line lowers is either a burden on the player
// (requirements, costs, damage taken, an ailment's time on you), and then
// more of the reduction is better, or something the player wants (flask
// recovery, movement speed), and then the line is a drawback and less of it
// is better. The same holds the other way round for "increased" and "more".
const burden = new RegExp([
  'Requirements?\\b', 'Charges per use', 'Charges used',
  // "Mana Cost of Skills", not "Cost Efficiency" or "Spells that cost Life".
  'Cost(?! Efficiency)', 'costs? .*Tribute', 'Reservation(?! Efficiency)',
  'Damage [Tt]aken', '\\bTake\\b.*\\bDamage\\b', 'against you', 'Penalty', 'Slowing Potency',
  // An ailment's or curse's hold on the player; "effect of Arcane Surge on
  // you" is a buff's and no burden.
  '(?:[Dd]uration|Magnitude|[Ee]ffect) of (?:Bleeding|Poison|Ignite|Chill|Freeze|Shock|Curses?|[\\w -]*Ailments?)[\\w ,]* on [Yy]ou',
  '(?:Bleeding|Poison|Ignite|Chill|Freeze|Shock) Duration on [Yy]ou',
  'Detonation Time', 'Reload Time', '\\bdelay\\b',
  'enemies to be Surrounded', 'Delirium Fog .*dissipates',
].join('|'))

// moreIsBetter tells whether a larger number on the line as the game writes
// it ("54% less Life Flask Recovery") is better for the player. Lines that
// neither raise nor lower anything count as better with more.
export function moreIsBetter(text: string): boolean {
  const lowers = lowering.test(text)
  const raises = raising.test(text)
  if (!lowers && !raises) return true
  return lowers === burden.test(text)
}

// searchRange is what a line's own value asks for, or 10% less when loosened.
// "29% reduced" of a burden (a cost, a requirement) is searched as "at most
// -29% increased": the value is the maximum, and loosening raises it toward
// zero. A drawback ("54% less Life Flask Recovery", -54 of the site's "more")
// is a minimum like any other roll: -54 or better.
export function searchRange(mod: { text: string; negated?: boolean }, value: number, loosen: boolean): { min?: number; max?: number } {
  if (mod.negated && moreIsBetter(mod.text)) return { max: loosen ? value * 0.9 : value }
  return { min: loosen ? (value >= 0 ? value * 0.9 : value * 1.1) : value }
}
