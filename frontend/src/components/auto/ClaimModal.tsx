import { useEffect, useMemo, useState } from 'react'
import { api } from '../../api'
import { useAppStore } from '../../stores/appStore'
import { useI18nStore } from '../../stores/i18nStore'
import { Icon } from '../Icons'
import NumberInput from '../NumberInput'
import Select from '../Select'
import { claimAmountValue, validateClaimForm, type ClaimValidationField } from '../../utils/autoClaim'
import type { AutoClaim, AutoClaimStatus, AutoClaimInput, AutoService } from '../../types'

function todayISO(): string {
  const now = new Date()
  const offset = now.getTimezoneOffset()
  return new Date(now.getTime() - offset * 60 * 1000).toISOString().slice(0, 10)
}

// FIELD_IDS asocia cada campo validable con el control que recibe el foco
// cuando falla la validación (UX-FEEDBACK).
const FIELD_IDS: Record<ClaimValidationField, string> = {
  service_id: 'claim-policy',
  occurred_on: 'claim-occurred-on',
  submitted_on: 'claim-submitted-on',
  description: 'claim-description',
  resolved_on: 'claim-resolved-on',
  claimed_amount: 'claim-claimed-amount',
  currency_id: 'claim-currency',
}

// ErrorSlot agrupa el mensaje visible: las dos fechas comparten un aviso bajo
// el grupo y los importes con la moneda comparten otro.
type ErrorSlot = 'policy' | 'dates' | 'description' | 'resolved' | 'amounts' | 'currency'

const FIELD_SLOTS: Record<ClaimValidationField, ErrorSlot> = {
  service_id: 'policy',
  occurred_on: 'dates',
  submitted_on: 'dates',
  description: 'description',
  resolved_on: 'resolved',
  claimed_amount: 'amounts',
  currency_id: 'currency',
}

const SLOT_ERROR_IDS: Record<ErrorSlot, string> = {
  policy: 'claim-policy-error',
  dates: 'claim-dates-error',
  description: 'claim-description-error',
  resolved: 'claim-resolved-error',
  amounts: 'claim-amounts-error',
  currency: 'claim-currency-error',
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
  const [status, setStatus] = useState<AutoClaimStatus>(claim?.status ?? 'in_progress')
  const [resolvedOn, setResolvedOn] = useState(claim?.resolved_on ?? '')
  const [notes, setNotes] = useState(claim?.notes ?? '')
  const [submitting, setSubmitting] = useState(false)
  const [fieldError, setFieldError] = useState<{ slot: ErrorSlot; message: string } | null>(null)
  const [formError, setFormError] = useState('')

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
    { value: 'in_progress', label: t('autos.claims.status.in_progress') },
    { value: 'cancelled', label: t('autos.claims.status.cancelled') },
    { value: 'approved', label: t('autos.claims.status.approved') },
  ]

  // clearSlot borra el error visible en cuanto el usuario edita el campo que lo
  // originó, sin esperar al siguiente envío.
  const clearSlot = (slot: ErrorSlot) => {
    setFieldError((current) => (current?.slot === slot ? null : current))
  }

  const handlePolicyChange = (value: string | number) => {
    const next = value === '' ? '' : Number(value)
    setServiceId(next)
    clearSlot('policy')
    const policy = policies.find((item) => item.service_id === next)
    if (policy?.currency_id) setCurrencyId(policy.currency_id)
  }

  const handleStatusChange = (value: string | number) => {
    const next = value as AutoClaimStatus
    setStatus(next)
    clearSlot('resolved')
    if ((next === 'approved' || next === 'cancelled') && !resolvedOn) {
      setResolvedOn(today)
    }
    if (next !== 'approved') setApprovedAmount('')
    if (next === 'in_progress') setResolvedOn('')
  }

  const handleSubmit = async () => {
    setFormError('')
    const issue = validateClaimForm({
      serviceId,
      occurredOn,
      submittedOn,
      description,
      status,
      resolvedOn,
      claimedAmount,
      approvedAmount,
      currencyId,
      today,
    })
    if (issue) {
      const slot = FIELD_SLOTS[issue.field]
      setFieldError({ slot, message: t(issue.messageKey) })
      // Llevar el foco y el scroll al primer campo inválido para que el aviso
      // quede visible aunque el formulario esté scrolleado (UX-FEEDBACK).
      const targetId = FIELD_IDS[issue.field]
      window.requestAnimationFrame(() => {
        const target = document.getElementById(targetId)
        target?.scrollIntoView({ block: 'center' })
        target?.focus({ preventScroll: true })
      })
      return
    }
    setFieldError(null)

    const body: AutoClaimInput = {
      service_id: Number(serviceId),
      claim_number: claimNumber.trim(),
      occurred_on: occurredOn,
      submitted_on: submittedOn,
      description: description.trim(),
      status,
      claimed_amount: claimAmountValue(claimedAmount),
      approved_amount: status === 'approved' ? claimAmountValue(approvedAmount) : 0,
      currency_id: Number(currencyId),
      resolved_on: status === 'approved' || status === 'cancelled' ? resolvedOn : null,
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
      setFormError(err instanceof Error ? err.message : t('autos.claims.toasts.save_error'))
    } finally {
      setSubmitting(false)
    }
  }

  const coverageLabel = (coverage: string) =>
    t(coverage === 'full_cover' ? 'services.coverage_full' : 'services.coverage_third_party')

  // Marca visual de obligatorio para los campos de REQ-010.
  const requiredMark = (
    <>
      <span className="ml-0.5 text-danger" aria-hidden="true">*</span>
      <span className="sr-only"> {t('errors.required')}</span>
    </>
  )

  const slotError = (slot: ErrorSlot) =>
    fieldError?.slot === slot ? SLOT_ERROR_IDS[slot] : undefined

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
                <label htmlFor="claim-policy" className="mb-1 block text-sm font-medium">
                  {t('autos.claims.fields.policy')}
                  {requiredMark}
                </label>
                <Select
                  id="claim-policy"
                  ariaLabel={t('autos.claims.fields.policy')}
                  ariaRequired
                  ariaInvalid={fieldError?.slot === 'policy'}
                  ariaDescribedBy={slotError('policy')}
                  options={policyOptions}
                  value={serviceId}
                  onChange={handlePolicyChange}
                  placeholder={t('autos.claims.fields.policy')}
                  searchable
                  searchPlaceholder={t('app.search')}
                  emptyLabel={t('app.no_results')}
                  disabled={lockedPolicy}
                />
                {fieldError?.slot === 'policy' && (
                  <p id={SLOT_ERROR_IDS.policy} role="alert" className="mt-1 text-sm text-danger">
                    {fieldError.message}
                  </p>
                )}
              </div>

              <div>
                <span className="mb-1 block text-sm font-medium">{t('autos.claims.fields.coverage')}</span>
                <span className="inline-flex items-center rounded-full border border-border bg-bg px-2.5 py-1 text-sm">
                  {selectedPolicy ? coverageLabel(selectedPolicy.coverage_type) : t('autos.claims.fields.coverage')}
                </span>
              </div>

              <div>
                <label htmlFor="claim-claim-number" className="mb-1 block text-sm font-medium">
                  {t('autos.claims.fields.claim_number')}
                </label>
                <input
                  id="claim-claim-number"
                  type="text"
                  value={claimNumber}
                  onChange={(event) => setClaimNumber(event.target.value)}
                  className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                  placeholder={t('autos.claims.fields.claim_number')}
                />
                <p className="mt-1 text-xs text-text-secondary">{t('autos.claims.number_optional_hint')}</p>
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="claim-occurred-on" className="mb-1 block text-sm font-medium">
                    {t('autos.claims.fields.occurred_on')}
                    {requiredMark}
                  </label>
                  <input
                    id="claim-occurred-on"
                    type="date"
                    value={occurredOn}
                    max={today}
                    onChange={(event) => {
                      setOccurredOn(event.target.value)
                      clearSlot('dates')
                    }}
                    aria-invalid={fieldError?.slot === 'dates'}
                    aria-required="true"
                    aria-describedby={slotError('dates')}
                    className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                    required
                  />
                </div>
                <div>
                  <label htmlFor="claim-submitted-on" className="mb-1 block text-sm font-medium">
                    {t('autos.claims.fields.submitted_on')}
                    {requiredMark}
                  </label>
                  <input
                    id="claim-submitted-on"
                    type="date"
                    value={submittedOn}
                    max={today}
                    min={occurredOn}
                    onChange={(event) => {
                      setSubmittedOn(event.target.value)
                      clearSlot('dates')
                    }}
                    aria-invalid={fieldError?.slot === 'dates'}
                    aria-required="true"
                    aria-describedby={slotError('dates')}
                    className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                    required
                  />
                </div>
                {fieldError?.slot === 'dates' && (
                  <p id={SLOT_ERROR_IDS.dates} role="alert" className="text-sm text-danger sm:col-span-2">
                    {fieldError.message}
                  </p>
                )}
              </div>

              <div>
                <label htmlFor="claim-description" className="mb-1 block text-sm font-medium">
                  {t('autos.claims.fields.description')}
                  {requiredMark}
                </label>
                <textarea
                  id="claim-description"
                  value={description}
                  onChange={(event) => {
                    setDescription(event.target.value)
                    clearSlot('description')
                  }}
                  rows={3}
                  aria-invalid={fieldError?.slot === 'description'}
                  aria-required="true"
                  aria-describedby={slotError('description')}
                  className="w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text placeholder:text-text-secondary focus:border-primary focus:outline-none"
                  placeholder={t('autos.claims.fields.description')}
                  required
                />
                {fieldError?.slot === 'description' && (
                  <p id={SLOT_ERROR_IDS.description} role="alert" className="mt-1 text-sm text-danger">
                    {fieldError.message}
                  </p>
                )}
              </div>

              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div>
                  <label htmlFor="claim-claimed-amount" className="mb-1 block text-sm font-medium">
                    {t('autos.claims.fields.claimed_amount')}
                  </label>
                  <NumberInput
                    id="claim-claimed-amount"
                    value={claimedAmount}
                    onChange={(event) => {
                      setClaimedAmount(event.target.value)
                      clearSlot('amounts')
                    }}
                    aria-invalid={fieldError?.slot === 'amounts'}
                    aria-describedby={slotError('amounts')}
                    placeholder="0"
                  />
                  {fieldError?.slot === 'amounts' && (
                    <p id={SLOT_ERROR_IDS.amounts} role="alert" className="mt-1 text-sm text-danger">
                      {fieldError.message}
                    </p>
                  )}
                </div>
                <div>
                  <label htmlFor="claim-currency" className="mb-1 block text-sm font-medium">
                    {t('autos.claims.fields.currency')}
                  </label>
                  <Select
                    id="claim-currency"
                    ariaLabel={t('autos.claims.fields.currency')}
                    ariaInvalid={fieldError?.slot === 'currency'}
                    ariaDescribedBy={slotError('currency')}
                    options={currencyOptions}
                    value={currencyId}
                    onChange={(value) => {
                      setCurrencyId(value === '' ? '' : Number(value))
                      clearSlot('currency')
                    }}
                    placeholder={t('autos.claims.fields.currency')}
                    searchable
                    searchPlaceholder={t('app.search')}
                    emptyLabel={t('app.no_results')}
                  />
                  {fieldError?.slot === 'currency' && (
                    <p id={SLOT_ERROR_IDS.currency} role="alert" className="mt-1 text-sm text-danger">
                      {fieldError.message}
                    </p>
                  )}
                </div>
              </div>

              {isEditing && (
                <div>
                  <label htmlFor="claim-status" className="mb-1 block text-sm font-medium">
                    {t('autos.claims.fields.status')}
                  </label>
                  <Select
                    id="claim-status"
                    ariaLabel={t('autos.claims.fields.status')}
                    options={statusOptions}
                    value={status}
                    onChange={handleStatusChange}
                  />
                </div>
              )}

              {(status === 'approved' || status === 'cancelled') && (
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  {status === 'approved' && (
                    <div>
                      <label htmlFor="claim-approved-amount" className="mb-1 block text-sm font-medium">
                        {t('autos.claims.fields.approved_amount')}
                      </label>
                      <NumberInput
                        id="claim-approved-amount"
                        value={approvedAmount}
                        onChange={(event) => {
                          setApprovedAmount(event.target.value)
                          clearSlot('amounts')
                        }}
                        aria-invalid={fieldError?.slot === 'amounts'}
                        aria-describedby={slotError('amounts')}
                        placeholder="0"
                      />
                    </div>
                  )}
                  <div>
                    <label htmlFor="claim-resolved-on" className="mb-1 block text-sm font-medium">
                      {t('autos.claims.fields.resolved_on')}
                      {requiredMark}
                    </label>
                    <input
                      id="claim-resolved-on"
                      type="date"
                      value={resolvedOn}
                      max={today}
                      min={submittedOn}
                      onChange={(event) => {
                        setResolvedOn(event.target.value)
                        clearSlot('resolved')
                      }}
                      aria-invalid={fieldError?.slot === 'resolved'}
                      aria-required="true"
                      aria-describedby={slotError('resolved')}
                      className="min-h-[44px] w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text focus:border-primary focus:outline-none"
                      required
                    />
                    {fieldError?.slot === 'resolved' && (
                      <p id={SLOT_ERROR_IDS.resolved} role="alert" className="mt-1 text-sm text-danger">
                        {fieldError.message}
                      </p>
                    )}
                  </div>
                </div>
              )}

              <div>
                <label htmlFor="claim-notes" className="mb-1 block text-sm font-medium">
                  {t('autos.claims.fields.notes')}
                </label>
                <textarea
                  id="claim-notes"
                  value={notes}
                  onChange={(event) => setNotes(event.target.value)}
                  rows={2}
                  className="w-full rounded-ios-sm border border-border bg-card px-3 py-2 text-text placeholder:text-text-secondary focus:border-primary focus:outline-none"
                  placeholder={t('autos.claims.fields.notes')}
                />
              </div>
            </>
          )}
        </div>

        <div className="border-t border-border p-4">
          {formError && (
            <p role="alert" className="mb-2 text-sm text-danger">{formError}</p>
          )}
          <div className="flex justify-end gap-3">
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
    </div>
  )
}
