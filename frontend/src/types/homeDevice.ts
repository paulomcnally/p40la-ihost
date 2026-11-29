export type HomeDeviceStatus = 'active' | 'archived'

export type HomeDeviceProtocol =
  | 'manual'
  | 'ewelink-ihost'
  | 'sony-bravia'
  | 'sonoff-diy'
  | 'matter'
  | 'other'

export interface HomeDeviceType {
  id: number
  slug: string
  name: string
  icon: string
  is_system: boolean
  sort_order: number
}

export interface HomeDeviceAttribute {
  id?: number
  device_id?: number
  label: string
  value: string
  unit: string
}

export interface HomeDeviceCapability {
  capability: string
  source: 'template' | 'manual'
}

export interface HomeDevice {
  id: number
  home_id: number
  type_id: number
  type?: HomeDeviceType
  name: string
  brand: string
  model: string
  year: number | null
  serial_number: string
  location: string
  notes: string
  protocol: HomeDeviceProtocol
  host: string
  mac: string
  integration_ref: string
  status: HomeDeviceStatus
  attribute_count: number
  capability_count: number
  attributes?: HomeDeviceAttribute[]
  capabilities?: HomeDeviceCapability[]
  created_at: string
  updated_at: string
}

export interface HomeDeviceInput {
  name: string
  type_id: number
  brand: string
  model: string
  year: number | null
  serial_number: string
  location: string
  notes: string
  protocol: HomeDeviceProtocol
  host: string
  mac: string
  integration_ref: string
  attributes: HomeDeviceAttribute[]
  capabilities: HomeDeviceCapability[]
}

export interface HomeDeviceList {
  items: HomeDevice[]
  total: number
  active_count: number
  archived_count: number
}

export interface HomeDeviceTypeInput {
  name: string
  icon?: string
}

export interface HomeDeviceListParams {
  status?: HomeDeviceStatus | ''
  type_id?: number | ''
  q?: string
  limit?: number
}
