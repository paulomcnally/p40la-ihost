import { useDeferredValue, useEffect, useMemo, useState, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { useListSearch } from '../hooks/useListSearch'
import { Icon } from '../components/Icons'
import ListSearch from '../components/ListSearch'
import SearchNoResults from '../components/SearchNoResults'
import CreateMenu from '../components/CreateMenu'
import CardMenu from '../components/CardMenu'
import DeleteModal from '../components/DeleteModal'
import LoadingSpinner from '../components/LoadingSpinner'
import InspectionStatusBadge from '../components/InspectionStatusBadge'
import EntityPhoto from '../components/EntityPhoto'
import AutoFinanceSummary from '../components/auto/AutoFinanceSummary'
import { Money } from '../components/rental/RentalUI'
import { autoColorLabel, autoSubtitle } from '../utils/auto'
import { useToast } from '../components/Toast'
import { filterBySearch } from '../utils/search'
import type { Auto, AutoInspectionAlert, AutoFinanceRow, AutoFinanceSummary as AutoFinanceSummaryData } from '../types'

export default function AutosPage() {
  const navigate = useNavigate()
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const [autos, setAutos] = useState<Auto[]>([])
  const [inspectionAlerts, setInspectionAlerts] = useState<Record<number, AutoInspectionAlert>>({})
  const [deleteTarget, setDeleteTarget] = useState<{ id: number; name: string } | null>(null)
  const [loading, setLoading] = useState(true)
  const [summary, setSummary] = useState<AutoFinanceSummaryData | null>(null)
  const [summaryLoading, setSummaryLoading] = useState(true)
  const [summaryError, setSummaryError] = useState<string | null>(null)
  const [period, setPeriod] = useState(() => {
    const now = new Date()
    return { year: now.getFullYear(), month: now.getMonth() + 1 }
  })
  const [query, setQuery] = useListSearch()
  const deferredQuery = useDeferredValue(query)

  usePageTitle(t('autos.title'))

  const loadAutos = useCallback(async () => {
    const [data, alerts] = await Promise.all([
      api.autos.list(),
      api.autos.inspectionAlerts().catch(() => [] as AutoInspectionAlert[]),
    ])
    setAutos(data || [])
    const alertMap: Record<number, AutoInspectionAlert> = {}
    for (const alert of alerts || []) alertMap[alert.auto_id] = alert
    setInspectionAlerts(alertMap)
  }, [])

  useEffect(() => {
    loadAutos().finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    let cancelled = false
    setSummaryLoading(true)
    setSummaryError(null)
    api.autos.financeSummary(period.year, period.month)
      .then((data) => {
        if (!cancelled) setSummary(data)
      })
      .catch(() => {
        if (!cancelled) {
          setSummary(null)
          setSummaryError(t('autos.finance.load_error'))
        }
      })
      .finally(() => {
        if (!cancelled) setSummaryLoading(false)
      })
    return () => { cancelled = true }
  }, [period.year, period.month, t])

  const shiftMonth = (delta: number) => {
    setPeriod((current) => {
      const date = new Date(current.year, current.month - 1 + delta, 1)
      return { year: date.getFullYear(), month: date.getMonth() + 1 }
    })
  }

  const handleDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await api.autos.delete(deleteTarget.id)
      setDeleteTarget(null)
      await loadAutos()
    } catch (err) {
      const code = (err as Error & { code?: string }).code
      showToast(code === 'auto_has_dependencies' ? t('autos.delete_dependencies') : (err as Error).message, 'error')
    }
  }, [deleteTarget, loadAutos, showToast, t])

  const searchedAutos = useMemo(
    () => filterBySearch(
      autos,
      deferredQuery,
      (auto) => [
        auto.brand,
        auto.model,
        auto.year,
        auto.placa,
        auto.vin,
        autoColorLabel(t, auto.color),
        auto.vehicle_type ? t(`autos.types.${auto.vehicle_type}`) : '',
      ],
    ),
    [autos, deferredQuery, t],
  )

  if (loading) {
    return <LoadingSpinner />
  }

  const createOptions = [
    { label: t('autos.create'), icon: 'plus', onClick: () => navigate('/autos/new') },
  ]

  const summaries = new Map<number, AutoFinanceRow>(
    (summary?.autos ?? []).map((item) => [item.auto_id, item]),
  )

  return (
    <div>
      <div className="flex items-center justify-between mb-4 sm:mb-5">
        <h2 className="text-xl sm:text-2xl font-bold">{t('autos.title')}</h2>
        <CreateMenu options={createOptions} />
      </div>
      {autos.length === 0 ? (
        <EmptyCard
          icon="vehicle"
          title={t('autos.empty_title')}
          subtitle={t('autos.empty_hint')}
        />
      ) : (
      <>
      <div className="mb-4">
        <AutoFinanceSummary
          summary={summary}
          loading={summaryLoading}
          error={summaryError}
          year={period.year}
          month={period.month}
          onPrev={() => shiftMonth(-1)}
          onNext={() => shiftMonth(1)}
        />
      </div>
      <ListSearch value={query} onChange={setQuery} resultCount={searchedAutos.length} />

      {searchedAutos.length === 0 ? (
        <SearchNoResults onClear={() => setQuery('')} />
      ) : (
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3 sm:gap-4">
        {searchedAutos.map((auto) => (
          <div
            key={auto.id}
            onClick={() => navigate(`/autos/${auto.id}`)}
            className="bg-card rounded-ios shadow-ios relative cursor-pointer overflow-hidden hover:shadow-ios-lg transition-shadow"
          >
            <CardMenu
              buttonClassName="bg-card/85 backdrop-blur-sm shadow-sm"
              options={[
                { label: t('app.edit'), icon: 'edit', onClick: () => navigate(`/autos/edit/${auto.id}`) },
                { label: t('app.delete'), icon: 'delete', danger: true, onClick: () => setDeleteTarget({ id: auto.id, name: `${auto.brand} ${auto.model}` }) },
              ]}
            />
            <div className="aspect-[16/10] w-full bg-bg">
              <EntityPhoto
                src={auto.photo_updated_at ? api.autos.photoUrl(auto.id, auto.photo_updated_at) : null}
                icon={auto.icon}
                alt={`${auto.brand} ${auto.model}`}
              />
            </div>
            <div className="p-4">
              <div className="w-11 h-11 rounded-ios bg-primary/10 text-primary flex items-center justify-center mb-3">
                <Icon name={auto.icon} className="w-6 h-6" />
              </div>
              <h3 className="font-semibold text-base truncate">{auto.brand} {auto.model}</h3>
              <p className="text-sm text-text-secondary mt-1 truncate">{autoSubtitle(t, auto)}</p>
              {summaries.get(auto.id) && (
                <div className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5 text-sm mt-2">
                  <span className="text-xs text-text-secondary">{t('autos.finance.month_net')}:</span>
                  {summaries.get(auto.id)!.net.length > 0 ? (
                    summaries.get(auto.id)!.net.map((item) => (
                      <Money key={item.currency} amount={item.amount} currency={item.currency} />
                    ))
                  ) : (
                    <span className="text-text-secondary">—</span>
                  )}
                </div>
              )}
              {inspectionAlerts[auto.id] && (
                <div className="mt-2 flex items-center gap-2">
                  <InspectionStatusBadge status={inspectionAlerts[auto.id].status} compact />
                  <span className="text-[11px] text-text-secondary truncate">
                    {inspectionAlerts[auto.id].next_due_date}
                  </span>
                </div>
              )}
            </div>
          </div>
        ))}
      </div>
      )}
      {deleteTarget && (
        <DeleteModal
          title={t('autos.delete_title')}
          subtitle={t('autos.delete_subtitle').replace('{name}', deleteTarget.name)}
          onConfirm={handleDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      )}
      </>
      )}
    </div>
  )
}

function EmptyCard({ icon, title, subtitle }: {
  icon: string; title: string; subtitle: string
}) {
  return (
    <div className="bg-card rounded-ios shadow-ios p-8 sm:p-12 text-center max-w-md mx-auto mt-8">
      <div className="w-16 h-16 mx-auto mb-5 text-primary opacity-80">
        <Icon name={icon} className="w-full h-full" />
      </div>
      <h3 className="text-lg sm:text-xl font-semibold mb-2">{title}</h3>
      <p className="text-text-secondary">{subtitle}</p>
    </div>
  )
}
