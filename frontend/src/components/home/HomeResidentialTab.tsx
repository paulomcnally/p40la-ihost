import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../../api'
import { useAppStore } from '../../stores/appStore'
import { useCurrencyFormatStore } from '../../stores/currencyFormatStore'
import { useI18nStore } from '../../stores/i18nStore'
import { useToast } from '../Toast'
import { Icon } from '../Icons'
import CardMenu from '../CardMenu'
import CreateMenu from '../CreateMenu'
import DeleteModal from '../DeleteModal'
import LoadingSpinner from '../LoadingSpinner'
import Select from '../Select'
import Toggle from '../Toggle'
import { resolveCurrency } from '../../utils/currency'
import type {
  ResidentialExpense,
  ResidentialExpenseKind,
  ResidentialExpenseTotals,
  ResidentialService,
} from '../../types/residential'
import ResidentialExpenseModal from './ResidentialExpenseModal'

const KINDS: ResidentialExpenseKind[] = ['maintenance', 'security', 'cleaning', 'fee', 'other']
const EMPTY_TOTALS: ResidentialExpenseTotals = { paid: [], pending: [] }

interface HomeResidentialTabProps {
  homeId: number
  residentialId: number
}

export default function HomeResidentialTab({ homeId, residentialId }: HomeResidentialTabProps) {
  const navigate = useNavigate()
  const { t, lang } = useI18nStore()
  const { showToast } = useToast()
  const { currencies, loadCurrencies } = useAppStore()
  const formatMoney = useCurrencyFormatStore((s) => s.formatMoney)

  const [items, setItems] = useState<ResidentialExpense[]>([])
  const [totals, setTotals] = useState<ResidentialExpenseTotals>(EMPTY_TOTALS)
  const [services, setServices] = useState<ResidentialService[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [year, setYear] = useState('')
  const [kind, setKind] = useState('')
  const [modalExpense, setModalExpense] = useState<ResidentialExpense | null>(null)
  const [modalOpen, setModalOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<ResidentialExpense | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [expenses, recurring] = await Promise.all([
        api.residentials.expenses(residentialId, {
          year: year ? Number(year) : undefined,
          kind: kind || undefined,
        }),
        api.residentials.services(residentialId),
      ])
      setItems(expenses?.items ?? [])
      setTotals(expenses?.totals ?? EMPTY_TOTALS)
      setServices(recurring ?? [])
    } catch (err) {
      setError(err instanceof Error ? err.message : t('residential.error_load'))
    } finally {
      setLoading(false)
    }
  }, [kind, residentialId, t, year])

  useEffect(() => {
    loadCurrencies()
  }, [loadCurrencies])

  useEffect(() => {
    load()
  }, [load])

  const years = useMemo(
    () => Array.from(new Set(items.map((item) => item.expense_date.slice(0, 4)))).sort().reverse(),
    [items],
  )

  const symbolFor = (code: string) => {
    const resolved = resolveCurrency(currencies, { code })
    return resolved.symbol || resolved.code || code
  }

  const formatDate = (value: string) => {
    const date = new Date(`${value.slice(0, 10)}T00:00:00`)
    if (Number.isNaN(date.getTime())) return value
    return date.toLocaleDateString(lang, { day: '2-digit', month: 'short', year: 'numeric' })
  }

  const togglePaid = useCallback(
    async (item: ResidentialExpense, paid: boolean) => {
      try {
        await api.residentials.updateExpense(item.id, { paid })
        showToast(t(paid ? 'residential.paid_ok' : 'residential.unpaid_ok'), 'success')
        load()
      } catch (err) {
        showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
      }
    },
    [load, showToast, t],
  )

  const handleDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await api.residentials.removeExpense(deleteTarget.id)
      showToast(t('residential.deleted_ok'), 'success')
      setDeleteTarget(null)
      load()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    }
  }, [deleteTarget, load, showToast, t])

  const openCreate = () => {
    setModalExpense(null)
    setModalOpen(true)
  }

  const openEdit = (item: ResidentialExpense) => {
    setModalExpense(item)
    setModalOpen(true)
  }

  const yearOptions = [
    { value: '', label: t('residential.filter_all_years') },
    ...years.map((value) => ({ value, label: value })),
  ]
  const kindOptions = [
    { value: '', label: t('residential.filter_all_kinds') },
    ...KINDS.map((value) => ({ value, label: t(`residential.kind_${value}`) })),
  ]

  return (
    <div className="space-y-4">
      <div className="flex flex-col sm:flex-row sm:items-center gap-3 sm:justify-between">
        <div className="grid grid-cols-2 gap-2 sm:flex sm:items-center">
          <Select
            options={yearOptions}
            value={year}
            onChange={(value) => setYear(String(value))}
            placeholder={t('residential.filter_year')}
            emptyLabel={t('app.no_results')}
          />
          <Select
            options={kindOptions}
            value={kind}
            onChange={(value) => setKind(String(value))}
            placeholder={t('residential.filter_kind')}
            emptyLabel={t('app.no_results')}
          />
        </div>
        <div className="flex justify-end">
          <CreateMenu
            title={t('residential.new_expense')}
            options={[{ label: t('app.add'), icon: 'plus', onClick: openCreate }]}
          />
        </div>
      </div>

      {loading ? (
        <LoadingSpinner />
      ) : error ? (
        <div className="bg-card rounded-ios shadow-ios p-6 text-center">
          <p className="text-sm text-danger">{error}</p>
          <button type="button" onClick={load} className="mt-3 text-sm text-primary hover:underline">
            {t('homeMaintenance.retry')}
          </button>
        </div>
      ) : (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div className="bg-card rounded-ios shadow-ios p-4">
              <p className="text-xs uppercase tracking-wide text-text-secondary">{t('residential.total_paid')}</p>
              <div className="flex flex-wrap gap-x-4 gap-y-1 mt-1">
                {totals.paid.length === 0 ? (
                  <span className="text-sm text-text-secondary">—</span>
                ) : (
                  totals.paid.map((total) => (
                    <span key={total.currency} className="text-lg font-bold text-success">
                      {formatMoney(total.amount, symbolFor(total.currency))}
                    </span>
                  ))
                )}
              </div>
            </div>
            <div className="bg-card rounded-ios shadow-ios p-4">
              <p className="text-xs uppercase tracking-wide text-text-secondary">{t('residential.total_pending')}</p>
              <div className="flex flex-wrap gap-x-4 gap-y-1 mt-1">
                {totals.pending.length === 0 ? (
                  <span className="text-sm text-text-secondary">—</span>
                ) : (
                  totals.pending.map((total) => (
                    <span key={total.currency} className="text-lg font-bold text-warning">
                      {formatMoney(total.amount, symbolFor(total.currency))}
                    </span>
                  ))
                )}
              </div>
            </div>
          </div>

          {items.length === 0 ? (
            <div className="bg-card rounded-ios shadow-ios p-8 text-center">
              <div className="w-12 h-12 rounded-ios bg-primary/10 text-primary flex items-center justify-center mx-auto">
                <Icon name="building" className="w-6 h-6" />
              </div>
              <h3 className="text-lg font-semibold mt-3">{t('residential.empty_title')}</h3>
              <p className="text-sm text-text-secondary mt-1">
                {year || kind ? t('residential.empty_filtered') : t('residential.empty_subtitle')}
              </p>
            </div>
          ) : (
            <div className="space-y-3">
              {items.map((item) => (
                <div key={item.id} className="relative bg-card rounded-ios shadow-ios p-4">
                  <CardMenu
                    options={[
                      { label: t('app.edit'), icon: 'edit', onClick: () => openEdit(item) },
                      { label: t('app.delete'), icon: 'delete', danger: true, onClick: () => setDeleteTarget(item) },
                    ]}
                  />
                  <div className="pr-10 space-y-2">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="font-semibold break-words">{item.concept}</span>
                      <span className="text-xs font-semibold px-2 py-0.5 rounded-full bg-primary/10 text-primary">
                        {t(`residential.kind_${item.kind}`)}
                      </span>
                      <span
                        className={`text-xs px-2 py-0.5 rounded-full ${
                          item.home_id === homeId ? 'bg-accent/10 text-accent' : 'bg-bg text-text-secondary'
                        }`}
                      >
                        {item.home_id === homeId
                          ? t('residential.imputed_home')
                          : item.home_id
                            ? item.home_name || t('residential.general')
                            : t('residential.general')}
                      </span>
                      {item.paid ? (
                        <span className="text-xs px-2 py-0.5 rounded-full bg-success/10 text-success">
                          {t('residential.paid')}
                        </span>
                      ) : (
                        <span className="text-xs px-2 py-0.5 rounded-full bg-warning/10 text-warning">
                          {t('residential.pending')}
                        </span>
                      )}
                    </div>
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm">
                      <span className="text-text-secondary">{formatDate(item.expense_date)}</span>
                      <span className="font-semibold">{formatMoney(item.amount, symbolFor(item.currency_code ?? ''))}</span>
                    </div>
                    {item.notes && <p className="text-xs text-text-secondary break-words">{item.notes}</p>}
                    <div className="flex items-center justify-end gap-2 pt-1">
                      <span className="text-xs text-text-secondary">{t('residential.paid')}</span>
                      <Toggle
                        checked={item.paid}
                        onChange={(checked) => togglePaid(item, checked)}
                        ariaLabel={t('residential.paid')}
                      />
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}

          <div className="bg-card rounded-ios shadow-ios p-4">
            <h3 className="text-sm font-semibold mb-3">{t('residential.services_section')}</h3>
            {services.length === 0 ? (
              <p className="text-sm text-text-secondary">{t('residential.services_empty')}</p>
            ) : (
              <div className="space-y-2">
                {services.map((service) => (
                  <button
                    key={service.id}
                    type="button"
                    onClick={() => navigate(`/services/bills/${service.id}`)}
                    className="w-full flex items-center justify-between gap-3 rounded-ios-sm border border-border p-3 text-left hover:bg-bg/60 transition-colors"
                  >
                    <div className="min-w-0">
                      <p className="text-sm font-medium truncate">{service.name}</p>
                      <p className="text-xs text-text-secondary truncate">
                        {[service.home_name, t(`frequency.${service.frequency}`, service.frequency)]
                          .filter(Boolean)
                          .join(' · ')}
                      </p>
                    </div>
                    <div className="text-right shrink-0">
                      <p className="text-sm font-semibold">
                        {formatMoney(service.suggested_amount, symbolFor(service.currency_code ?? ''))}
                      </p>
                      <p className="text-xs text-primary">{t('residential.view_bills')}</p>
                    </div>
                  </button>
                ))}
              </div>
            )}
          </div>
        </>
      )}

      {modalOpen && (
        <ResidentialExpenseModal
          homeId={homeId}
          residentialId={residentialId}
          expense={modalExpense}
          onSaved={() => {
            setModalOpen(false)
            showToast(t(modalExpense ? 'residential.updated_ok' : 'residential.created_ok'), 'success')
            load()
          }}
          onCancel={() => setModalOpen(false)}
        />
      )}

      {deleteTarget && (
        <DeleteModal
          title={t('residential.delete_title')}
          subtitle={t('residential.delete_subtitle').replace('{concept}', deleteTarget.concept)}
          onConfirm={handleDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      )}
    </div>
  )
}
