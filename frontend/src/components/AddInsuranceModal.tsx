import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../api'
import { useAppStore } from '../stores/appStore'
import { useCurrencyFormatStore } from '../stores/currencyFormatStore'
import { useI18nStore } from '../stores/i18nStore'
import { Icon } from './Icons'
import type { AutoService, Service } from '../types'
import { resolveCurrency } from '../utils/currency'

interface AddInsuranceModalProps {
  autoId: number
  onAdd: () => void
  onCancel: () => void
  insurance?: AutoService | null
}

export default function AddInsuranceModal({ autoId, onAdd, onCancel, insurance }: AddInsuranceModalProps) {
  const isEditing = !!insurance
  const navigate = useNavigate()
  const { t } = useI18nStore()
  const formatMoney = useCurrencyFormatStore(s => s.formatMoney)
  const { currencies, loadCurrencies } = useAppStore()
  const currencyLabel = (currencyId: number) => {
    const resolved = resolveCurrency(currencies, { id: currencyId })
    return resolved.symbol || resolved.code
  }
  const [services, setServices] = useState<Service[]>([])
  const [search, setSearch] = useState('')
  const [selectedServiceId, setSelectedServiceId] = useState<number | null>(insurance?.service_id ?? null)
  const [coverageType, setCoverageType] = useState<'daños_a_terceros' | 'full_cover'>(insurance?.coverage_type ?? 'daños_a_terceros')
  const [policyNumber, setPolicyNumber] = useState(insurance?.policy_number ?? '')
  const [certificate, setCertificate] = useState(insurance?.certificate ?? '')
  const [insurerNumber, setInsurerNumber] = useState(insurance?.insurer_number ?? '')
  const [loading, setLoading] = useState(!isEditing)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    if (isEditing) return
    api.autos.availableServices(autoId).then((data) => {
      setServices(data || [])
      setLoading(false)
    })
    loadCurrencies()
  }, [autoId, isEditing, loadCurrencies])

  const filtered = services.filter(s =>
    s.name.toLowerCase().includes(search.toLowerCase())
  )

  const handleSubmit = async () => {
    if (!selectedServiceId) return
    setSubmitting(true)
    const body = {
      coverage_type: coverageType,
      policy_number: policyNumber,
      certificate: certificate || undefined,
      insurer_number: insurerNumber
    }
    try {
      if (isEditing && insurance) {
        await api.autos.updateService(autoId, insurance.service_id, body)
      } else {
        await api.autos.addService(autoId, { service_id: selectedServiceId, ...body })
      }
      onAdd()
    } catch {
      setSubmitting(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-[60] p-4">
      <div className="bg-card rounded-ios shadow-ios w-full max-w-lg max-h-[80vh] flex flex-col" onClick={e => e.stopPropagation()}>
        <div className="p-4 border-b border-border">
          <div className="flex items-center justify-between gap-3">
            <h3 className="text-lg font-bold">{isEditing ? 'Editar Seguro' : 'Agregar Seguro'}</h3>
            <button
              onClick={onCancel}
              className="w-8 h-8 rounded-full flex items-center justify-center text-text-secondary hover:bg-bg transition-colors shrink-0"
              title="Cerrar"
              aria-label="Cerrar"
            >
              <Icon name="cancel" className="w-4 h-4" />
            </button>
          </div>
          {!isEditing && (
            <input
              type="text"
              placeholder="Buscar servicio..."
              value={search}
              onChange={e => setSearch(e.target.value)}
              className="w-full mt-3 px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
            />
          )}
        </div>
        {!isEditing && (
          <div className="flex-1 overflow-y-auto p-4">
            {loading ? (
              <p className="text-text-secondary text-center py-4">Cargando...</p>
            ) : services.length === 0 ? (
              <div className="text-center py-4">
                <p className="text-text-secondary mb-3">{t('autos.insurance_empty')}</p>
                <button
                  type="button"
                  onClick={() => {
                    onCancel()
                    navigate(`/services/new?scope=auto&auto=${autoId}`)
                  }}
                  className="inline-flex items-center justify-center gap-2 px-4 py-2 bg-primary/10 text-primary rounded-ios-sm hover:bg-primary/20 transition-colors min-h-[44px] text-sm font-medium"
                >
                  <Icon name="plus" className="w-4 h-4" />
                  {t('autos.insurance_create_service')}
                </button>
              </div>
            ) : filtered.length === 0 ? (
              <p className="text-text-secondary text-center py-4">{t('app.no_results')}</p>
            ) : (
              <div className="space-y-2">
                {filtered.map(svc => (
                  <button
                    key={svc.id}
                    onClick={() => setSelectedServiceId(svc.id)}
                    className={`w-full flex items-center gap-3 p-3 rounded-ios-sm border text-left transition-colors ${
                      selectedServiceId === svc.id
                        ? 'border-primary bg-primary/5'
                        : 'border-border hover:border-primary/50'
                    }`}
                  >
                    <div className="w-9 h-9 rounded-ios bg-primary/10 text-primary flex items-center justify-center flex-shrink-0">
                      <Icon name={svc.icon_key || 'other'} className="w-5 h-5" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="font-medium text-sm truncate">{svc.name}</p>
                      <p className="text-xs text-text-secondary">{formatMoney(svc.suggested_amount, currencyLabel(svc.currency_id))} · {svc.frequency === 'monthly' ? 'Mensual' : 'Anual'}</p>
                    </div>
                  </button>
                ))}
              </div>
            )}
          </div>
        )}
        {selectedServiceId && (
          <div className="p-4 border-t border-border">
            <p className="text-sm font-medium mb-2">Tipo de cobertura</p>
            <div className="flex gap-2 mb-4">
              <button
                onClick={() => setCoverageType('daños_a_terceros')}
                className={`flex-1 px-3 py-2 rounded-ios-sm border text-sm font-medium transition-colors ${
                  coverageType === 'daños_a_terceros'
                    ? 'border-amber-400 bg-amber-50 text-amber-700 dark:border-amber-600 dark:bg-amber-900/30 dark:text-amber-300'
                    : 'border-border hover:border-amber-300 dark:hover:border-amber-700'
                }`}
              >
                Daños a terceros
              </button>
              <button
                onClick={() => setCoverageType('full_cover')}
                className={`flex-1 px-3 py-2 rounded-ios-sm border text-sm font-medium transition-colors ${
                  coverageType === 'full_cover'
                    ? 'border-green-400 bg-green-50 text-green-700 dark:border-green-600 dark:bg-green-900/30 dark:text-green-300'
                    : 'border-border hover:border-green-300 dark:hover:border-green-700'
                }`}
              >
                Full Cover
              </button>
            </div>
            <div className="space-y-3 mb-4">
              <div>
                <label className="block text-sm font-medium mb-1">Número de póliza</label>
                <input
                  type="text"
                  value={policyNumber}
                  onChange={e => setPolicyNumber(e.target.value)}
                  placeholder="Ej: POL-2026-001"
                  className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
                  required
                />
              </div>
              <div>
                <label className="block text-sm font-medium mb-1">Certificado (opcional)</label>
                <input
                  type="text"
                  value={certificate}
                  onChange={e => setCertificate(e.target.value)}
                  placeholder="Ej: CERT-123456"
                  className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
                />
              </div>
              <div>
                <label className="block text-sm font-medium mb-1">Número de aseguradora</label>
                <input
                  type="text"
                  value={insurerNumber}
                  onChange={e => setInsurerNumber(e.target.value)}
                  placeholder="Ej: ASEG-987654"
                  className="w-full px-3 py-2 border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px]"
                  required
                />
              </div>
            </div>
            <div className="flex justify-end gap-3">
              <button
                onClick={onCancel}
                className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors min-h-[44px]"
              >
                Cancelar
              </button>
              <button
                onClick={handleSubmit}
                disabled={submitting}
                className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors min-h-[44px]"
              >
                {submitting ? (isEditing ? 'Guardando...' : 'Asociando...') : (isEditing ? 'Guardar' : 'Asociar')}
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}