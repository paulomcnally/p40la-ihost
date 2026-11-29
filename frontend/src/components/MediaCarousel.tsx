import { useCallback, useEffect, useRef, useState } from 'react'
import { Icon } from './Icons'
import { useI18nStore } from '../stores/i18nStore'

export interface MediaCarouselItem {
  id: number
  mediaType: 'image' | 'video'
  src: string
  fileName: string
}

// MediaCarousel muestra una sola diapositiva a la vez, sin autoplay. Solo monta
// el medio activo (REQ-001, REQ-004, REQ-012): las imágenes inactivas no se
// descargan y los videos inactivos no crean reproductores.
export default function MediaCarousel({
  items,
  label,
  className = '',
}: {
  items: MediaCarouselItem[]
  label: string
  className?: string
}) {
  const { t } = useI18nStore()
  const [index, setIndex] = useState(0)
  const [failed, setFailed] = useState<Record<number, boolean>>({})
  const pointer = useRef<{ x: number; y: number; pointerId: number } | null>(null)
  const total = items.length

  useEffect(() => {
    setIndex((current) => Math.min(current, Math.max(0, total - 1)))
  }, [total])

  const goTo = useCallback(
    (delta: number) => {
      setIndex((current) => Math.min(total - 1, Math.max(0, current + delta)))
    },
    [total],
  )

  if (total === 0) return null

  const activeIndex = Math.min(index, total - 1)
  const active = items[activeIndex]
  const position = activeIndex + 1
  const hasMany = total > 1
  const isVideo = active.mediaType === 'video'
  const activeFailed = failed[active.id] === true

  const markFailed = (id: number) => {
    setFailed((current) => ({ ...current, [id]: true }))
  }

  const isInteractiveTarget = (target: EventTarget | null) => {
    if (!(target instanceof HTMLElement)) return false
    return target.tagName === 'VIDEO' || target.tagName === 'BUTTON'
  }

  const handlePointerDown = (event: React.PointerEvent<HTMLDivElement>) => {
    if (isInteractiveTarget(event.target)) return
    pointer.current = { x: event.clientX, y: event.clientY, pointerId: event.pointerId }
    event.currentTarget.setPointerCapture?.(event.pointerId)
  }

  const handlePointerUp = (event: React.PointerEvent<HTMLDivElement>) => {
    const start = pointer.current
    pointer.current = null
    if (!start || !hasMany || isInteractiveTarget(event.target)) return
    const dx = event.clientX - start.x
    const dy = event.clientY - start.y
    if (Math.abs(dx) >= 40 && Math.abs(dx) > Math.abs(dy)) {
      goTo(dx < 0 ? 1 : -1)
    }
  }

  const handleKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
    if (event.target instanceof HTMLVideoElement) return
    if (event.key === 'ArrowLeft') {
      event.preventDefault()
      goTo(-1)
    } else if (event.key === 'ArrowRight') {
      event.preventDefault()
      goTo(1)
    }
  }

  const pauseOtherVideos = (event: React.SyntheticEvent<HTMLVideoElement>) => {
    const current = event.currentTarget
    document.querySelectorAll('video').forEach((video) => {
      if (video !== current) video.pause()
    })
  }

  const slideLabel = t(isVideo ? 'homeWorkRequest.carousel_video' : 'homeWorkRequest.carousel_image')
    .replace('{current}', String(position))
    .replace('{total}', String(total))

  return (
    <div
      role="group"
      aria-roledescription={t('homeWorkRequest.carousel_role')}
      aria-label={label}
      tabIndex={0}
      onKeyDown={handleKeyDown}
      className={`relative aspect-[3/2] w-full overflow-hidden rounded-ios-sm bg-bg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary ${className}`}
    >
      <div
        aria-live="polite"
        aria-atomic="false"
        className="h-full w-full"
        style={{ touchAction: 'pan-y' }}
        onPointerDown={handlePointerDown}
        onPointerUp={handlePointerUp}
      >
        <div
          role="group"
          aria-roledescription={t('homeWorkRequest.slide_role')}
          aria-label={slideLabel}
          className="h-full w-full"
        >
          {activeFailed ? (
            <div className="flex h-full w-full flex-col items-center justify-center gap-1.5 bg-bg px-4 text-center text-text-secondary">
              <Icon name={isVideo ? 'film' : 'camera'} className="h-8 w-8" />
              <span className="text-xs">{t('homeWorkRequest.media_unsupported')}</span>
              <span className="max-w-full truncate text-xs font-medium">{active.fileName}</span>
            </div>
          ) : isVideo ? (
            <video
              key={active.id}
              src={active.src}
              controls
              playsInline
              preload="none"
              className="h-full w-full bg-black object-cover"
              aria-label={active.fileName}
              onPlay={pauseOtherVideos}
              onError={() => markFailed(active.id)}
            />
          ) : (
            <img
              src={active.src}
              alt=""
              loading="lazy"
              decoding="async"
              width={960}
              height={640}
              className="h-full w-full object-cover"
              onError={() => markFailed(active.id)}
            />
          )}
        </div>
      </div>

      {hasMany && (
        <>
          <button
            type="button"
            aria-label={t('homeWorkRequest.carousel_prev')}
            disabled={activeIndex === 0}
            onClick={() => goTo(-1)}
            className="absolute left-2 top-1/2 flex h-11 w-11 -translate-y-1/2 items-center justify-center rounded-full bg-black/55 text-white transition-colors hover:bg-black/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white disabled:cursor-not-allowed disabled:opacity-40"
          >
            <Icon name="chevron" className="h-6 w-6 rotate-180" />
          </button>
          <button
            type="button"
            aria-label={t('homeWorkRequest.carousel_next')}
            disabled={activeIndex === total - 1}
            onClick={() => goTo(1)}
            className="absolute right-2 top-1/2 flex h-11 w-11 -translate-y-1/2 items-center justify-center rounded-full bg-black/55 text-white transition-colors hover:bg-black/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white disabled:cursor-not-allowed disabled:opacity-40"
          >
            <Icon name="chevron" className="h-6 w-6" />
          </button>
          <span
            aria-hidden="true"
            className="absolute right-2 top-2 rounded-full bg-black/55 px-2 py-1 text-xs text-white"
          >
            {t('homeWorkRequest.carousel_position')
              .replace('{current}', String(position))
              .replace('{total}', String(total))}
          </span>
        </>
      )}
    </div>
  )
}
