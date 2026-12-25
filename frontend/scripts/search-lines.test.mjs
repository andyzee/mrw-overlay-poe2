import test from 'node:test'
import assert from 'node:assert/strict'
import { pickVersion, searchesFractured, searchLines, withPlain } from '../src/lib/searchLines.ts'

const line = (type, stat, name, min, extra = {}) => ({
  selected: true, min,
  mod: { key: `${type}.${stat}`, type, statId: `${type}.${stat}`, name, affix: 'prefix', text: '', values: [min], ...extra },
})
const asked = (choices) => searchLines(choices).map(({ ids, min, max }) => [ids.join('+'), min, max])
const tick = (choices, i, on = true) => {
  choices[i].selected = on
  return pickVersion(choices, choices[i])
}

test('a fractured line gets an unticked row of its normal version under it', () => {
  const wand = withPlain([line('fractured', 'stat_1', 'Storming', 4), line('explicit', 'stat_2', 'Runic', 53), line('desecrated', 'stat_3', '', 7), line('fractured', 'x', '', 1, { statId: '' })])
  assert.deepEqual(wand.map((c) => [c.mod.statId, c.selected]), [
    ['fractured.stat_1', true], ['explicit.stat_1', false], ['explicit.stat_2', true], ['desecrated.stat_3', true], ['', true]])
  assert.equal(new Set(wand.map((c) => c.mod.key)).size, wand.length)
  assert.deepEqual(asked(wand)[0], ['fractured.stat_1', 4, undefined])
  assert.equal(searchesFractured(wand), true)
})

test('ticking one version lets go of the other', () => {
  const wand = withPlain([line('fractured', 'stat_1', 'Storming', 4), line('explicit', 'stat_2', 'Runic', 53)])
  assert.equal(tick(wand, 1), true)
  assert.deepEqual(asked(wand), [['explicit.stat_1', 4, undefined], ['explicit.stat_2', 53, undefined]])
  assert.equal(searchesFractured(wand), false)
  assert.equal(tick(wand, 0), true)
  assert.deepEqual(asked(wand)[0], ['fractured.stat_1', 4, undefined])
  assert.equal(searchesFractured(wand), true)
  // Clearing a row, or ticking another modifier, changes no version.
  assert.equal(tick(wand, 0, false), false)
  assert.equal(tick(wand, 0), false)
  assert.equal(tick(wand, 2), false)
  assert.deepEqual(asked(wand).map(([id]) => id), ['fractured.stat_1', 'explicit.stat_2'])
})

test('the lines of one modifier change together, others stay', () => {
  const hybrid = withPlain([line('fractured', 'stat_1', 'Hale', 40), line('fractured', 'stat_2', 'Hale', 20), line('fractured', 'stat_3', 'Other', 5)])
  tick(hybrid, 1)
  assert.deepEqual(asked(hybrid).map(([id]) => id), ['explicit.stat_1', 'explicit.stat_2', 'fractured.stat_3'])
  assert.equal(searchesFractured(hybrid), true)
  // A line that is not searched stays out of the search.
  const half = withPlain([line('fractured', 'stat_1', 'Hale', 40), line('fractured', 'stat_2', 'Hale', 20)])
  half[2].selected = false
  tick(half, 1)
  assert.deepEqual(asked(half).map(([id]) => id), ['explicit.stat_1'])
  assert.equal(searchesFractured(half), false)
})

test('stats of the same wording follow the line', () => {
  const armour = withPlain([line('fractured', 'stat_1', 'Thick', 30, { altStatIds: ['fractured.stat_9'] })])
  tick(armour, 1)
  assert.deepEqual(asked(armour), [['explicit.stat_1+explicit.stat_9', 30, undefined]])
})

test('a normal line of the same stat takes the plain row in: the site adds them up', () => {
  const ring = withPlain([line('explicit', 'stat_1', 'Pirate', 18), line('fractured', 'stat_1', 'of Plunder', 16.2, { affix: 'suffix' })])
  assert.equal(asked(ring).length, 2)
  tick(ring, 2)
  assert.deepEqual(asked(ring), [['explicit.stat_1', 34.2, undefined]])
  ring[0].max = 20
  assert.deepEqual(asked(ring), [['explicit.stat_1', 34.2, undefined]])
  ring[2].max = 18
  assert.deepEqual(asked(ring), [['explicit.stat_1', 34.2, 38]])
  // The rows themselves keep their own numbers.
  assert.deepEqual(ring.map((c) => c.min), [18, 16.2, 16.2])
  ring[0].selected = false
  assert.deepEqual(asked(ring), [['explicit.stat_1', 16.2, 18]])
})
