import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  clampCropRectToImage,
  computeCropGeometry,
  isCropRectWithinImage,
  type CropGeometry,
} from '../src/utils/photoCrop.ts'

const EPSILON = 1e-9

function closeTo(actual: number, expected: number, message?: string, epsilon = EPSILON) {
  assert.ok(
    Math.abs(actual - expected) <= epsilon,
    message ?? `esperado ${expected} ± ${epsilon}, recibido ${actual}`,
  )
}

function geometryFor(
  imageWidth: number,
  imageHeight: number,
  viewportWidth = 400,
  viewportHeight = 250,
  zoom = 1,
  offsetX = 0,
  offsetY = 0,
): CropGeometry {
  return computeCropGeometry({
    imageWidth,
    imageHeight,
    viewportWidth,
    viewportHeight,
    zoom,
    offsetX,
    offsetY,
  })
}

function assertInsideImage(geometry: CropGeometry, imageWidth: number, imageHeight: number) {
  assert.ok(geometry.sx >= -EPSILON, `sx debe ser >= 0 (${geometry.sx})`)
  assert.ok(geometry.sy >= -EPSILON, `sy debe ser >= 0 (${geometry.sy})`)
  assert.ok(
    geometry.sx + geometry.sw <= imageWidth + EPSILON,
    `sx + sw debe ser <= ${imageWidth} (${geometry.sx + geometry.sw})`,
  )
  assert.ok(
    geometry.sy + geometry.sh <= imageHeight + EPSILON,
    `sy + sh debe ser <= ${imageHeight} (${geometry.sy + geometry.sh})`,
  )
}

// SPEC-168 REQ-006 — caso exacto 16:10, sin recorte adicional.
test('16:10 exacto no recorta: sx y sy son 0', () => {
  const geometry = geometryFor(1600, 1000)
  closeTo(geometry.sx, 0)
  closeTo(geometry.sy, 0)
  closeTo(geometry.sw, 1600)
  closeTo(geometry.sh, 1000)
  closeTo(geometry.maxOffsetX, 0)
  closeTo(geometry.maxOffsetY, 0)
})

// SPEC-168 REQ-006 — paisaje 4:3: con la fórmula vieja sy = -250 (10 % de banda).
test('paisaje 4:3 recorta el eje vertical y deja sy = 250', () => {
  const geometry = geometryFor(4000, 3000)
  closeTo(geometry.sx, 0)
  closeTo(geometry.sy, 250)
  closeTo(geometry.sw, 4000)
  closeTo(geometry.sh, 2500)
  assertInsideImage(geometry, 4000, 3000)

  const oldFaultySy = -((geometry.displayHeight - 250) / 2 + 0) / geometry.scale
  closeTo(oldFaultySy, -250)
  assert.notEqual(geometry.sy, oldFaultySy)
})

// SPEC-168 REQ-006 — retrato 3:4: el caso reportado, 56,7 % de banda con el bug.
test('retrato 3:4 recorta el eje vertical y deja sy = 1062.5', () => {
  const geometry = geometryFor(3000, 4000)
  closeTo(geometry.sx, 0)
  closeTo(geometry.sy, 1062.5)
  closeTo(geometry.sw, 3000)
  closeTo(geometry.sh, 1875)
  assertInsideImage(geometry, 3000, 4000)

  const oldFaultySy = -((geometry.displayHeight - 250) / 2 + 0) / geometry.scale
  closeTo(oldFaultySy, -1062.5)
  assert.notEqual(geometry.sy, oldFaultySy)
})

// SPEC-168 REQ-006 — paisaje 16:9: con la fórmula vieja sx = -96 (5,6 % de banda).
test('paisaje 16:9 recorta el eje horizontal y deja sx = 96', () => {
  const geometry = geometryFor(1920, 1080)
  closeTo(geometry.sx, 96)
  closeTo(geometry.sy, 0)
  closeTo(geometry.sw, 1728)
  closeTo(geometry.sh, 1080)
  assertInsideImage(geometry, 1920, 1080)

  const oldFaultySx = -((geometry.displayWidth - 400) / 2 + 0) / geometry.scale
  closeTo(oldFaultySx, -96)
  assert.notEqual(geometry.sx, oldFaultySx)
})

// SPEC-168 REQ-006 — zoom sobre una imagen 16:10: rectángulo centrado e invariante.
test('zoom 1.5 y 3 sobre 16:10 mantienen el rectángulo centrado', () => {
  for (const zoom of [1.5, 3]) {
    const geometry = geometryFor(1600, 1000, 400, 250, zoom)
    closeTo(geometry.displayWidth / geometry.scale, 1600)
    closeTo(geometry.displayHeight / geometry.scale, 1000)
    closeTo(geometry.sx + geometry.sw / 2, 800)
    closeTo(geometry.sy + geometry.sh / 2, 500)
    closeTo(geometry.sw, 1600 / zoom)
    closeTo(geometry.sh, 1000 / zoom)
    assertInsideImage(geometry, 1600, 1000)

    const oldFaultySy = -((geometry.displayHeight - 250) / 2 + 0) / geometry.scale
    assert.ok(oldFaultySy < 0, `la fórmula vieja debe dar sy negativo con zoom ${zoom}`)
  }
})

// SPEC-168 REQ-006 — offsets en los cuatro extremos.
test('offsets en ±maxOffsetX y ±maxOffsetY tocan los bordes de la imagen', () => {
  const images = [
    { width: 4000, height: 3000, zoom: 2 },
    { width: 3000, height: 4000, zoom: 2 },
    { width: 1920, height: 1080, zoom: 1.5 },
  ]

  for (const image of images) {
    const base = geometryFor(image.width, image.height, 400, 250, image.zoom)

    const left = geometryFor(image.width, image.height, 400, 250, image.zoom, base.maxOffsetX, 0)
    closeTo(left.offsetX, base.maxOffsetX)
    closeTo(left.sx, 0)

    const right = geometryFor(image.width, image.height, 400, 250, image.zoom, -base.maxOffsetX, 0)
    closeTo(right.sx, image.width - right.sw)

    const top = geometryFor(image.width, image.height, 400, 250, image.zoom, 0, base.maxOffsetY)
    closeTo(top.offsetY, base.maxOffsetY)
    closeTo(top.sy, 0)

    const bottom = geometryFor(image.width, image.height, 400, 250, image.zoom, 0, -base.maxOffsetY)
    closeTo(bottom.sy, image.height - bottom.sh)

    for (const geometry of [left, right, top, bottom]) {
      assertInsideImage(geometry, image.width, image.height)
    }
  }
})

// SPEC-168 REQ-006 / CA-REQ-003 — barrido de propiedades: 5 relaciones × 3 zooms × 9 posiciones × 2 viewports.
test('barrido de invariantes en 270 combinaciones de relación, zoom y posición', () => {
  const images = [
    { width: 1600, height: 1000 }, // 16:10
    { width: 4000, height: 3000 }, // 4:3
    { width: 3000, height: 4000 }, // 3:4
    { width: 1920, height: 1080 }, // 16:9
    { width: 2000, height: 2000 }, // 1:1
  ]
  const viewports = [
    { width: 400, height: 250 },
    { width: 320, height: 200 },
  ]
  const zooms = [1, 1.5, 3]
  const positions = [-1, 0, 1]

  let combinations = 0
  for (const image of images) {
    for (const viewport of viewports) {
      for (const zoom of zooms) {
        const base = geometryFor(image.width, image.height, viewport.width, viewport.height, zoom)
        for (const px of positions) {
          for (const py of positions) {
            const geometry = geometryFor(
              image.width,
              image.height,
              viewport.width,
              viewport.height,
              zoom,
              px * base.maxOffsetX,
              py * base.maxOffsetY,
            )
            assertInsideImage(geometry, image.width, image.height)
            assert.equal(
              isCropRectWithinImage(geometry, image.width, image.height, 0.5),
              true,
              `rectángulo fuera de la imagen: ${JSON.stringify({ image, viewport, zoom, px, py })}`,
            )
            combinations += 1
          }
        }
      }
    }
  }

  assert.equal(combinations, 270)
})

// SPEC-168 REQ-006 — el centro del visor mapea al centro de la imagen sin offset.
// Detecta cualquier inversión de signo en el término de centrado.
test('sin offset, el centro del visor mapea al centro de la imagen', () => {
  const images = [
    { width: 1600, height: 1000 },
    { width: 4032, height: 3024 },
    { width: 3024, height: 4032 },
    { width: 1920, height: 1080 },
    { width: 2000, height: 2000 },
  ]
  for (const image of images) {
    for (const zoom of [1, 1.5, 3]) {
      const geometry = geometryFor(image.width, image.height, 400, 250, zoom)
      closeTo(geometry.sx + geometry.sw / 2, image.width / 2)
      closeTo(geometry.sy + geometry.sh / 2, image.height / 2)
    }
  }
})

// SPEC-168 CA-REQ-003A — validación del rectángulo.
test('isCropRectWithinImage rechaza rectángulos fuera de la imagen', () => {
  const geometry = geometryFor(3000, 4000)
  assert.equal(isCropRectWithinImage(geometry, 3000, 4000, 0.5), true)

  assert.equal(isCropRectWithinImage({ ...geometry, sx: -1 }, 3000, 4000, 0.5), false)
  assert.equal(isCropRectWithinImage({ ...geometry, sy: -1 }, 3000, 4000, 0.5), false)
  assert.equal(
    isCropRectWithinImage({ ...geometry, sx: 3000 - geometry.sw + 1 }, 3000, 4000, 0.5),
    false,
  )
  assert.equal(
    isCropRectWithinImage({ ...geometry, sy: 4000 - geometry.sh + 1 }, 3000, 4000, 0.5),
    false,
  )
})

test('isCropRectWithinImage tolera desviaciones subpíxel solo dentro del umbral', () => {
  const geometry = geometryFor(3000, 4000)
  const subpixel = { ...geometry, sx: -0.3, sy: -0.2 }

  assert.equal(isCropRectWithinImage(subpixel, 3000, 4000, 0.5), true)
  assert.equal(isCropRectWithinImage(subpixel, 3000, 4000, 0), false)
})

// SPEC-168 CA-REQ-003A — el clamp deja el rectángulo dentro de la imagen.
test('clampCropRectToImage corrige desviaciones subpíxel', () => {
  const geometry = geometryFor(3000, 4000)
  const clamped = clampCropRectToImage({ ...geometry, sx: -0.3, sy: -0.2 }, 3000, 4000)

  closeTo(clamped.sx, 0)
  closeTo(clamped.sy, 0)
  closeTo(clamped.sw, geometry.sw)
  closeTo(clamped.sh, geometry.sh)
  assertInsideImage({ ...clamped, scale: 1, displayWidth: 0, displayHeight: 0, maxOffsetX: 0, maxOffsetY: 0, offsetX: 0, offsetY: 0 }, 3000, 4000)
})

test('clampCropRectToImage nunca devuelve un rectángulo mayor que la imagen', () => {
  const geometry = geometryFor(3000, 4000)
  const clamped = clampCropRectToImage({ ...geometry, sx: -50, sw: 3500 }, 3000, 4000)

  closeTo(clamped.sw, 3000)
  closeTo(clamped.sx, 0)
  assert.ok(clamped.sx + clamped.sw <= 3000 + EPSILON)
})

// SPEC-168 REQ-002 — entradas degeneradas no producen NaN ni negativos.
test('geometría degenerada devuelve valores finitos y en cero', () => {
  for (const input of [
    { imageWidth: 0, imageHeight: 0, viewportWidth: 400, viewportHeight: 250 },
    { imageWidth: 1600, imageHeight: 1000, viewportWidth: 0, viewportHeight: 0 },
  ]) {
    const geometry = computeCropGeometry({ ...input, zoom: 1, offsetX: 0, offsetY: 0 })
    for (const value of Object.values(geometry)) {
      assert.ok(Number.isFinite(value), `valor no finito: ${value}`)
    }
    closeTo(geometry.sx, 0)
    closeTo(geometry.sy, 0)
  }
})

test('el zoom nunca baja de 1 aunque se reciba un valor menor', () => {
  const geometry = computeCropGeometry({
    imageWidth: 1600,
    imageHeight: 1000,
    viewportWidth: 400,
    viewportHeight: 250,
    zoom: 0.5,
    offsetX: 0,
    offsetY: 0,
  })
  closeTo(geometry.displayWidth, 400)
  closeTo(geometry.displayHeight, 250)
})
