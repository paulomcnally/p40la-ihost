import { useCallback, useState, useEffect } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'
import { useAppStore } from '../stores/appStore'
import { useI18nStore } from '../stores/i18nStore'
import { isInsuranceCapable } from '../constants/vehicleTypes'
import { usePageTitle } from '../hooks/usePageTitle'
import { useToast } from '../components/Toast'
import { api } from '../api'
import { Icon } from '../components/Icons'
import IconPickerModal from '../components/IconPickerModal'
import LoadingSpinner from '../components/LoadingSpinner'
import Select, { ADD_OPTION_VALUE, addOption } from '../components/Select'
import Toggle from '../components/Toggle'
import type { Auto, Institution, InstitutionCategory, ServiceAuto, ServiceInput } from '../types'

type ServiceScope = 'home' | 'auto'
type CoverageType = 'daños_a_terceros' | 'full_cover'

export default function ServiceFormPage() {
  const navigate = useNavigate()
  const { id } = useParams()
  const { homes, currencies, loadAll } = useAppStore()
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const isEdit = !!id
  const [searchParams] = useSearchParams()
  const rawQueryHomeId = Number(searchParams.get('home') || 0)
  const queryHomeId = Number.isInteger(rawQueryHomeId) && rawQueryHomeId > 0 ? rawQueryHomeId : 0
  const rawQueryAutoId = Number(searchParams.get('auto') || 0)
  const queryAutoId = Number.isInteger(rawQueryAutoId) && rawQueryAutoId > 0 ? rawQueryAutoId : 0
  const queryScope: ServiceScope = searchParams.get('scope') === 'auto' ? 'auto' : 'home'
  const [formData, setFormData] = useState({
    scope: queryScope as ServiceScope,
    home_id: 0,
    residential_id: 0,
    auto_id: queryAutoId,
    name: '',
    institution: '',
    currency_id: 0,
    frequency: 'monthly' as 'monthly' | 'yearly',
    suggested_amount: '0.00',
    active: true,
    icon_key: 'other',
    billing_type: 'variable' as 'fixed' | 'variable',
    billing_day: null as number | null,
    auto_generate: false,
    institution_id: 0,
    institution_analyzer_id: 0,
    is_recurring: false,
    start_date: '',
    end_date: '',
    automation_account_id: '',
    coverage_type: 'daños_a_terceros' as CoverageType,
    policy_number: '',
    certificate: '',
    insurer_number: '',
  })
  const [originalScope, setOriginalScope] = useState<ServiceScope | null>(null)
  const [hasBills, setHasBills] = useState(false)
  const [linkedAutos, setLinkedAutos] = useState<ServiceAuto[]>([])
  const [institutions, setInstitutions] = useState<Institution[]>([])
  const [autos, setAutos] = useState<Auto[]>([])
  const [analyzerOptions, setAnalyzerOptions] = useState<{id: number, analyzer_id: string, analyzer_name: string}[]>([])
  const [loading, setLoading] = useState(false)
  const [initializing, setInitializing] = useState(isEdit)
  const [showIconPicker, setShowIconPicker] = useState(false)
  const [noInstitutions, setNoInstitutions] = useState(false)
  const [noCompatibleInstitutions, setNoCompatibleInstitutions] = useState(false)
  const [destinationError, setDestinationError] = useState('')
  const [categories, setCategories] = useState<InstitutionCategory[]>([])
  const [quickOpen, setQuickOpen] = useState(false)
  const [quickName, setQuickName] = useState('')
  const [quickCategoryId, setQuickCategoryId] = useState<number | ''>('')
  const [quickSaving, setQuickSaving] = useState(false)
  const [quickError, setQuickError] = useState('')
  const [pendingScope, setPendingScope] = useState<ServiceScope | null>(null)

  const loadInstitutions = useCallback(async (scope: ServiceScope, currentId = 0) => {
    try {
      const list = await api.institutions.list(scope)
      let merged = list || []
      if (currentId > 0 && !merged.some((institution) => institution.id === currentId)) {
        const current = await api.institutions.get(currentId).catch(() => null)
        if (current) merged = [...merged, current]
      }
      setInstitutions(merged)
      if (merged.length === 0) {
        const all = await api.institutions.list().catch(() => [])
        setNoInstitutions((all || []).length === 0)
        setNoCompatibleInstitutions((all || []).length > 0)
      } else {
        setNoInstitutions(false)
        setNoCompatibleInstitutions(false)
      }
    } catch {
      setInstitutions([])
      setNoInstitutions(true)
      setNoCompatibleInstitutions(false)
    }
  }, [])

  const loadCategories = useCallback(async () => {
    try {
      const list = await api.institutionCategories.list()
      setCategories(list || [])
    } catch {
      setCategories([])
    }
  }, [])

  useEffect(() => {
    loadAll()
    loadCategories()
    api.autos.list().then((list) => setAutos(list || [])).catch(() => setAutos([]))
    loadInstitutions(queryScope, 0)
  }, [loadAll, loadCategories, loadInstitutions, queryScope])

  useEffect(() => {
    if (formData.institution_id) {
      loadAnalyzerOptions(formData.institution_id)
    } else {
      setAnalyzerOptions([])
    }
  }, [formData.institution_id])

  const loadAnalyzerOptions = async (institutionId: number) => {
    try {
      const options = await api.services.getAnalyzerOptions(institutionId)
      setAnalyzerOptions(options || [])
    } catch {
      setAnalyzerOptions([])
    }
  }

  useEffect(() => {
    if (!isEdit) return
    const load = async () => {
      try {
        const svc = await api.services.get(Number(id))
        if (!svc) return
        const scope: ServiceScope = svc.scope === 'auto' ? 'auto' : 'home'
        setOriginalScope(scope)
        setFormData(prev => ({
          ...prev,
          scope,
          home_id: svc.home_id ?? 0,
          residential_id: svc.residential_id ?? 0,
          auto_id: svc.auto_id ?? 0,
          name: svc.name,
          institution: svc.institution || '',
          currency_id: svc.currency_id,
          frequency: svc.frequency,
          suggested_amount: String(svc.suggested_amount),
          active: svc.active,
          icon_key: svc.icon_key || 'other',
          billing_type: svc.billing_type || 'variable',
          billing_day: svc.billing_day ?? null,
          auto_generate: svc.auto_generate || false,
          institution_id: svc.institution_id || 0,
          institution_analyzer_id: svc.institution_analyzer_id || 0,
          is_recurring: svc.is_recurring || false,
          start_date: svc.start_date || '',
          end_date: svc.end_date || '',
          automation_account_id: svc.automation_account_id ? String(svc.automation_account_id) : '',
        }))
        await loadInstitutions(scope, svc.institution_id || 0)
        api.bills.list(Number(id)).then((bills) => setHasBills((bills || []).length > 0)).catch(() => setHasBills(false))
        if (scope === 'home') {
          api.services.listAutos(Number(id)).then((list) => setLinkedAutos(list || [])).catch(() => setLinkedAutos([]))
        }
      } finally {
        setInitializing(false)
      }
    }
    load()
  }, [id, isEdit, loadInstitutions])

  useEffect(() => {
    if (isEdit || currencies.length === 0) return
    setFormData(prev => ({
      ...prev,
      currency_id: prev.currency_id || currencies[0].id,
      home_id: prev.scope === 'home' && !prev.home_id
        ? (homes.find((h) => h.id === queryHomeId)?.id ?? homes[0]?.id ?? 0)
        : prev.home_id,
      auto_id: prev.scope === 'auto' && !prev.auto_id
        ? (autos.some((a) => a.id === queryAutoId && isInsuranceCapable(a.vehicle_type))
          ? queryAutoId
          : (autos.find((a) => isInsuranceCapable(a.vehicle_type))?.id ?? 0))
        : prev.auto_id,
    }))
  }, [autos, currencies, homes, isEdit, queryAutoId, queryHomeId])

  usePageTitle(isEdit ? (formData.name || null) : t('services.create'))

  const selectedInstitution = institutions.find((institution) => institution.id === formData.institution_id)
  const selectedCategory = categories.find((category) => category.id === selectedInstitution?.category_id)
  const isInsurance = formData.scope === 'auto' && selectedCategory?.key === 'insurance'
  // Solo los vehículos asegurables pueden ser destino de un servicio scope=auto
  // (SPEC-191). En edición se conserva el vehículo ya asociado.
  const insurableAutos = autos.filter((auto) => isInsuranceCapable(auto.vehicle_type) || auto.id === formData.auto_id)
  const institutionMismatch = isEdit && !!selectedInstitution &&
    selectedInstitution.scope !== 'both' && selectedInstitution.scope !== formData.scope

  const applyScopeChange = (scope: ServiceScope) => {
    setDestinationError('')
    setFormData(prev => ({
      ...prev,
      scope,
      home_id: scope === 'home' ? (homes.find((h) => h.id === queryHomeId)?.id ?? homes[0]?.id ?? 0) : 0,
      auto_id: scope === 'auto'
        ? (autos.some((a) => a.id === queryAutoId && isInsuranceCapable(a.vehicle_type))
          ? queryAutoId
          : (autos.find((a) => isInsuranceCapable(a.vehicle_type))?.id ?? 0))
        : 0,
    }))
    loadInstitutions(scope, formData.institution_id)
  }

  const handleScopeChange = (scope: ServiceScope) => {
    if (scope === formData.scope) return
    if (isEdit && hasBills && originalScope !== scope) {
      setPendingScope(scope)
      return
    }
    applyScopeChange(scope)
  }

  const handleChange = (field: string, value: string | number | boolean | null) => {
    setFormData(prev => ({ ...prev, [field]: value }))
  }

  const filteredHomeId = !isEdit && homes.some((h) => h.id === queryHomeId) ? queryHomeId : 0
  const servicesPath = filteredHomeId ? `/services?home=${filteredHomeId}` : '/services'

  const openQuickCreate = () => {
    setQuickName('')
    setQuickCategoryId('')
    setQuickError('')
    setQuickOpen(true)
  }

  const handleQuickCreate = async () => {
    const name = quickName.trim()
    if (!name) {
      setQuickError(t('institutions.name_required'))
      return
    }
    setQuickSaving(true)
    setQuickError('')
    try {
      const created = await api.institutions.create({
        name,
        category_id: quickCategoryId === '' ? null : Number(quickCategoryId),
        scope: 'both',
      })
      if (created) {
        setInstitutions(prev => (
          prev.some((institution) => institution.id === created.id)
            ? prev
            : [...prev, created].sort((a, b) => a.name.localeCompare(b.name))
        ))
        setNoInstitutions(false)
        setNoCompatibleInstitutions(false)
        handleChange('institution_id', created.id)
        handleChange('institution_analyzer_id', 0)
        showToast(t('institutions.created'), 'success')
      }
      setQuickOpen(false)
      loadInstitutions(formData.scope, created?.id ?? 0)
    } catch (err: unknown) {
      setQuickError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setQuickSaving(false)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (formData.scope === 'auto' && autos.length === 0) {
      showToast(t('services.requires_auto'), 'error')
      return
    }
    if (formData.scope === 'auto' && !formData.auto_id) {
      setDestinationError(t('services.vehicle_required'))
      return
    }
    if (formData.scope === 'home' && !formData.home_id) {
      setDestinationError(t('services.home_required'))
      return
    }
    setDestinationError('')
    if (formData.auto_generate && formData.billing_type === 'fixed' && !formData.billing_day) {
      showToast(t('services.billing_day_required') || 'El día de facturación es requerido para facturación automática', 'error')
      return
    }
    setLoading(true)
    try {
      const data: ServiceInput = {
        scope: formData.scope,
        home_id: formData.scope === 'home' ? formData.home_id : null,
        residential_id: formData.scope === 'home' && formData.residential_id
          ? formData.residential_id
          : undefined,
        auto_id: formData.scope === 'auto' ? formData.auto_id : null,
        name: formData.name,
        institution: formData.institution,
        currency_id: formData.currency_id,
        frequency: formData.frequency,
        suggested_amount: parseFloat(formData.suggested_amount) || 0,
        active: formData.active,
        icon_key: formData.icon_key,
        billing_type: formData.billing_type,
        billing_day: formData.billing_day,
        auto_generate: formData.auto_generate,
        institution_id: formData.institution_id || undefined,
        institution_analyzer_id: formData.institution_analyzer_id || undefined,
        is_recurring: formData.is_recurring,
        start_date: formData.is_recurring && formData.start_date ? formData.start_date : undefined,
        end_date: formData.is_recurring && formData.end_date ? formData.end_date : undefined,
        automation_account_id: formData.automation_account_id
          ? Number(formData.automation_account_id)
          : undefined,
      }
      if (isInsurance) {
        data.policy = {
          coverage_type: formData.coverage_type,
          policy_number: formData.policy_number,
          certificate: formData.certificate || null,
          insurer_number: formData.insurer_number,
        }
      }
      if (isEdit && hasBills && originalScope !== formData.scope) {
        data.confirm_scope_change = true
      }
      if (isEdit) {
        await api.services.update(Number(id), data)
      } else {
        await api.services.create(data)
      }
      showToast(t('services.saved_success') || 'Servicio guardado', 'success')
      navigate(servicesPath)
    } catch (err: unknown) {
      const message = (err as { message?: string })?.message || t('errors.generic')
      showToast(message, 'error')
    } finally {
      setLoading(false)
    }
  }

  if (initializing) return <LoadingSpinner />

  if (noInstitutions) {
    return (
      <DependencyWarning
        icon="building"
        title={t('services.institution_required_title')}
        subtitle={t('services.institution_required_subtitle')}
        actionLabel={t('institutions.new')}
        onAction={() => navigate('/institutions/new')}
      />
    )
  }

  return (
    <>
    <div className="max-w-xl mx-auto bg-card rounded-ios shadow-ios p-4 sm:p-6">
      <h2 className="text-lg sm:text-xl font-bold mb-4 sm:mb-6">{t(isEdit ? 'services.edit' : 'services.create')}</h2>
      <form onSubmit={handleSubmit} className="space-y-5">
        <div>
          <label className="block text-sm font-medium mb-1">{t('services.scope')}</label>
          <Select
            options={[
              { value: 'home', label: t('services.scope_home') },
              { value: 'auto', label: t('services.scope_auto') },
            ]}
            value={formData.scope}
            onChange={(v) => handleScopeChange(v as ServiceScope)}
          />
        </div>

        {formData.scope === 'home' ? (
          homes.length === 0 ? (
            <div className="rounded-ios-sm border border-dashed border-border p-4">
              <p className="text-sm font-medium">{t('services.home_required_title')}</p>
              <p className="text-sm text-text-secondary mt-1">{t('services.home_required_subtitle')}</p>
              <button
                type="button"
                onClick={() => navigate('/home/new')}
                className="mt-3 inline-flex items-center gap-2 px-4 py-2 bg-primary/10 text-primary rounded-ios-sm hover:bg-primary/20 transition-colors min-h-[44px] text-sm font-medium"
              >
                <Icon name="plus" className="w-4 h-4" />
                {t('home.create')}
              </button>
            </div>
          ) : (
            <div>
              <label className="block text-sm font-medium mb-1">{t('services.home')}</label>
              <Select
                options={homes.map(h => ({ value: h.id, label: h.name }))}
                value={formData.home_id}
                onChange={(v) => {
                  setDestinationError('')
                  const nextHome = homes.find(h => h.id === Number(v))
                  setFormData(prev => ({
                    ...prev,
                    home_id: Number(v),
                    residential_id: prev.residential_id === (nextHome?.residential_id ?? 0)
                      ? prev.residential_id
                      : 0,
                  }))
                }}
                searchable
              />
              {destinationError && <p className="text-sm text-danger mt-1">{destinationError}</p>}
              {(() => {
                const selected = homes.find(h => h.id === formData.home_id)
                const residentialId = selected?.residential_id ?? 0
                if (!residentialId) return null
                return (
                  <div className="mt-3 flex items-center justify-between gap-4 rounded-ios-sm border border-border p-3">
                    <div className="min-w-0">
                      <p className="text-sm font-medium">{t('services.residential_common')}</p>
                      <p className="text-xs text-text-secondary">{t('services.residential_hint')}</p>
                    </div>
                    <Toggle
                      checked={formData.residential_id === residentialId}
                      onChange={(checked) => handleChange('residential_id', checked ? residentialId : 0)}
                      ariaLabel={t('services.residential_common')}
                    />
                  </div>
                )
              })()}
            </div>
          )
        ) : insurableAutos.length === 0 ? (
          <div className="rounded-ios-sm border border-dashed border-border p-4 text-center">
            <p className="text-sm text-text-secondary mb-3">{t('services.requires_auto')}</p>
            <button
              type="button"
              onClick={() => navigate('/autos/new')}
              className="inline-flex items-center justify-center gap-2 px-4 py-2 bg-card border-2 border-dashed border-border rounded-ios text-primary font-semibold hover:border-primary hover:bg-primary/5 transition-colors min-h-[44px]"
            >
              <Icon name="plus" className="w-4 h-4" />
              {t('autos.create')}
            </button>
          </div>
        ) : (
          <div>
            <label className="block text-sm font-medium mb-1">{t('services.vehicle')}</label>
            <Select
              options={insurableAutos.map(auto => ({
                value: auto.id,
                label: `${auto.brand} ${auto.model}${auto.placa ? ` (${auto.placa})` : ''}`,
              }))}
              value={formData.auto_id}
              onChange={(v) => {
                setDestinationError('')
                handleChange('auto_id', v as number)
              }}
              searchable
            />
            {destinationError && <p className="text-sm text-danger mt-1">{destinationError}</p>}
          </div>
        )}

        {isEdit && formData.scope === 'home' && linkedAutos.length > 0 && (
          <div className="rounded-ios-sm bg-primary/5 border border-primary/20 p-3">
            <p className="text-sm text-text-secondary">
              {t('services.linked_autos_notice').replace('{count}', String(linkedAutos.length))}
            </p>
            <button
              type="button"
              onClick={() => handleScopeChange('auto')}
              className="mt-2 text-sm font-semibold text-primary hover:underline min-h-[36px]"
            >
              {t('services.switch_to_auto')}
            </button>
          </div>
        )}

        <div>
          <label className="block text-sm font-medium mb-1">{t('services.name')}</label>
          <input
            type="text"
            value={formData.name}
            onChange={(e) => handleChange('name', e.target.value)}
            className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
            required
          />
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('services.institution')}</label>
          {noCompatibleInstitutions ? (
            <div className="rounded-ios-sm border border-dashed border-border p-4">
              <p className="text-sm text-text-secondary mb-3">{t('services.no_compatible_institutions')}</p>
              <button
                type="button"
                onClick={openQuickCreate}
                className="inline-flex items-center gap-2 px-4 py-2 bg-primary/10 text-primary rounded-ios-sm hover:bg-primary/20 transition-colors min-h-[44px] text-sm font-medium"
              >
                <Icon name="plus" className="w-4 h-4" />
                {t('app.add')}
              </button>
            </div>
          ) : (
            <Select
              options={[
                ...institutions.map(i => ({ value: i.id, label: i.name })),
                addOption(t('app.add')),
              ]}
              value={formData.institution_id}
              onChange={(v) => {
                if (v === ADD_OPTION_VALUE) {
                  openQuickCreate()
                  return
                }
                handleChange('institution_id', v as number)
                handleChange('institution_analyzer_id', 0)
              }}
              searchable
              placeholder="Seleccionar institución"
            />
          )}
          {institutionMismatch && (
            <p className="text-sm text-warning mt-1">{t('services.institution_scope_mismatch')}</p>
          )}
        </div>
        {analyzerOptions.length > 0 && (
          <div>
            <label className="block text-sm font-medium mb-1">Analizador</label>
            <Select
              options={analyzerOptions.map(a => ({ value: a.id, label: a.analyzer_name }))}
              value={formData.institution_analyzer_id}
              onChange={(v) => handleChange('institution_analyzer_id', v as number)}
            />
          </div>
        )}
        {isInsurance && (
          <div className="rounded-ios-sm border border-border p-4 space-y-4">
            <div>
              <label className="block text-sm font-medium mb-1">{t('services.coverage')}</label>
              <Select
                options={[
                  { value: 'daños_a_terceros', label: t('services.coverage_third_party') },
                  { value: 'full_cover', label: t('services.coverage_full') },
                ]}
                value={formData.coverage_type}
                onChange={(v) => handleChange('coverage_type', v as CoverageType)}
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('services.policy_number')}</label>
              <input
                type="text"
                value={formData.policy_number}
                onChange={(e) => handleChange('policy_number', e.target.value)}
                className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('services.certificate')}</label>
              <input
                type="text"
                value={formData.certificate}
                onChange={(e) => handleChange('certificate', e.target.value)}
                className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('services.insurer_number')}</label>
              <input
                type="text"
                value={formData.insurer_number}
                onChange={(e) => handleChange('insurer_number', e.target.value)}
                className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
          </div>
        )}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-medium mb-1">{t('services.currency')}</label>
            <Select
              options={currencies.map(c => ({ value: c.id, label: `${c.code} (${c.symbol})` }))}
              value={formData.currency_id}
              onChange={(v) => handleChange('currency_id', v as number)}
              searchable
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{t('services.frequency')}</label>
            <Select
              options={[
                { value: 'monthly', label: t('frequency.monthly') },
                { value: 'yearly', label: t('frequency.yearly') },
              ]}
              value={formData.frequency}
              onChange={(v) => handleChange('frequency', v as 'monthly' | 'yearly')}
            />
          </div>
        </div>
        <div>
          <label className="block text-sm font-medium mb-1">{t('services.suggested_amount')}</label>
          <input
            type="number"
            step="0.01"
            value={formData.suggested_amount}
            onChange={(e) => handleChange('suggested_amount', e.target.value)}
            className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
            required
          />
        </div>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="block text-sm font-medium mb-1">{t('services.billing_type')}</label>
            <Select
              options={[
                { value: 'variable', label: t('billing_type.variable') },
                { value: 'fixed', label: t('billing_type.fixed') },
              ]}
              value={formData.billing_type}
              onChange={(v) => handleChange('billing_type', v as 'fixed' | 'variable')}
            />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{t('services.billing_day')}</label>
            <input
              type="number"
              min="1"
              max="31"
              value={formData.billing_day ?? ''}
              onChange={(e) => {
                const val = e.target.value
                handleChange('billing_day', val === '' ? null : parseInt(val) || null)
              }}
              className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
            />
          </div>
        </div>
        <div className="flex items-center gap-3">
          <Toggle
            checked={formData.auto_generate}
            onChange={(checked) => handleChange('auto_generate', checked)}
            ariaLabel={t('services.auto_generate')}
          />
          <span className="text-sm font-medium">{t('services.auto_generate')}</span>
        </div>
        <div className="flex items-center gap-3">
          <Toggle
            checked={formData.is_recurring}
            onChange={(checked) => {
              handleChange('is_recurring', checked)
              if (!checked) {
                handleChange('start_date', '')
                handleChange('end_date', '')
              }
            }}
            ariaLabel="Recurrente"
          />
          <span className="text-sm font-medium">Recurrente</span>
        </div>
        {formData.is_recurring && (
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium mb-1">Fecha de inicio</label>
              <input
                type="date"
                value={formData.start_date}
                onChange={(e) => handleChange('start_date', e.target.value)}
                className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">Fecha de fin (opcional)</label>
              <input
                type="date"
                value={formData.end_date}
                onChange={(e) => handleChange('end_date', e.target.value)}
                className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
          </div>
        )}
        <div>
          <label className="block text-sm font-medium mb-2">{t('services.icon')}</label>
          <button
            type="button"
            onClick={() => setShowIconPicker(true)}
            className="flex items-center gap-3 px-4 py-3 border border-border rounded-ios-sm hover:border-primary/50 transition-colors w-full"
          >
            <Icon name={formData.icon_key} className="w-6 h-6 text-primary" />
            <span className="text-sm text-text-secondary">{t('services.select_icon')}</span>
            <Icon name="chevron" className="w-4 h-4 ml-auto text-text-secondary" />
          </button>
        </div>
        <IconPickerModal
          isOpen={showIconPicker}
          selectedIcon={formData.icon_key}
          onSelect={(key) => setFormData(prev => ({ ...prev, icon_key: key }))}
          onClose={() => setShowIconPicker(false)}
        />
        <div className="flex items-center gap-3">
          <Toggle
            checked={formData.active}
            onChange={(checked) => handleChange('active', checked)}
            ariaLabel={t('services.active')}
          />
          <span className="text-sm font-medium">{t('services.active')}</span>
        </div>
        <div className="flex justify-end gap-3 pt-4 border-t border-border">
          <button
            type="button"
            onClick={() => navigate(servicesPath)}
            className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors flex items-center gap-2 min-h-[44px]"
          >
            <Icon name="cancel" className="w-4 h-4" />
            {t('app.cancel')}
          </button>
          <button
            type="submit"
            disabled={loading}
            className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors flex items-center gap-2 min-h-[44px]"
          >
            <Icon name="save" className="w-4 h-4" />
            {loading ? t('app.saving') : t('app.save')}
          </button>
        </div>
      </form>
    </div>

    {quickOpen && (
      <div
        className="fixed inset-0 bg-black/50 flex items-center justify-center z-[70] p-4"
        role="dialog"
        aria-modal="true"
        aria-labelledby="quick-institution-title"
      >
        <div className="bg-card rounded-ios shadow-ios w-full max-w-sm max-h-[90vh] flex flex-col">
          <div className="p-4 border-b border-border flex items-center justify-between gap-3">
            <h3 id="quick-institution-title" className="text-lg font-bold">{t('institutions.create')}</h3>
            <button
              type="button"
              onClick={() => setQuickOpen(false)}
              className="p-2 text-text-secondary hover:text-text rounded-full transition-colors"
              aria-label={t('app.close')}
            >
              <Icon name="cancel" className="w-5 h-5" />
            </button>
          </div>

          <div className="flex-1 overflow-y-auto p-4 space-y-4">
            <div>
              <label className="block text-sm font-medium mb-1">{t('institutions.name')}</label>
              <input
                type="text"
                value={quickName}
                onChange={(event) => setQuickName(event.target.value)}
                placeholder={t('institutions.name_placeholder')}
                className="w-full px-3 py-2 bg-card text-text border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px] placeholder:text-text-secondary"
                autoFocus
              />
              {quickError && <p className="text-sm text-danger mt-1">{quickError}</p>}
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('institutions.category')}</label>
              <Select
                options={[
                  { value: '', label: t('institutions.uncategorized') },
                  ...categories.map((category) => ({ value: category.id, label: category.name })),
                ]}
                value={quickCategoryId}
                onChange={(value) => setQuickCategoryId(value === '' ? '' : Number(value))}
                placeholder={t('institutions.select_category')}
                searchable
                searchPlaceholder={t('app.search')}
                emptyLabel={t('app.no_results')}
              />
            </div>
          </div>

          <div className="p-4 border-t border-border flex justify-end gap-3">
            <button
              type="button"
              onClick={() => setQuickOpen(false)}
              className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors min-h-[44px]"
            >
              {t('app.cancel')}
            </button>
            <button
              type="button"
              onClick={handleQuickCreate}
              disabled={quickSaving}
              className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors min-h-[44px]"
            >
              {quickSaving ? t('app.saving') : t('app.create')}
            </button>
          </div>
        </div>
      </div>
    )}

    {pendingScope && (
      <div
        className="fixed inset-0 bg-black/50 flex items-center justify-center z-[60] p-4"
        role="dialog"
        aria-modal="true"
        aria-labelledby="scope-change-title"
      >
        <div className="bg-card rounded-ios shadow-ios w-full max-w-md">
          <div className="p-4 border-b border-border flex items-center justify-between gap-3">
            <h3 id="scope-change-title" className="text-lg font-bold">{t('services.scope_change_title')}</h3>
            <button
              type="button"
              onClick={() => setPendingScope(null)}
              className="p-2 text-text-secondary hover:text-text rounded-full transition-colors"
              aria-label={t('app.close')}
            >
              <Icon name="cancel" className="w-5 h-5" />
            </button>
          </div>
          <p className="p-4 text-sm text-text-secondary">{t('services.scope_change_warning')}</p>
          <div className="p-4 border-t border-border flex justify-end gap-3">
            <button
              type="button"
              onClick={() => setPendingScope(null)}
              className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors min-h-[44px]"
            >
              {t('app.cancel')}
            </button>
            <button
              type="button"
              onClick={() => {
                const scope = pendingScope
                setPendingScope(null)
                applyScopeChange(scope)
              }}
              className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover transition-colors min-h-[44px]"
            >
              {t('services.scope_change_confirm')}
            </button>
          </div>
        </div>
      </div>
    )}
    </>
  )
}

function DependencyWarning({ icon, title, subtitle, actionLabel, onAction }: {
  icon: string; title: string; subtitle: string; actionLabel: string; onAction: () => void
}) {
  return (
    <div className="bg-card rounded-ios shadow-ios p-12 text-center max-w-md mx-auto mt-8">
      <div className="w-16 h-16 mx-auto mb-5 text-amber-500 opacity-80">
        <Icon name={icon} className="w-full h-full" />
      </div>
      <h3 className="text-xl font-semibold mb-2">{title}</h3>
      <p className="text-text-secondary mb-6">{subtitle}</p>
      <button
        onClick={onAction}
        className="inline-flex items-center justify-center gap-2 px-6 py-3 bg-card border-2 border-dashed border-border rounded-ios text-primary font-semibold hover:border-primary hover:bg-primary/5 transition-colors min-w-48"
      >
        <Icon name="plus" className="w-5 h-5" />
        {actionLabel}
      </button>
    </div>
  )
}
