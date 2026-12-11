import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  claimAmountValue,
  claimDateLabel,
  claimRepairTotals,
  claimDaysInProgress,
  claimDaysInProgressText,
  claimStatusTone,
  claimTitle,
  validateClaimForm,
  type ClaimValidationInput,
} from '../src/utils/autoClaim.ts'
import type { AutoClaimRepair } from '../src/types/index.ts'

test('claimTitle usa el número de reclamo y cae a la fecha del hecho', () => {
  assert.equal(claimTitle({ claim_number: ' SIN-DEMO-001 ', occurred_on: '2026-11-20' }), 'SIN-DEMO-001')
  assert.equal(claimTitle({ claim_number: '   ', occurred_on: '2026-11-20' }), '2026-11-20')
})

test('claimDateLabel devuelve la fecha del hecho', () => {
  assert.equal(claimDateLabel({ occurred_on: '2026-11-20' }), '2026-11-20')
})

test('claimStatusTone mapea los tres estados', () => {
  assert.equal(claimStatusTone('in_progress'), 'info')
  assert.equal(claimStatusTone('approved'), 'success')
  assert.equal(claimStatusTone('cancelled'), 'danger')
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

// Base de un formulario de reclamo válido para aislar cada regla.
const validClaim: ClaimValidationInput = {
  serviceId: 1,
  occurredOn: '2026-11-20',
  submittedOn: '2026-11-21',
  description: 'Siniestro demo contra un poste',
  status: 'in_progress',
  resolvedOn: '',
  claimedAmount: '',
  approvedAmount: '',
  currencyId: 1,
  today: '2026-12-10',
}

test('claimAmountValue normaliza vacío e inválido a 0', () => {
  assert.equal(claimAmountValue(''), 0)
  assert.equal(claimAmountValue('abc'), 0)
  assert.equal(claimAmountValue('1250.50'), 1250.5)
})

test('validateClaimForm acepta un formulario completo', () => {
  assert.equal(validateClaimForm(validClaim), null)
  assert.equal(validateClaimForm({ ...validClaim, claimedAmount: '1500', approvedAmount: '900', status: 'approved', resolvedOn: '2026-11-25' }), null)
  assert.equal(validateClaimForm({ ...validClaim, status: 'cancelled', resolvedOn: '2026-11-25' }), null)
  assert.equal(validateClaimForm({ ...validClaim, status: 'in_progress', resolvedOn: '' }), null)
})

test('validateClaimForm señala póliza, fechas y descripción obligatorias', () => {
  assert.deepEqual(validateClaimForm({ ...validClaim, serviceId: '' }), {
    field: 'service_id',
    messageKey: 'autos.claims.errors.policy_required',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, occurredOn: '' }), {
    field: 'occurred_on',
    messageKey: 'autos.claims.errors.date_required',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, submittedOn: '' }), {
    field: 'submitted_on',
    messageKey: 'autos.claims.errors.date_required',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, description: '   ' }), {
    field: 'description',
    messageKey: 'autos.claims.errors.description_required',
  })
})

test('validateClaimForm señala el orden y las fechas futuras en su campo', () => {
  assert.deepEqual(validateClaimForm({ ...validClaim, occurredOn: '2026-11-25', submittedOn: '2026-11-20' }), {
    field: 'submitted_on',
    messageKey: 'autos.claims.errors.date_order',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, occurredOn: '2026-12-11', submittedOn: '2026-12-11' }), {
    field: 'occurred_on',
    messageKey: 'autos.claims.errors.date_future',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, submittedOn: '2026-12-11' }), {
    field: 'submitted_on',
    messageKey: 'autos.claims.errors.date_future',
  })
})

test('validateClaimForm exige la fecha de resolución al aprobar o cancelar', () => {
  assert.deepEqual(validateClaimForm({ ...validClaim, status: 'approved', resolvedOn: '' }), {
    field: 'resolved_on',
    messageKey: 'autos.claims.errors.resolved_required',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, status: 'cancelled', resolvedOn: '' }), {
    field: 'resolved_on',
    messageKey: 'autos.claims.errors.resolved_required',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, status: 'cancelled', resolvedOn: '2026-12-11' }), {
    field: 'resolved_on',
    messageKey: 'autos.claims.errors.date_future',
  })
})

test('validateClaimForm rechaza montos negativos y moneda vacía', () => {
  assert.deepEqual(validateClaimForm({ ...validClaim, claimedAmount: '-1' }), {
    field: 'claimed_amount',
    messageKey: 'autos.claims.errors.amount_invalid',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, status: 'approved', resolvedOn: '2026-11-25', approvedAmount: '-1' }), {
    field: 'claimed_amount',
    messageKey: 'autos.claims.errors.amount_invalid',
  })
  assert.deepEqual(validateClaimForm({ ...validClaim, currencyId: '' }), {
    field: 'currency_id',
    messageKey: 'autos.claims.errors.amount_invalid',
  })
})

test('claimDaysInProgress calcula días calendario y descarta fechas inválidas', () => {
  assert.equal(claimDaysInProgress('2026-12-10', '2026-12-10'), 0)
  assert.equal(claimDaysInProgress('2026-12-09', '2026-12-10'), 1)
  assert.equal(claimDaysInProgress('2026-11-28', '2026-12-10'), 12)
  assert.equal(claimDaysInProgress('2026-12-10', new Date(2026, 11, 12)), 2)
  assert.equal(claimDaysInProgress('', '2026-12-10'), null)
  assert.equal(claimDaysInProgress(null, '2026-12-10'), null)
  assert.equal(claimDaysInProgress('2026-13-01', '2026-12-10'), null)
  assert.equal(claimDaysInProgress('2026-02-30', '2026-12-10'), null)
  assert.equal(claimDaysInProgress('2026-12-11', '2026-12-10'), null)
})

test('claimDaysInProgressText usa hoy, singular y plural', () => {
  const t = (key: string) =>
    ({
      'autos.claims.days.zero': 'Hoy',
      'autos.claims.days.one': '1 día',
      'autos.claims.days.other': '{count} días',
    })[key] ?? key
  assert.equal(claimDaysInProgressText(0, t), 'Hoy')
  assert.equal(claimDaysInProgressText(1, t), '1 día')
  assert.equal(claimDaysInProgressText(12, t), '12 días')
})
