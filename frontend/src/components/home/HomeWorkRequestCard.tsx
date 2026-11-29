import { useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import CardMenu from '../../components/CardMenu'
import MediaCarousel, { type MediaCarouselItem } from '../../components/MediaCarousel'
import type { HomeWorkRequest } from '../../types/homeWorkRequest'

// HomeWorkRequestCard monta el carrusel solo cuando la tarjeta está a ≤ 200 px
// del viewport (REQ-019): evita cientos de imágenes y reproductores WebMedia en
// una vivienda con muchos reportes. Fuera de vista deja un contenedor 3:2.
export default function HomeWorkRequestCard({
  homeId,
  item,
  onOpen,
  onEdit,
  onDelete,
}: {
  homeId: number
  item: HomeWorkRequest
  onOpen: () => void
  onEdit: () => void
  onDelete: () => void
}) {
  const { t } = useI18nStore()
  const cardRef = useRef<HTMLDivElement>(null)
  const [visible, setVisible] = useState(false)
  const attachments = item.attachments ?? []
  const hasAttachments = attachments.length > 0

  useEffect(() => {
    if (!hasAttachments) return
    const node = cardRef.current
    if (!node) return
    if (typeof IntersectionObserver === 'undefined') {
      setVisible(true)
      return
    }
    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries[0]
        if (entry) setVisible(entry.isIntersecting)
      },
      { rootMargin: '200px' },
    )
    observer.observe(node)
    return () => observer.disconnect()
  }, [hasAttachments])

  const mediaItems = useMemo<MediaCarouselItem[]>(
    () =>
      attachments.map((attachment) => ({
        id: attachment.id,
        mediaType: attachment.media_type,
        src:
          attachment.media_type === 'image'
            ? api.homeWorkRequest.previewUrl(homeId, item.id, attachment.id)
            : api.homeWorkRequest.attachmentUrl(homeId, item.id, attachment.id),
        fileName: attachment.file_name,
      })),
    [attachments, homeId, item.id],
  )

  return (
    <div
      ref={cardRef}
      className="relative bg-card rounded-ios shadow-ios p-4 hover:shadow-ios-lg transition-shadow"
    >
      <CardMenu
        options={[
          { label: t('app.edit'), icon: 'edit', onClick: onEdit },
          { label: t('app.delete'), icon: 'delete', danger: true, onClick: onDelete },
        ]}
      />
      <button type="button" onClick={onOpen} className="block w-full text-left pr-10">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-semibold">{item.title}</span>
          <span className={`text-xs font-semibold px-2 py-0.5 rounded-full ${
            item.status === 'converted'
              ? 'bg-success/10 text-success'
              : item.status === 'dismissed'
                ? 'bg-bg text-text-secondary'
                : 'bg-primary/10 text-primary'
          }`}>
            {t(`homeWorkRequest.status_${item.status}`)}
          </span>
          <span className="text-xs px-2 py-0.5 rounded-full bg-bg text-text-secondary">
            {t(`homeWorkRequest.category_${item.category}`)}
          </span>
          <span className={`text-xs px-2 py-0.5 rounded-full ${item.priority === 'high' ? 'bg-warning/10 text-warning' : 'bg-bg text-text-secondary'}`}>
            {t(`homeWorkRequest.priority_${item.priority}`)}
          </span>
        </div>
        {item.description && (
          <p className="text-sm text-text-secondary mt-1 break-words">{item.description}</p>
        )}
        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 mt-2 text-xs text-text-secondary">
          <span>{item.reported_at}</span>
          <span>{t('homeWorkRequest.attachment_count_label')}: {item.attachment_count}</span>
          {item.maintenance_id && <span>{t('homeWorkRequest.converted_link')}</span>}
        </div>
      </button>

      {hasAttachments && (
        <div className="mt-3 w-full max-w-md">
          {visible ? (
            <MediaCarousel
              items={mediaItems}
              label={`${t('homeWorkRequest.carousel_label')}: ${item.title}`}
            />
          ) : (
            <div
              aria-hidden="true"
              className="aspect-[3/2] w-full rounded-ios-sm bg-bg"
            />
          )}
        </div>
      )}
    </div>
  )
}
