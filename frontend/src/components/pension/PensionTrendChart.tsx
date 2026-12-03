import { useI18nStore } from '../../stores/i18nStore'
import { formatCurrency } from '../../utils/currency'

export interface PensionTrendPoint {
  year: number
  month: number
  paid: number
  pending: number
  hasData: boolean
}

const PAID_COLOR = 'rgb(var(--color-success))'
const PENDING_COLOR = 'rgb(var(--color-warning))'

function formatCompact(value: number): string {
  const abs = Math.abs(value)
  if (abs >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (abs >= 1_000) return `${(value / 1_000).toFixed(1)}k`
  return String(Math.round(value))
}

function niceMax(value: number): number {
  if (value <= 0) return 1
  const exponent = Math.floor(Math.log10(value))
  const base = Math.pow(10, exponent)
  const scaled = value / base
  const nice = scaled <= 1 ? 1 : scaled <= 2 ? 2 : scaled <= 5 ? 5 : 10
  return nice * base
}

// PensionTrendChart dibuja 12 meses de pensión con pagado y pendiente
// apilados. SVG propio, sin dependencias (SPEC-182).
export default function PensionTrendChart({ points, currency }: { points: PensionTrendPoint[]; currency: string }) {
  const { t } = useI18nStore()
  const width = 720
  const height = 240
  const pad = { top: 14, right: 8, bottom: 30, left: 48 }
  const chartW = width - pad.left - pad.right
  const chartH = height - pad.top - pad.bottom
  const max = niceMax(Math.max(0, ...points.map((point) => point.paid + point.pending)))
  const groupW = chartW / Math.max(points.length, 1)
  const barW = Math.min(22, groupW * 0.55)
  const y = (value: number) => pad.top + chartH - (value / max) * chartH
  const ticks = [0, max / 2, max]

  return (
    <div>
      <div className="flex items-center gap-4 mb-2 text-xs text-text-secondary">
        <span className="inline-flex items-center gap-1.5">
          <span className="w-2.5 h-2.5 rounded-sm" style={{ background: PAID_COLOR }} />
          {t('pensionFinance.status_paid')}
        </span>
        <span className="inline-flex items-center gap-1.5">
          <span className="w-2.5 h-2.5 rounded-sm" style={{ background: PENDING_COLOR }} />
          {t('pensionFinance.status_pending')}
        </span>
      </div>
      <svg viewBox={`0 0 ${width} ${height}`} className="w-full h-auto" role="img" aria-label={t('pensionFinance.trend_title')}>
        {ticks.map((tick) => (
          <g key={tick}>
            <line x1={pad.left} x2={width - pad.right} y1={y(tick)} y2={y(tick)} stroke="rgb(var(--color-border))" strokeWidth={1} />
            <text x={pad.left - 6} y={y(tick) + 3} textAnchor="end" fontSize={9} fill="rgb(var(--color-text-secondary))">
              {formatCompact(tick)}
            </text>
          </g>
        ))}

        {points.map((point, index) => {
          const center = pad.left + index * groupW + groupW / 2
          const paidH = Math.max(0, (point.paid / max) * chartH)
          const pendingH = Math.max(0, (point.pending / max) * chartH)
          const label = t(`months.${point.month}`).slice(0, 3)
          return (
            <g key={`${point.year}-${point.month}`}>
              {point.hasData ? (
                <>
                  <rect x={center - barW / 2} y={pad.top + chartH - paidH} width={barW} height={paidH} rx={2} fill={PAID_COLOR}>
                    <title>{`${label} ${point.year} · ${t('pensionFinance.status_paid')}: ${currency} ${formatCurrency(point.paid)}`}</title>
                  </rect>
                  <rect
                    x={center - barW / 2}
                    y={pad.top + chartH - paidH - pendingH}
                    width={barW}
                    height={pendingH}
                    rx={2}
                    fill={PENDING_COLOR}
                  >
                    <title>{`${label} ${point.year} · ${t('pensionFinance.status_pending')}: ${currency} ${formatCurrency(point.pending)}`}</title>
                  </rect>
                </>
              ) : (
                <line
                  x1={center - barW / 2}
                  x2={center + barW / 2}
                  y1={pad.top + chartH}
                  y2={pad.top + chartH}
                  stroke="rgb(var(--color-border))"
                  strokeWidth={3}
                  strokeDasharray="4 4"
                />
              )}
              <text x={center} y={height - 10} textAnchor="middle" fontSize={9} fill="rgb(var(--color-text-secondary))">
                {label}
              </text>
            </g>
          )
        })}
      </svg>
    </div>
  )
}
