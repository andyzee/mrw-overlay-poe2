import type { ModChoice } from './overlayQuery'

export function round(value: number): number {
  return Math.round(value * 100) / 100
}

export function finite(value: number | undefined): number | undefined {
  return typeof value === 'number' && Number.isFinite(value) ? value : undefined
}

// withPlain puts a second, unticked row under every fractured line: the same
// modifier not fractured. The trade site keeps the two apart, a search for one
// never finds the other. Every fractured stat it has comes with an explicit
// one of the same number.
export function withPlain(choices: ModChoice[]): ModChoice[] {
  const plainId = (id: string) => id.replace(/^fractured\./, 'explicit.')
  return choices.flatMap((choice) => {
    const { mod } = choice
    if (mod.type !== 'fractured' || !mod.statId?.startsWith('fractured.')) return [choice]
    const plain = { ...mod, key: `${mod.key}-plain`, type: 'explicit', statId: plainId(mod.statId), altStatIds: mod.altStatIds?.map(plainId), selected: false }
    return [choice, { ...choice, mod: plain, selected: false, plain: true, picked: false }]
  })
}

// pickVersion follows a tick on a fractured line or on its plain row: an item
// has the modifier one way, so the other row lets go. The other lines of the
// same modifier go along, it is fractured as a whole. It tells whether the
// search changed from one version to the other.
export function pickVersion(choices: ModChoice[], ticked: ModChoice): boolean {
  if (!ticked.selected) return false
  let changed = false
  choices.forEach((plain, i) => {
    if (!plain.plain) return
    const own = choices[i - 1]
    if (ticked !== own && ticked !== plain && !(sameModifier(ticked, own) && (ticked.plain || ticked.mod.type === 'fractured'))) return
    const pick = !!ticked.plain
    changed ||= !!plain.picked !== pick
    plain.picked = pick
    const either = own.selected || plain.selected
    own.selected = either && !pick
    plain.selected = either && pick
  })
  return changed
}

const sameModifier = (a: ModChoice, b: ModChoice) => a.mod.name === b.mod.name && a.mod.affix === b.mod.affix

// searchesFractured: the item has a fractured line the player did not leave
// for its plain row.
export function searchesFractured(choices: ModChoice[]): boolean {
  return choices.some((choice) => choice.plain && !choice.picked)
}

export type SearchLine = { ids: string[]; weightStats?: string[] | null; min?: number; max?: number }

// searchLines are the ticked lines with the trade stats they are searched by.
// The site adds two modifiers of one stat and kind into one value, so a
// fractured line searched by its plain row joins the item's own normal line:
// 18% and 18% fractured Rarity are 36% on an item that has neither fractured.
export function searchLines(choices: ModChoice[]): SearchLine[] {
  const lines: SearchLine[] = []
  const plain: SearchLine[] = []
  for (const choice of choices) {
    if (!choice.selected || !choice.mod.statId) continue
    const line: SearchLine = {
      ids: [choice.mod.statId, ...(choice.mod.altStatIds ?? [])],
      weightStats: choice.mod.weightStats, min: finite(choice.min), max: finite(choice.max),
    }
    lines.push(line)
    if (choice.plain) plain.push(line)
  }
  for (const line of plain) {
    const own = lines.find((other) => other !== line && !other.weightStats?.length && other.ids[0] === line.ids[0])
    if (!own) continue
    if (own.min !== undefined || line.min !== undefined) own.min = round((own.min ?? 0) + (line.min ?? 0))
    own.max = own.max !== undefined && line.max !== undefined ? round(own.max + line.max) : undefined
    lines.splice(lines.indexOf(line), 1)
  }
  return lines
}
