import { test } from 'node:test'
import assert from 'node:assert/strict'
import { policyCountdown, sortInsurancePolicies, telHref } from '../src/utils/policyCountdown.ts'

const today = new Date(2026, 0, 15) // 15 de enero de 2026, hora local.

test('policyCountdown usa rojo hasta 30 días', () => {
  const result = policyCountdown('2026-02-14', 'es', today)
  assert.equal(result?.days, 30)
  assert.equal(result?.tone, 'danger')
  assert.equal(result?.expired, false)
  assert.equal(result?.text, 'en 4 semanas')
})

test('policyCountdown pasa a amarillo a los 31 días', () => {
  const result = policyCountdown('2026-02-15', 'es', today)
  assert.equal(result?.days, 31)
  assert.equal(result?.tone, 'warning')
})

test('policyCountdown mantiene amarillo a los 180 días y verde a los 181', () => {
  assert.equal(policyCountdown('2026-07-14', 'es', today)?.tone, 'warning')
  assert.equal(policyCountdown('2026-07-15', 'es', today)?.tone, 'success')
})

test('policyCountdown usa días, semanas, meses y años', () => {
  assert.equal(policyCountdown('2026-01-28', 'es', today)?.text, 'en 13 días')
  assert.equal(policyCountdown('2026-01-29', 'es', today)?.text, 'en 2 semanas')
  assert.equal(policyCountdown('2026-04-15', 'es', today)?.text, 'en 3 meses')
  assert.equal(policyCountdown('2027-01-15', 'es', today)?.text, 'en 1 año')
})

test('policyCountdown localiza inglés y el día de hoy', () => {
  assert.equal(policyCountdown('2026-02-14', 'en', today)?.text, 'in 4 weeks')
  assert.equal(policyCountdown('2026-01-15', 'es', today)?.text, 'hoy')
  assert.equal(policyCountdown('2026-01-15', 'en', today)?.text, 'today')
})

test('policyCountdown marca vencidas y devuelve null sin fecha', () => {
  const result = policyCountdown('2025-11-01', 'es', today)
  assert.equal(result?.expired, true)
  assert.equal(result?.tone, 'danger')
  assert.equal(result?.text, 'hace 2 meses')
  assert.equal(policyCountdown('', 'es', today), null)
  assert.equal(policyCountdown(null, 'es', today), null)
  assert.equal(policyCountdown('2026-13-01', 'es', today), null)
})

test('sortInsurancePolicies pone vigentes primero y vencidas al final', () => {
  const items = [
    { id: 1, end_date: '2025-06-01' }, // vencida más vieja
    { id: 2, end_date: null }, // vigente sin fecha
    { id: 3, end_date: '2026-08-01' }, // vigente
    { id: 4, end_date: '2025-12-01' }, // vencida más reciente
    { id: 5, end_date: '2026-03-01' }, // vigente más próxima
  ]
  const result = sortInsurancePolicies(items, today)
  assert.deepEqual(result.current.map((item) => item.id), [5, 3, 2])
  assert.deepEqual(result.expired.map((item) => item.id), [4, 1])
})

test('telHref normaliza teléfonos y rechaza identificadores', () => {
  assert.equal(telHref('+1 555 0100'), 'tel:+15550100')
  assert.equal(telHref('(555) 010-0'), 'tel:5550100')
  assert.equal(telHref('ASE-DEMO-01'), null)
  assert.equal(telHref('1234'), null)
  assert.equal(telHref('1234567890123456'), null)
  assert.equal(telHref(''), null)
})
