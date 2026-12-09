import { test } from 'node:test'
import assert from 'node:assert/strict'
import { sortReport, sortValue } from './sort.js'

test('cells sort by value', () => {
  assert.equal(sortValue('1,234.56', true), 1234.56)
  assert.equal(sortValue('-3', true), -3)
  assert.equal(sortValue('33.3%', true), 33.3)
  assert.equal(sortValue('72.00 / kg', true), 72)
  assert.equal(sortValue('', true), -Infinity)
  assert.ok(sortValue('08 Dec 2026, 14:05') > sortValue('30 Nov 2026, 23:59'))
  assert.equal(sortValue('Coke'), 'coke')
})

test('totals stay last', () => {
  const rows = [['A', '9.00'], ['B', '10.00'], ['C', '1,000.00'], ['Total', '1,019.00']]
  assert.deepEqual(sortReport(rows, 1, 1, 'desc', true).map((r) => r[0]), ['C', 'B', 'A', 'Total'])
  assert.deepEqual(sortReport(rows, 1, 0, 'asc', false).map((r) => r[0]), ['A', 'B', 'C', 'Total'])
  assert.deepEqual(sortReport(rows, 0, 1, 'asc', true).map((r) => r[0]), ['A', 'B', 'C', 'Total'])
})
