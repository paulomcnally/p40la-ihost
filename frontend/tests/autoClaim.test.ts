import { test } from 'node:test'
import assert from 'node:assert/strict'
import { claimDateLabel, claimRepairTotals, claimStatusTone, claimTitle } from '../src/utils/autoClaim.ts'
import type { AutoClaimRepair } from '../src/types/index.ts'

test('claimTitle usa el número de reclamo y cae a la fecha del hecho', () => {
  assert.equal(claimTitle({ claim_number: ' SIN-DEMO-001 ', occurred_on: '2026-11-20' }), 'SIN-DEMO-001')
  assert.equal(claimTitle({ claim_number: '   ', occurred_on: '2026-11-20' }), '2026-11-20')
})

test('claimDateLabel devuelve la fecha del hecho', () => {
  assert.equal(claimDateLabel({ occurred_on: '2026-11-20' }), '2026-11-20')
})

test('claimStatusTone mapea los tres estados', () => {
  assert.equal(claimStatusTone('submitted'), 'info')
  assert.equal(claimStatusTone('approved'), 'success')
  assert.equal(claimStatusTone('rejected'), 'danger')
})

test('claimRepairTotals agrupa por moneda sin mezclar importes', () => {
  const repairs: AutoClaimRepair[] = [
    { id: 1, performed_at: '2026-12-01', institution_name: 'Taller Demo', description: 'Demo 1', labor_cost: 600, supplies_cost: 300, total_cost: 900, currency_id: 1, currency_code: 'NIO' },
    { id: 2, performed_at: '2026-12-02', institution_name: 'Taller Demo', description: 'Demo 2', labor_cost: 100, supplies_cost: 50, total_cost: 150, currency_id: 2, currency_code: 'USD' },
    { id: 3, performed_at: '2026-12-03', institution_name: 'Taller Demo', description: 'Demo 3', labor_cost: 400, supplies_cost: 100, total_cost: 500, currency_id: 1, currency_code: 'NIO' },
  ]
  const totals = claimRepairTotals(repairs)
  assert.equal(totals.length, 2)
  assert.deepEqual(totals[0], { currency_id: 1, currency_code: 'NIO', labor_cost: 1000, supplies_cost: 400, total: 1400 })
  assert.deepEqual(totals[1], { currency_id: 2, currency_code: 'USD', labor_cost: 100, supplies_cost: 50, total: 150 })
})
