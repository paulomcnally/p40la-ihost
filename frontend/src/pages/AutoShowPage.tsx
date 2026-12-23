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
import Select from '../components/Select'
import Tabs from '../components/Tabs'
import MaintenanceModal from '../components/MaintenanceModal'
import InspectionModal from '../components/InspectionModal'
import IgnoreInspectionModal from '../components/IgnoreInspectionModal'
import InspectionStatusBadge from '../components/InspectionStatusBadge'
import { useToast } from '../components/Toast'
import AutoFinancesTab from '../components/auto/AutoFinancesTab'
import AutoInsuranceCard from '../components/auto/AutoInsuranceCard'
import AutoClaimCard from '../components/auto/AutoClaimCard'
import ClaimModal from '../components/auto/ClaimModal'
import AutoFuelLogCard from '../components/auto/AutoFuelLogCard'
import FuelLogModal from '../components/auto/FuelLogModal'
import AutoMileageLogCard from '../components/auto/AutoMileageLogCard'
import MileageLogModal from '../components/auto/MileageLogModal'
import EntityPhoto from '../components/EntityPhoto'
import type {
  Auto,
  AutoService,
  AutoRental,
  AutoMaintenance,
  AutoMaintenanceList,
  AutoInspection,
  AutoInspectionList,
  AutoFuelLog,
  AutoMileageLog,
  AutoClaim,
} from '../types'
import { resolveCurrency } from '../utils/currency'
import { autoSubtitle } from '../utils/auto'
import { latestMileageLog } from '../utils/mileage'
import { vehicleCapabilities } from '../constants/vehicleTypes'
import { sortInsurancePolicies } from '../utils/policyCountdown'

type TabKey = 'seguros' | 'mantenimientos' | 'inspecciones' | 'alquileres' | 'finanzas' | 'combustible' | 'kilometraje'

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
  const requestedTab: TabKey =
    tabParam === 'seguros' || tabParam === 'mantenimientos' || tabParam === 'inspecciones' || tabParam === 'alquileres' || tabParam === 'finanzas' || tabParam === 'combustible' || tabParam === 'kilometraje' ? tabParam : 'finanzas'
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
  const [claims, setClaims] = useState<AutoClaim[]>([])
  const [claimFilter, setClaimFilter] = useState<'all' | 'in_progress' | 'approved' | 'cancelled'>('all')
  const [showClaimModal, setShowClaimModal] = useState(false)
  const [editClaim, setEditClaim] = useState<AutoClaim | null>(null)
  const [deleteClaimTarget, setDeleteClaimTarget] = useState<AutoClaim | null>(null)
  const [claimPresetServiceId, setClaimPresetServiceId] = useState<number | null>(null)
  const initialView = searchParams.get('view')
  const [insuranceView, setInsuranceViewState] = useState<'active' | 'expired' | 'claims'>(
    initialView === 'claims' || initialView === 'expired' ? initialView : 'active',
  )
  const setInsuranceView = (view: 'active' | 'expired' | 'claims') => {
    setInsuranceViewState(view)
    const next = new URLSearchParams(searchParams)
    next.set('tab', 'seguros')
    if (view === 'active') next.delete('view')
    else next.set('view', view)
    setSearchParams(next, { replace: true })
  }
  const [fuelLogs, setFuelLogs] = useState<AutoFuelLog[]>([])
  const [mileageLogs, setMileageLogs] = useState<AutoMileageLog[]>([])
  const [showMileageModal, setShowMileageModal] = useState(false)
  const [editMileageLog, setEditMileageLog] = useState<AutoMileageLog | null>(null)
  const [deleteMileageLogTarget, setDeleteMileageLogTarget] = useState<AutoMileageLog | null>(null)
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
  const [showFuelModal, setShowFuelModal] = useState(false)
  const [editFuelLog, setEditFuelLog] = useState<AutoFuelLog | null>(null)
  const [deleteFuelLogTarget, setDeleteFuelLogTarget] = useState<AutoFuelLog | null>(null)
  const [fuelYear, setFuelYear] = useState<number | 'all'>(() => new Date().getFullYear())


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

  const loadClaims = useCallback(async () => {
    const data = await api.autos.claims.list(Number(id))
    setClaims(data || [])
  }, [id])

  const loadInspections = useCallback(async () => {
    const data = await api.autos.listInspections(Number(id))
    setInspections(data)
  }, [id])

  const loadRentals = useCallback(async () => {
    const data = await api.autos.listRentals(Number(id))
    setRentals(data || [])
  }, [id])

  const loadFuelLogs = useCallback(async () => {
    const data = await api.autos.listFuelLogs(Number(id))
    setFuelLogs(data || [])
  }, [id])

  const loadMileageLogs = useCallback(async () => {
    const data = await api.autos.listMileageLogs(Number(id))
    setMileageLogs(data || [])
  }, [id])

  useEffect(() => {
    loadCurrencies()
    Promise.all([loadAuto(), loadInsurance(), loadMaintenances(), loadInspections(), loadRentals(), loadFuelLogs(), loadClaims(), loadMileageLogs()])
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

  const handleClaimSaved = useCallback(async () => {
    const wasEditing = Boolean(editClaim)
    setShowClaimModal(false)
    setEditClaim(null)
    setClaimPresetServiceId(null)
    await loadClaims()
    showToast(t(wasEditing ? 'autos.claims.toasts.updated' : 'autos.claims.toasts.created'), 'success')
  }, [editClaim, loadClaims, showToast, t])

  const handleRemoveClaim = useCallback(async () => {
    if (!deleteClaimTarget) return
    try {
      await api.autos.claims.delete(Number(id), deleteClaimTarget.id)
      setDeleteClaimTarget(null)
      await loadClaims()
      showToast(t('autos.claims.toasts.deleted'), 'success')
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('autos.claims.toasts.delete_error'), 'error')
    }
  }, [deleteClaimTarget, id, loadClaims, showToast, t])

  const openClaimModal = (claim?: AutoClaim, serviceId?: number) => {
    setEditClaim(claim ?? null)
    setClaimPresetServiceId(serviceId ?? null)
    setShowClaimModal(true)
  }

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

  const handleFuelSaved = useCallback(() => {
    setShowFuelModal(false)
    setEditFuelLog(null)
    loadFuelLogs()
    showToast(t('autos.fuel.saved'), 'success')
  }, [loadFuelLogs, showToast, t])

  const handleRemoveFuelLog = useCallback(async () => {
    if (!deleteFuelLogTarget) return
    await api.autos.deleteFuelLog(Number(id), deleteFuelLogTarget.id)
    setDeleteFuelLogTarget(null)
    loadFuelLogs()
    showToast(t('autos.fuel.deleted'), 'success')
  }, [deleteFuelLogTarget, id, loadFuelLogs, showToast, t])

  const handleMileageSaved = useCallback(() => {
    const wasEditing = Boolean(editMileageLog)
    setShowMileageModal(false)
    setEditMileageLog(null)
    loadMileageLogs()
    showToast(t(wasEditing ? 'autos.mileage.updated' : 'autos.mileage.saved'), 'success')
  }, [editMileageLog, loadMileageLogs, showToast, t])

  const handleRemoveMileageLog = useCallback(async () => {
    if (!deleteMileageLogTarget) return
    try {
      await api.autos.deleteMileageLog(Number(id), deleteMileageLogTarget.id)
      setDeleteMileageLogTarget(null)
      await loadMileageLogs()
      showToast(t('autos.mileage.deleted'), 'success')
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('autos.mileage.delete_error'), 'error')
    }
  }, [deleteMileageLogTarget, id, loadMileageLogs, showToast, t])

  const handleRemoveInspection = useCallback(async () => {
    if (!deleteInspectionTarget) return
    await api.autos.deleteInspection(Number(id), deleteInspectionTarget.id)
    setDeleteInspectionTarget(null)
    loadInspections()
  }, [deleteInspectionTarget, id, loadInspections])

  if (loading) return <LoadingSpinner />
  if (!auto) return <div className="text-center text-text-secondary p-8">Auto no encontrado</div>

  const capabilities = vehicleCapabilities(auto.vehicle_type)
  const hasInspections = (inspections?.items.length ?? 0) > 0
  const showInspections = capabilities.inspection || hasInspections
  const showInsurance = capabilities.insurance || insurance.length > 0 || claims.length > 0
  const showFuel = capabilities.fuelLogs || fuelLogs.length > 0
  const visibleTabs: TabKey[] = [
    'finanzas',
    'alquileres',
    'mantenimientos',
    ...(showInspections ? ['inspecciones' as const] : []),
    ...(showInsurance ? ['seguros' as const] : []),
    ...(showFuel ? ['combustible' as const] : []),
    'kilometraje',
  ]
  const tab: TabKey = visibleTabs.includes(requestedTab) ? requestedTab : 'finanzas'

  const { current: currentInsurance, expired: expiredInsurance } = sortInsurancePolicies(insurance)
  const groupedByInstitution = currentInsurance.reduce((acc, item) => {
    const key = item.institution_name.trim()
    if (!acc[key]) acc[key] = []
    acc[key].push(item)
    return acc
  }, {} as Record<string, AutoService[]>)
  const insuranceGroups = Object.entries(groupedByInstitution)
  const effectiveInsuranceView =
    insuranceView === 'claims'
      ? 'claims'
      : insuranceView === 'expired' && expiredInsurance.length > 0
        ? 'expired'
        : 'active'
  const filteredClaims = claimFilter === 'all' ? claims : claims.filter((claim) => claim.status === claimFilter)
  const claimFilterOptions = [
    { value: 'all', label: t('autos.claims.filter.all') },
    { value: 'in_progress', label: t('autos.claims.filter.in_progress') },
    { value: 'approved', label: t('autos.claims.filter.approved') },
    { value: 'cancelled', label: t('autos.claims.filter.cancelled') },
  ]
  const addClaimMenu = capabilities.insurance ? (
    <CardMenu
      inline
      size="lg"
      options={[
        {
          label: t('autos.claims.add'),
          icon: 'plus',
          disabled: insurance.length === 0,
          onClick: () => openClaimModal(),
        },
      ]}
    />
  ) : null
  const addInsuranceMenu = capabilities.insurance ? (
    <CardMenu
      inline
      size="lg"
      options={[
        { label: t('autos.insurance.add'), icon: 'plus', onClick: () => setShowAddModal(true) },
      ]}
    />
  ) : null
  const fuelMenu = capabilities.fuelLogs ? (
    <CardMenu
      inline
      size="lg"
      options={[
        {
          label: t('autos.fuel.add'),
          icon: 'plus',
          onClick: () => {
            setEditFuelLog(null)
            setShowFuelModal(true)
          },
        },
      ]}
    />
  ) : null
  const today = new Date()
  const currentYear = today.getFullYear()
  const monthPrefix = `${currentYear}-${String(today.getMonth() + 1).padStart(2, '0')}`
  const fuelYears = Array.from(
    new Set(fuelLogs.map((log) => Number(log.filled_on.slice(0, 4))).filter((year) => Number.isFinite(year))),
  ).sort((a, b) => b - a)
  const fuelYearOptions = [
    ...fuelYears.map((year) => ({ value: year, label: String(year) })),
    { value: 'all', label: t('autos.fuel.all_years') },
  ]
  const visibleFuelLogs = fuelYear === 'all' ? fuelLogs : fuelLogs.filter((log) => log.filled_on.startsWith(String(fuelYear)))
  const monthSummary = (['liters', 'gallons'] as const)
    .map((unit) => {
      const rows = fuelLogs.filter((log) => log.unit === unit && log.filled_on.startsWith(monthPrefix))
      if (rows.length === 0) return null
      return {
        unit,
        quantity: rows.reduce((sum, log) => sum + log.quantity, 0),
        amount: rows.reduce((sum, log) => sum + log.amount, 0),
        currencyId: rows[0].currency_id,
      }
    })
    .filter((row): row is NonNullable<typeof row> => row !== null)
  const showMonthSummary = monthSummary.length > 0 && (fuelYear === 'all' || fuelYear === currentYear)
  const latestMileage = latestMileageLog(mileageLogs)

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
            {(auto.motor || auto.chasis || auto.vin || auto.fuel_type || auto.fuel_bars || latestMileage) && (
              <div className="mt-3 space-y-1 text-sm text-text-secondary">
                {auto.fuel_type && (
                  <p className="break-words"><span className="font-medium">{t('autos.fuel_type')}:</span> {t(`autos.fuel_types.${auto.fuel_type}`)}</p>
                )}
                {auto.fuel_bars && (
                  <p className="break-words"><span className="font-medium">{t('autos.fuel_bars')}:</span> {auto.fuel_bars}</p>
                )}
                {latestMileage && (
                  <p className="break-words">
                    <span className="font-medium">{t('autos.mileage.latest')}:</span>{' '}
                    <span className="text-text">{latestMileage.mileage.toLocaleString()} km</span>
                    {' · '}
                    {latestMileage.recorded_at.replace('T', ' ')}
                  </p>
                )}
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
          ...(showInspections ? [{ key: 'inspecciones' as const, label: t('autos.tabs.inspections'), icon: 'calendar', count: inspections?.items.length ?? 0,
            dot: inspections && inspections.schedule.status !== 'ok'
              ? (inspections.schedule.status === 'overdue' ? 'danger' as const : 'warning' as const)
              : undefined }] : []),
          ...(showInsurance ? [{ key: 'seguros' as const, label: t('autos.tabs.insurance'), icon: 'insurance', count: currentInsurance.length,
            dot: expiredInsurance.length > 0 ? 'danger' as const : undefined }] : []),
          ...(showFuel ? [{ key: 'combustible' as const, label: t('autos.tabs.fuel'), icon: 'fuel', count: fuelLogs.length }] : []),
          { key: 'kilometraje' as const, label: t('autos.tabs.mileage'), icon: 'toll', count: mileageLogs.length },
        ]}
      />

      {tab === 'seguros' && (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
        {!capabilities.insurance && (
          <div className="mb-4 rounded-ios-sm border border-border bg-bg p-3">
            <p className="text-sm font-medium">{t('autos.not_applicable')}</p>
            <p className="mt-1 text-xs text-text-secondary">{t('autos.not_applicable_history')}</p>
          </div>
        )}
        {insurance.length === 0 ? (
          <>
            <div className="flex justify-end mb-2">{addInsuranceMenu}</div>
            <div className="text-center py-8">
              <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
                <Icon name="insurance" className="w-full h-full" />
              </div>
              <p className="text-text-secondary">{t('autos.insurance_list_empty')}</p>
            </div>
          </>
        ) : (
          <>
            <Tabs<'active' | 'expired' | 'claims'>
              id="insurance-tabs"
              className="mb-4"
              value={effectiveInsuranceView}
              onChange={setInsuranceView}
              items={[
                { key: 'active', label: t('autos.insurance.tabs.active'), icon: 'check', count: currentInsurance.length },
                ...(expiredInsurance.length > 0
                  ? [{ key: 'expired' as const, label: t('autos.insurance.tabs.expired'), icon: 'clock', count: expiredInsurance.length, dot: 'danger' as const }]
                  : []),
                { key: 'claims', label: t('autos.claims.tab'), icon: 'shield', count: claims.length },
              ]}
            />

            {effectiveInsuranceView === 'claims' ? (
              <div>
                <div className="mb-4 flex flex-wrap items-end justify-between gap-3">
                  {claims.length > 0 ? (
                    <div className="w-full sm:w-48">
                      <label className="mb-1 block text-sm text-text-secondary">{t('autos.claims.fields.status')}</label>
                      <Select
                        options={claimFilterOptions}
                        value={claimFilter}
                        onChange={(value) => setClaimFilter(value as typeof claimFilter)}
                      />
                    </div>
                  ) : (
                    <span />
                  )}
                  {addClaimMenu}
                </div>

                {claims.length === 0 ? (
                  <div className="py-8 text-center">
                    <div className="mx-auto mb-3 h-12 w-12 text-text-secondary opacity-50">
                      <Icon name="shield" className="h-full w-full" />
                    </div>
                    <p className="font-medium text-text">{t('autos.claims.empty_title')}</p>
                    <p className="mt-1 text-sm text-text-secondary">{t('autos.claims.empty_hint')}</p>
                    <div className="mt-4 flex justify-center">{addClaimMenu}</div>
                  </div>
                ) : filteredClaims.length === 0 ? (
                  <div className="py-8 text-center">
                    <p className="text-text-secondary">{t('autos.claims.empty_filter')}</p>
                  </div>
                ) : (
                  <div className="space-y-2">
                    {filteredClaims.map((claim) => (
                      <AutoClaimCard
                        key={claim.id}
                        autoId={auto.id}
                        claim={claim}
                        money={(amount, currencyId) => formatMoney(amount, currencyLabel(currencyId))}
                        onEdit={(target) => openClaimModal(target)}
                        onDelete={setDeleteClaimTarget}
                      />
                    ))}
                  </div>
                )}
              </div>
            ) : effectiveInsuranceView === 'active' ? (
              currentInsurance.length === 0 ? (
                <div className="text-center py-8">
                  <div className="w-12 h-12 mx-auto mb-3 text-warning opacity-80">
                    <Icon name="warning" className="w-full h-full" />
                  </div>
                  <p className="text-text font-medium">{t('autos.insurance.no_active_title')}</p>
                  <p className="text-sm text-text-secondary mt-1">{t('autos.insurance.no_active_hint')}</p>
                  <button
                    type="button"
                    onClick={() => setInsuranceView('expired')}
                    className="inline-flex items-center gap-2 mt-4 px-4 py-2 bg-primary/10 text-primary rounded-ios-sm hover:bg-primary/20 transition-colors min-h-[44px] text-sm font-medium"
                  >
                    <Icon name="clock" className="w-4 h-4" />
                    {t('autos.insurance.view_expired').replace('{count}', String(expiredInsurance.length))}
                  </button>
                  <div className="flex justify-center mt-4">{addInsuranceMenu}</div>
                </div>
              ) : (
                <>
                  {insuranceGroups.length !== 1 && (
                    <div className="flex justify-end mb-2">{addInsuranceMenu}</div>
                  )}
                  <div className={insuranceGroups.length === 1 ? 'space-y-2' : 'space-y-4'}>
                    {insuranceGroups.map(([instName, items]) => (
                      <div key={instName || '__none__'}>
                        <div className={`mb-2 flex min-w-0 items-center gap-3 ${insuranceGroups.length === 1 ? 'justify-between' : ''}`}>
                          <div className="flex min-w-0 items-center gap-2">
                            <Icon name="building" className="h-4 w-4 flex-shrink-0 text-text-secondary" />
                            <span className="truncate text-sm font-semibold text-text-secondary">
                              {instName || t('autos.insurance_no_institution')}
                            </span>
                            <span className="flex-shrink-0 rounded-full bg-bg px-2 py-0.5 text-sm text-text-secondary ring-1 ring-border">
                              {items.length}
                            </span>
                          </div>
                          {insuranceGroups.length === 1 && addInsuranceMenu}
                        </div>
                        <div className="space-y-2">
                          {items.map((item) => (
                            <AutoInsuranceCard
                              key={item.id}
                              autoId={auto.id}
                              item={item}
                              cost={serviceCosts[item.service_id]}
                              money={(amount, currencyId) => formatMoney(amount, currencyLabel(currencyId))}
                              onEdit={setEditInsurance}
                              onDelete={(target) => setDeleteTarget({ serviceId: target.service_id, serviceName: target.service_name })}
                              onClaim={(target) => openClaimModal(undefined, target.service_id)}
                            />
                          ))}
                        </div>
                      </div>
                    ))}
                  </div>
                </>
              )
            ) : (
              <div className="space-y-2">
                {expiredInsurance.map((item) => (
                  <AutoInsuranceCard
                    key={item.id}
                    autoId={auto.id}
                    item={item}
                    cost={serviceCosts[item.service_id]}
                    money={(amount, currencyId) => formatMoney(amount, currencyLabel(currencyId))}
                    onEdit={setEditInsurance}
                    onDelete={(target) => setDeleteTarget({ serviceId: target.service_id, serviceName: target.service_name })}
                    onClaim={(target) => openClaimModal(undefined, target.service_id)}
                  />
                ))}
              </div>
            )}
          </>
        )}
      </div>
      )}

      {tab === 'combustible' && (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
        {!capabilities.fuelLogs && (
          <div className="mb-4 rounded-ios-sm border border-border bg-bg p-3">
            <p className="text-sm font-medium">{t('autos.not_applicable')}</p>
            <p className="mt-1 text-xs text-text-secondary">{t('autos.not_applicable_history')}</p>
          </div>
        )}
        {auto.fuel_type === 'electric' ? (
          <div className="text-center py-8">
            <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
              <Icon name="bolt" className="w-full h-full" />
            </div>
            <p className="text-text font-medium">{t('autos.fuel.electric_title')}</p>
            <p className="text-sm text-text-secondary mt-1">{t('autos.fuel.electric_hint')}</p>
          </div>
        ) : (
          <>
            <div className="mb-4 flex flex-wrap items-end justify-between gap-3">
              {fuelLogs.length > 0 ? (
                <div className="w-full sm:w-44">
                  <label className="mb-1 block text-sm text-text-secondary">{t('autos.fuel.year')}</label>
                  <Select
                    options={fuelYearOptions}
                    value={fuelYear}
                    onChange={(value) => setFuelYear(value === 'all' ? 'all' : Number(value))}
                  />
                </div>
              ) : (
                <span />
              )}
              {fuelMenu}
            </div>
            {showMonthSummary && (
              <div className="mb-4 rounded-ios-sm border border-border bg-bg p-3">
                <p className="text-sm font-semibold">{t('autos.fuel.summary_title')}</p>
                <div className="mt-1 space-y-0.5">
                  {monthSummary.map((row) => (
                    <p key={row.unit} className="text-sm text-text-secondary">
                      {row.quantity} {t(row.unit === 'liters' ? 'autos.fuel.unit_liters' : 'autos.fuel.unit_gallons')}
                      {' · '}
                      {formatMoney(row.amount, currencyLabel(row.currencyId))}
                    </p>
                  ))}
                </div>
              </div>
            )}
            {visibleFuelLogs.length === 0 ? (
              <div className="text-center py-8">
                <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
                  <Icon name="fuel" className="w-full h-full" />
                </div>
                <p className="text-text-secondary">
                  {fuelLogs.length === 0
                    ? t('autos.fuel.empty')
                    : t('autos.fuel.empty_year').replace('{year}', String(fuelYear))}
                </p>
                <p className="text-sm text-text-secondary mt-1">{t('autos.fuel.empty_hint')}</p>
              </div>
            ) : (
              <div className="space-y-2">
                {visibleFuelLogs.map((item) => (
                  <AutoFuelLogCard
                    key={item.id}
                    item={item}
                    money={(amount, currencyId) => formatMoney(amount, currencyLabel(currencyId))}
                    onEdit={() => {
                      setEditFuelLog(item)
                      setShowFuelModal(true)
                    }}
                    onDelete={() => setDeleteFuelLogTarget(item)}
                  />
                ))}
              </div>
            )}
          </>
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
                {item.claim_id && (
                  <button
                    type="button"
                    onClick={() => navigate(`/autos/${auto.id}/claims/${item.claim_id}`)}
                    className="mt-1 inline-flex items-center gap-1 rounded-full border border-border bg-card px-2 py-0.5 text-xs text-text-secondary transition-colors hover:border-primary/50 hover:text-text"
                  >
                    <Icon name="shield" className="h-3.5 w-3.5 flex-shrink-0" />
                    <span className="truncate">
                      {t('autos.maintenances.claim')}: {item.claim_number || `#${item.claim_id}`}
                    </span>
                  </button>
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
        {!capabilities.inspection && (
          <div className="mb-4 rounded-ios-sm border border-border bg-bg p-3">
            <p className="text-sm font-medium">{t('autos.not_applicable')}</p>
            <p className="mt-1 text-xs text-text-secondary">{t('autos.not_applicable_history')}</p>
          </div>
        )}
        {capabilities.inspection && (
        <div className="flex justify-end mb-4">
          <CardMenu
            inline
            options={[
              { label: t('autos.inspections.add'), icon: 'plus', onClick: () => setShowInspectionModal(true) },
              { label: t('autos.inspections.ignore'), icon: 'calendar', onClick: () => setShowIgnoreModal(true) },
            ]}
          />
        </div>
        )}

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
            {capabilities.inspection && (
            <button
              type="button"
              onClick={() => setShowInspectionModal(true)}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-ios-sm bg-primary text-white text-xs font-semibold hover:bg-primary-hover transition-colors min-h-[36px]"
            >
              <Icon name="plus" className="w-3.5 h-3.5" />
              {t('autos.inspections.register_pending').replace('{year}', String(inspections.schedule.next_due_year))}
            </button>
            )}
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
          title={t('autos.insurance_delete_title')}
          subtitle={t('autos.insurance_delete_subtitle').replace('{name}', deleteTarget.serviceName)}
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


      {showFuelModal && (
        <FuelLogModal
          auto={auto}
          log={editFuelLog}
          onSaved={handleFuelSaved}
          onCancel={() => {
            setShowFuelModal(false)
            setEditFuelLog(null)
          }}
        />
      )}
      {deleteFuelLogTarget && (
        <DeleteModal
          title={t('autos.fuel.delete_title')}
          subtitle={t('autos.fuel.delete_subtitle')
            .replace('{date}', deleteFuelLogTarget.filled_on)
            .replace('{station}', deleteFuelLogTarget.institution_name)}
          onConfirm={handleRemoveFuelLog}
          onCancel={() => setDeleteFuelLogTarget(null)}
        />
      )}

      {showMileageModal && (
        <MileageLogModal
          auto={auto}
          log={editMileageLog}
          onSaved={handleMileageSaved}
          onCancel={() => {
            setShowMileageModal(false)
            setEditMileageLog(null)
          }}
        />
      )}
      {deleteMileageLogTarget && (
        <DeleteModal
          title={t('autos.mileage.delete_title')}
          subtitle={t('autos.mileage.delete_subtitle')
            .replace('{mileage}', deleteMileageLogTarget.mileage.toLocaleString())
            .replace('{date}', deleteMileageLogTarget.recorded_at.replace('T', ' '))}
          onConfirm={handleRemoveMileageLog}
          onCancel={() => setDeleteMileageLogTarget(null)}
        />
      )}

      {showClaimModal && (
        <ClaimModal
          autoId={auto.id}
          claim={editClaim}
          presetServiceId={claimPresetServiceId}
          onSaved={handleClaimSaved}
          onCancel={() => {
            setShowClaimModal(false)
            setEditClaim(null)
            setClaimPresetServiceId(null)
          }}
        />
      )}
      {deleteClaimTarget && (
        <DeleteModal
          title={t('autos.claims.delete_title')}
          subtitle={t('autos.claims.delete_subtitle').replace('{title}', deleteClaimTarget.claim_number || deleteClaimTarget.occurred_on)}
          onConfirm={handleRemoveClaim}
          onCancel={() => setDeleteClaimTarget(null)}
        />
      )}

      {tab === 'kilometraje' && (
      <div className="bg-card rounded-ios shadow-ios p-4 sm:p-6">
        {capabilities.fuelLogs && auto.fuel_type !== 'electric' && !(auto.fuel_bars && auto.fuel_bars >= 2) && (
          <div className="mb-4 rounded-ios-sm border border-border bg-bg p-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <p className="text-sm font-medium">{t('autos.mileage.fuel_missing_title')}</p>
                <p className="mt-1 text-xs text-text-secondary">{t('autos.mileage.fuel_missing_hint')}</p>
              </div>
              <button
                type="button"
                onClick={() => navigate(`/autos/edit/${auto.id}`)}
                className="inline-flex min-h-[44px] items-center gap-2 rounded-ios-sm bg-primary px-3 py-2 text-sm text-white hover:bg-primary-hover transition-colors"
              >
                <Icon name="settings" className="w-4 h-4" />
                {t('autos.mileage.fuel_missing_action')}
              </button>
            </div>
          </div>
        )}
        <div className="flex justify-end mb-2">
          <CardMenu
            inline
            size="lg"
            options={[
              {
                label: t('autos.mileage.add'),
                icon: 'plus',
                onClick: () => {
                  setEditMileageLog(null)
                  setShowMileageModal(true)
                },
              },
            ]}
          />
        </div>
        {mileageLogs.length === 0 ? (
          <div className="text-center py-8">
            <div className="w-12 h-12 mx-auto mb-3 text-text-secondary opacity-50">
              <Icon name="toll" className="w-full h-full" />
            </div>
            <p className="text-text-secondary">{t('autos.mileage.empty')}</p>
            <p className="text-sm text-text-secondary mt-1">{t('autos.mileage.empty_hint')}</p>
          </div>
        ) : (
          <div className="space-y-2">
            {mileageLogs.map((item) => (
              <AutoMileageLogCard
                key={item.id}
                item={item}
                fuelBars={auto.fuel_bars}
                fuelApplicable={capabilities.fuelLogs && auto.fuel_type !== 'electric'}
                onEdit={() => {
                  setEditMileageLog(item)
                  setShowMileageModal(true)
                }}
                onDelete={() => setDeleteMileageLogTarget(item)}
              />
            ))}
          </div>
        )}
      </div>
      )}

      {tab === 'finanzas' && <AutoFinancesTab autoId={auto.id} />}
    </div>
  )
}
