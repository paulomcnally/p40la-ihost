import { useEffect, useMemo, useState } from 'react'
import { api } from '../../api'
import { useAppStore } from '../../stores/appStore'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import NumberInput from '../NumberInput'
import Select from '../Select'
import type { AutoClaim, AutoClaimStatus, AutoClaimInput, AutoService } from '../../types'

function todayISO(): string {
  const now = new Date()
  const offset = now.getTimezoneOffset()
  return new Date(now.getTime() - offset * 60 * 1000).toISOString().slice(0, 10)
}

function amountValue(value: string): number {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : 0
}

export default function ClaimModal({
  autoId,
  claim,
  presetServiceId,
  onSaved,
  onCancel,
}: {
  autoId: number
  claim?: AutoClaim | null
  presetServiceId?: number | null
  onSaved: () => void
  onCancel: () => void
}) {
  const { t } = useI18nStore()
  const { currencies, loadCurrencies } = useAppStore()
  const isEditing = Boolean(claim)
  const today = todayISO()

  const [policies, setPolicies] = useState<AutoService[]>([])
  const [loading, setLoading] = useState(true)
  const [serviceId, setServiceId] = useState<number | ''>(claim?.service_id ?? presetServiceId ?? '')
  const [claimNumber, setClaimNumber] = useState(claim?.claim_number ?? '')
  const [occurredOn, setOccurredOn] = useState(claim?.occurred_on ?? today)
  const [submittedOn, setSubmittedOn] = useState(claim?.submitted_on ?? today)
  const [description, setDescription] = useState(claim?.description ?? '')
  const [claimedAmount, setClaimedAmount] = useState(claim && claim.claimed_amount > 0 ? String(claim.claimed_amount) : '')
  const [approvedAmount, setApprovedAmount] = useState(claim && claim.approved_amount > 0 ? String(claim.approved_amount) : '')
  const [currencyId, setCurrencyId] = useState<number | ''>(claim?.currency_id ?? '')
  const [status, setStatus] = useState<AutoClaimStatus>(claim?.status ?? 'submitted')
  const [resolvedOn, setResolvedOn] = useState(claim?.resolved_on ?? '')
  const [notes, setNotes] = useState(claim?.notes ?? '')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  const lockedPolicy = Boolean(presetServiceId) || isEditing

  useEffect(() => {
    loadCurrencies()
    api.autos.listServices(autoId)
      .then((items) => {
        const list = items || []
        setPolicies(list)
        setServiceId((current) => {
          if (current !== '') return current
          if (presetServiceId) return presetServiceId
          if (claim?.service_id) return claim.service_id
          return list.length === 1 ? list[0].service_id : ''
        })
      })
      .catch(() => setPolicies([]))
      .finally(() => setLoading(false))
  }, [autoId, claim?.service_id, loadCurrencies, presetServiceId])

  const selectedPolicy = useMemo(
    () => policies.find((policy) => policy.service_id === serviceId) ?? null,
    [policies, serviceId],
  )

  useEffect(() => {
    if (currencyId || !selectedPolicy) return
    setCurrencyId(selectedPolicy.currency_id || (currencies[0]?.id ?? ''))
  }, [currencies, currencyId, selectedPolicy])

  const policyOptions = policies.map((policy) => ({
    value: policy.service_id,
    label: `${policy.service_name}${policy.institution_name ? ` · ${policy.institution_name}` : ''}`,
  }))
  const currencyOptions = currencies.map((currency) => ({
    value: currency.id,
    label: `${currency.code} (${currency.symbol})`,
  }))
  const statusOptions: { value: AutoClaimStatus; label: string }[] = [
    { value: 'submitted', label: t('autos.claims.status.submitted') },
    { value: 'approved', label: t('autos.claims.status.approved') },
    { value: 'rejected', label: t('autos.claims.status.rejected') },
  ]

  const handlePolicyChange = (value: string | number) => {
    const next = value === '' ? '' : Number(value)
    setServiceId(next)
    const policy = policies.find((item) => item.service_id === next)
    if (policy?.currency_id) setCurrencyId(policy.currency_id)
  }

  const handleStatusChange = (value: string | number) => {
    const next = value as AutoClaimStatus
    setStatus(next)
    if ((next === 'approved' || next === 'rejected') && !resolvedOn) {
      setResolvedOn(today)
    }
    if (next !== 'approved') setApprovedAmount('')
    if (next === 'submitted') setResolvedOn('')
  }

  const handleSubmit = async () => {
    setError('')
    if (!serviceId) {
      setError(t('autos.claims.errors.policy_required'))
      return
    }
    if (!occurredOn || !submittedOn) {
      setError(t('autos.claims.errors.date_required'))
      return
    }
    if (submittedOn < occurredOn) {
      setError(t('autos.claims.errors.date_order'))
      return
    }
    if (occurredOn > today || submittedOn > today) {
      setError(t('autos.claims.errors.date_future'))
      return
    }
    if (!description.trim()) {
      setError(t('autos.claims.errors.description_required'))
      return
    }
    if ((status === 'approved' || status === 'rejected') && !resolvedOn) {
      setError(t('autos.claims.errors.resolved_required'))
      return
    }
    if (resolvedOn && resolvedOn > today) {
      setError(t('autos.claims.errors.date_future'))
      return
    }
    if (amountValue(claimedAmount) < 0 || amountValue(approvedAmount) < 0) {
      setError(t('autos.claims.errors.amount_invalid'))
      return
    }
    if (!currencyId) {
      setError(t('autos.claims.errors.amount_invalid'))
      return
    }

    const body: AutoClaimInput = {
      service_id: Number(serviceId),
      claim_number: claimNumber.trim(),
      occurred_on: occurredOn,
      submitted_on: submittedOn,
      description: description.trim(),
      status,
      claimed_amount: amountValue(claimedAmount),
      approved_amount: status === 'approved' ? amountValue(approvedAmount) : 0,
      currency_id: Number(currencyId),
      resolved_on: status === 'approved' || status === 'rejected' ? resolvedOn : null,
      notes: notes.trim(),
    }

    setSubmitting(true)
    try {
      if (isEditing && claim) {
        await api.autos.claims.update(autoId, claim.id, body)
      } else {
        await api.autos.claims.create(autoId, body)
      }
      onSaved()
    } catch (err) {
      setError(err instanceof Error ? err.message : t('autos.claims.toasts.save_error'))
    } finally {
      setSubmitting(false)
    }
  }

  const coverageLabel = (coverage: string) =>
    t(coverage === 'full_cover' ? 'services.coverage_full' : 'services.coverage_third_party')

  return (
    <div className="fixed inset-0 z-[60] flex items-center justify-center bg-black/50 p-4">
      <div className="flex max-h-[90vh] w-full max-w-lg flex-col rounded-ios bg-card shadow-ios" onClick={(event) => event.stopPropagation()}>
        <div className="flex items-center justify-between gap-3 border-b border-border p-4">
          <h3 className="text-lg font-bold">{isEditing ? t('autos.claims.edit') : t('autos.claims.submit')}</h3>
          <button
            type="button"
            onClick={onCancel}
            className="rounded-full p-2 text-text-secondary transition-colors hover:text-text"
            aria-label={t('app.cancel')}
          >
            <Icon name="cancel" className="h-5 w-5" />
          </button>
        </div>

        <div className="flex-1 space-y-4 overflow-y-auto p-4">
          {loading ? (
            <p className="py-6 text-center text-text-secondary">{t('app.loading')}</p>
          ) : (
            <>
              <div>
                <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.policy')}</label>
                <Select
                  options={policyOptions}
                  value={serviceId}
                  onChange={handlePolicyChange}
                  placeholder={t('autos.claims.fields.policy')}
                  searchable
                  searchPlaceholder={t('app.search')}
                  emptyLabel={t('app.no_results')}
                  disabled={lockedPolicy}
                />
              </div>

              <div>
                <span className="mb-1 block text-sm font-medium">{t('autos.claims.fields.coverage')}</span>
                <span className="inline-flex items-center rounded-full border border-border bg-bg px-2.5 py-1 text-sm">
                  {selectedPolicy ? coverageLabel(selectedPolicy.coverage_type) : t('autos.claims.fields.coverage')}
                </span>
              </div>

              <div>
                <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.claim_number')}</label>
                <input
                  type="text"
                  value={claimNumber}
                  onChange={(event) => setClaimNumber(event.target.value)}
                  className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                  placeholder={t('autos.claims.fields.claim_number')}
                />
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.occurred_on')}</label>
                  <input
                    type="date"
                    value={occurredOn}
                    max={today}
                    onChange={(event) => setOccurredOn(event.target.value)}
                    className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                    required
                  />
                </div>
                <div>
                  <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.submitted_on')}</label>
                  <input
                    type="date"
                    value={submittedOn}
                    max={today}
                    min={occurredOn}
                    onChange={(event) => setSubmittedOn(event.target.value)}
                    className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                    required
                  />
                </div>
              </div>

              <div>
                <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.description')}</label>
                <textarea
                  value={description}
                  onChange={(event) => setDescription(event.target.value)}
                  rows={3}
                  className="w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text placeholder:text-text-secondary focus:border-primary focus:outline-none"
                  placeholder={t('autos.claims.fields.description')}
                  required
                />
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.claimed_amount')}</label>
                  <NumberInput value={claimedAmount} onChange={(event) => setClaimedAmount(event.target.value)} placeholder="0" />
                </div>
                <div>
                  <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.currency')}</label>
                  <Select
                    options={currencyOptions}
                    value={currencyId}
                    onChange={(value) => setCurrencyId(value === '' ? '' : Number(value))}
                    placeholder={t('autos.claims.fields.currency')}
                    searchable
                    searchPlaceholder={t('app.search')}
                    emptyLabel={t('app.no_results')}
                  />
                </div>
              </div>

              {isEditing && (
                <div>
                  <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.status')}</label>
                  <Select options={statusOptions} value={status} onChange={handleStatusChange} />
                </div>
              )}

              {(status === 'approved' || status === 'rejected') && (
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  {status === 'approved' && (
                    <div>
                      <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.approved_amount')}</label>
                      <NumberInput value={approvedAmount} onChange={(event) => setApprovedAmount(event.target.value)} placeholder="0" />
                    </div>
                  )}
                  <div>
                    <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.resolved_on')}</label>
                    <input
                      type="date"
                      value={resolvedOn}
                      max={today}
                      min={submittedOn}
                      onChange={(event) => setResolvedOn(event.target.value)}
                      className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                      required
                    />
                  </div>
                </div>
              )}

              <div>
                <label className="mb-1 block text-sm font-medium">{t('autos.claims.fields.notes')}</label>
                <textarea
                  value={notes}
                  onChange={(event) => setNotes(event.target.value)}
                  rows={2}
                  className="w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text placeholder:text-text-secondary focus:border-primary focus:outline-none"
                  placeholder={t('autos.claims.fields.notes')}
                />
              </div>

              {error && <p className="text-sm text-danger">{error}</p>}
            </>
          )}
        </div>

        <div className="flex justify-end gap-3 border-t border-border p-4">
          <button
            type="button"
            onClick={onCancel}
            className="min-h-[44px] rounded-ios-sm bg-bg px-4 py-2 text-text transition-colors hover:bg-border"
          >
            {t('app.cancel')}
          </button>
          <button
            type="button"
            onClick={handleSubmit}
            disabled={submitting || loading}
            className="min-h-[44px] rounded-ios-sm bg-primary px-4 py-2 text-white transition-colors hover:bg-primary-hover disabled:opacity-50"
          >
            {submitting ? t('app.saving') : isEditing ? t('app.save') : t('autos.claims.submit')}
          </button>
        </div>
      </div>
    </div>
  )
}
