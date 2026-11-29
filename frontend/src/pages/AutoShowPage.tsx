import { useEffect, useState, useCallback } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { api } from '../api'
import { useCurrencyFormatStore } from '../stores/currencyFormatStore'
import { useAppStore } from '../stores/appStore'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { Icon } from '../components/Icons'
import DeleteModal from '../components/DeleteModal'
import LoadingSpinner from '../components/LoadingSpinner'
import AddInsuranceModal from '../components/AddInsuranceModal'
import AutoRentalModal from '../components/AutoRentalModal'
import CardMenu from '../components/CardMenu'
import Tabs from '../components/Tabs'
import MaintenanceModal from '../components/MaintenanceModal'
import InspectionModal from '../components/InspectionModal'
import IgnoreInspectionModal from '../components/IgnoreInspectionModal'
import InspectionStatusBadge from '../components/InspectionStatusBadge'
import { useToast } from '../components/Toast'
import AutoFinancesTab from '../components/auto/AutoFinancesTab'
import EntityPhoto from '../components/EntityPhoto'
import type {
  Auto,
  AutoService,
  AutoRental,
  AutoMaintenance,
  AutoMaintenanceList,
  AutoInspection,
  AutoInspectionList,
} from '../types'
import { resolveCurrency } from '../utils/currency'
import { autoSubtitle } from '../utils/auto'

type TabKey = 'seguros' | 'mantenimientos' | 'inspecciones' | 'alquileres' | 'finanzas'

type ServiceCost = {
  yearTotal: number
  lastPayment?: number
  lastPaymentDate?: string
}

export default function AutoShowPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const [searchParams, setSearchParams] = useSearchParams()
  const tabParam = searchParams.get('tab')
  const tab: TabKey =
    tabParam === 'seguros' || tabParam === 'mantenimientos' || tabParam === 'inspecciones' || tabParam === 'alquileres' || tabParam === 'finanzas' ? tabParam : 'finanzas'
  const setTab = (key: TabKey) => {
    const next = new URLSearchParams(searchParams)
    next.set('tab', key)
    setSearchParams(next, { replace: false })
  }
  const formatMoney = useCurrencyFormatStore(s => s.formatMoney)
  const { currencies, loadCurrencies } = useAppStore()
  const currencyLabel = (currencyId: number) => {
    const resolved = resolveCurrency(currencies, { id: currencyId })
    return resolved.symbol || resolved.code
  }
  const [auto, setAuto] = useState<Auto | null>(null)
  const [insurance, setInsurance] = useState<AutoService[]>([])
  const [serviceCosts, setServiceCosts] = useState<Record<number, ServiceCost>>({})
  const [rentals, setRentals] = useState<AutoRental[]>([])
  const [showRentalModal, setShowRentalModal] = useState(false)
  const [editRental, setEditRental] = useState<AutoRental | null>(null)
  const [deleteRentalTarget, setDeleteRentalTarget] = useState<AutoRental | null>(null)
  const [maintenances, setMaintenances] = useState<AutoMaintenanceList | null>(null)
  const [inspections, setInspections] = useState<AutoInspectionList | null>(null)
  const [loading, setLoading] = useState(true)
  const [showAddModal, setShowAddModal] = useState(false)
  const [editInsurance, setEditInsurance] = useState<AutoService | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<{ serviceId: number; serviceName: string } | null>(null)
  const [showMaintenanceModal, setShowMaintenanceModal] = useState(false)
  const [deleteMaintenanceTarget, setDeleteMaintenanceTarget] = useState<AutoMaintenance | null>(null)
  const [showInspectionModal, setShowInspectionModal] = useState(false)
  const [showIgnoreModal, setShowIgnoreModal] = useState(false)

  const [deleteInspectionTarget, setDeleteInspectionTarget] = useState<AutoInspection | null>(null)


  const loadAuto = useCallback(async () => {
    const data = await api.autos.get(Number(id))
    setAuto(data)
  }, [id])

  const loadInsurance = useCallback(async () => {
    const data = await api.autos.listServices(Number(id))
    setInsurance(data || [])
    const year = new Date().getFullYear()
    const costs: Record<number, ServiceCost> = {}
    await Promise.all((data || []).map(async (item) => {
      const bills = await api.bills.list(item.service_id).catch(() => [])
      const yearTotal = (bills || [])
        .filter((bill) => bill.year === year)
        .reduce((sum, bill) => sum + bill.amount, 0)
      const paid = (bills || [])
        .filter((bill) => bill.status === 'paid')
        .sort((a, b) => {
          const aDate = a.paid_at || `${a.year}-${String(a.month).padStart(2, '0')}`
          const bDate = b.paid_at || `${b.year}-${String(b.month).padStart(2, '0')}`
          return bDate.localeCompare(aDate)
        })[0]
      costs[item.service_id] = {
        yearTotal,
        lastPayment: paid?.amount,
        lastPaymentDate: paid?.paid_at || undefined,
      }
    }))
    setServiceCosts(costs)
  }, [id])

  const loadMaintenances = useCallback(async () => {
    const data = await api.autos.listMaintenances(Number(id))
    setMaintenances(data)
  }, [id])

  const loadInspections = useCallback(async () => {
    const data = await api.autos.listInspections(Number(id))
    setInspections(data)
  }, [id])

  const loadRentals = useCallback(async () => {
    const data = await api.autos.listRentals(Number(id))
    setRentals(data || [])
  }, [id])

  useEffect(() => {
    loadCurrencies()
    Promise.all([loadAuto(), loadInsurance(), loadMaintenances(), loadInspections(), loadRentals()])
      .finally(() => setLoading(false))
  }, [])

  usePageTitle(auto ? `${auto.brand} ${auto.model}` : null)

  const handleAddInsurance = useCallback(async () => {
    await loadInsurance()
    setShowAddModal(false)
  }, [loadInsurance])

  const handleRemoveInsurance = useCallback(async () => {
    if (!deleteTarget) return
    await api.autos.removeService(Number(id), deleteTarget.serviceId)
    setDeleteTarget(null)
    loadInsurance()
  }, [deleteTarget, id, loadInsurance])

  const handleMaintenanceSaved = useCallback(() => {
    setShowMaintenanceModal(false)
    loadMaintenances()
  }, [loadMaintenances])

  const handleRemoveMaintenance = useCallback(async () => {
    if (!deleteMaintenanceTarget) return
    await api.autos.deleteMaintenance(Number(id), deleteMaintenanceTarget.id)
    setDeleteMaintenanceTarget(null)
    loadMaintenances()
  }, [deleteMaintenanceTarget, id, loadMaintenances])

  const handleInspectionSaved = useCallback(() => {
    setShowInspectionModal(false)
    loadInspections()
  }, [loadInspections])

  const handleIgnoreSaved = useCallback(() => {
    setShowIgnoreModal(false)
    loadInspections()
    showToast(t('autos.inspections.ignore_success'), 'success')
  }, [loadInspections, showToast, t])

  const pendingInspectionYears: number[] = (() => {
    if (!auto || !inspections) return []
    const currentYear = new Date().getFullYear()
    const completed = new Set<number>([
      ...(inspections.schedule.approved_years || []),
      ...(inspections.schedule.ignored_years || []),
    ])
    const years: number[] = []
    for (let year = inspections.schedule.first_due_year; year <= currentYear; year++) {
      if (!completed.has(year)) years.push(year)
    }
    return years
  })()

  const handleRentalSaved = useCallback(() => {
    setShowRentalModal(false)
    setEditRental(null)
    loadRentals()
  }, [loadRentals])

  const handleRemoveRental = useCallback(async () => {
    if (!deleteRentalTarget) return
    await api.autos.deleteRental(Number(id), deleteRentalTarget.id)
    setDeleteRentalTarget(null)
    loadRentals()
  }, [deleteRentalTarget, id, loadRentals])

  const handleRemoveInspection = useCallback(async () => {
    if (!deleteInspectionTarget) return
    await api.autos.deleteInspection(Number(id), deleteInspectionTarget.id)
    setDeleteInspectionTarget(null)
    loadInspections()
  }, [deleteInspectionTarget, id, loadInspections])

  if (loading) return <LoadingSpinner />
  if (!auto) return <div className="text-center text-text-secondary p-8">Auto no encontrado</div>

  const groupedByInstitution = insurance.reduce((acc, item) => {
    const key = item.institution_name || 'Sin institución'
    if (!acc[key]) acc[key] = []
    acc[key].push(item)
    return acc
  }, {} as Record<string, AutoService[]>)

  return (
    <div>
      <div className="relative bg-card rounded-ios shadow-ios overflow-hidden mb-6">
        <CardMenu
          buttonClassName="bg-card/85 backdrop-blur-sm shadow-sm"
          options={[
            { label: t('app.edit'), icon: 'edit', onClick: () => navigate(`/autos/edit/${auto.id}`) },
          ]}
        />
        <div className="grid grid-cols-1 sm:grid-cols-[minmax(0,0.9fr)_minmax(0,1.1fr)]">
          <div className="relative aspect-[16/10] w-full overflow-hidden bg-bg sm:aspect-auto sm:min-h-[260px]">
            <div className="absolute inset-0">
              <EntityPhoto
                src={auto.photo_updated_at ? api.autos.photoUrl(auto.id, auto.photo_updated_at) : null}
                icon={auto.icon}
                alt={`${auto.brand} ${auto.model}`}
              />
            </div>
          </div>
          <div className="min-w-0 p-4 sm:p-6 sm:pr-14">
            <h2 className="text-xl sm:text-2xl font-bold break-words">{auto.brand} {auto.model}</h2>
            <p className="text-text-secondary mt-1 break-words">{autoSubtitle(t, auto)}</p>
            {(auto.motor || auto.chasis || auto.vin) && (
              <div className="mt-3 space-y-1 text-sm text-text-secondary">
                {auto.motor && (
                  <p className="break-words"><span className="font-medium">{t('autos.motor')}:</span> {auto.motor}</p>
                )}
                {auto.chasis && (
                  <p className="break-words"><span className="font-medium">{t('autos.chasis')}:</span> {auto.chasis}</p>
                )}
                {auto.vin && (
                  <p className="break-words"><span className="font-medium">{t('autos.vin')}:</span> {auto.vin}</p>
                )}
              </div>
            )}
          </div>
        </div>
      </div>

      <Tabs<TabKey>
        id="auto-tabs"
        className="mb-4"
        value={tab}
        onChange={setTab}
        items={[
          { key: 'finanzas', label: t('autos.tabs.finances'), icon: 'chart' },
          { key: 'alquileres', label: t('autos.tabs.rentals'), icon: 'key', count: rentals.length },
          { key: 'mantenimientos', label: t('autos.tabs.maintenances'), icon: 'wrench', count: maintenances?.items.length ?? 0 },
          { key: 'inspecciones', label: t('autos.tabs.inspections'), icon: 'calendar', count: inspections?.items.length ?? 0,
            dot: inspections && inspections.schedule.status !== 'ok'
              ? (inspections.schedule.status === 'overdue' ? 'danger' : 'warning')
              : undefined },
          { key: 'seguros', label: t('autos.tabs.insurance'), icon: 'insurance', count: insurance.length },
        ]}
      />

      {tab === 'seguros' && (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
        <div className="flex justify-end mb-4">
          <CardMenu
            inline
            options={[
              { label: t('autos.insurance.add'), icon: 'plus', onClick: () => setShowAddModal(true) },
            ]}
          />
        </div>

        {insurance.length === 0 ? (
          <div className="text-center py-8">
            <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
              <Icon name="insurance" className="w-full h-full" />
            </div>
            <p className="text-text-secondary">No hay seguros asociados</p>
          </div>
        ) : (
          <div className="space-y-4">
            {Object.entries(groupedByInstitution).map(([instName, items]) => (
              <div key={instName}>
                <div className="flex items-center gap-2 mb-2 min-w-0">
                  <Icon name="building" className="w-4 h-4 text-text-secondary flex-shrink-0" />
                  <span className="text-sm font-semibold text-text-secondary truncate">{instName}</span>
                  <span className="text-xs bg-gray-100 text-gray-600 px-2 py-0.5 rounded-full dark:bg-[#2c2c2e] dark:text-gray-400 flex-shrink-0">{items.length}</span>
                </div>
                <div className="space-y-2">
                  {items.map((item) => {
                    const isExpired = item.end_date && new Date(item.end_date) < new Date()
                    const isDestination = item.scope === 'auto' && item.service_auto_id === auto.id
                    return (
<div
                        key={item.id}
                        className={`relative rounded-ios-sm border border-border p-3 ${
                          !item.active ? 'bg-gray-50 opacity-60 dark:bg-[#2c2c2e]' : 'bg-bg'
                        }`}
                      >
                        <div className="flex items-center gap-3">
                          <div className={`w-9 h-9 rounded-ios flex items-center justify-center flex-shrink-0 ${
                            item.active ? 'bg-primary/10 text-primary' : 'bg-gray-200 text-gray-400 dark:bg-[#2c2c2e] dark:text-gray-500'
                          }`}>
                            <Icon name={item.icon_key || 'other'} className="w-5 h-5" />
                          </div>
                          <div className="flex-1 min-w-0">
                            <p className="font-medium text-sm truncate">{item.service_name}</p>
                            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 mt-0.5">
                              <span className={`text-xs font-semibold px-2 py-0.5 rounded-full ${
                                item.coverage_type === 'full_cover' ? 'bg-green-100 text-green-700 dark:bg-green-900/40 dark:text-green-300' : 'bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-300'
                              }`}>
                                {item.coverage_type === 'full_cover' ? 'Full Cover' : 'Daños a terceros'}
                              </span>
                              <span className="text-xs text-text-secondary break-all">Póliza: {item.policy_number}</span>
                              <span className="text-xs text-text-secondary break-all">Aseguradora: {item.insurer_number}</span>
                              {item.certificate && (
                                <span className="text-xs text-text-secondary break-all">Certificado: {item.certificate}</span>
                              )}
                              {!item.active && (
                                <span className="text-xs font-semibold px-2 py-0.5 rounded-full bg-gray-200 text-gray-600 dark:bg-[#2c2c2e] dark:text-gray-400">
                                  Inactivo
                                </span>
                              )}
                              {isExpired && (
                                <span className="text-xs font-semibold px-2 py-0.5 rounded-full bg-red-100 text-red-700 dark:bg-red-900/40 dark:text-red-300">
                                  Vencido
                                </span>
                              )}
                            </div>
                            {isDestination && (
                              <p className="text-xs text-text-secondary mt-1">
                                {t('autos.insurance_locked_hint')}
                              </p>
                            )}
                          </div>
                          <div className="text-right shrink-0 min-w-0 max-w-[45%] pr-8">
                            <p className="text-sm font-semibold break-words">{formatMoney(item.suggested_amount, currencyLabel(item.currency_id))}</p>
                            <p className="text-xs text-text-secondary">{item.frequency === 'monthly' ? 'Mensual' : 'Anual'}</p>
                            {serviceCosts[item.service_id] && (
                              <div className="text-xs text-text-secondary mt-1 space-y-0.5">
                                <p>
                                  {t('autos.insurance_year_cost')}: {formatMoney(serviceCosts[item.service_id].yearTotal, currencyLabel(item.currency_id))}
                                </p>
                                {serviceCosts[item.service_id].lastPayment !== undefined && (
                                  <p>
                                    {t('autos.insurance_last_payment')}: {formatMoney(serviceCosts[item.service_id].lastPayment || 0, currencyLabel(item.currency_id))}
                                    {serviceCosts[item.service_id].lastPaymentDate ? ` · ${serviceCosts[item.service_id].lastPaymentDate?.slice(0, 10)}` : ''}
                                  </p>
                                )}
                              </div>
                            )}
                            {item.start_date && (
                              <p className="text-xs text-text-secondary mt-0.5 break-words">
                                {item.start_date}{item.end_date ? ` → ${item.end_date}` : ''}
                              </p>
                            )}
                          </div>
                          <CardMenu
                            options={[
                              { label: t('app.edit'), icon: 'edit', onClick: () => setEditInsurance(item) },
                              {
                                label: t('app.delete'),
                                icon: 'delete',
                                danger: true,
                                disabled: isDestination,
                                hint: isDestination ? t('autos.insurance_locked_hint') : undefined,
                                onClick: () => setDeleteTarget({ serviceId: item.service_id, serviceName: item.service_name }),
                              },
                            ]}
                          />
                        </div>
                      </div>
                    )
                  })}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
      )}

      {tab === 'alquileres' && (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
        <div className="flex justify-end mb-4">
          <CardMenu
            inline
            options={[
              {
                label: t('autos.rentals.add'),
                icon: 'plus',
                onClick: () => {
                  setEditRental(null)
                  setShowRentalModal(true)
                },
              },
            ]}
          />
        </div>

        {rentals.length === 0 ? (
          <div className="text-center py-8">
            <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
              <Icon name="key" className="w-full h-full" />
            </div>
            <p className="text-text-secondary">{t('autos.rentals.empty')}</p>
          </div>
        ) : (
          <div className="space-y-2">
            {rentals.map((rental) => (
              <div key={rental.id} className="relative rounded-ios-sm border border-border p-3 bg-bg">
                <CardMenu
                  options={[
                    {
                      label: t('app.edit'),
                      icon: 'edit',
                      onClick: () => {
                        setEditRental(rental)
                        setShowRentalModal(true)
                      },
                    },
                    {
                      label: t('app.delete'),
                      icon: 'delete',
                      danger: true,
                      onClick: () => setDeleteRentalTarget(rental),
                    },
                  ]}
                />
                <div className="flex items-center gap-3 pr-10">
                  <div className="w-9 h-9 rounded-ios bg-primary/10 text-primary flex items-center justify-center flex-shrink-0">
                    <Icon name="key" className="w-5 h-5" />
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="font-medium text-sm">
                      {rental.start_date} → {rental.end_date}
                      <span className="text-xs text-text-secondary ml-2">
                        {rental.days} {t('autos.rentals.days_short')}
                      </span>
                    </p>
                    <p className="text-xs text-text-secondary truncate">
                      {rental.tenant || t('autos.rentals.no_tenant')}
                      {rental.notes ? ` · ${rental.notes}` : ''}
                    </p>
                  </div>
                  <div className="text-right shrink-0">
                    <p className="text-sm font-semibold">{formatMoney(rental.total, currencyLabel(rental.currency_id))}</p>
                    <span className={`text-xs font-semibold px-2 py-0.5 rounded-full ${
                      rental.status === 'paid'
                        ? 'bg-success/20 text-green-800 dark:text-green-400'
                        : 'bg-warning/20 text-yellow-800 dark:text-yellow-400'
                    }`}>
                      {t(`bills.status_${rental.status}`)}
                    </span>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
      )}

      {tab === 'mantenimientos' && (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
        <div className="flex justify-end mb-4">
          <CardMenu
            inline
            options={[
              { label: t('autos.maintenances.add'), icon: 'plus', onClick: () => setShowMaintenanceModal(true) },
            ]}
          />
        </div>

        {maintenances && (maintenances.latest_mileage > 0 || maintenances.totals_by_currency.length > 0) && (
          <div className="flex flex-wrap items-center gap-x-4 gap-y-1 mb-4 text-sm text-text-secondary">
            <span>
              {t('autos.maintenances.latest_mileage')}:{' '}
              <strong className="text-text">{maintenances.latest_mileage.toLocaleString()} km</strong>
            </span>
            {maintenances.totals_by_currency.map((total) => (
              <span key={total.currency_id}>
                {t('autos.maintenances.total')}:{' '}
                <strong className="text-text">{formatMoney(total.total, currencyLabel(total.currency_id))}</strong>
              </span>
            ))}
          </div>
        )}

        {(maintenances?.items.length ?? 0) === 0 ? (
          <div className="text-center py-8">
            <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
              <Icon name="wrench" className="w-full h-full" />
            </div>
            <p className="text-text-secondary">{t('autos.maintenances.empty')}</p>
            <p className="text-sm text-text-secondary mt-1">{t('autos.maintenances.empty_hint')}</p>
          </div>
        ) : (
          <div className="space-y-2">
            {maintenances?.items.map((item) => (
              <div key={item.id} className="relative rounded-ios-sm border border-border p-3 pr-12 bg-bg">
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span className="text-sm font-semibold">{item.performed_at}</span>
                  <span className="text-xs font-semibold px-2 py-0.5 rounded-full bg-primary/10 text-primary">
                    {item.mileage.toLocaleString()} km
                  </span>
                  <span className="text-sm text-text-secondary break-words">{item.institution_name}</span>
                </div>
                {item.description && (
                  <p className="text-sm text-text-secondary mt-1 break-words">{item.description}</p>
                )}
                {item.items.length > 0 && (
                  <div className="mt-1 space-y-0.5 text-xs text-text-secondary">
                    {(['labor', 'supplies'] as const).map((itemType) => {
                      const detailItems = item.items.filter((detail) => detail.item_type === itemType)
                      if (detailItems.length === 0) return null
                      return (
                        <p key={itemType} className="break-words">
                          <span className="font-medium">
                            {itemType === 'labor'
                              ? t('autos.maintenances.labor_items')
                              : t('autos.maintenances.supplies_items')}:
                          </span>{' '}
                          {detailItems
                            .map((detail) => `${detail.description} (${formatMoney(detail.amount, currencyLabel(item.currency_id))})`)
                            .join(' · ')}
                        </p>
                      )
                    })}
                  </div>
                )}
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1 mt-2 text-xs text-text-secondary">
                  <span>{t('autos.maintenances.labor_cost')}: {formatMoney(item.labor_cost, currencyLabel(item.currency_id))}</span>
                  <span>{t('autos.maintenances.supplies_cost')}: {formatMoney(item.supplies_cost, currencyLabel(item.currency_id))}</span>
                  <span className="font-semibold text-text">
                    {t('autos.maintenances.total')}: {formatMoney(item.total_cost, currencyLabel(item.currency_id))}
                  </span>
                </div>
                {item.attachments.length > 0 && (
                  <div className="flex flex-wrap gap-2 mt-2">
                    {item.attachments.map((attachment) => (
                      <a
                        key={attachment.id}
                        href={api.autos.maintenanceAttachmentUrl(auto.id, item.id, attachment.id)}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="inline-flex items-center gap-1 px-2 py-1 rounded-full bg-card border border-border text-xs hover:border-primary/50 transition-colors max-w-full"
                      >
                        <Icon name="pdf" className="w-3.5 h-3.5 text-danger flex-shrink-0" />
                        <span className="truncate max-w-[12rem]">{attachment.file_name}</span>
                      </a>
                    ))}
                  </div>
                )}
                <CardMenu
                  options={[
                    {
                      label: t('app.view'),
                      icon: 'info',
                      onClick: () => navigate(`/autos/${auto.id}/maintenances/${item.id}`),
                    },
                    { label: t('app.delete'), icon: 'delete', danger: true, onClick: () => setDeleteMaintenanceTarget(item) },
                  ]}
                />
              </div>
            ))}
          </div>
        )}
      </div>
      )}

      {tab === 'inspecciones' && (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
        <div className="flex justify-end mb-4">
          <CardMenu
            inline
            options={[
              { label: t('autos.inspections.add'), icon: 'plus', onClick: () => setShowInspectionModal(true) },
              { label: t('autos.inspections.ignore'), icon: 'calendar', onClick: () => setShowIgnoreModal(true) },
            ]}
          />
        </div>

        {inspections && (
          <div className="flex flex-wrap items-center gap-x-3 gap-y-2 rounded-ios-sm border border-border bg-bg p-3 mb-4">
            <InspectionStatusBadge status={inspections.schedule.status} />
            <span className="text-sm">
              {t('autos.inspections.next_due')}: <strong>{inspections.schedule.next_due_date}</strong>
            </span>
            <span className="text-xs text-text-secondary">
              {t('autos.inspections.first_due_hint').replace('{year}', String(inspections.schedule.first_due_year))}
            </span>
            {inspections.schedule.ignored_years.length > 0 && (
              <span className="text-xs text-text-secondary">
                {t('autos.inspections.ignored_years')}: {inspections.schedule.ignored_years.join(', ')}
              </span>
            )}
            <button
              type="button"
              onClick={() => setShowInspectionModal(true)}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-ios-sm bg-primary text-white text-xs font-semibold hover:bg-primary-hover transition-colors min-h-[36px]"
            >
              <Icon name="plus" className="w-3.5 h-3.5" />
              {t('autos.inspections.register_pending').replace('{year}', String(inspections.schedule.next_due_year))}
            </button>
          </div>
        )}

        {(inspections?.items.length ?? 0) === 0 ? (
          <div className="text-center py-8">
            <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
              <Icon name="calendar" className="w-full h-full" />
            </div>
            <p className="text-text-secondary">{t('autos.inspections.empty')}</p>
            <p className="text-sm text-text-secondary mt-1">{t('autos.inspections.empty_hint')}</p>
          </div>
        ) : (
          <div className="space-y-2">
            {inspections?.items.map((item) => (
              <div key={item.id} className="relative rounded-ios-sm border border-border p-3 pr-12 bg-bg">
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span className="text-sm font-semibold">{t('autos.inspections.cycle_year')} {item.inspection_year}</span>
                  {item.result !== 'ignored' && (
                    <span className="text-xs text-text-secondary">{item.performed_at}</span>
                  )}
                  <span
                    className={`text-xs font-semibold px-2 py-0.5 rounded-full ${
                      item.result === 'approved'
                        ? 'bg-success/10 text-success'
                        : item.result === 'ignored'
                          ? 'bg-bg text-text-secondary border border-border'
                          : 'bg-danger/10 text-danger'
                    }`}
                  >
                    {item.result === 'approved'
                      ? t('autos.inspections.result_approved')
                      : item.result === 'ignored'
                        ? t('autos.inspections.ignored')
                        : t('autos.inspections.result_rejected')}
                  </span>
                </div>
                {item.result === 'ignored' ? (
                  item.notes && (
                    <p className="text-sm text-text-secondary mt-1 break-words">
                      <span className="font-medium">{t('autos.inspections.reason')}:</span> {item.notes}
                    </p>
                  )
                ) : (
                  <>
                    <p className="text-sm text-text-secondary mt-1 break-words">{item.institution_name}</p>
                    {item.amount > 0 && (
                      <p className="text-sm text-text-secondary mt-1">
                        {t('autos.inspections.amount')}: {formatMoney(item.amount, item.currency_code || '')}
                      </p>
                    )}
                    {item.notes && <p className="text-sm text-text-secondary mt-1 break-words">{item.notes}</p>}
                    {item.attachments.length > 0 && (
                      <div className="flex flex-wrap gap-2 mt-2">
                        {item.attachments.map((attachment) => (
                          <a
                            key={attachment.id}
                            href={api.autos.inspectionAttachmentUrl(auto.id, item.id, attachment.id)}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="inline-flex items-center gap-1 px-2 py-1 rounded-full bg-card border border-border text-xs hover:border-primary/50 transition-colors max-w-full"
                          >
                            <Icon name="pdf" className="w-3.5 h-3.5 text-danger flex-shrink-0" />
                            <span className="truncate max-w-[12rem]">{attachment.file_name}</span>
                          </a>
                        ))}
                      </div>
                    )}
                  </>
                )}
                <CardMenu
                  options={[
                    {
                      label: t('app.view'),
                      icon: 'info',
                      onClick: () => navigate(`/autos/${auto.id}/inspections/${item.id}`),
                    },
                    { label: t('app.delete'), icon: 'delete', danger: true, onClick: () => setDeleteInspectionTarget(item) },
                  ]}
                />
              </div>
            ))}
          </div>
        )}
      </div>
      )}

      {showAddModal && (
        <AddInsuranceModal
          autoId={Number(id)}
          onAdd={handleAddInsurance}
          onCancel={() => setShowAddModal(false)}
        />
      )}
      {editInsurance && (
        <AddInsuranceModal
          autoId={Number(id)}
          insurance={editInsurance}
          onAdd={() => {
            setEditInsurance(null)
            loadInsurance()
          }}
          onCancel={() => setEditInsurance(null)}
        />
      )}
      {deleteTarget && (
        <DeleteModal
          title="Eliminar seguro"
          subtitle={`¿Eliminar "${deleteTarget.serviceName}" de este auto?`}
          onConfirm={handleRemoveInsurance}
          onCancel={() => setDeleteTarget(null)}
        />
      )}

      {showMaintenanceModal && (
        <MaintenanceModal
          autoId={auto.id}
          onSaved={handleMaintenanceSaved}
          onCancel={() => setShowMaintenanceModal(false)}
        />
      )}
      {deleteMaintenanceTarget && (
        <DeleteModal
          title={t('autos.maintenances.delete_title')}
          subtitle={t('autos.maintenances.delete_subtitle').replace('{date}', deleteMaintenanceTarget.performed_at)}
          onConfirm={handleRemoveMaintenance}
          onCancel={() => setDeleteMaintenanceTarget(null)}
        />
      )}

      {showInspectionModal && (
        <InspectionModal
          autoId={auto.id}
          autoYear={auto.year}
          nextDueYear={inspections?.schedule.next_due_year}
          onSaved={handleInspectionSaved}
          onCancel={() => setShowInspectionModal(false)}
        />
      )}
      {showIgnoreModal && (
        <IgnoreInspectionModal
          autoId={auto.id}
          years={pendingInspectionYears}
          defaultYear={pendingInspectionYears[0]}
          onSaved={handleIgnoreSaved}
          onCancel={() => setShowIgnoreModal(false)}
        />
      )}
      {deleteInspectionTarget && (
        <DeleteModal
          title={deleteInspectionTarget.result === 'ignored'
            ? t('autos.inspections.delete_ignored_title')
            : t('autos.inspections.delete_title')}
          subtitle={(deleteInspectionTarget.result === 'ignored'
            ? t('autos.inspections.delete_ignored_subtitle')
            : t('autos.inspections.delete_subtitle')).replace('{year}', String(deleteInspectionTarget.inspection_year))}
          onConfirm={handleRemoveInspection}
          onCancel={() => setDeleteInspectionTarget(null)}
        />
      )}

      {showRentalModal && (
        <AutoRentalModal
          autoId={auto.id}
          rental={editRental}
          onSaved={handleRentalSaved}
          onCancel={() => {
            setShowRentalModal(false)
            setEditRental(null)
          }}
        />
      )}
      {deleteRentalTarget && (
        <DeleteModal
          title={t('autos.rentals.delete_title')}
          subtitle={t('autos.rentals.delete_subtitle')
            .replace('{start}', deleteRentalTarget.start_date)
            .replace('{end}', deleteRentalTarget.end_date)}
          onConfirm={handleRemoveRental}
          onCancel={() => setDeleteRentalTarget(null)}
        />
      )}


      {tab === 'finanzas' && <AutoFinancesTab autoId={auto.id} />}
    </div>
  )
}
