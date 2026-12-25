import test from 'node:test'
import assert from 'node:assert/strict'
import { isNegativeSide, moreIsBetter, searchRange } from '../src/lib/modDirection.ts'

test('a reduction of something the player wants is a drawback', () => {
  for (const line of [
    '54(70-60)% less Life Flask Recovery',
    '10% reduced Movement Speed',
    '20% reduced maximum Life',
    '15% reduced Rarity of Items found',
    '30% reduced Mana Cost Efficiency',
    '25% less Spell Damage with Spells that cost Life',
    '12% reduced effect of Arcane Surge on you',
    '20% reduced Reservation Efficiency of Herald Skills',
  ]) assert.equal(moreIsBetter(line), false, line)
})

test('a reduction of a burden helps', () => {
  for (const line of [
    '20(15-25)% reduced Attribute Requirements',
    'Deferring Favours at Ritual Altars in Map costs 29(30-20)% reduced Tribute',
    '18% reduced Charges per use',
    '12% reduced Mana Cost of Skills',
    '10% reduced Damage taken',
    'Take 8% less Damage from Hits',
    '30% reduced Slowing Potency of Debuffs on You',
    '40% reduced Duration of Curses on you',
    '25% reduced Poison Duration on you',
    '35% reduced duration of Ailments on you',
    'Hits have 20% reduced Critical Hit Chance against you',
    '15% reduced Movement Speed Penalty from using Skills while moving',
  ]) assert.equal(moreIsBetter(line), true, line)
})

test('the negative sides with words of their own', () => {
  for (const line of ['Require 2(4-2) fewer enemies to be Surrounded', 'Delirium Fog in Area dissipates 25% slower']) assert.equal(moreIsBetter(line), true, line)
  for (const line of ['Minions Revive 41(50-30)% slower', '30% slower start of Energy Shield Recharge', 'Leech Life 22% slower',
    'Lose 10 Life per enemy killed', 'Lose 2% of maximum Life on Kill']) assert.equal(moreIsBetter(line), false, line)
})

test('a line is read against the site\'s wording of its stat', () => {
  assert.equal(isNegativeSide('Require 2 fewer enemies to be Surrounded', 'Require # additional enemies to be Surrounded'), true)
  assert.equal(isNegativeSide('29% reduced Tribute', '#% increased Tribute'), true)
  assert.equal(isNegativeSide('Lose 5 Life per enemy killed', 'Gain # Life per enemy killed'), true)
  assert.equal(isNegativeSide('10% faster Curse Activation', '#% slower Curse Activation'), true)
  assert.equal(isNegativeSide('20% reduced Presence Area of Effect', '#% reduced Presence Area of Effect'), false)
  assert.equal(isNegativeSide('40% increased Spell Damage', '#% increased Spell Damage'), false)
  assert.equal(isNegativeSide('+37% to Cold Resistance', '#% to Cold Resistance'), false)
  assert.equal(isNegativeSide('Lose 5 Life per enemy killed', ''), false)
})

test('a turned value is the maximum where more of it helps', () => {
  const fewer = { text: 'Require 2(4-2) fewer enemies to be Surrounded', negated: true }
  assert.deepEqual(searchRange(fewer, -2, false), { max: -2 })
  assert.deepEqual(searchRange(fewer, -4, true), { max: -3.6 })
  const slower = { text: 'Minions Revive 40(50-30)% slower', negated: true }
  assert.deepEqual(searchRange(slower, -40, false), { min: -40 })
  assert.deepEqual(searchRange(slower, -40, true), { min: -44 })
  assert.deepEqual(searchRange({ text: '+90 to maximum Life' }, 90, true), { min: 81 })
})

test('raising goes the other way round', () => {
  assert.equal(moreIsBetter('40% increased Spell Damage'), true)
  assert.equal(moreIsBetter('25% more Life Flask Recovery'), true)
  assert.equal(moreIsBetter('20% increased Attribute Requirements'), false)
  assert.equal(moreIsBetter('15% increased Damage taken'), false)
  assert.equal(moreIsBetter('Enemies you Curse take 8% increased Damage'), true)
  assert.equal(moreIsBetter('+37% to Cold Resistance'), true)
})
