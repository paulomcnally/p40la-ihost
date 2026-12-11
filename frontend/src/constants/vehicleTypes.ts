import type { AutoVehicleType } from '../types'

// Tipos canónicos de vehículo y matriz de capacidades (SPEC-191).
// Fuente de verdad del backend: internal/models/vehicle_type.go. Ambas tablas
// deben coincidir; hay tests en Go y en frontend que las fijan.
export const VEHICLE_TYPES: AutoVehicleType[] = ['car', 'motorcycle', 'bicycle', 'e_scooter', 'other']

export interface VehicleCapabilities {
  fuelLogs: boolean
  insurance: boolean
  inspection: boolean
  plate: boolean
}

const CAPABILITIES: Record<AutoVehicleType, VehicleCapabilities> = {
  car: { fuelLogs: true, insurance: true, inspection: true, plate: true },
  motorcycle: { fuelLogs: true, insurance: true, inspection: true, plate: true },
  bicycle: { fuelLogs: false, insurance: false, inspection: false, plate: false },
  e_scooter: { fuelLogs: false, insurance: false, inspection: false, plate: false },
  other: { fuelLogs: false, insurance: false, inspection: false, plate: false },
}

const DEFAULT_ICONS: Record<AutoVehicleType, string> = {
  car: 'vehicle',
  motorcycle: 'moto',
  bicycle: 'bicycle',
  e_scooter: 'scooter',
  other: 'vehicle',
}

export function isVehicleType(value: string | null | undefined): value is AutoVehicleType {
  return !!value && (VEHICLE_TYPES as string[]).includes(value)
}

export function vehicleCapabilities(type: string | null | undefined): VehicleCapabilities {
  if (!isVehicleType(type)) {
    return { fuelLogs: false, insurance: false, inspection: false, plate: false }
  }
  return CAPABILITIES[type]
}

export function defaultVehicleIcon(type: string | null | undefined): string {
  if (!isVehicleType(type)) return 'vehicle'
  return DEFAULT_ICONS[type]
}

export function isInsuranceCapable(type: string | null | undefined): boolean {
  return vehicleCapabilities(type).insurance
}
