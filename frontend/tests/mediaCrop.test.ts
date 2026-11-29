import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  CROP_ASPECT,
  centerCropRect,
  type CropRect,
} from '../src/utils/mediaCrop.ts'

const EPSILON = 1e-9

function closeTo(actual: number, expected: number, message?: string, epsilon = EPSILON) {
  assert.ok(
    Math.abs(actual - expected) <= epsilon,
    message ?? `esperado ${expected} ± ${epsilon}, recibido ${actual}`,
  )
}

function assertRect(actual: CropRect, expected: CropRect) {
  closeTo(actual.sx, expected.sx, `sx: ${actual.sx} != ${expected.sx}`)
  closeTo(actual.sy, expected.sy, `sy: ${actual.sy} != ${expected.sy}`)
  closeTo(actual.sw, expected.sw, `sw: ${actual.sw} != ${expected.sw}`)
  closeTo(actual.sh, expected.sh, `sh: ${actual.sh} != ${expected.sh}`)
}

// SPEC-174 — 3:2, no 16:10 ni 16:9.
test('la constante de aspecto es 3:2', () => {
  closeTo(CROP_ASPECT, 1.5)
})

// SPEC-174 7.3 — paisaje 16:10 recorta el eje horizontal centrado.
test('centerCropRect(1600, 1000) recorta a 1500×1000 con sx = 50', () => {
  assertRect(centerCropRect(1600, 1000), { sx: 50, sy: 0, sw: 1500, sh: 1000 })
})

// SPEC-174 7.3 — retrato 3:4 recorta el eje vertical centrado.
test('centerCropRect(3000, 4000) recorta a 3000×2000 con sy = 1000', () => {
  assertRect(centerCropRect(3000, 4000), { sx: 0, sy: 1000, sw: 3000, sh: 2000 })
})

// SPEC-174 7.3 — paisaje 4:3 conserva el ancho y centra el recorte vertical.
test('centerCropRect(4000, 3000) recorta a 4000×2666.66 con sy = 166.66', () => {
  const rect = centerCropRect(4000, 3000)
  closeTo(rect.sx, 0)
  closeTo(rect.sy, 166.66666666666666)
  closeTo(rect.sw, 4000)
  closeTo(rect.sh, 2666.6666666666665)
})

// SPEC-174 — un 3:2 exacto no recorta.
test('centerCropRect(1500, 1000) devuelve el rectángulo completo', () => {
  assertRect(centerCropRect(1500, 1000), { sx: 0, sy: 0, sw: 1500, sh: 1000 })
})

// SPEC-174 — entradas degeneradas no producen NaN ni negativos.
test('centerCropRect(0, 0) devuelve ceros finitos', () => {
  const rect = centerCropRect(0, 0)
  assertRect(rect, { sx: 0, sy: 0, sw: 0, sh: 0 })
  for (const value of Object.values(rect)) {
    assert.ok(Number.isFinite(value), `valor no finito: ${value}`)
  }
  assertRect(centerCropRect(-10, 500), { sx: 0, sy: 0, sw: 0, sh: 0 })
  assertRect(centerCropRect(500, -10), { sx: 0, sy: 0, sw: 0, sh: 0 })
})

// SPEC-174 7.3 — detecta 16:10/16:9: con 3:2 un 1920×1080 recorta a 1620×1080.
test('centerCropRect(1920, 1080) recorta a 1620×1080, no a 16:10', () => {
  const rect = centerCropRect(1920, 1080)
  assertRect(rect, { sx: 150, sy: 0, sw: 1620, sh: 1080 })
  assert.notEqual(rect.sw, 1728, '1728 correspondería a 16:10')
})

// Una inversión de eje (intercambiar sw y sh) rompe estas invariantes.
test('el rectángulo siempre conserva el aspecto 3:2 y cabe en la imagen', () => {
  const images = [
    { width: 1600, height: 1000 },
    { width: 3000, height: 4000 },
    { width: 4000, height: 3000 },
    { width: 1920, height: 1080 },
    { width: 1500, height: 1000 },
    { width: 500, height: 2000 },
  ]
  for (const image of images) {
    const rect = centerCropRect(image.width, image.height)
    closeTo(rect.sw / rect.sh, CROP_ASPECT, `aspecto de ${JSON.stringify(image)}`)
    assert.ok(rect.sx >= 0 && rect.sy >= 0)
    assert.ok(rect.sx + rect.sw <= image.width + EPSILON)
    assert.ok(rect.sy + rect.sh <= image.height + EPSILON)
  }
})
