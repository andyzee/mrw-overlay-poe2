import test from 'node:test'
import assert from 'node:assert/strict'
import { lines, move, stepped } from '../src/lib/padNav.ts'

const at = (top, left, width, number = false, height = 20) => ({ top, left, width, height, number })

// The price window from its top: the name and base, level | requirement (each
// with a figure), two modifiers, the four presets, three lists, Search.
const page = [
  at(10, 0, 500), // 0 name
  at(32, 0, 500), // 1 base
  at(60, 100, 120, true), // 2 item level
  at(61, 260, 120, true), // 3 requires
  at(90, 0, 500, true), // 4 modifier
  at(112, 0, 500, true, 34), // 5 modifier of two lines
  at(160, 60, 60), // 6 quick
  at(160, 180, 60), // 7 exact
  at(160, 300, 60), // 8 broad
  at(190, 0, 160), // 9 currency
  at(190, 170, 160), // 10 sale type
  at(190, 340, 160), // 11 age
  at(220, 0, 500), // 12 search
]

test('stops with a figure are lines of their own, others side by side are one', () => {
  assert.deepEqual(lines(page), [[0], [1], [2], [3], [4], [5], [6, 7, 8], [9, 10, 11], [12]])
})

test('down and up go through every line, to what is nearest across', () => {
  const down = [0]
  for (let i = 0; i < 9; i++) down.push(move(page, down[down.length - 1], 'down'))
  assert.deepEqual(down, [0, 1, 2, 3, 4, 5, 7, 10, 12, 12])
  assert.equal(move(page, 11, 'up'), 8)
  assert.equal(move(page, 6, 'up'), 5)
  assert.equal(move(page, 0, 'up'), 0)
})

test('left and right go along a line and stop at its ends', () => {
  assert.equal(move(page, 6, 'right'), 7)
  assert.equal(move(page, 8, 'right'), 8)
  assert.equal(move(page, 9, 'left'), 9)
  assert.equal(move(page, 4, 'right'), 4)
})

test('up and down come to what is set aside only from its like', () => {
  const list = [at(0, 0, 500), at(30, 0, 20), { ...at(30, 200, 30), aside: true }, at(60, 0, 20), { ...at(60, 200, 30), aside: true }]
  assert.equal(move(list, 0, 'down'), 1)
  assert.equal(move(list, 1, 'right'), 2)
  assert.equal(move(list, 2, 'down'), 4)
  assert.equal(move(list, 1, 'down'), 3)
})

test('with the stop gone, the first one is next', () => {
  assert.equal(move(page, 99, 'down'), 0)
  assert.equal(move([], 0, 'down'), -1)
})

test('a figure changes by its last place, faster the longer it is held', () => {
  assert.equal(stepped('26', true, 0), '27')
  assert.equal(stepped('26', false, 3), '25')
  assert.equal(stepped('1.25', true, 0), '1.26')
  assert.equal(stepped('0.3', false, 0), '0.2')
  assert.equal(stepped('100', true, 13), '105')
  assert.equal(stepped('100', true, 31), '110')
  assert.equal(stepped('', true, 0), '1')
  assert.equal(stepped('-3', false, 0), '-4')
})
