import { useEffect, useState } from 'react'
import { api } from '../../api'
import { useAppStore } from '../../stores/appStore'
import { useI18nStore } from '../../stores/i18nStore'
import { gasStationOptions } from '../../utils/auto'
import { Icon } from '../Icons'
import NumberInput from '../NumberInput'
import QuickInstitutionModal from '../QuickInstitutionModal'
import Select, { ADD_OPTION_VALUE, addOption } from '../Select'
import type { Auto, AutoFuelLog, AutoFuelType, AutoFuelUnit, Institution, InstitutionCategory } from '../../types'

function todayISO(): string {
  const now = new Date()
  const offset = now.getTimezoneOffset()
  return new Date(now.getTime() - offset * 60 * 1000).toISOString().slice(0, 10)
}

const fieldClass =
  'w-full px-3 py-2 bg-card text-text border border-border rounded-ios-sm focus:outline-none focus:border-primary min-h-[44px] placeholder:text-text-secondary'

type Props = {
  auto: Auto
  log?: AutoFuelLog | null
  onSaved: () => void
  onCancel: () => void
}

export default function FuelLogModal({ auto, log, onSaved, onCancel }: Props) {
  const { t } = useI18nStore()
  const { currencies, loadCurrencies } = useAppStore()
  const isEditing = !!log

  const [institutions, setInstitutions] = useState<Institution[]>([])
  const [categories, setCategories] = useState<InstitutionCategory[]>([])
  const [loading, setLoading] = useState(true)
  const [filledOn, setFilledOn] = useState(log?.filled_on ?? todayISO())
  const [fuelType, setFuelType] = useState<'gasoline' | 'diesel' | ''>(
    log?.fuel_type ?? (auto.fuel_type === 'gasoline' || auto.fuel_type === 'diesel' ? auto.fuel_type : '')
  )
  const [quantity, setQuantity] = useState<number | ''>(log?.quantity ?? '')
  const [unit, setUnit] = useState<AutoFuelUnit>(log?.unit ?? 'liters')
  const [amount, setAmount] = useState<number | ''>(log?.amount ?? '')
  const [currencyId, setCurrencyId] = useState<number | ''>(log?.currency_id ?? '')
  const [institutionId, setInstitutionId] = useState<number | ''>(log?.institution_id ?? '')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [quickOpen, setQuickOpen] = useState(false)

  useEffect(() => {
    loadCurrencies()
    Promise.all([api.institutions.list('auto'), api.institutionCategories.list()])
      .then(([institutionList, categoryList]) => {
        setInstitutions(institutionList || [])
        setCategories(categoryList || [])
      })
      .catch((err: unknown) => setError(err instanceof Error ? err.message : t('errors.generic')))
      .finally(() => setLoading(false))
  }, [loadCurrencies, t])

  useEffect(() => {
    if (!currencyId && currencies.length > 0) {
      setCurrencyId(log?.currency_id ?? currencies[0].id)
    }
  }, [currencies, currencyId, log])

  const gasCategory = categories.find((category) => category.key === 'gas_station')
  const gasStations = gasStationOptions(institutions, categories)
  const stationOptions = [
    ...gasStations.map((institution) => ({ value: institution.id, label: institution.name })),
    ...(gasCategory ? [addOption(t('app.add'))] : []),
  ]
  const currencyOptions = currencies.map((currency) => ({
    value: currency.id,
    label: `${currency.code} (${currency.symbol})`,
  }))
  const fuelTypeOptions: Array<{ value: AutoFuelType; label: string }> = [
    { value: 'gasoline', label: t('autos.fuel_types.gasoline') },
    { value: 'diesel', label: t('autos.fuel_types.diesel') },
  ]
  const lockedFuelType = !isEditing && (auto.fuel_type === 'gasoline' || auto.fuel_type === 'diesel')

  const handleSubmit = async () => {
    setError('')
    if (!filledOn) {
      setError(t('autos.fuel.date_required'))
      return
    }
    if (!fuelType) {
      setError(t('autos.fuel.fuel_type_required'))
      return
    }
    if (quantity === '' || Number(quantity) <= 0) {
      setError(t('autos.fuel.quantity_required'))
      return
    }
    if (amount === '' || Number(amount) <= 0) {
      setError(t('autos.fuel.amount_required'))
      return
    }
    if (!currencyId) {
      setError(t('autos.fuel.currency_required'))
      return
    }
    if (!institutionId) {
      setError(t('autos.fuel.gas_station_required'))
      return
    }
    if (!gasCategory) {
      setError(t('autos.fuel.gas_station_category_missing'))
      return
    }

    setSubmitting(true)
    try {
      const body = {
        filled_on: filledOn,
        fuel_type: fuelType,
        quantity: Number(quantity),
        unit,
        amount: Number(amount),
        currency_id: Number(currencyId),
        institution_id: Number(institutionId),
      }
      const saved = isEditing && log
        ? await api.autos.updateFuelLog(auto.id, log.id, body)
        : await api.autos.createFuelLog(auto.id, body)
      if (!saved) throw new Error(t('autos.fuel.save_error'))
      onSaved()
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t('autos.fuel.save_error'))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-[60] p-4">
      <div
        className="bg-card rounded-ios shadow-ios w-full max-w-lg max-h-[90vh] flex flex-col"
        onClick={(event) => event.stopPropagation()}
      >
        <div className="p-4 border-b border-border flex items-center justify-between gap-3">
          <h3 className="text-lg font-bold">
            {isEditing ? t('autos.fuel.edit') : t('autos.fuel.add')}
          </h3>
          <button
            type="button"
            onClick={onCancel}
            className="p-2 text-text-secondary hover:text-text rounded-full transition-colors"
            aria-label={t('app.cancel')}
          >
            <Icon name="cancel" className="w-5 h-5" />
          </button>
        </div>

        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          {loading ? (
            <p className="text-text-secondary text-center py-6">{t('app.loading')}</p>
          ) : (
            <>
              <div>
                <label className="block text-sm font-medium mb-1">{t('autos.fuel.date')}</label>
                <input
                  type="date"
                  value={filledOn}
                  max={todayISO()}
                  onChange={(event) => setFilledOn(event.target.value)}
                  className={fieldClass}
                  required
                />
              </div>

              <div>
                <label className="block text-sm font-medium mb-1">{t('autos.fuel.fuel_type')}</label>
                <Select
                  options={fuelTypeOptions}
                  value={fuelType}
                  onChange={(value) => setFuelType(value as 'gasoline' | 'diesel')}
                  placeholder={t('autos.fuel.fuel_type_placeholder')}
                  disabled={lockedFuelType}
                />
                {lockedFuelType && (
                  <p className="text-xs text-text-secondary mt-1">{t('autos.fuel.fuel_type_from_auto')}</p>
                )}
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium mb-1">{t('autos.fuel.quantity')}</label>
                  <NumberInput
                    value={quantity}
                    onValueChange={setQuantity}
                    placeholder={t('autos.fuel.quantity_placeholder')}
                    min={0}
                    required
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium mb-1">{t('autos.fuel.unit')}</label>
                  <Select
                    options={[
                      { value: 'liters', label: t('autos.fuel.unit_liters') },
                      { value: 'gallons', label: t('autos.fuel.unit_gallons') },
                    ]}
                    value={unit}
                    onChange={(value) => setUnit(value as AutoFuelUnit)}
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium mb-1">{t('autos.fuel.amount')}</label>
                  <NumberInput
                    value={amount}
                    onValueChange={setAmount}
                    placeholder={t('autos.fuel.amount_placeholder')}
                    min={0}
                    required
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium mb-1">{t('autos.fuel.currency')}</label>
                  <Select
                    options={currencyOptions}
                    value={currencyId}
                    onChange={(value) => setCurrencyId(Number(value))}
                    searchable
                    searchPlaceholder={t('app.search')}
                    emptyLabel={t('app.no_results')}
                  />
                </div>
              </div>

              <div>
                <label className="block text-sm font-medium mb-1">{t('autos.fuel.gas_station')}</label>
                <Select
                  options={stationOptions}
                  value={institutionId}
                  onChange={(value) => {
                    if (value === ADD_OPTION_VALUE) {
                      setQuickOpen(true)
                      return
                    }
                    setInstitutionId(Number(value))
                  }}
                  searchable
                  searchPlaceholder={t('app.search')}
                  emptyLabel={t('app.no_results')}
                  placeholder={t('autos.fuel.gas_station_placeholder')}
                />
                {!gasCategory && (
                  <p className="text-sm text-danger mt-1">{t('autos.fuel.gas_station_category_missing')}</p>
                )}
              </div>

              {error && <p className="text-sm text-danger">{error}</p>}
            </>
          )}
        </div>

        <div className="p-4 border-t border-border flex justify-end gap-3">
          <button
            type="button"
            onClick={onCancel}
            className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors min-h-[44px]"
          >
            {t('app.cancel')}
          </button>
          <button
            type="button"
            onClick={handleSubmit}
            disabled={submitting || loading || !gasCategory}
            className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors min-h-[44px]"
          >
            {submitting ? t('app.saving') : t('app.save')}
          </button>
        </div>
      </div>

      {quickOpen && gasCategory && (
        <QuickInstitutionModal
          title={t('autos.fuel.add_gas_station')}
          categoryID={gasCategory.id}
          categoryName={gasCategory.name}
          scope="auto"
          onCreated={(institution) => {
            setInstitutions((current) => [...current, institution])
            setInstitutionId(institution.id)
          }}
          onClose={() => setQuickOpen(false)}
        />
      )}
    </div>
  )
}
