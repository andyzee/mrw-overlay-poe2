import { AppService } from '../../bindings/poe2filter/internal/app'
import type { Affinity } from './affinity'

// The window's one affinity tip (AffinityTip.svelte) and the table behind it.
let table = $state<Affinity[]>([])
const byStat = $derived(new Map(table.map((affinity) => [affinity.stat, affinity])))
export const tip = $state<{ affinity: Affinity | null; line: DOMRect | null }>({ affinity: null, line: null })
let owner: HTMLElement | null = null

export function loadAffinities() {
  AppService.Affinities().then((list) => (table = list ?? [])).catch(() => {})
}

export function allAffinities(): Affinity[] { return table }
export function affinityOf(statId: string | undefined): Affinity | undefined { return statId ? byStat.get(statId) : undefined }

export function hideAffinity() {
  owner = null
  tip.affinity = null
}

// use:affinityTip={{ stat }} explains the line while the pointer is on it. The
// tip stands beside the line, or beside `beside`, the row the line is part of.
export function affinityTip(node: HTMLElement, options: { stat?: string; beside?: string }) {
  let current = options
  const enter = () => {
    const affinity = affinityOf(current.stat)
    if (!affinity) return
    owner = node
    tip.affinity = affinity
    tip.line = ((current.beside && node.closest(current.beside)) || node).getBoundingClientRect()
  }
  const leave = () => { if (owner === node) hideAffinity() }
  node.addEventListener('pointerenter', enter)
  node.addEventListener('pointerleave', leave)
  return {
    update(next: { stat?: string; beside?: string }) {
      if (next.stat !== current.stat) leave()
      current = next
    },
    destroy() {
      leave()
      node.removeEventListener('pointerenter', enter)
      node.removeEventListener('pointerleave', leave)
    },
  }
}
