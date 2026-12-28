// Moving through the price window with a controller. What can be stopped at
// is read off the page as it stands, so whatever the window shows can be
// reached: the item's modifiers and properties, the search's choices, the
// listings.

// controllerChoices are the pairs of buttons a price check can be asked for
// with, as the settings keep them (overlay.Controllers), and padNames what is
// printed on the buttons.
export const controllerChoices = ['l3+r3', 'back+l3', 'back+r3', 'off']
export const padNames: Record<string, string> = { l3: 'L3', r3: 'R3', back: 'View' }

export type PadPress = { button: string; repeat: number }

// Place is where a stop is on the page; number tells that left and right
// change its figure (a modifier's lowest roll) instead of moving on; aside,
// that up and down do not come to it from elsewhere: travelling to a seller
// is not to be a press away by accident.
export type Place = { top: number; left: number; width: number; height: number; number: boolean; aside?: boolean }

export type Direction = 'up' | 'down' | 'left' | 'right'

// lines groups the stops into what up and down go through, by their place in
// the list: one with a figure is a line of its own, those without that stand
// side by side are one line, which left and right go along.
export function lines(places: Place[]): number[][] {
  const order = places.map((_, i) => i).sort((a, b) => middle(places[a]) - middle(places[b]))
  const rows: number[][] = []
  for (const i of order) {
    const row = rows[rows.length - 1]
    const first = row && places[row[0]]
    if (first && Math.abs(middle(places[i]) - middle(first)) < Math.min(first.height, places[i].height) / 2) row.push(i)
    else rows.push([i])
  }
  return rows.flatMap((row) => {
    row.sort((a, b) => places[a].left - places[b].left)
    const out: number[][] = []
    let together: number[] | null = null
    for (const i of row) {
      if (places[i].number) {
        out.push([i])
        together = null
      } else if (together) together.push(i)
      else out.push((together = [i]))
    }
    return out
  })
}

const middle = (p: Place) => p.top + p.height / 2
const centre = (p: Place) => p.left + p.width / 2

// move is the stop reached from stop `from`, itself at an end.
export function move(places: Place[], from: number, to: Direction): number {
  const all = lines(places)
  const at = all.findIndex((line) => line.includes(from))
  if (at < 0) return all[0]?.[0] ?? -1
  if (to === 'left' || to === 'right') {
    const line = all[at]
    return line[line.indexOf(from) + (to === 'right' ? 1 : -1)] ?? from
  }
  const next = all[at + (to === 'down' ? 1 : -1)]
  if (!next) return from
  const x = centre(places[from])
  const open = places[from].aside ? next : next.filter((i) => !places[i].aside)
  return (open.length ? open : next).reduce((best, i) => (Math.abs(centre(places[i]) - x) < Math.abs(centre(places[best]) - x) ? i : best))
}

// stepped is a figure one step further: by its last decimal place, and by
// more the longer the button is held.
export function stepped(value: string, up: boolean, repeat: number): string {
  const places = value.split('.')[1]?.length ?? 0
  const size = 10 ** -places * (repeat > 30 ? 10 : repeat > 12 ? 5 : 1)
  const next = (Number(value) || 0) + (up ? size : -size)
  return String(Number(next.toFixed(places)))
}

export type Stop = Place & { el: HTMLElement; row: HTMLElement; min: HTMLInputElement | null }

// The buttons that sort the listings are left out: they are on every one.
const reached = 'button:not(:disabled):not(.sortable):not(.prop-sort):not(.mod-sort), select:not(:disabled), input[type=checkbox]:not(:disabled), input[type=radio]:not(:disabled)'

// stopsIn are the stops shown in root.
export function stopsIn(root: HTMLElement): Stop[] {
  return [...root.querySelectorAll<HTMLElement>(reached)].flatMap((el) => {
    // A tick's row is what is lit and measured: the box itself is not drawn.
    const row = el.closest<HTMLElement>('.mod-row, .meta-filter') ?? el.closest<HTMLElement>('label') ?? el
    const box = row.getBoundingClientRect()
    if (!box.width || !box.height) return []
    const min = el.matches('input[type=checkbox]') ? row.querySelector<HTMLInputElement>('input[type=number]:not(:disabled)') : null
    return [{ el, row, min, number: !!min, aside: el.matches('.hideout'), top: box.top, left: box.left, width: box.width, height: box.height }]
  })
}

// change gives a field its new value as typing or choosing it would.
function change(el: HTMLInputElement | HTMLSelectElement, value: string, event: 'input' | 'change') {
  el.value = value
  el.dispatchEvent(new Event(event, { bubbles: true }))
}

// use does what the A button means on a stop: ticks it, presses it, or goes
// to a list's next choice.
export function use(stop: Stop) {
  if (stop.el instanceof HTMLSelectElement) {
    const list = [...stop.el.options].filter((o) => !o.disabled)
    const next = list[(list.findIndex((o) => o.selected) + 1) % list.length]
    if (next) change(stop.el, next.value, 'change')
  } else stop.el.click()
}

// step changes a stop's figure.
export function step(stop: Stop, up: boolean, repeat: number) {
  if (stop.min) change(stop.min, stepped(stop.min.value, up, repeat), 'input')
}
