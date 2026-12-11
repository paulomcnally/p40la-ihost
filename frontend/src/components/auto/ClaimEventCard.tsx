import { useState } from 'react'
import CardMenu from '../CardMenu'
import ClaimEvidenceStrip from './ClaimEvidenceStrip'
import { useI18nStore } from '../../stores/i18nStore'
import type { AutoClaimEvent } from '../../types'
import { claimEventDateLabel } from '../../utils/claimEvent'

const CLAMP_THRESHOLD = 180

export default function ClaimEventCard({
  autoId,
  claimId,
  event,
  onEdit,
  onDelete,
  onOpenViewer,
}: {
  autoId: number
  claimId: number
  event: AutoClaimEvent
  onEdit: () => void
  onDelete: () => void
  onOpenViewer: (attachmentId: number) => void
}) {
  const { t, lang } = useI18nStore()
  const [expanded, setExpanded] = useState(false)
  const canCollapse = event.description.trim().length > CLAMP_THRESHOLD

  return (
    <section className="relative rounded-ios-sm border border-border bg-bg p-3 sm:p-4">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <time
            dateTime={event.event_on}
            className="inline-flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wide text-text-secondary"
          >
            <span className="h-1.5 w-1.5 rounded-full bg-primary" aria-hidden="true" />
            {claimEventDateLabel(event.event_on, lang)}
          </time>
          <h4 className="mt-1 break-words text-base font-semibold">{event.title}</h4>
        </div>
        <div className="flex justify-end">
          <CardMenu
            inline
            size="lg"
            options={[
              { label: t('app.edit'), icon: 'edit', onClick: onEdit },
              { label: t('app.delete'), icon: 'delete', danger: true, onClick: onDelete },
            ]}
          />
        </div>
      </div>

      {event.description && (
        <div className="mt-2">
          <p
            className={`whitespace-pre-line break-words text-sm text-text-secondary ${
              !expanded && canCollapse ? 'line-clamp-3' : ''
            }`}
          >
            {event.description}
          </p>
          {canCollapse && (
            <button
              type="button"
              onClick={() => setExpanded((value) => !value)}
              className="mt-1 min-h-[32px] text-xs font-semibold text-primary transition-colors hover:text-primary-hover"
              aria-expanded={expanded}
            >
              {expanded ? t('autos.claims.events.show_less') : t('autos.claims.events.show_more')}
            </button>
          )}
        </div>
      )}

      <ClaimEvidenceStrip
        autoId={autoId}
        claimId={claimId}
        eventId={event.id}
        attachments={event.attachments ?? []}
        onOpenViewer={onOpenViewer}
      />
    </section>
  )
}
