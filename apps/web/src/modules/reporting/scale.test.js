import { test } from 'node:test'
import assert from 'node:assert/strict'
import { niceTicks, tickText } from './scale.js'

test('niceTicks covers the max in clean steps', () => {
  assert.deepEqual(niceTicks(0), [0, 1])
  assert.deepEqual(niceTicks(93174), [0, 25000, 50000, 75000, 100000])
  assert.deepEqual(niceTicks(150000), [0, 50000, 100000, 150000])
  assert.deepEqual(niceTicks(7), [0, 2, 4, 6, 8])
  assert.deepEqual(niceTicks(1), [0, 0.25, 0.5, 0.75, 1])
})

test('tickText is full below 10,000 and compact above', () => {
  assert.equal(tickText(2500, false), '2,500')
  assert.equal(tickText(50000, true), '50K')
  assert.equal(tickText(1500000, true), '1.5M')
  assert.equal(tickText(0, true), '0')
})
