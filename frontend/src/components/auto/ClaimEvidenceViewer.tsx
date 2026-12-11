import { useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import type { AutoClaimEventAttachment } from '../../types'
import { claimEventMediaKind } from '../../utils/claimEvent'

function focusable(container: HTMLElement | null): HTMLElement[] {
  if (!container) return []
  return Array.from(
    container.querySelectorAll<HTMLElement>('button:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])'),
  )
}

export default function ClaimEvidenceViewer({
  autoId,
  claimId,
  eventId,
  attachments,
  initialAttachmentId,
  onClose,
}: {
  autoId: number
  claimId: number
  eventId: number
  attachments: AutoClaimEventAttachment[]
  initialAttachmentId: number
  onClose: () => void
}) {
  const { t } = useI18nStore()
  const dialogRef = useRef<HTMLDivElement>(null)
  const closeRef = useRef<HTMLButtonElement>(null)
  const media = useMemo(
    () => attachments.filter((item) => ['image', 'video'].includes(claimEventMediaKind(item.mime_type, item.media_type))),
    [attachments],
  )
  const initialIndex = Math.max(0, media.findIndex((item) => item.id === initialAttachmentId))
  const [index, setIndex] = useState(initialIndex)

  const current = media[index]
  const kind = current ? claimEventMediaKind(current.mime_type, current.media_type) : 'image'
  const url = current ? api.autos.claimEventAttachmentUrl(autoId, claimId, eventId, current.id) : ''

  useEffect(() => {
    const previous = document.activeElement as HTMLElement | null
    closeRef.current?.focus()
    return () => {
      previous?.focus?.()
    }
  }, [])

  useEffect(() => {
    const handler = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault()
        onClose()
        return
      }
      if (event.key === 'ArrowRight' && media.length > 1) {
        event.preventDefault()
        setIndex((value) => (value + 1) % media.length)
        return
      }
      if (event.key === 'ArrowLeft' && media.length > 1) {
        event.preventDefault()
        setIndex((value) => (value - 1 + media.length) % media.length)
        return
      }
      if (event.key === 'Tab') {
        const items = focusable(dialogRef.current)
        if (items.length === 0) return
        const first = items[0]
        const last = items[items.length - 1]
        if (event.shiftKey && document.activeElement === first) {
          event.preventDefault()
          last.focus()
        } else if (!event.shiftKey && document.activeElement === last) {
          event.preventDefault()
          first.focus()
        }
      }
    }
    document.addEventListener('keydown', handler, true)
    return () => document.removeEventListener('keydown', handler, true)
  }, [media.length, onClose])

  if (!current) {
    return null
  }

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/70 p-3 sm:p-6">
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-label={t('autos.claims.events.viewer_label')}
        className="flex max-h-[92vh] w-full max-w-4xl flex-col overflow-hidden rounded-ios bg-card shadow-ios-lg"
      >
        <div className="flex items-center justify-between gap-3 border-b border-border p-3 sm:p-4">
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold">{current.file_name}</p>
            <p className="text-xs text-text-secondary">
              {t('autos.claims.events.viewer_position')
                .replace('{current}', String(index + 1))
                .replace('{total}', String(media.length))}
            </p>
          </div>
          <button
            ref={closeRef}
            type="button"
            onClick={onClose}
            aria-label={t('app.close')}
            className="min-h-[44px] min-w-[44px] rounded-full p-2 text-text-secondary transition-colors hover:text-text"
          >
            <Icon name="cancel" className="h-5 w-5" />
          </button>
        </div>

        <div className="flex min-h-0 flex-1 items-center justify-center bg-black/90 p-2">
          {kind === 'video' ? (
            <video
              key={current.id}
              src={url}
              controls
              playsInline
              preload="metadata"
              className="max-h-[70vh] w-full"
            >
              {t('autos.claims.events.video_unsupported')}
            </video>
          ) : (
            <img
              key={current.id}
              src={url}
              alt={t('autos.claims.events.photo_alt').replace('{title}', current.file_name)}
              loading="lazy"
              decoding="async"
              className="max-h-[70vh] w-auto max-w-full object-contain"
            />
          )}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border p-3 sm:p-4">
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => setIndex((value) => (value - 1 + media.length) % media.length)}
              disabled={media.length <= 1}
              aria-label={t('autos.claims.events.viewer_prev')}
              className="min-h-[44px] min-w-[44px] rounded-full border border-border bg-bg p-2 text-text transition-colors hover:bg-border disabled:opacity-40"
            >
              <Icon name="back" className="h-5 w-5 -rotate-90" />
            </button>
            <button
              type="button"
              onClick={() => setIndex((value) => (value + 1) % media.length)}
              disabled={media.length <= 1}
              aria-label={t('autos.claims.events.viewer_next')}
              className="min-h-[44px] min-w-[44px] rounded-full border border-border bg-bg p-2 text-text transition-colors hover:bg-border disabled:opacity-40"
            >
              <Icon name="back" className="h-5 w-5 rotate-90" />
            </button>
          </div>
          <a
            href={api.autos.claimEventAttachmentUrl(autoId, claimId, eventId, current.id, true)}
            className="inline-flex min-h-[44px] items-center gap-2 rounded-ios-sm bg-bg px-3 py-2 text-sm font-medium text-text transition-colors hover:bg-border"
          >
            <Icon name="download" className="h-4 w-4" />
            {t('autos.claims.events.download')}
          </a>
        </div>
      </div>
    </div>
  )
}
