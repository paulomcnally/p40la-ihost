import { useEffect, useState } from 'react'
import { api } from '../../api'
import { useAppStore } from '../../stores/appStore'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import NumberInput from '../NumberInput'
import Select from '../Select'
import Toggle from '../Toggle'
import type { ResidentialExpense, ResidentialExpenseInput, ResidentialExpenseKind } from '../../types/residential'

interface ResidentialExpenseModalProps {
  homeId: number
  residentialId: number
  expense?: ResidentialExpense | null
  onSaved: () => void
  onCancel: () => void
}

const KINDS: ResidentialExpenseKind[] = ['maintenance', 'security', 'cleaning', 'fee', 'other']

function today(): string {
  return new Date().toISOString().slice(0, 10)
}

export default function ResidentialExpenseModal({
  homeId,
  residentialId,
  expense,
  onSaved,
  onCancel,
}: ResidentialExpenseModalProps) {
  const { t } = useI18nStore()
  const { currencies, loadCurrencies } = useAppStore()
  const isEdit = !!expense
  const [concept, setConcept] = useState(expense?.concept ?? '')
  const [kind, setKind] = useState<ResidentialExpenseKind>(expense?.kind ?? 'other')
  const [amount, setAmount] = useState<number | ''>(expense?.amount ?? '')
  const [currencyId, setCurrencyId] = useState<number | ''>(expense?.currency_id ?? '')
  const [expenseDate, setExpenseDate] = useState(expense?.expense_date ?? today())
  const [paid, setPaid] = useState(expense?.paid ?? false)
  const [imputeHome, setImputeHome] = useState(isEdit ? expense?.home_id === homeId : true)
  const [notes, setNotes] = useState(expense?.notes ?? '')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    loadCurrencies()
  }, [loadCurrencies])

  useEffect(() => {
    if (currencyId === '' && currencies.length > 0) {
      setCurrencyId(currencies[0].id)
    }
  }, [currencies, currencyId])

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!concept.trim() || amount === '' || amount <= 0 || currencyId === '' || !expenseDate) {
      setError(t('residential.required'))
      return
    }
    setSaving(true)
    setError('')
    try {
      const body: ResidentialExpenseInput = {
        residential_id: residentialId,
        concept: concept.trim(),
        kind,
        amount: Number(amount),
        currency_id: Number(currencyId),
        expense_date: expenseDate,
        paid,
        notes: notes.trim(),
        clear_home: !imputeHome,
      }
      if (imputeHome) body.home_id = homeId
      if (isEdit && expense) {
        await api.residentials.updateExpense(expense.id, body)
      } else {
        await api.residentials.createExpense(body)
      }
      onSaved()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('residential.error_save'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/50 p-4">
      <div className="w-full max-w-lg max-h-[90vh] overflow-y-auto rounded-ios bg-card shadow-ios-lg">
        <div className="flex items-center justify-between border-b border-border px-4 py-3">
          <h3 className="text-base font-semibold">
            {t(isEdit ? 'residential.edit_expense' : 'residential.new_expense')}
          </h3>
          <button
            type="button"
            onClick={onCancel}
            className="w-9 h-9 rounded-full flex items-center justify-center hover:bg-bg transition-colors"
            aria-label={t('app.close')}
          >
            <Icon name="cancel" className="w-5 h-5" />
          </button>
        </div>
        <form onSubmit={handleSubmit} className="space-y-4 p-4">
          <div>
            <label className="block text-sm font-medium mb-1">{t('residential.concept')} *</label>
            <input
              type="text"
              value={concept}
              onChange={(e) => setConcept(e.target.value)}
              className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text placeholder:text-text-secondary focus:outline-none focus:border-primary min-h-[44px]"
              required
            />
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium mb-1">{t('residential.kind')}</label>
              <Select
                options={KINDS.map((value) => ({ value, label: t(`residential.kind_${value}`) }))}
                value={kind}
                onChange={(value) => setKind(value as ResidentialExpenseKind)}
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('residential.currency')} *</label>
              <Select
                options={currencies.map((currency) => ({
                  value: currency.id,
                  label: `${currency.code} — ${currency.name}`,
                }))}
                value={currencyId}
                onChange={(value) => setCurrencyId(Number(value))}
                searchable
                placeholder={t('residential.currency')}
                emptyLabel={t('app.no_results')}
              />
            </div>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium mb-1">{t('residential.amount')} *</label>
              <NumberInput
                value={amount}
                onValueChange={(value) => setAmount(value)}
                min="0"
                placeholder="0"
              />
            </div>
            <div>
              <label className="block text-sm font-medium mb-1">{t('residential.date')} *</label>
              <input
                type="date"
                value={expenseDate}
                onChange={(e) => setExpenseDate(e.target.value)}
                className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text focus:outline-none focus:border-primary min-h-[44px]"
                required
              />
            </div>
          </div>
          <div className="flex items-center justify-between gap-4 rounded-ios-sm border border-border p-3">
            <div className="min-w-0">
              <p className="text-sm font-medium">{t('residential.impute_home')}</p>
              <p className="text-xs text-text-secondary">{t('residential.impute_home_hint')}</p>
            </div>
            <Toggle
              checked={imputeHome}
              onChange={setImputeHome}
              ariaLabel={t('residential.impute_home')}
            />
          </div>
          <div className="flex items-center justify-between gap-4 rounded-ios-sm border border-border p-3">
            <p className="text-sm font-medium">{t('residential.paid')}</p>
            <Toggle checked={paid} onChange={setPaid} ariaLabel={t('residential.paid')} />
          </div>
          <div>
            <label className="block text-sm font-medium mb-1">{t('residential.notes_field')}</label>
            <textarea
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              rows={2}
              className="w-full px-3 py-2 border border-border rounded-ios-sm bg-card text-text placeholder:text-text-secondary focus:outline-none focus:border-primary"
            />
          </div>
          {error && <p className="text-sm text-danger">{error}</p>}
          <div className="flex justify-end gap-3 border-t border-border pt-4">
            <button
              type="button"
              onClick={onCancel}
              className="px-4 py-2 bg-bg text-text rounded-ios-sm hover:bg-border transition-colors flex items-center gap-2 min-h-[44px]"
            >
              <Icon name="cancel" className="w-4 h-4" />
              {t('app.cancel')}
            </button>
            <button
              type="submit"
              disabled={saving}
              className="px-4 py-2 bg-primary text-white rounded-ios-sm hover:bg-primary-hover disabled:opacity-50 transition-colors flex items-center gap-2 min-h-[44px]"
            >
              <Icon name="save" className="w-4 h-4" />
              {t('app.save')}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
