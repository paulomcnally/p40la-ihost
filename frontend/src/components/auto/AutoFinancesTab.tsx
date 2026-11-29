import { useEffect, useState } from 'react'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { Money } from '../rental/RentalUI'
import Select from '../Select'
import LoadingSpinner from '../LoadingSpinner'
import { FinanceBars, type MonthPoint } from '../home/HomeFinanceCharts'
import type { AutoFinanceDetail, AutoFinanceMoney } from '../../types'

function amountOf(items: AutoFinanceMoney[] | undefined, currency: string): number {
  return items?.find((item) => item.currency === currency)?.amount ?? 0
}

function pickCurrency(data: AutoFinanceDetail): string {
  let best = ''
  let bestIncome = 0
  let fallback = ''
  let bestActivity = -1
  for (const currency of data.currencies) {
    const income = data.months.reduce((sum, month) => sum + amountOf(month.income, currency), 0)
    const activity = data.months.reduce(
      (sum, month) => sum + amountOf(month.income, currency) + amountOf(month.expenses, currency),
      0,
    )
    if (income > bestIncome) {
      best = currency
      bestIncome = income
    }
    if (activity > bestActivity) {
      fallback = currency
      bestActivity = activity
    }
  }
  return best || fallback
}

function Kpi({ label, children, strong = false }: { label: string; children: React.ReactNode; strong?: boolean }) {
  return (
    <div className={`rounded-ios-sm bg-bg/60 px-3 py-2 ${strong ? 'ring-1 ring-border' : ''}`}>
      <p className="text-xs text-text-secondary">{label}</p>
      <p className={`mt-0.5 tabular-nums ${strong ? 'text-base font-semibold' : 'text-sm font-medium'}`}>{children}</p>
    </div>
  )
}

// AutoFinancesTab muestra el mes elegido y la serie de 12 meses de un vehículo.
export default function AutoFinancesTab({ autoId }: { autoId: number }) {
  const { t } = useI18nStore()
  const [period, setPeriod] = useState(() => {
    const now = new Date()
    return { year: now.getFullYear(), month: now.getMonth() + 1 }
  })
  const [data, setData] = useState<AutoFinanceDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [currency, setCurrency] = useState('')
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(null)
    api.autos.financeDetail(autoId, period.year, period.month)
      .then((result) => {
        if (!cancelled) setData(result)
      })
      .catch(() => {
        if (!cancelled) {
          setData(null)
          setError(t('autos.finance.load_error'))
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [autoId, period.year, period.month, reloadKey, t])

  useEffect(() => {
    if (!data) return
    if (data.currencies.length === 0) {
      setCurrency('')
      return
    }
    setCurrency((current) => (data.currencies.includes(current) ? current : pickCurrency(data)))
  }, [data])

  const shiftMonth = (delta: number) => {
    setPeriod((current) => {
      const date = new Date(current.year, current.month - 1 + delta, 1)
      return { year: date.getFullYear(), month: date.getMonth() + 1 }
    })
  }

  if (loading && !data) return <LoadingSpinner />

  if (error && !data) {
    return (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-5">
        <p className="text-sm text-danger">{error}</p>
        <button
          type="button"
          onClick={() => setReloadKey((value) => value + 1)}
          className="mt-3 px-4 py-2 rounded-ios-sm border border-border hover:bg-bg min-h-[44px]"
        >
          {t('autos.finance.retry')}
        </button>
      </div>
    )
  }

  if (!data) return null

  const points: MonthPoint[] = data.months.map((month) => ({
    year: month.year,
    month: month.month,
    income: amountOf(month.income, currency),
    expenses: amountOf(month.expenses, currency),
  }))
  const currencyOptions = data.currencies.map((code) => ({ value: code, label: code }))
  const amountNode = (items: AutoFinanceMoney[]) => (
    currency
      ? <Money amount={amountOf(items, currency)} currency={currency} />
      : <span className="text-text-secondary">—</span>
  )

  return (
    <div className="space-y-4">
      <section className="bg-card rounded-ios shadow-ios p-4 sm:p-5 space-y-3">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="min-w-0">
            <h3 className="font-semibold">{t('autos.finance.detail_title')}</h3>
            <p className="text-xs text-text-secondary mt-0.5 max-w-2xl">{t('autos.finance.detail_criteria')}</p>
          </div>
          <div className="flex items-center gap-2 shrink-0">
            {currencyOptions.length > 1 && (
              <div className="w-24">
                <Select
                  options={currencyOptions}
                  value={currency}
                  onChange={(value) => setCurrency(String(value))}
                  placeholder={t('autos.finance.currency')}
                />
              </div>
            )}
            <button
              type="button"
              onClick={() => shiftMonth(-1)}
              aria-label={t('autos.finance.prev_month')}
              className="w-9 h-9 rounded-ios-sm border border-border hover:bg-bg flex items-center justify-center text-lg leading-none"
            >
              ‹
            </button>
            <span className="text-sm font-medium min-w-[112px] text-center">
              {t(`months.${data.month}`)} {data.year}
            </span>
            <button
              type="button"
              onClick={() => shiftMonth(1)}
              aria-label={t('autos.finance.next_month')}
              className="w-9 h-9 rounded-ios-sm border border-border hover:bg-bg flex items-center justify-center text-lg leading-none"
            >
              ›
            </button>
          </div>
        </div>

        <div className="grid grid-cols-2 lg:grid-cols-5 gap-2">
          <Kpi label={t('autos.finance.income')}>{amountNode(data.income)}</Kpi>
          <Kpi label={t('autos.finance.expenses')}>{amountNode(data.expenses)}</Kpi>
          <Kpi label={t('autos.finance.net')} strong>{amountNode(data.net)}</Kpi>
          <Kpi label={t('autos.finance.pending_income')}>{amountNode(data.pending_income)}</Kpi>
          <Kpi label={t('autos.finance.pending_expenses')}>{amountNode(data.pending_expenses)}</Kpi>
        </div>
      </section>

      <section className="bg-card rounded-ios shadow-ios p-4 sm:p-5">
        <h3 className="font-semibold mb-3">{t('autos.finance.series_title')}</h3>
        {currency ? (
          <FinanceBars points={points} currency={currency} />
        ) : (
          <p className="text-sm text-text-secondary py-4 text-center">{t('autos.finance.no_data')}</p>
        )}
      </section>
    </div>
  )
}
