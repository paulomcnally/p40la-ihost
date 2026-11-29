import { useEffect, useState } from 'react'
import { api } from '../api'
import { useAppStore } from '../stores/appStore'
import { useI18nStore } from '../stores/i18nStore'
import { Icon } from './Icons'
import NumberInput from './NumberInput'
import Select from './Select'
import type { AutoRental } from '../types'

interface AutoRentalModalProps {
  autoId: number
  rental?: AutoRental | null
  onSaved: () => void
  onCancel: () => void
}

function todayISO(): string {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')}`
}

function rentalDays(start: string, end: string): number {
  if (!start || !end) return 0
  const startDate = new Date(`${start}T00:00:00`)
  const endDate = new Date(`${end}T00:00:00`)
  if (Number.isNaN(startDate.getTime()) || Number.isNaN(endDate.getTime()) || endDate < startDate) return 0
  return Math.round((endDate.getTime() - startDate.getTime()) / 86400000) + 1
}

export default function AutoRentalModal({ autoId, rental, onSaved, onCancel }: AutoRentalModalProps) {
  const { t } = useI18nStore()
  const { currencies, loadCurrencies } = useAppStore()
  const isEdit = !!rental
  const [form, setForm] = useState({
    start_date: rental?.start_date || todayISO(),
    end_date: rental?.end_date || todayISO(),
    daily_amount: rental?.daily_amount ?? 0,
    currency_id: rental?.currency_id || 0,
    status: (rental?.status || 'pending') as 'pending' | 'paid',
    tenant: rental?.tenant || '',
    notes: rental?.notes || '',
  })
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    loadCurrencies()
  }, [loadCurrencies])

  useEffect(() => {
    if (!form.currency_id && currencies.length > 0) {
      setForm((prev) => ({ ...prev, currency_id: currencies[0].id }))
    }
  }, [currencies, form.currency_id])

  const days = rentalDays(form.start_date, form.end_date)
  const total = days * (typeof form.daily_amount === 'number' ? form.daily_amount : 0)

  const handleSubmit = async () => {
    setError('')
    setSaving(true)
    try {
      const body = {
        start_date: form.start_date,
        end_date: form.end_date,
        daily_amount: typeof form.daily_amount === 'number' ? form.daily_amount : 0,
        currency_id: form.currency_id,
        status: form.status,
        tenant: form.tenant,
        notes: form.notes,
      }
      if (isEdit && rental) {
        await api.autos.updateRental(autoId, rental.id, body)
      } else {
        await api.autos.createRental(autoId, body)
      }
      onSaved()
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-[60] p-4" role="dialog" aria-modal="true" aria-labelledby="auto-rental-title">
      <div className="bg-card rounded-ios shadow-ios w-full max-w-lg max-h-[90vh] flex flex-col">
        <div className="p-4 border-b border-border flex items-center justify-between gap-3">
          <h3 id="auto-rental-title" className="text-lg font-bold">
            {t(isEdit ? 'autos.rentals.edit' : 'autos.rentals.create')}
          </h3>
          <button
            type="button"
            onClick={onCancel}
            className="p-2 text-text-secondary hover:text-text rounded-full transition-colors"
            aria-label={t('app.close')}
          >
            <Icon name="cancel" className="w-5 h-5" />
          </button>
        </div>

        <div className="flex-1 overflow-y-auto p-4 space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium mb-1">{t('autos.rentals.start_date')}</label>
              <input
                type="date"
                value={form.start_date}
                onChange={(e) => setForm((prev) => ({ ...prev, start_date: e.target.value }))}
                className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('autos.rentals.end_date')}</label>
              <input
                type="date"
                value={form.end_date}
                min={form.start_date}
                onChange={(e) => setForm((prev) => ({ ...prev, end_date: e.target.value }))}
                className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium mb-1">{t('autos.rentals.daily_amount')}</label>
              <NumberInput
                value={form.daily_amount}
                onValueChange={(value) => setForm((prev) => ({ ...prev, daily_amount: value === '' ? 0 : value }))}
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('autos.rentals.currency')}</label>
              <Select
                options={currencies.map((currency) => ({ value: currency.id, label: `${currency.code} (${currency.symbol})` }))}
                value={form.currency_id}
                onChange={(value) => setForm((prev) => ({ ...prev, currency_id: Number(value) }))}
                searchable
              />
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium mb-1">{t('autos.rentals.status')}</label>
              <Select
                options={[
                  { value: 'pending', label: t('bills.status_pending') },
                  { value: 'paid', label: t('bills.status_paid') },
                ]}
                value={form.status}
                onChange={(value) => setForm((prev) => ({ ...prev, status: value as 'pending' | 'paid' }))}
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('autos.rentals.tenant')}</label>
              <input
                type="text"
                value={form.tenant}
                onChange={(e) => setForm((prev) => ({ ...prev, tenant: e.target.value }))}
                className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text focus:outline-none focus:border-primary min-h-[44px]"
              />
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium mb-1">{t('autos.rentals.notes')}</label>
            <textarea
              value={form.notes}
              onChange={(e) => setForm((prev) => ({ ...prev, notes: e.target.value }))}
              rows={2}
              className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text focus:outline-none focus:border-primary"
            />
          </div>

          <div className="rounded-ios-sm bg-bg px-3 py-2 text-sm flex items-center justify-between gap-3">
            <span className="text-text-secondary">
              {t('autos.rentals.days')}: <strong className="text-text">{days}</strong>
            </span>
            <span className="text-text-secondary">
              {t('autos.rentals.total')}: <strong className="text-text">
                {currencies.find((currency) => currency.id === form.currency_id)?.symbol || ''} {total.toFixed(2)}
              </strong>
            </span>
          </div>
          {error && <p className="text-sm text-danger">{error}</p>}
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
            disabled={saving}
            className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors min-h-[44px]"
          >
            {saving ? t('app.saving') : t('app.save')}
          </button>
        </div>
      </div>
    </div>
  )
}
