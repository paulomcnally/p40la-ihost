export const CROP_ASPECT = 3 / 2
export const CROP_WIDTH = 960
export const CROP_HEIGHT = 640
export const CROP_QUALITY = 0.82
export const MAX_CROP_BYTES = 2 * 1024 * 1024

export interface CropRect {
  sx: number
  sy: number
  sw: number
  sh: number
}

/**
 * Rectángulo fuente centrado para llenar `aspect` sin deformar la imagen.
 *
 * Paisaje: recorta el eje horizontal; retrato: recorta el vertical. No redondea
 * (drawImage acepta flotantes) y devuelve ceros ante entradas inválidas para no
 * propagar NaN al canvas.
 */
export function centerCropRect(width: number, height: number, aspect: number = CROP_ASPECT): CropRect {
  if (!(width > 0) || !(height > 0) || !(aspect > 0)) {
    return { sx: 0, sy: 0, sw: 0, sh: 0 }
  }
  const current = width / height
  if (current > aspect) {
    const sh = height
    const sw = height * aspect
    return { sx: (width - sw) / 2, sy: 0, sw, sh }
  }
  if (current < aspect) {
    const sw = width
    const sh = width / aspect
    return { sx: 0, sy: (height - sh) / 2, sw, sh }
  }
  return { sx: 0, sy: 0, sw: width, sh: height }
}

/**
 * Genera en el navegador un JPEG 3:2 de 960×640 a partir de un archivo de
 * imagen. Aplica la orientación EXIF del navegador y nunca lanza: ante cualquier
 * fallo (decodificación, canvas, blob nulo o demasiado grande) devuelve null y
 * la evidencia se sube solo con el original (ADR-001, ADR-006).
 */
export async function createImageCrop(file: File): Promise<File | null> {
  let bitmap: ImageBitmap | null = null
  let objectUrl: string | null = null
  try {
    let source: CanvasImageSource | null = null
    let width = 0
    let height = 0

    if (typeof createImageBitmap === 'function') {
      try {
        bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
        source = bitmap
        width = bitmap.width
        height = bitmap.height
      } catch {
        bitmap = null
      }
    }

    if (!bitmap) {
      objectUrl = URL.createObjectURL(file)
      const image = new Image()
      image.src = objectUrl
      await image.decode()
      source = image
      width = image.naturalWidth
      height = image.naturalHeight
    }

    const rect = centerCropRect(width, height)
    if (!source || rect.sw <= 0 || rect.sh <= 0) return null

    const canvas = document.createElement('canvas')
    canvas.width = CROP_WIDTH
    canvas.height = CROP_HEIGHT
    const ctx = canvas.getContext('2d')
    if (!ctx) return null
    ctx.imageSmoothingEnabled = true
    ctx.imageSmoothingQuality = 'high'
    ctx.drawImage(source, rect.sx, rect.sy, rect.sw, rect.sh, 0, 0, CROP_WIDTH, CROP_HEIGHT)

    const blob = await new Promise<Blob | null>((resolve) => {
      canvas.toBlob(resolve, 'image/jpeg', CROP_QUALITY)
    })
    if (!blob || blob.size === 0 || blob.size > MAX_CROP_BYTES) return null
    return new File([blob], 'crop.jpg', { type: 'image/jpeg' })
  } catch {
    return null
  } finally {
    if (bitmap) bitmap.close()
    if (objectUrl) URL.revokeObjectURL(objectUrl)
  }
}
