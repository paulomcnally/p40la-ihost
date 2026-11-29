export type CropGeometryInput = {
  imageWidth: number
  imageHeight: number
  viewportWidth: number
  viewportHeight: number
  zoom: number
  offsetX: number
  offsetY: number
}

export type CropGeometry = {
  scale: number
  displayWidth: number
  displayHeight: number
  maxOffsetX: number
  maxOffsetY: number
  offsetX: number
  offsetY: number
  sx: number
  sy: number
  sw: number
  sh: number
}

export type CropRect = { sx: number; sy: number; sw: number; sh: number }

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value))
}

/**
 * Geometría única para el visor (cover) y el rectángulo fuente del canvas.
 *
 * `scale` convierte píxeles de la imagen en píxeles de pantalla:
 * `max(viewportWidth / imageWidth, viewportHeight / imageHeight) * zoom`.
 *
 * El visor posiciona la imagen en `left = (viewportWidth - displayWidth) / 2 + offsetX`.
 * Invirtiendo ese mapeo, el píxel fuente del borde visible es
 * `((displayWidth - viewportWidth) / 2 - offsetX) / scale`. Negar el paréntesis
 * completo invierte el término de centrado y deja `sx`/`sy` negativos, que el
 * navegador recorta y exporta como banda negra en JPEG (SPEC-168).
 */
export function computeCropGeometry(input: CropGeometryInput): CropGeometry {
  const { imageWidth, imageHeight, viewportWidth, viewportHeight } = input
  const zoom = Math.max(1, input.zoom || 1)

  if (!(imageWidth > 0 && imageHeight > 0 && viewportWidth > 0 && viewportHeight > 0)) {
    return {
      scale: 1,
      displayWidth: 0,
      displayHeight: 0,
      maxOffsetX: 0,
      maxOffsetY: 0,
      offsetX: 0,
      offsetY: 0,
      sx: 0,
      sy: 0,
      sw: 0,
      sh: 0,
    }
  }

  const scale = Math.max(viewportWidth / imageWidth, viewportHeight / imageHeight) * zoom
  const displayWidth = imageWidth * scale
  const displayHeight = imageHeight * scale
  const maxOffsetX = Math.max(0, (displayWidth - viewportWidth) / 2)
  const maxOffsetY = Math.max(0, (displayHeight - viewportHeight) / 2)
  const offsetX = clamp(input.offsetX || 0, -maxOffsetX, maxOffsetX)
  const offsetY = clamp(input.offsetY || 0, -maxOffsetY, maxOffsetY)
  const sx = ((displayWidth - viewportWidth) / 2 - offsetX) / scale
  const sy = ((displayHeight - viewportHeight) / 2 - offsetY) / scale
  const sw = viewportWidth / scale
  const sh = viewportHeight / scale

  return {
    scale,
    displayWidth,
    displayHeight,
    maxOffsetX,
    maxOffsetY,
    offsetX,
    offsetY,
    sx,
    sy,
    sw,
    sh,
  }
}

/** Verifica que el rectángulo fuente quede dentro de la imagen, con tolerancia subpíxel. */
export function isCropRectWithinImage(
  geometry: CropGeometry,
  imageWidth: number,
  imageHeight: number,
  tolerancePx = 0.5,
): boolean {
  const tolerance = Math.max(0, tolerancePx)
  return (
    geometry.sx >= -tolerance &&
    geometry.sy >= -tolerance &&
    geometry.sx + geometry.sw <= imageWidth + tolerance &&
    geometry.sy + geometry.sh <= imageHeight + tolerance
  )
}

/** Recorta el rectángulo a los límites de la imagen conservando su tamaño cuando es posible. */
export function clampCropRectToImage(
  geometry: CropGeometry,
  imageWidth: number,
  imageHeight: number,
): CropRect {
  const sw = Math.min(geometry.sw, imageWidth)
  const sh = Math.min(geometry.sh, imageHeight)
  return {
    sx: clamp(geometry.sx, 0, imageWidth - sw),
    sy: clamp(geometry.sy, 0, imageHeight - sh),
    sw,
    sh,
  }
}
