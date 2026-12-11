import { useNavigate } from 'react-router-dom'
import CardMenu from '../CardMenu'
import { useI18nStore } from '../../stores/i18nStore'
import ClaimStatusBadge from './ClaimStatusBadge'
import type { AutoClaim } from '../../types'
import { claimDaysInProgress, claimDaysInProgressText, claimTitle } from '../../utils/autoClaim'

const chipClass = 'inline-flex items-center rounded-full border px-2 py-0.5 text-sm whitespace-nowrap shrink-0'

export default function AutoClaimCard({
  autoId,
  claim,
  money,
  onEdit,
  onDelete,
}: {
  autoId: number
  claim: AutoClaim
  money: (amount: number, currencyId: number) => string
  onEdit: (claim: AutoClaim) => void
  onDelete: (claim: AutoClaim) => void
}) {
  const { t } = useI18nStore()
  const navigate = useNavigate()
  const title = claimTitle(claim)
  const policy = claim.policy_number?.trim()
  const days = claim.status === 'in_progress' ? claimDaysInProgress(claim.submitted_on) : null
  const daysText = days !== null ? claimDaysInProgressText(days, t) : null
  const daysLabel = daysText
    ? `${t('autos.claims.days.label')}: ${daysText} · ${t('autos.claims.detail.submitted_on')}: ${claim.submitted_on}`
    : undefined

  const open = () => navigate(`/autos/${autoId}/claims/${claim.id}`)

  return (
    <article
      role="button"
      tabIndex={0}
      onClick={open}
      onKeyDown={(event) => {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault()
          open()
        }
      }}
      className="relative cursor-pointer rounded-ios-sm border border-border bg-bg p-3 pr-12 transition-colors hover:border-primary/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/40"
    >
      <div className="flex flex-wrap items-center gap-1.5">
        <ClaimStatusBadge status={claim.status} compact />
        {daysText && (
          <span
            className={`${chipClass} border-info/30 bg-info/10 text-info`}
            title={daysLabel}
            aria-label={daysLabel}
          >
            {daysText}
          </span>
        )}
        <span className={`${chipClass} ${claim.coverage_type === 'full_cover' ? 'border-success/40 bg-success/10 text-text' : 'border-warning/40 bg-warning/10 text-text'}`}>
          {t(claim.coverage_type === 'full_cover' ? 'services.coverage_full' : 'services.coverage_third_party')}
        </span>
        {claim.repair_count > 0 && (
          <span className="text-xs text-text-secondary">
            {t('autos.claims.repairs.count').replace('{count}', String(claim.repair_count))}
          </span>
        )}
      </div>

      <h3 className="mt-2 break-words text-sm font-semibold leading-snug">{title}</h3>
      <p className="mt-0.5 break-words text-sm text-text-secondary">
        {claim.service_name}
        {claim.institution_name ? ` · ${claim.institution_name}` : ''}
      </p>
      <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-0.5 text-xs text-text-secondary">
        <span>{t('autos.claims.detail.occurred_on')}: {claim.occurred_on}</span>
        {policy && <span className="break-all">{policy}</span>}
      </div>
      {claim.claimed_amount > 0 && (
        <p className="mt-2 text-sm font-semibold tabular-nums">
          {t('autos.claims.fields.claimed_amount')}: {money(claim.claimed_amount, claim.currency_id)}
        </p>
      )}

      <CardMenu
        options={[
          { label: t('app.edit'), icon: 'edit', onClick: () => onEdit(claim) },
          { label: t('app.delete'), icon: 'delete', danger: true, onClick: () => onDelete(claim) },
        ]}
      />
    </article>
  )
}
