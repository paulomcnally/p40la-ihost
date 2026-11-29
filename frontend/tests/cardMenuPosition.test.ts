import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  cardMenuHeight,
  computeCardMenuPosition,
} from '../src/utils/cardMenuPosition.ts'

test('cardMenuHeight usa filas de 44 px más el borde', () => {
  assert.equal(cardMenuHeight(4), 178)
  assert.equal(cardMenuHeight(2), 90)
})

test('ancla cerca del borde derecho en viewport de 360 px', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 100, bottom: 140, left: 200, right: 348 },
    viewport: { width: 360, height: 640 },
    optionCount: 4,
  })
  assert.equal(pos.align, 'right')
  assert.equal(pos.offset, 12)
  assert.equal(pos.maxWidth, 320)
  assert.equal(pos.minWidth, 160)
  assert.equal(pos.top, 144)
  assert.equal(pos.maxHeight, null)
})

test('viewport angosto de 320 px mantiene 8 px de margen derecho', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 100, bottom: 140, left: 180, right: 312 },
    viewport: { width: 320, height: 568 },
    optionCount: 4,
  })
  assert.equal(pos.align, 'right')
  assert.equal(pos.offset, 8)
  assert.equal(pos.maxWidth, 304)
  assert.equal(pos.minWidth, 160)
})

test('viewport muy angosto acota el ancho sin valores negativos', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 100, bottom: 140, left: 150, right: 242 },
    viewport: { width: 250, height: 480 },
    optionCount: 4,
  })
  assert.equal(pos.align, 'right')
  assert.equal(pos.offset, 8)
  assert.equal(pos.maxWidth, 234)
  assert.equal(pos.minWidth, 160)
  assert.ok(pos.maxWidth >= 0)
  assert.ok(pos.minWidth >= 0)
})

test('ancla inline cerca del margen izquierdo se alinea a la izquierda sin truncar', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 100, bottom: 140, left: 8, right: 40 },
    viewport: { width: 360, height: 640 },
    optionCount: 1,
  })
  assert.equal(pos.align, 'left')
  assert.equal(pos.offset, 8)
  assert.equal(pos.maxWidth, 320)
  assert.equal(pos.minWidth, 160)
  assert.equal(pos.top, 144)
})

test('ancla a la izquierda conserva su borde izquierdo y espacio a la derecha', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 100, bottom: 140, left: 16, right: 60 },
    viewport: { width: 360, height: 640 },
    optionCount: 3,
  })
  assert.equal(pos.align, 'left')
  assert.equal(pos.offset, 16)
  assert.equal(pos.maxWidth, 320)
})

test('con espacio debajo el menú abre debajo del ancla', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 100, bottom: 180, left: 100, right: 300 },
    viewport: { width: 390, height: 800 },
    optionCount: 4,
  })
  assert.equal(pos.top, 184)
  assert.equal(pos.maxHeight, null)
})

test('sin espacio debajo y con espacio arriba el menú abre encima', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 500, bottom: 600, left: 100, right: 300 },
    viewport: { width: 390, height: 640 },
    optionCount: 4,
  })
  assert.equal(pos.top, 500 - 178 - 4)
  assert.equal(pos.maxHeight, null)
})

test('sin espacio arriba ni abajo limita el alto y permite scroll interno', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 100, bottom: 220, left: 100, right: 300 },
    viewport: { width: 390, height: 250 },
    optionCount: 4,
  })
  assert.equal(pos.top, 8)
  assert.equal(pos.maxHeight, 250 - 16)
})

test('viewport degenerado devuelve valores seguros sin NaN', () => {
  const pos = computeCardMenuPosition({
    anchor: { top: 0, bottom: 0, left: 0, right: 0 },
    viewport: { width: 10, height: 100 },
    optionCount: 4,
  })
  assert.deepEqual(pos, {
    align: 'left',
    offset: 8,
    maxWidth: 0,
    minWidth: 0,
    top: 8,
    maxHeight: 0,
  })
})
