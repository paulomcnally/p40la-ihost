import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../api'
import { useI18nStore } from '../stores/i18nStore'
import { useCurrencyFormatStore } from '../stores/currencyFormatStore'
import { usePageTitle } from '../hooks/usePageTitle'
import Select from '../components/Select'
import LoadingSpinner from '../components/LoadingSpinner'
import DonutChart from '../components/DonutChart'
import PensionTrendChart, { type PensionTrendPoint } from '../components/pension/PensionTrendChart'
import { Icon } from '../components/Icons'
import type { Child, PensionCategory, PensionFinanceSummary, SupportRecord, SupportRecordStatus } from '../types'

const SLICE_COLORS = [
  'rgb(var(--color-primary))',
  'rgb(var(--color-success))',
  'rgb(var(--color-warning))',
  'rgb(var(--color-danger))',
  'rgb(var(--color-accent))',
  'rgb(var(--color-text-secondary))',
]

const STATUS_TONES: Record<SupportRecordStatus, string> = {
  paid: 'bg-emerald-600/10 text-emerald-700 border-emerald-600/30 dark:text-emerald-300 dark:border-emerald-500/30',
  pending: 'bg-amber-500/10 text-amber-700 border-amber-500/30 dark:text-amber-300 dark:border-amber-500/30',
  rejected: 'bg-red-500/10 text-red-700 border-red-500/30 dark:text-red-300 dark:border-red-500/30',
}

function shiftMonth(year: number, month: number, delta: number) {
  const index = year * 12 + (month - 1) + delta
  return { year: Math.floor(index / 12), month: (index % 12) + 1 }
}

function monthKey(year: number, month: number) {
  return `${year}-${String(month).padStart(2, '0')}`
}

function formatCompact(value: number) {
  const abs = Math.abs(value)
  if (abs >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`
  if (abs >= 1_000) return `${(value / 1_000).toFixed(1)}k`
  return String(Math.round(value))
}

function Kpi({ label, value, hint, tone }: { label: string; value: string; hint?: string; tone?: string }) {
  return (
    <div className="bg-card rounded-ios shadow-ios p-4">
      <p className="text-xs text-text-secondary">{label}</p>
      <p className={`mt-1 text-lg sm:text-xl font-semibold tabular-nums ${tone ?? ''}`}>{value}</p>
      {hint && <p className="mt-1 text-xs text-text-secondary">{hint}</p>}
    </div>
  )
}

function EmptyCard({ title, subtitle, actionLabel, onAction }: { title: string; subtitle: string; actionLabel?: string; onAction?: () => void }) {
  return (
    <div className="bg-card rounded-ios shadow-ios p-8 sm:p-12 text-center max-w-md mx-auto">
      <div className="w-14 h-14 mx-auto mb-4 text-text-secondary opacity-60">
        <Icon name="chart" className="w-full h-full" />
      </div>
      <h3 className="text-lg font-semibold mb-2">{title}</h3>
      <p className="text-text-secondary text-sm">{subtitle}</p>
      {actionLabel && onAction && (
        <button
          type="button"
          onClick={onAction}
          className="mt-5 px-4 py-2.5 bg-primary text-white rounded-ios-sm hover:bg-primary-hover transition-colors min-h-[44px]"
        >
          {actionLabel}
        </button>
      )}
    </div>
  )
}

export default function PensionFinancePage() {
  const navigate = useNavigate()
  const { t, lang } = useI18nStore()
  const formatMoney = useCurrencyFormatStore((s) => s.formatMoney)
  const [searchParams, setSearchParams] = useSearchParams()
  usePageTitle(t('pensionFinance.title'))

  const now = new Date()
  const year = Number(searchParams.get('year')) || now.getFullYear()
  const month = Number(searchParams.get('month')) || now.getMonth() + 1

  const [childId, setChildId] = useState(0)
  const [categoryId, setCategoryId] = useState(0)
  const [statusFilter, setStatusFilter] = useState('')
  const [currency, setCurrency] = useState('')
  const [summary, setSummary] = useState<PensionFinanceSummary | null>(null)
  const [records, setRecords] = useState<SupportRecord[]>([])
  const [children, setChildren] = useState<Child[]>([])
  const [categories, setCategories] = useState<PensionCategory[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [reloadKey, setReloadKey] = useState(0)

  const from = shiftMonth(year, month, -11)
  const fromKey = monthKey(from.year, from.month)
  const toKey = monthKey(year, month)

  useEffect(() => {
    let cancelled = false
    Promise.all([api.children.list(), api.pensionCategories.list()])
      .then(([childList, categoryList]) => {
        if (cancelled) return
        setChildren(childList ?? [])
        setCategories(categoryList ?? [])
      })
      .catch(() => {
        if (!cancelled) setError(t('pensionFinance.load_error'))
      })
    return () => { cancelled = true }
  }, [t])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(null)
    Promise.all([
      api.pensionFinance.summary({
        from: fromKey,
        to: toKey,
        child_id: childId || undefined,
        category_id: categoryId || undefined,
        include_series: true,
      }),
      api.pensionRecords.list({ year, month, child_id: childId || undefined }),
    ])
      .then(([summaryResult, recordList]) => {
        if (cancelled) return
        setSummary(summaryResult)
        setRecords(recordList ?? [])
      })
      .catch(() => {
        if (cancelled) return
        setError(t('pensionFinance.load_error'))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [fromKey, toKey, year, month, childId, categoryId, reloadKey, t])

  useEffect(() => {
    if (!summary || summary.totals.length === 0) {
      setCurrency('')
      return
    }
    setCurrency((current) => (summary.totals.some((item) => item.currency === current) ? current : summary.totals[0].currency))
  }, [summary])

  const activeCurrency = currency || summary?.totals[0]?.currency || ''
  const total = summary?.totals.find((item) => item.currency === activeCurrency)
  const paidPercent = total && total.total > 0 ? Math.round((total.paid / total.total) * 100) : 0
  const pendingPercent = total && total.total > 0 ? Math.round((total.pending / total.total) * 100) : 0

  const trendPoints: PensionTrendPoint[] = useMemo(() => {
    const byMonth = summary?.by_month ?? []
    const points: PensionTrendPoint[] = []
    for (let offset = -11; offset <= 0; offset += 1) {
      const period = shiftMonth(year, month, offset)
      const key = monthKey(period.year, period.month)
      const row = byMonth.find((item) => item.period === key && item.currency === activeCurrency)
      points.push({
        year: period.year,
        month: period.month,
        paid: row?.paid ?? 0,
        pending: row?.pending ?? 0,
        hasData: Boolean(row),
      })
    }
    return points
  }, [summary, year, month, activeCurrency])

  const overdue = useMemo(() => {
    const byMonth = summary?.by_month ?? []
    return byMonth
      .filter((item) => item.currency === activeCurrency && item.period < toKey)
      .reduce((sum, item) => sum + item.pending, 0)
  }, [summary, activeCurrency, toKey])

  const categoryRows = useMemo(
    () => (summary?.by_category ?? []).filter((item) => item.currency === activeCurrency),
    [summary, activeCurrency],
  )
  const topCategories = categoryRows.slice(0, 5)
  const otherTotal = categoryRows.slice(5).reduce((sum, item) => sum + item.total, 0)
  const donutSegments = [
    ...topCategories.map((item, index) => ({
      label: item.category_name,
      value: item.total,
      color: SLICE_COLORS[index % SLICE_COLORS.length],
    })),
    ...(otherTotal > 0 ? [{ label: t('pensionFinance.other_categories'), value: otherTotal, color: SLICE_COLORS[5] }] : []),
  ]

  const childRows = (summary?.by_child ?? []).filter((item) => item.currency === activeCurrency)

  const childOptions = [
    { value: 0, label: t('pensionFinance.all_children') },
    ...children.map((child) => ({ value: child.id, label: `${child.first_name} ${child.last_name}`.trim() })),
  ]
  const categoryOptions = [
    { value: 0, label: t('pensionFinance.all_categories') },
    ...categories.map((category) => ({ value: category.id, label: category.name })),
  ]

  const filteredRecords = records.filter((record) => {
    if (categoryId && record.pension_category_id !== categoryId) return false
    if (statusFilter && record.status !== statusFilter) return false
    return true
  })

  const setPeriod = (nextYear: number, nextMonth: number) => {
    setSearchParams({ year: String(nextYear), month: String(nextMonth) }, { replace: true })
  }
  const prevMonth = () => {
    const next = shiftMonth(year, month, -1)
    setPeriod(next.year, next.month)
  }
  const nextMonth = () => {
    const next = shiftMonth(year, month, 1)
    setPeriod(next.year, next.month)
  }
  const recordsLink = `/pension/registros?year=${year}&month=${month}${childId ? `&child_id=${childId}` : ''}`

  if (children.length === 0 && !loading) {
    return (
      <div>
        <h2 className="text-xl sm:text-2xl font-bold mb-4">{t('pensionFinance.title')}</h2>
        <EmptyCard
          title={t('pensionFinance.empty_children')}
          subtitle={t('pensionFinance.empty_children_hint')}
          actionLabel={t('pensionFinance.create_child')}
          onAction={() => navigate('/pension/hijos/new')}
        />
      </div>
    )
  }

  if (categories.length === 0 && !loading) {
    return (
      <div>
        <h2 className="text-xl sm:text-2xl font-bold mb-4">{t('pensionFinance.title')}</h2>
        <EmptyCard
          title={t('pensionFinance.empty_categories')}
          subtitle={t('pensionFinance.empty_categories_hint')}
          actionLabel={t('pensionFinance.create_category')}
          onAction={() => navigate('/pension/categorias/new')}
        />
      </div>
    )
  }

  return (
    <div>
      <div className="flex flex-wrap items-center justify-between gap-2 mb-4 sm:mb-5">
        <div>
          <h2 className="text-xl sm:text-2xl font-bold">{t('pensionFinance.title')}</h2>
          <p className="text-sm text-text-secondary">{t('pensionFinance.registered_part_note')}</p>
        </div>
        <div className="flex items-center gap-1 bg-card rounded-ios shadow-ios px-2 py-1">
          <button onClick={prevMonth} className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-bg transition-colors" aria-label={t('pensionFinance.previous_month')}>
            <Icon name="chevron" className="w-4 h-4 rotate-180" />
          </button>
          <span className="text-sm font-semibold min-w-28 text-center">
            {t(`months.${month}`)} {year}
          </span>
          <button onClick={nextMonth} className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-bg transition-colors" aria-label={t('pensionFinance.next_month')}>
            <Icon name="chevron" className="w-4 h-4" />
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 mb-4">
        <Select options={childOptions} value={childId} onChange={(value) => setChildId(Number(value))} searchable placeholder={t('pensionFinance.filters_child')} />
        <Select options={categoryOptions} value={categoryId} onChange={(value) => setCategoryId(Number(value))} searchable placeholder={t('pensionFinance.filters_category')} />
      </div>

      {error && !summary ? (
        <div className="bg-card rounded-ios shadow-ios p-6 text-center">
          <p className="text-sm text-danger">{error}</p>
          <button type="button" onClick={() => setReloadKey((value) => value + 1)} className="mt-3 px-4 py-2 rounded-ios-sm border border-border hover:bg-bg min-h-[44px]">
            {t('pensionFinance.retry')}
          </button>
        </div>
      ) : loading && !summary ? (
        <div className="space-y-4">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
            {[0, 1, 2, 3].map((key) => <div key={key} className="h-24 bg-card rounded-ios shadow-ios animate-pulse" />)}
          </div>
          <div className="h-64 bg-card rounded-ios shadow-ios animate-pulse" />
          <div className="h-64 bg-card rounded-ios shadow-ios animate-pulse" />
        </div>
      ) : !summary || summary.records_count === 0 ? (
        <EmptyCard
          title={t('pensionFinance.empty_month')}
          subtitle={t('pensionFinance.empty_month_hint')}
          actionLabel={t('pensionFinance.previous_month')}
          onAction={prevMonth}
        />
      ) : (
        <div className="space-y-4">
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
            <Kpi label={t('pensionFinance.kpi_registered')} value={`${activeCurrency} ${formatMoney(total?.total ?? 0)}`} />
            <Kpi label={t('pensionFinance.kpi_paid')} value={`${activeCurrency} ${formatMoney(total?.paid ?? 0)}`} hint={`${paidPercent}%`} tone="text-emerald-600 dark:text-emerald-400" />
            <Kpi label={t('pensionFinance.kpi_pending')} value={`${activeCurrency} ${formatMoney(total?.pending ?? 0)}`} tone="text-amber-600 dark:text-amber-400" />
            <Kpi label={t('pensionFinance.kpi_overdue')} value={`${activeCurrency} ${formatMoney(overdue)}`} tone="text-red-600 dark:text-red-400" />
          </div>

          {summary.totals.length > 1 && (
            <div className="bg-card rounded-ios shadow-ios p-4">
              <p className="text-xs text-text-secondary mb-2">{t('pensionFinance.mixed_currency_note')}</p>
              <Select
                options={summary.totals.map((item) => ({ value: item.currency, label: item.currency }))}
                value={activeCurrency}
                onChange={(value) => setCurrency(String(value))}
              />
            </div>
          )}

          <div className="bg-card rounded-ios shadow-ios p-4 sm:p-5">
            <div className="flex items-center justify-between gap-2 mb-1">
              <h3 className="text-sm font-semibold uppercase tracking-wide text-text-secondary">{t('pensionFinance.month_status')}</h3>
              <span className="text-xs text-text-secondary">{paidPercent}% {t('pensionFinance.status_paid')}</span>
            </div>
            <div className="h-3 rounded-full bg-bg overflow-hidden flex" role="img" aria-label={t('pensionFinance.month_status')}>
              <div className="h-full bg-emerald-600 dark:bg-emerald-500" style={{ width: `${paidPercent}%` }} />
              <div className="h-full bg-amber-500" style={{ width: `${pendingPercent}%` }} />
            </div>
            <div className="flex flex-wrap gap-x-4 gap-y-1 mt-2 text-xs text-text-secondary">
              <span className="inline-flex items-center gap-1.5"><span className="w-2 h-2 rounded-full bg-emerald-600 dark:bg-emerald-500" />{t('pensionFinance.status_paid')}: {activeCurrency} {formatMoney(total?.paid ?? 0)}</span>
              <span className="inline-flex items-center gap-1.5"><span className="w-2 h-2 rounded-full bg-amber-500" />{t('pensionFinance.status_pending')}: {activeCurrency} {formatMoney(total?.pending ?? 0)}</span>
              {(total?.rejected ?? 0) > 0 && (
                <span className="inline-flex items-center gap-1.5"><span className="w-2 h-2 rounded-full bg-red-500" />{t('pensionFinance.status_rejected')}: {activeCurrency} {formatMoney(total?.rejected ?? 0)}</span>
              )}
            </div>
          </div>

          <div className="bg-card rounded-ios shadow-ios p-4 sm:p-5">
            <h3 className="text-sm font-semibold uppercase tracking-wide text-text-secondary mb-2">{t('pensionFinance.trend_title')}</h3>
            <PensionTrendChart points={trendPoints} currency={activeCurrency} />
          </div>

          <div className="bg-card rounded-ios shadow-ios p-4 sm:p-5">
            <h3 className="text-sm font-semibold uppercase tracking-wide text-text-secondary mb-3">{t('pensionFinance.category_title')}</h3>
            {categoryRows.length === 0 ? (
              <p className="text-sm text-text-secondary">{t('pensionFinance.empty_filters')}</p>
            ) : (
              <div className="flex flex-col sm:flex-row gap-5">
                <div className="flex items-center justify-center sm:justify-start">
                  <DonutChart segments={donutSegments} size={150} thickness={18} centerValue={`${activeCurrency} ${formatCompact(total?.total ?? 0)}`} />
                </div>
                <ul className="flex-1 space-y-2">
                  {topCategories.map((item, index) => {
                    const percent = total && total.total > 0 ? Math.round((item.total / total.total) * 100) : 0
                    return (
                      <li key={item.pension_category_id}>
                        <button
                          type="button"
                          onClick={() => setCategoryId(item.pension_category_id)}
                          className="w-full text-left group"
                        >
                          <span className="flex items-center justify-between gap-3 text-sm">
                            <span className="inline-flex items-center gap-2 min-w-0">
                              <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ background: SLICE_COLORS[index % SLICE_COLORS.length] }} />
                              <span className="truncate group-hover:text-primary">{item.category_name}</span>
                            </span>
                            <span className="tabular-nums shrink-0">{activeCurrency} {formatMoney(item.total)} · {percent}%</span>
                          </span>
                          <span className="mt-1 block h-1.5 rounded-full bg-bg overflow-hidden">
                            <span className="block h-full rounded-full" style={{ width: `${percent}%`, background: SLICE_COLORS[index % SLICE_COLORS.length] }} />
                          </span>
                        </button>
                      </li>
                    )
                  })}
                  {otherTotal > 0 && (
                    <li className="flex items-center justify-between text-sm text-text-secondary">
                      <span>{t('pensionFinance.other_categories')}</span>
                      <span className="tabular-nums">{activeCurrency} {formatMoney(otherTotal)}</span>
                    </li>
                  )}
                </ul>
              </div>
            )}
          </div>

          <div className="bg-card rounded-ios shadow-ios p-4 sm:p-5">
            <h3 className="text-sm font-semibold uppercase tracking-wide text-text-secondary mb-3">{t('pensionFinance.child_title')}</h3>
            {childRows.length === 0 ? (
              <p className="text-sm text-text-secondary">{t('pensionFinance.empty_filters')}</p>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
                {childRows.map((child) => {
                  const childPercent = child.total > 0 ? Math.round((child.paid / child.total) * 100) : 0
                  const childRecords = records.filter((record) => record.child_id === child.child_id)
                  const topCategory = childRecords.reduce<Record<string, number>>((acc, record) => {
                    acc[record.category_name] = (acc[record.category_name] ?? 0) + record.amount
                    return acc
                  }, {})
                  const topName = Object.entries(topCategory).sort((a, b) => b[1] - a[1])[0]?.[0] ?? '—'
                  return (
                    <button
                      key={`${child.child_id}-${child.currency}`}
                      type="button"
                      onClick={() => setChildId(child.child_id)}
                      className="text-left rounded-ios-sm border border-border p-3 hover:bg-bg transition-colors min-h-[44px]"
                    >
                      <p className="font-semibold truncate">{child.child_name}</p>
                      <p className="text-lg font-semibold tabular-nums mt-1">{activeCurrency} {formatMoney(child.total)}</p>
                      <p className="text-xs text-text-secondary mt-1">{childPercent}% {t('pensionFinance.status_paid')} · {topName}</p>
                    </button>
                  )
                })}
              </div>
            )}
          </div>

          <div className="bg-card rounded-ios shadow-ios p-4 sm:p-5">
            <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
              <h3 className="text-sm font-semibold uppercase tracking-wide text-text-secondary">{t('pensionFinance.detail_title')}</h3>
              <button type="button" onClick={() => navigate(recordsLink)} className="text-sm text-primary hover:underline min-h-[44px]">
                {t('pensionFinance.view_all_records')}
              </button>
            </div>
            <div className="mb-3 max-w-xs">
              <Select
                options={[
                  { value: '', label: t('pensionFinance.all_statuses') },
                  { value: 'paid', label: t('pensionFinance.status_paid') },
                  { value: 'pending', label: t('pensionFinance.status_pending') },
                  { value: 'rejected', label: t('pensionFinance.status_rejected') },
                ]}
                value={statusFilter}
                onChange={(value) => setStatusFilter(String(value))}
              />
            </div>
            {filteredRecords.length === 0 ? (
              <p className="text-sm text-text-secondary">{t('pensionFinance.empty_filters')}</p>
            ) : (
              <div className="space-y-2">
                {filteredRecords.map((record) => (
                  <div key={record.id} className="flex flex-wrap items-center justify-between gap-2 rounded-ios-sm border border-border p-3">
                    <div className="min-w-0">
                      <p className="font-medium truncate">{record.category_name}</p>
                      <p className="text-xs text-text-secondary">
                        {record.child_name}
                        {record.paid_at ? ` · ${new Date(record.paid_at).toLocaleDateString(lang, { day: '2-digit', month: 'short', year: 'numeric' })}` : ''}
                      </p>
                    </div>
                    <div className="flex items-center gap-3">
                      <span className="font-semibold tabular-nums">{record.currency} {formatMoney(record.amount)}</span>
                      <span className={`text-xs px-2.5 py-1 rounded-full border font-medium ${STATUS_TONES[record.status]}`}>
                        {t(`pensionFinance.status_${record.status}`)}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
