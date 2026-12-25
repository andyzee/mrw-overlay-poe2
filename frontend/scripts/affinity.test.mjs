import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { wordMatcher } from '../src/lib/wordMatch.ts'
import { affinityHits, mayHaveAffinity, placeTip } from '../src/lib/affinity.ts'

const { affinities } = JSON.parse(readFileSync(new URL('../../internal/affinity/data/affinities.json', import.meta.url), 'utf8'))
const found = (query) => Object.fromEntries(affinityHits(wordMatcher(query), affinities).map((hit) => [hit.affinity.name, hit.lines]))

test('an affinity is found by what it does, with the bonus that says so', () => {
  const stun = found('stun threshold')
  assert.deepEqual(stun['Moderate Resilience Affinity'], [2])
  assert.deepEqual(stun['Greater Resilience Affinity'], [3])
  assert.equal(stun['Lesser Resilience Affinity'], undefined)
  assert.deepEqual(found('THRESHOLD stun'), stun)
})

test('the words have to meet in one bonus', () => {
  // Moderate Resilience has "Stun Threshold" and "Low Life" in two bonuses.
  assert.equal(found('stun threshold low life')['Moderate Resilience Affinity'], undefined)
})

test('part name, part bonus; and a tag alone', () => {
  assert.deepEqual(found('greater stun threshold')['Greater Resilience Affinity'], [3])
  assert.equal(found('greater stun threshold')['Moderate Resilience Affinity'], undefined)
  assert.deepEqual(found('resistance')['Lesser Defiance Affinity'], [0, 2])
  // Nothing in it says "curse aura"; its tag and name say "aura influence".
  assert.deepEqual(found('influence aura')['Lesser Influence Affinity'], [])
})

test('a query about the name is the stat list\'s business', () => {
  assert.deepEqual(found('resilience affinity'), {})
  assert.deepEqual(found('grants greater'), {})
})

test('only a Diamond is offered affinities', () => {
  assert.ok(mayHaveAffinity('', '') && mayHaveAffinity('Diamond', '') && mayHaveAffinity(undefined, 'jewel'))
  assert.ok(!mayHaveAffinity('Gold Amulet', '') && !mayHaveAffinity('', 'accessory.amulet') && !mayHaveAffinity('Ruby', 'jewel'))
})

test('the tip stands beside the line and stays in the window', () => {
  const line = (left, top, right, bottom) => ({ left, top, right, bottom })
  assert.deepEqual(placeTip(line(100, 100, 300, 120), 300, 100, 1000, 800), { x: 306, y: 60 })
  assert.deepEqual(placeTip(line(600, 10, 990, 30), 300, 100, 1000, 800), { x: 294, y: 6 }) // no room right, close to the top
  assert.deepEqual(placeTip(line(20, 100, 400, 120), 300, 100, 420, 800), { x: 60, y: 126 }) // narrow: under it
  assert.deepEqual(placeTip(line(20, 700, 400, 720), 300, 100, 420, 800), { x: 60, y: 594 }) // no room under: over it
  const tight = placeTip(line(20, 60, 400, 80), 300, 160, 420, 200)
  assert.ok(tight.y >= 6 && tight.y + 160 <= 194)
})
