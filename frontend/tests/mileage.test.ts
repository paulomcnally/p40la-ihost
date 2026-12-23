import { test } from 'node:test'
import assert from 'node:assert/strict'
import { latestMileageLog } from '../src/utils/mileage.ts'
import type { AutoMileageLog } from '../src/types/index.ts'

const base: Omit<AutoMileageLog, 'id' | 'mileage' | 'recorded_at'> = {
  auto_id: 1,
  fuel_level: null,
  fuel_percent: null,
  note: null,
  created_at: '',
  updated_at: '',
}

const log = (id: number, mileage: number, recorded_at: string): AutoMileageLog => ({
  ...base,
  id,
  mileage,
  recorded_at,
})

test('latestMileageLog devuelve null sin registros', () => {
  assert.equal(latestMileageLog([]), null)
})

test('latestMileageLog devuelve el único registro', () => {
  const item = log(1, 15200, '2026-12-23T10:30')
  assert.equal(latestMileageLog([item]), item)
})

test('latestMileageLog devuelve el de mayor recorded_at sin importar el orden', () => {
  const older = log(1, 15000, '2026-12-01T09:00')
  const newer = log(2, 15200, '2026-12-23T10:30')
  assert.equal(latestMileageLog([older, newer]), newer)
  assert.equal(latestMileageLog([newer, older]), newer)
})

test('latestMileageLog desempata por id cuando recorded_at coincide', () => {
  const first = log(3, 15200, '2026-12-23T10:30')
  const second = log(4, 15200, '2026-12-23T10:30')
  assert.equal(latestMileageLog([first, second]), second)
  assert.equal(latestMileageLog([second, first]), second)
})
