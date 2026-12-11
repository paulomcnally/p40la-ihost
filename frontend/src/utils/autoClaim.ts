import type { AutoClaim, AutoClaimCurrencyTotal, AutoClaimRepair, AutoClaimStatus } from '../types'

export type ClaimStatusTone = 'info' | 'success' | 'danger'

// claimStatusTone mapea el estado del reclamo a un tono visual estable.
export function claimStatusTone(status: AutoClaimStatus): ClaimStatusTone {
  switch (status) {
    case 'approved':
      return 'success'
    case 'rejected':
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
