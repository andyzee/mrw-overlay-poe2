// The trade site keeps one stat per kind of modifier under the same wording:
// "# to Spirit" is a rolled modifier, and a stat of its own when fractured,
// desecrated, crafted, an enchant, an implicit or an augment. A search for one
// never finds the other, so wherever a stat is named its kind is too. A rolled
// modifier goes without: it is what a bare name means.
const kinds: Record<string, string> = {
  implicit: 'implicit', fractured: 'fractured', desecrated: 'desecrated', crafted: 'crafted', enchant: 'enchant',
  // The site's own word for what runes, soul cores and the like add.
  rune: 'augment',
}

export function statKind(statId: string | undefined): string {
  const dot = statId?.indexOf('.') ?? -1
  return dot > 0 ? kinds[statId!.slice(0, dot)] ?? '' : ''
}

export function withKind(name: string, statId: string | undefined): string {
  const kind = statKind(statId)
  return name && kind ? `${name} (${kind})` : name
}
