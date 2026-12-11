import { Fragment } from 'react'
import { useI18nStore } from '../../stores/i18nStore'
import type { AutoClaimEvent } from '../../types'
import {
  claimEventMonthLabel,
  eventIntervalDays,
  hasMultipleClaimEventMonths,
  shouldShowEventGap,
  sortClaimEventsDesc,
} from '../../utils/claimEvent'
import ClaimEventCard from './ClaimEventCard'

export default function ClaimTimeline({
  autoId,
  claimId,
  events,
  onEdit,
  onDelete,
  onOpenViewer,
}: {
  autoId: number
  claimId: number
  events: AutoClaimEvent[]
  onEdit: (event: AutoClaimEvent) => void
  onDelete: (event: AutoClaimEvent) => void
  onOpenViewer: (event: AutoClaimEvent, attachmentId: number) => void
}) {
  const { t, lang } = useI18nStore()
  const sorted = sortClaimEventsDesc(events)
  const multiMonth = hasMultipleClaimEventMonths(sorted)
  let previousMonth = ''
  let previousEvent: AutoClaimEvent | null = null

  return (
    <ol className="relative space-y-3 border-l border-border/80 pl-4 sm:pl-5">
      {sorted.map((event) => {
        const month = event.event_on.slice(0, 7)
        const gap = previousEvent ? eventIntervalDays(previousEvent.event_on, event.event_on) : null
        const showMonth = multiMonth && month !== previousMonth
        const showGap = previousEvent !== null && shouldShowEventGap(gap)
        previousMonth = month
        previousEvent = event

        return (
          <Fragment key={event.id}>
            {showMonth && (
              <li className="-ml-4 mb-2 mt-4 list-none first:mt-0 sm:-ml-5">
                <span className="inline-flex items-center gap-1.5 rounded-full bg-bg px-2.5 py-1 text-xs font-semibold uppercase tracking-wide text-text-secondary ring-1 ring-border">
                  {claimEventMonthLabel(month, lang)}
                </span>
              </li>
            )}
            {showGap && gap !== null && (
              <li className="-ml-4 mb-2 list-none pl-4 sm:-ml-5 sm:pl-5">
                <span
                  aria-label={t('autos.claims.events.gap_aria').replace('{count}', String(gap))}
                  className="inline-flex items-center gap-1 rounded-full bg-primary/10 px-2.5 py-1 text-xs font-semibold text-primary"
                >
                  <span aria-hidden="true">↕</span>
                  {t('autos.claims.events.gap').replace('{count}', String(gap))}
                </span>
              </li>
            )}
            <li className="list-none">
              <ClaimEventCard
                autoId={autoId}
                claimId={claimId}
                event={event}
                onEdit={() => onEdit(event)}
                onDelete={() => onDelete(event)}
                onOpenViewer={(attachmentId) => onOpenViewer(event, attachmentId)}
              />
            </li>
          </Fragment>
        )
      })}
    </ol>
  )
}
