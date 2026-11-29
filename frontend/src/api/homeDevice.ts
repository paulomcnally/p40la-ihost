import type {
  HomeDevice,
  HomeDeviceInput,
  HomeDeviceList,
  HomeDeviceListParams,
  HomeDeviceStatus,
  HomeDeviceType,
  HomeDeviceTypeInput,
} from '../types/homeDevice'

async function json<T>(path: string, options: RequestInit = {}): Promise<T | null> {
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

const get = <T>(path: string) => json<T>(path, { method: 'GET' })
const post = <T>(path: string, body: unknown) => json<T>(path, { method: 'POST', body: JSON.stringify(body) })
const put = <T>(path: string, body: unknown) => json<T>(path, { method: 'PUT', body: JSON.stringify(body) })
const del = <T>(path: string) => json<T>(path, { method: 'DELETE' })

export const homeDeviceApi = {
  types: {
    list: () => get<{ items: HomeDeviceType[] }>('/api/device-types'),
    create: (body: HomeDeviceTypeInput) => post<HomeDeviceType>('/api/device-types', body),
  },
  list: (homeId: number, params: HomeDeviceListParams = {}) => {
    const query = new URLSearchParams()
    if (params.status) query.set('status', params.status)
    if (params.type_id) query.set('type_id', String(params.type_id))
    if (params.q) query.set('q', params.q)
    if (params.limit) query.set('limit', String(params.limit))
    const suffix = query.toString() ? `?${query.toString()}` : ''
    return get<HomeDeviceList>(`/api/homes/${homeId}/devices${suffix}`)
  },
  get: (homeId: number, id: number) => get<HomeDevice>(`/api/homes/${homeId}/devices/${id}`),
  create: (homeId: number, body: HomeDeviceInput) =>
    post<HomeDevice>(`/api/homes/${homeId}/devices`, body),
  update: (homeId: number, id: number, body: HomeDeviceInput) =>
    put<HomeDevice>(`/api/homes/${homeId}/devices/${id}`, body),
  setStatus: (homeId: number, id: number, status: HomeDeviceStatus) =>
    post<HomeDevice>(`/api/homes/${homeId}/devices/${id}/status`, { status }),
  delete: (homeId: number, id: number) => del(`/api/homes/${homeId}/devices/${id}`),
}
