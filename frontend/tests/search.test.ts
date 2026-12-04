import { test } from 'node:test'
import assert from 'node:assert/strict'
import { filterBySearch, foldText, matchesSearch } from '../src/utils/search.ts'

// SPEC-184: utilidad de búsqueda local, insensible a mayúsculas y acentos.

test('foldText pliega acentos y mayúsculas', () => {
  assert.equal(foldText('Marrón'), 'marron')
  assert.equal(foldText('Núñez'), 'nunez')
  assert.equal(foldText('ÁÉÍÓÚ'), 'aeiou')
  assert.equal(foldText('üç'), 'uc')
  assert.equal(foldText('DEMO-ACCOUNT-001'), 'demo-account-001')
})

test('matchesSearch sin query coincide siempre', () => {
  assert.equal(matchesSearch('', ['Casa Demo']), true)
  assert.equal(matchesSearch('   ', ['Casa Demo']), true)
  assert.equal(matchesSearch('\t\n', []), true)
})

test('matchesSearch ignora null, undefined y convierte números', () => {
  assert.equal(matchesSearch('2026', [null, undefined, 2026]), true)
  assert.equal(matchesSearch('2025', [null, undefined, 2026]), false)
  assert.equal(matchesSearch('demo', [null, undefined]), false)
})

test('matchesSearch compara por subcadena sin acentos', () => {
  assert.equal(matchesSearch('marron', ['Marrón']), true)
  assert.equal(matchesSearch('NUNEZ', ['Núñez']), true)
  assert.equal(matchesSearch('demo', ['Casa Demo']), true)
  assert.equal(matchesSearch('zzz', ['Casa Demo']), false)
})

test('matchesSearch con varias palabras requiere todas, en cualquier orden', () => {
  assert.equal(matchesSearch('demo casa', ['Casa Demo']), true)
  assert.equal(matchesSearch('casa demo', ['Casa Demo']), true)
  assert.equal(matchesSearch('casa auto', ['Casa Demo']), false)
  assert.equal(matchesSearch('demo 001', ['Casa Demo', 'demo-account-001']), true)
})

test('filterBySearch devuelve el mismo array con query vacía', () => {
  const items = [{ name: 'Casa Demo' }, { name: 'Casa Dos' }]
  assert.equal(filterBySearch(items, '   ', (item) => [item.name]), items)
})

test('filterBySearch filtra sin mutar ni reordenar', () => {
  const items = [
    { id: 1, name: 'Casa Demo' },
    { id: 2, name: 'Servicio Demo' },
    { id: 3, name: 'Casa Norte' },
  ]
  const snapshot = items.map((item) => item.id)
  const result = filterBySearch(items, 'casa', (item) => [item.name])
  assert.deepEqual(result.map((item) => item.id), [1, 3])
  assert.deepEqual(items.map((item) => item.id), snapshot)
})

test('filterBySearch encuentra por cualquiera de los campos', () => {
  const items = [
    { id: 1, name: 'Auto Demo', placa: 'M000001' },
    { id: 2, name: 'Auto Norte', placa: 'M000002' },
  ]
  assert.deepEqual(
    filterBySearch(items, 'm000002', (item) => [item.name, item.placa]).map((item) => item.id),
    [2],
  )
})

test('filterBySearch sin coincidencias devuelve lista vacía', () => {
  const items = [{ id: 1, name: 'Casa Demo' }]
  assert.deepEqual(filterBySearch(items, 'inexistente', (item) => [item.name]), [])
})
