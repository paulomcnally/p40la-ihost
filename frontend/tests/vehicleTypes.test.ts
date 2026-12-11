import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  VEHICLE_TYPES,
  defaultVehicleIcon,
  isInsuranceCapable,
  vehicleCapabilities,
} from '../src/constants/vehicleTypes.ts'
import { autoSubtitle } from '../src/utils/auto.ts'

// La matriz debe coincidir con internal/models/vehicle_type.go (SPEC-191).
test('la matriz de capacidades coincide con el backend', () => {
  const expected = {
    car: { fuelLogs: true, insurance: true, inspection: true, plate: true },
    motorcycle: { fuelLogs: true, insurance: true, inspection: true, plate: true },
    bicycle: { fuelLogs: false, insurance: false, inspection: false, plate: false },
    e_scooter: { fuelLogs: false, insurance: false, inspection: false, plate: false },
    other: { fuelLogs: false, insurance: false, inspection: false, plate: false },
  }
  assert.deepEqual(VEHICLE_TYPES, ['car', 'motorcycle', 'bicycle', 'e_scooter', 'other'])
  for (const type of VEHICLE_TYPES) {
    assert.deepEqual(vehicleCapabilities(type), expected[type])
  }
  assert.deepEqual(vehicleCapabilities('plane'), {
    fuelLogs: false,
    insurance: false,
    inspection: false,
    plate: false,
  })
})

test('defaultVehicleIcon propone el ícono del tipo', () => {
  assert.equal(defaultVehicleIcon('car'), 'vehicle')
  assert.equal(defaultVehicleIcon('motorcycle'), 'moto')
  assert.equal(defaultVehicleIcon('bicycle'), 'bicycle')
  assert.equal(defaultVehicleIcon('e_scooter'), 'scooter')
  assert.equal(defaultVehicleIcon('other'), 'vehicle')
  assert.equal(defaultVehicleIcon(undefined), 'vehicle')
})

test('isInsuranceCapable solo admite car y motorcycle', () => {
  assert.equal(isInsuranceCapable('car'), true)
  assert.equal(isInsuranceCapable('motorcycle'), true)
  assert.equal(isInsuranceCapable('bicycle'), false)
  assert.equal(isInsuranceCapable('e_scooter'), false)
  assert.equal(isInsuranceCapable('other'), false)
})

test('autoSubtitle antepone el tipo y omite partes vacías', () => {
  const t = (key: string, fallback?: string) => {
    if (key === 'autos.types.bicycle') return 'Bicicleta'
    if (key === 'autos.types.car') return 'Automóvil'
    if (key === 'autos.colors.blue') return 'Azul'
    return fallback ?? key
  }
  assert.equal(
    autoSubtitle(t, { year: 2024, color: 'blue', placa: '', vehicle_type: 'bicycle' }),
    'Bicicleta · 2024 · Azul',
  )
  assert.equal(
    autoSubtitle(t, { year: 2024, color: 'blue', placa: 'DEMO-001', vehicle_type: 'car' }),
    'Automóvil · 2024 · Azul · DEMO-001',
  )
})
