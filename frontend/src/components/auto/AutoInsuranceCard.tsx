import CardMenu from '../CardMenu'
import { Icon } from '../Icons'
import { useI18nStore } from '../../stores/i18nStore'
import type { ReactNode } from 'react'
import type { AutoService } from '../../types'
import { policyCountdown, telHref } from '../../utils/policyCountdown'

type Props = {
  autoId: number
  item: AutoService
  cost?: { yearTotal: number; lastPayment?: number; lastPaymentDate?: string }
  money: (amount: number, currencyId: number) => string
  today?: Date
  onEdit: (item: AutoService) => void
  onDelete: (item: AutoService) => void
  onClaim?: (item: AutoService) => void
}

type DetailRow = {
  key: string
  label: string
  value: ReactNode
  nowrap?: boolean
}

const chipClass = 'inline-flex items-center rounded-full border px-2 py-0.5 text-sm whitespace-nowrap shrink-0'

function chipToneClass(tone: 'warning' | 'success' | 'neutral' | 'danger'): string {
  switch (tone) {
    case 'success':
      return 'border-success/40 bg-success/10 text-text'
    case 'danger':
      return 'border-danger/40 bg-danger/10 text-text'
    case 'neutral':
      return 'border-border bg-bg text-text-secondary'
    default:
      return 'border-warning/40 bg-warning/10 text-text'
  }
}

// AutoInsuranceCard muestra una póliza en una sola columna, en modo lectura.
export default function AutoInsuranceCard({ autoId, item, cost, money, onEdit, onDelete, onClaim, today }: Props) {
  const { t, lang } = useI18nStore()
  const countdown = policyCountdown(item.end_date, lang, today)
  const isExpired = Boolean(countdown?.expired)
  const isDestination = item.scope === 'auto' && item.service_auto_id === autoId
  const policyNumber = item.policy_number?.trim() ?? ''
  const insurerNumber = item.insurer_number?.trim() ?? ''
  const certificate = item.certificate?.trim() ?? ''
  const startDate = item.start_date?.trim() ?? ''
  const endDate = item.end_date?.trim() ?? ''

  const rows: DetailRow[] = []
  if (policyNumber) {
    rows.push({ key: 'policy', label: t('services.policy_number'), value: policyNumber })
  }
  if (insurerNumber) {
    const href = telHref(insurerNumber)
    rows.push({
      key: 'insurer',
      label: t('services.insurer_number'),
      value: href ? (
        <a
          href={href}
          className="inline-flex items-center gap-1.5 text-primary underline-offset-2 hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/40 rounded-sm"
          aria-label={t('autos.insurance.call_insurer').replace('{name}', item.institution_name || item.service_name)}
        >
          <Icon name="phone" className="h-4 w-4 flex-shrink-0" />
          {insurerNumber}
        </a>
      ) : insurerNumber,
    })
  }
  if (certificate) {
    rows.push({ key: 'certificate', label: t('services.certificate'), value: certificate })
  }
  if (startDate || endDate) {
    const validity = startDate ? `${startDate}${endDate ? ` → ${endDate}` : ''}` : endDate
    rows.push({ key: 'validity', label: t('autos.insurance_validity'), value: validity, nowrap: true })
  }
  if (cost) {
    rows.push({ key: 'year_cost', label: t('autos.insurance_year_cost'), value: money(cost.yearTotal, item.currency_id), nowrap: true })
    if (cost.lastPayment !== undefined) {
      const paidAt = cost.lastPaymentDate ? ` · ${cost.lastPaymentDate.slice(0, 10)}` : ''
      rows.push({
        key: 'last_payment',
        label: t('autos.insurance_last_payment'),
        value: `${money(cost.lastPayment, item.currency_id)}${paidAt}`,
        nowrap: true,
      })
    }
  }

  return (
    <article className="rounded-ios-sm border border-border bg-bg p-3 sm:p-4">
      <div className="flex items-start gap-3">
        <div
          aria-hidden
          className={`flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-ios ${
            item.active ? 'bg-primary/10 text-primary' : 'bg-card text-text-secondary'
          }`}
        >
          <Icon name={item.icon_key || 'other'} className="h-4 w-4" />
        </div>
        <div className="min-w-0 flex-1">
          <h3 className="line-clamp-2 break-words text-pretty text-sm font-semibold leading-snug">{item.service_name}</h3>
          <div className="mt-1 flex flex-wrap items-center gap-1.5">
            <span className={`${chipClass} ${chipToneClass(item.coverage_type === 'full_cover' ? 'success' : 'warning')}`}>
              {t(item.coverage_type === 'full_cover' ? 'services.coverage_full' : 'services.coverage_third_party')}
            </span>
            {!item.active && (
              <span className={`${chipClass} ${chipToneClass('neutral')}`}>{t('services.inactive')}</span>
            )}
            {countdown && (
              <span
                className={`${chipClass} ${chipToneClass(countdown.tone)}`}
                title={t('autos.insurance.expires_on').replace('{date}', endDate)}
                aria-label={t('autos.insurance.expires_on').replace('{date}', endDate)}
              >
                {countdown.text}
              </span>
            )}
            {isExpired && (
              <span className={`${chipClass} ${chipToneClass('danger')}`}>{t('services.expired')}</span>
            )}
          </div>
        </div>
        <CardMenu
          inline
          size="lg"
          options={[
            ...(onClaim ? [{ label: t('autos.claims.add'), icon: 'shield', onClick: () => onClaim(item) }] : []),
            { label: t('app.edit'), icon: 'edit', onClick: () => onEdit(item) },
            {
              label: t('app.delete'),
              icon: 'delete',
              danger: true,
              disabled: isDestination,
              hint: isDestination ? t('autos.insurance_locked_hint') : undefined,
              onClick: () => onDelete(item),
            },
          ]}
        />
      </div>

      <p className="mt-3 flex flex-wrap items-baseline gap-x-1.5 gap-y-0.5">
        <span className="whitespace-nowrap text-lg font-semibold tabular-nums">
          {money(item.suggested_amount, item.currency_id)}
        </span>
        <span className="whitespace-nowrap text-sm text-text-secondary">
          {t(item.frequency === 'monthly' ? 'frequency.monthly' : 'frequency.yearly')}
        </span>
      </p>

      {rows.length > 0 && (
        <dl className="mt-2 space-y-1.5 border-t border-border pt-2">
          {rows.map((row) => (
            <div key={row.key} className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
              <dt className="text-sm text-text-secondary">{row.label}</dt>
              <dd
                className={`ml-auto text-right text-sm font-medium ${
                  row.nowrap ? 'whitespace-nowrap tabular-nums' : 'break-all'
                }`}
              >
                {row.value}
              </dd>
            </div>
          ))}
        </dl>
      )}

      {isDestination && (
        <div role="note" className="mt-3 flex gap-2 rounded-ios-sm border border-warning/40 bg-warning/5 p-3">
          <span aria-hidden className="mt-0.5 flex-shrink-0 text-warning">
            <Icon name="warning" className="h-4 w-4" />
          </span>
          <p className="text-sm text-text">{t('autos.insurance_locked_hint')}</p>
        </div>
      )}
    </article>
  )
}
