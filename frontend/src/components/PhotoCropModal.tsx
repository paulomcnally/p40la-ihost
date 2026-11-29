import { useCallback, useEffect, useRef, useState } from 'react'
import { useI18nStore } from '../stores/i18nStore'
import {
  clampCropRectToImage,
  computeCropGeometry,
  isCropRectWithinImage,
} from '../utils/photoCrop'
import { Icon } from './Icons'

type Offset = { x: number; y: number }

export default function PhotoCropModal({
  file,
  aspect,
  outputWidth = 1200,
  onCancel,
  onCropped,
}: {
  file: File
  aspect: number
  outputWidth?: number
  onCancel: () => void
  onCropped: (file: File) => void
}) {
  const { t } = useI18nStore()
  const [src, setSrc] = useState('')
  const [natural, setNatural] = useState({ width: 0, height: 0 })
  const [viewport, setViewport] = useState({ width: 0, height: 0 })
  const [zoom, setZoom] = useState(1)
  const [offset, setOffset] = useState<Offset>({ x: 0, y: 0 })
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const viewportRef = useRef<HTMLDivElement>(null)
  const imgRef = useRef<HTMLImageElement>(null)
  const dragRef = useRef<{ startX: number; startY: number; originX: number; originY: number } | null>(null)

  useEffect(() => {
    const url = URL.createObjectURL(file)
    setSrc(url)
    return () => URL.revokeObjectURL(url)
  }, [file])

  useEffect(() => {
    const el = viewportRef.current
    if (!el) return
    const measure = () => setViewport({ width: el.clientWidth, height: el.clientHeight })
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const geometry = computeCropGeometry({
    imageWidth: natural.width,
    imageHeight: natural.height,
    viewportWidth: viewport.width,
    viewportHeight: viewport.height,
    zoom,
    offsetX: offset.x,
    offsetY: offset.y,
  })
  const maxX = geometry.maxOffsetX
  const maxY = geometry.maxOffsetY

  useEffect(() => {
    setOffset((current) => {
      const x = Math.max(-maxX, Math.min(maxX, current.x))
      const y = Math.max(-maxY, Math.min(maxY, current.y))
      return x === current.x && y === current.y ? current : { x, y }
    })
  }, [maxX, maxY])

  const clamp = useCallback((x: number, y: number): Offset => ({
    x: Math.max(-maxX, Math.min(maxX, x)),
    y: Math.max(-maxY, Math.min(maxY, y)),
  }), [maxX, maxY])

  const handlePointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!viewport.width) return
    e.currentTarget.setPointerCapture(e.pointerId)
    dragRef.current = {
      startX: e.clientX,
      startY: e.clientY,
      originX: offset.x,
      originY: offset.y,
    }
  }

  const handlePointerMove = (e: React.PointerEvent<HTMLDivElement>) => {
    const drag = dragRef.current
    if (!drag) return
    setOffset(clamp(drag.originX + e.clientX - drag.startX, drag.originY + e.clientY - drag.startY))
  }

  const handlePointerUp = (e: React.PointerEvent<HTMLDivElement>) => {
    dragRef.current = null
    if (e.currentTarget.hasPointerCapture(e.pointerId)) {
      e.currentTarget.releasePointerCapture(e.pointerId)
    }
  }

  const handleApply = async () => {
    const image = imgRef.current
    if (!image || !viewport.width || !viewport.height || !natural.width) return
    setSaving(true)
    setError('')
    try {
      if (!isCropRectWithinImage(geometry, natural.width, natural.height, 0.5)) {
        setError(t('photo.invalid'))
        return
      }
      const source = clampCropRectToImage(geometry, natural.width, natural.height)

      const canvas = document.createElement('canvas')
      canvas.width = outputWidth
      canvas.height = Math.round(outputWidth / aspect)
      const ctx = canvas.getContext('2d')
      if (!ctx) throw new Error('canvas')
      ctx.imageSmoothingQuality = 'high'
      ctx.drawImage(
        image,
        source.sx, source.sy, source.sw, source.sh,
        0, 0, canvas.width, canvas.height,
      )
      const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.9))
      if (!blob) throw new Error('blob')
      onCropped(new File([blob], 'photo.jpg', { type: 'image/jpeg' }))
    } catch {
      setError(t('photo.invalid'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 z-[70] flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true" aria-labelledby="photo-crop-title">
      <div className="flex max-h-[92vh] w-full max-w-lg flex-col rounded-ios bg-card shadow-ios">
        <div className="flex items-center justify-between gap-3 border-b border-border p-4">
          <h3 id="photo-crop-title" className="text-lg font-bold">{t('photo.crop_title')}</h3>
          <button
            type="button"
            onClick={onCancel}
            className="rounded-full p-2 text-text-secondary transition-colors hover:text-text"
            aria-label={t('app.cancel')}
          >
            <Icon name="cancel" className="h-5 w-5" />
          </button>
        </div>

        <div className="flex-1 space-y-4 overflow-y-auto p-4">
          <div
            ref={viewportRef}
            className="relative w-full touch-none select-none overflow-hidden rounded-ios bg-black cursor-grab active:cursor-grabbing"
            style={{ aspectRatio: String(aspect) }}
            onPointerDown={handlePointerDown}
            onPointerMove={handlePointerMove}
            onPointerUp={handlePointerUp}
            onPointerCancel={handlePointerUp}
          >
            {src && (
              <img
                ref={imgRef}
                src={src}
                alt=""
                draggable={false}
                onLoad={(e) => setNatural({
                  width: e.currentTarget.naturalWidth,
                  height: e.currentTarget.naturalHeight,
                })}
                onError={() => setError(t('photo.invalid'))}
                className="pointer-events-none absolute max-w-none"
                style={{
                  width: geometry.displayWidth > 0 ? geometry.displayWidth : undefined,
                  height: geometry.displayHeight > 0 ? geometry.displayHeight : undefined,
                  left: (viewport.width - geometry.displayWidth) / 2 + geometry.offsetX,
                  top: (viewport.height - geometry.displayHeight) / 2 + geometry.offsetY,
                  opacity: geometry.displayWidth > 0 ? 1 : 0,
                }}
              />
            )}
            <div className="pointer-events-none absolute inset-0 border-2 border-white/80" />
            <div className="pointer-events-none absolute inset-x-0 top-1/3 border-t border-white/35" />
            <div className="pointer-events-none absolute inset-x-0 top-2/3 border-t border-white/35" />
            <div className="pointer-events-none absolute inset-y-0 left-1/3 border-l border-white/35" />
            <div className="pointer-events-none absolute inset-y-0 left-2/3 border-l border-white/35" />
          </div>

          <div>
            <label className="mb-1 block text-sm font-medium" htmlFor="photo-zoom">
              {t('photo.zoom')}
            </label>
            <input
              id="photo-zoom"
              type="range"
              min={1}
              max={3}
              step={0.01}
              value={zoom}
              onChange={(e) => setZoom(Number(e.target.value))}
              className="w-full accent-primary"
            />
          </div>

          <p className="text-xs text-text-secondary">{t('photo.crop_hint')}</p>
          {error && <p className="text-sm text-danger">{error}</p>}
        </div>

        <div className="flex justify-end gap-3 border-t border-border p-4">
          <button
            type="button"
            onClick={onCancel}
            className="flex min-h-[44px] items-center gap-2 rounded-ios-sm bg-bg px-4 py-2 text-text transition-colors hover:bg-border"
          >
            <Icon name="cancel" className="h-4 w-4" />
            {t('app.cancel')}
          </button>
          <button
            type="button"
            onClick={handleApply}
            disabled={saving || !natural.width}
            className="flex min-h-[44px] items-center gap-2 rounded-ios-sm bg-primary px-4 py-2 text-white transition-colors hover:bg-primary-hover disabled:opacity-50"
          >
            <Icon name="save" className="h-4 w-4" />
            {saving ? t('app.saving') : t('photo.apply')}
          </button>
        </div>
      </div>
    </div>
  )
}
