import type {
  Residential,
  ResidentialExpense,
  ResidentialExpenseInput,
  ResidentialExpenseList,
  ResidentialInput,
  ResidentialService,
} from '../types/residential'

async function request<T>(path: string, options: RequestInit = {}): Promise<T | null> {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json', ...options.headers },
    ...options,
  })
  if (res.status === 401) {
    window.location.href = '/login'
    return null
  }
  if (!res.ok) {
    const data = await res.json().catch(() => ({}))
    throw new Error(data.message || 'Request failed')
  }
  if (res.status === 204) return null
  return res.json()
}

function query(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') search.set(key, String(value))
  }
  const encoded = search.toString()
  return encoded ? `?${encoded}` : ''
}

export const residentialApi = {
  list: (activeOnly = true, search = '') =>
    request<Residential[]>(`/api/residentials${query({ active: activeOnly ? undefined : '0', q: search })}`),
  get: (id: number) => request<Residential>(`/api/residentials/${id}`),
  create: (body: ResidentialInput) =>
    request<Residential>('/api/residentials', { method: 'POST', body: JSON.stringify(body) }),
  update: (id: number, body: ResidentialInput) =>
    request<Residential>(`/api/residentials/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  remove: (id: number) => request<{ message: string }>(`/api/residentials/${id}`, { method: 'DELETE' }),
  services: (id: number) => request<ResidentialService[]>(`/api/residentials/${id}/services`),

  expenses: (residentialId: number, filters: { year?: number; kind?: string; homeId?: number; paid?: boolean } = {}) =>
    request<ResidentialExpenseList>(`/api/residential-expenses${query({
      residential_id: residentialId,
      home_id: filters.homeId,
      year: filters.year,
      kind: filters.kind,
      paid: filters.paid === undefined ? undefined : (filters.paid ? '1' : '0'),
    })}`),
  createExpense: (body: ResidentialExpenseInput) =>
    request<ResidentialExpense>('/api/residential-expenses', { method: 'POST', body: JSON.stringify(body) }),
  updateExpense: (id: number, body: ResidentialExpenseInput) =>
    request<ResidentialExpense>(`/api/residential-expenses/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  removeExpense: (id: number) =>
    request<{ message: string }>(`/api/residential-expenses/${id}`, { method: 'DELETE' }),
}
