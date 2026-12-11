import type { AutoClaim, AutoClaimCurrencyTotal, AutoClaimRepair, AutoClaimStatus } from '../types'

export type ClaimStatusTone = 'info' | 'success' | 'danger'

// claimStatusTone mapea el estado del reclamo a un tono visual estable.
export function claimStatusTone(status: AutoClaimStatus): ClaimStatusTone {
  switch (status) {
    case 'approved':
      return 'success'
    case 'cancelled':
      return 'danger'
    default:
      return 'info'
  }
}

// claimTitle usa el número de siniestro/reclamo si existe; si no, la fecha del
// hecho. No expone datos personales.
export function claimTitle(claim: Pick<AutoClaim, 'claim_number' | 'occurred_on'>): string {
  const number = claim.claim_number?.trim()
  return number || claim.occurred_on
}

// claimDateLabel devuelve la fecha del hecho del reclamo.
export function claimDateLabel(claim: Pick<AutoClaim, 'occurred_on'>): string {
  return claim.occurred_on
}

// claimAmountValue normaliza el texto de un monto a número; vacío o inválido
// se trata como 0 para no bloquear el guardado de importes opcionales.
export function claimAmountValue(value: string): number {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : 0
}

const DAY_MS = 86_400_000

// parseDateOnly interpreta una fecha YYYY-MM-DD como medianoche UTC para que
// la diferencia de días no dependa de la zona horaria ni del DST.
function parseDateOnly(value?: string | null): number | null {
  const text = (value ?? '').trim()
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text)
  if (!match) return null
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  const timestamp = Date.UTC(year, month - 1, day)
  const date = new Date(timestamp)
  if (date.getUTCFullYear() !== year || date.getUTCMonth() !== month - 1 || date.getUTCDate() !== day) return null
  return timestamp
}

function utcDay(value: Date): number {
  return Date.UTC(value.getFullYear(), value.getMonth(), value.getDate())
}

// claimDaysInProgress devuelve los días calendario transcurridos desde la
// presentación del reclamo hasta hoy (0 el mismo día). Devuelve null si la
// fecha falta, es inválida o es futura.
export function claimDaysInProgress(submittedOn?: string | null, today: Date | string = new Date()): number | null {
  const submitted = parseDateOnly(submittedOn)
  if (submitted === null) return null
  const todayDay = typeof today === 'string' ? parseDateOnly(today) : utcDay(today)
  if (todayDay === null) return null
  const days = Math.round((todayDay - submitted) / DAY_MS)
  if (days < 0) return null
  return days
}

// claimDaysInProgressText elige la variante singular/plural y reemplaza el
// contador; el mismo día se muestra como «Hoy».
export function claimDaysInProgressText(days: number, t: (key: string) => string): string {
  if (days <= 0) return t('autos.claims.days.zero')
  if (days === 1) return t('autos.claims.days.one')
  return t('autos.claims.days.other').replace('{count}', String(days))
}

// ClaimValidationField identifica el control que origina un error de
// validación para poder mostrarlo junto al campo y enfocarlo (UX-FEEDBACK).
export type ClaimValidationField =
  | 'service_id'
  | 'occurred_on'
  | 'submitted_on'
  | 'description'
  | 'resolved_on'
  | 'claimed_amount'
  | 'currency_id'

export interface ClaimValidationInput {
  serviceId: number | ''
  occurredOn: string
  submittedOn: string
  description: string
  status: AutoClaimStatus
  resolvedOn: string
  claimedAmount: string
  approvedAmount?: string
  currencyId: number | ''
  today: string
}

export interface ClaimValidationIssue {
  field: ClaimValidationField
  messageKey: string
}

// validateClaimForm valida el formulario de reclamo en el mismo orden que la
// API y devuelve el primer error con el campo que lo origina. El componente
// traduce `messageKey` y pinta el mensaje junto a ese campo.
export function validateClaimForm(input: ClaimValidationInput): ClaimValidationIssue | null {
  const {
    serviceId,
    occurredOn,
    submittedOn,
    description,
    status,
    resolvedOn,
    claimedAmount,
    approvedAmount = '',
    currencyId,
    today,
  } = input

  if (!serviceId) return { field: 'service_id', messageKey: 'autos.claims.errors.policy_required' }
  if (!occurredOn) return { field: 'occurred_on', messageKey: 'autos.claims.errors.date_required' }
  if (!submittedOn) return { field: 'submitted_on', messageKey: 'autos.claims.errors.date_required' }
  if (submittedOn < occurredOn) return { field: 'submitted_on', messageKey: 'autos.claims.errors.date_order' }
  if (occurredOn > today) return { field: 'occurred_on', messageKey: 'autos.claims.errors.date_future' }
  if (submittedOn > today) return { field: 'submitted_on', messageKey: 'autos.claims.errors.date_future' }
  if (!description.trim()) return { field: 'description', messageKey: 'autos.claims.errors.description_required' }
  const terminal = status === 'approved' || status === 'cancelled'
  if (terminal && !resolvedOn) {
    return { field: 'resolved_on', messageKey: 'autos.claims.errors.resolved_required' }
  }
  if (terminal && resolvedOn > today) return { field: 'resolved_on', messageKey: 'autos.claims.errors.date_future' }
  if (claimAmountValue(claimedAmount) < 0 || claimAmountValue(approvedAmount) < 0) {
    return { field: 'claimed_amount', messageKey: 'autos.claims.errors.amount_invalid' }
  }
  if (!currencyId) return { field: 'currency_id', messageKey: 'autos.claims.errors.amount_invalid' }
  return null
}

// claimRepairTotals agrupa mano de obra, insumos y total por moneda sin sumar
// monedas distintas.
export function claimRepairTotals(repairs: AutoClaimRepair[]): AutoClaimCurrencyTotal[] {
  const grouped = new Map<number, AutoClaimCurrencyTotal>()
  for (const repair of repairs) {
    const current = grouped.get(repair.currency_id) ?? {
      currency_id: repair.currency_id,
      currency_code: repair.currency_code,
      labor_cost: 0,
      supplies_cost: 0,
      total: 0,
    }
    current.labor_cost += repair.labor_cost
    current.supplies_cost += repair.supplies_cost
    current.total += repair.total_cost
    grouped.set(repair.currency_id, current)
  }
  return Array.from(grouped.values()).sort((a, b) => a.currency_code.localeCompare(b.currency_code))
}
