export type ResidentialExpenseKind = 'maintenance' | 'security' | 'cleaning' | 'fee' | 'other'

export interface Residential {
  id: number
  name: string
  address?: string
  notes?: string
  active: boolean
  home_count: number
  expense_count: number
}

export interface ResidentialInput {
  name?: string
  address?: string
  notes?: string
  active?: boolean
}

export interface ResidentialExpense {
  id: number
  residential_id: number
  home_id: number | null
  home_name?: string
  concept: string
  kind: ResidentialExpenseKind
  amount: number
  currency_id: number
  currency_code?: string
  expense_date: string
  paid: boolean
  paid_at?: string
  notes?: string
}

export interface ResidentialMoney {
  currency: string
  amount: number
}

export interface ResidentialExpenseTotals {
  paid: ResidentialMoney[]
  pending: ResidentialMoney[]
}

export interface ResidentialExpenseList {
  items: ResidentialExpense[]
  totals: ResidentialExpenseTotals
}

export interface ResidentialExpenseInput {
  residential_id?: number
  home_id?: number | null
  concept?: string
  kind?: ResidentialExpenseKind
  amount?: number
  currency_id?: number
  expense_date?: string
  paid?: boolean
  notes?: string
  clear_home?: boolean
}

export interface ResidentialService {
  id: number
  name: string
  home_id: number | null
  home_name?: string
  frequency: string
  suggested_amount: number
  currency_id: number
  currency_code?: string
  active: boolean
}
