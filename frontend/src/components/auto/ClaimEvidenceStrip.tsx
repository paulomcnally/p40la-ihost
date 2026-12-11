import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import type { AutoClaimEventAttachment } from '../../types'
import { claimEventMediaKind } from '../../utils/claimEvent'

const MAX_THUMBNAILS = 3

export default function ClaimEvidenceStrip({
  autoId,
  claimId,
  eventId,
  attachments,
  onOpenViewer,
}: {
  autoId: number
  claimId: number
  eventId: number
  attachments: AutoClaimEventAttachment[]
  onOpenViewer: (attachmentId: number) => void
}) {
  const { t } = useI18nStore()
  if (attachments.length === 0) return null

  const images = attachments.filter((item) => claimEventMediaKind(item.mime_type, item.media_type) === 'image')
  const documents = attachments.filter((item) => claimEventMediaKind(item.mime_type, item.media_type) === 'document')
  const videos = attachments.filter((item) => claimEventMediaKind(item.mime_type, item.media_type) === 'video')
  const visibleImages = images.slice(0, MAX_THUMBNAILS)
  const hiddenImages = images.length - visibleImages.length

  return (
    <div className="mt-2 flex flex-wrap items-center gap-2">
      {visibleImages.map((item) => {
        const url = api.autos.claimEventAttachmentUrl(autoId, claimId, eventId, item.id)
        return (
          <button
            key={item.id}
            type="button"
            onClick={() => onOpenViewer(item.id)}
            aria-label={t('autos.claims.events.media.open_image').replace('{name}', item.file_name)}
            className="overflow-hidden rounded-ios-sm border border-border bg-bg transition-transform hover:scale-[1.02]"
          >
            <img
              src={url}
              alt={t('autos.claims.events.photo_alt').replace('{title}', item.file_name)}
              loading="lazy"
              decoding="async"
              width={96}
              height={96}
              className="h-16 w-16 object-cover sm:h-20 sm:w-20"
            />
          </button>
        )
      })}

      {videos.map((item) => (
        <button
          key={item.id}
          type="button"
          onClick={() => onOpenViewer(item.id)}
          aria-label={t('autos.claims.events.media.open_video').replace('{name}', item.file_name)}
          className="inline-flex min-h-[44px] max-w-full items-center gap-2 rounded-full border border-border bg-bg px-3 py-1.5 text-xs font-medium text-text transition-colors hover:bg-border"
        >
          <Icon name="film" className="h-4 w-4 shrink-0 text-text-secondary" />
          <span className="truncate">{item.file_name}</span>
        </button>
      ))}

      {documents.map((item) => {
        const url = api.autos.claimEventAttachmentUrl(autoId, claimId, eventId, item.id)
        const downloadUrl = api.autos.claimEventAttachmentUrl(autoId, claimId, eventId, item.id, true)
        return (
          <span
            key={item.id}
            className="inline-flex max-w-full items-center gap-1 rounded-full border border-border bg-bg pl-3 text-xs font-medium text-text"
          >
            <a
              href={url}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex min-h-[44px] items-center gap-2 transition-colors hover:text-primary"
              aria-label={t('autos.claims.events.media.open_document').replace('{name}', item.file_name)}
            >
              <Icon name="pdf" className="h-4 w-4 shrink-0 text-text-secondary" />
              <span className="truncate">{item.file_name}</span>
            </a>
            <a
              href={downloadUrl}
              className="inline-flex min-h-[44px] min-w-[44px] items-center justify-center rounded-full text-text-secondary transition-colors hover:text-text"
              aria-label={t('autos.claims.events.download')}
            >
              <Icon name="download" className="h-4 w-4" />
            </a>
          </span>
        )
      })}

      {hiddenImages > 0 && (
        <button
          type="button"
          onClick={() => onOpenViewer(visibleImages[visibleImages.length - 1].id)}
          aria-label={t('autos.claims.events.media.more_aria').replace('{count}', String(hiddenImages))}
          className="inline-flex min-h-[44px] items-center rounded-full border border-border bg-bg px-3 py-1.5 text-xs font-semibold text-text-secondary transition-colors hover:bg-border"
        >
          {t('autos.claims.events.media.more').replace('{count}', String(hiddenImages))}
        </button>
      )}
    </div>
  )
}
