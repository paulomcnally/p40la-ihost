import { test } from 'node:test'
import assert from 'node:assert/strict'
import { gasStationOptions } from '../src/utils/auto.ts'
import type { Institution, InstitutionCategory } from '../src/types/index.ts'

const categories: InstitutionCategory[] = [
  { id: 1, key: 'transport', name: 'Transporte', description: '', icon_key: 'vehicle', created_at: '', updated_at: '' },
  { id: 2, key: 'gas_station', name: 'Gasolineras', description: '', icon_key: 'fuel', created_at: '', updated_at: '' },
]

const base: Omit<Institution, 'id' | 'name' | 'category_id' | 'scope'> = { created_at: '', updated_at: '' }
const institutions: Institution[] = [
  { ...base, id: 1, name: 'Gasolinera Demo', category_id: 2, scope: 'auto' },
  { ...base, id: 2, name: 'Gasolinera Ambos Demo', category_id: 2, scope: 'both' },
  { ...base, id: 3, name: 'Gasolinera Casa Demo', category_id: 2, scope: 'home' },
  { ...base, id: 4, name: 'Transporte Demo', category_id: 1, scope: 'auto' },
  { ...base, id: 5, name: 'Sin Categoría Demo', scope: 'auto' },
]

test('gasStationOptions solo devuelve gasolineras de ámbito auto o both', () => {
  const result = gasStationOptions(institutions, categories)
  assert.deepEqual(result.map((item) => item.id), [1, 2])
})

test('gasStationOptions devuelve vacío si no existe la categoría', () => {
  assert.deepEqual(gasStationOptions(institutions, []), [])
})
