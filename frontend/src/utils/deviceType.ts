import type { HomeDeviceProtocol, HomeDeviceType } from '../types/homeDevice'

type Translate = (key: string) => string

// Los tipos del sistema se resuelven con un mapa estático de claves (UI-I18N);
// los tipos propios muestran su nombre tal como lo escribió el usuario.
export const SYSTEM_TYPE_KEYS: Record<string, string> = {
  light: 'homeDevice.type_light',
  switch: 'homeDevice.type_switch',
  plug: 'homeDevice.type_plug',
  tv: 'homeDevice.type_tv',
  speaker: 'homeDevice.type_speaker',
  coffee_maker: 'homeDevice.type_coffee_maker',
  refrigerator: 'homeDevice.type_refrigerator',
  microwave: 'homeDevice.type_microwave',
  washing_machine: 'homeDevice.type_washing_machine',
  air_conditioner: 'homeDevice.type_air_conditioner',
  curtain: 'homeDevice.type_curtain',
  camera: 'homeDevice.type_camera',
  sensor: 'homeDevice.type_sensor',
  lock: 'homeDevice.type_lock',
  network: 'homeDevice.type_network',
  other: 'homeDevice.type_other',
}

export const CAPABILITY_KEYS: Record<string, string> = {
  'power.onoff': 'homeDevice.capability_power_onoff',
  'power.toggle': 'homeDevice.capability_power_toggle',
  brightness: 'homeDevice.capability_brightness',
  colorTemperature: 'homeDevice.capability_color_temperature',
  colorRGB: 'homeDevice.capability_color_rgb',
  percentage: 'homeDevice.capability_percentage',
  position: 'homeDevice.capability_position',
  volume: 'homeDevice.capability_volume',
  mute: 'homeDevice.capability_mute',
  'input.source': 'homeDevice.capability_input_source',
  'media.playback': 'homeDevice.capability_media_playback',
  'media.app': 'homeDevice.capability_media_app',
  temperature: 'homeDevice.capability_temperature',
  humidity: 'homeDevice.capability_humidity',
  battery: 'homeDevice.capability_battery',
  rssi: 'homeDevice.capability_rssi',
  'energy.power': 'homeDevice.capability_energy_power',
  'sensor.contact': 'homeDevice.capability_sensor_contact',
  'sensor.motion': 'homeDevice.capability_sensor_motion',
  'sensor.leak': 'homeDevice.capability_sensor_leak',
  'sensor.smoke': 'homeDevice.capability_sensor_smoke',
  lock: 'homeDevice.capability_lock',
}

export const CAPABILITY_VALUES = Object.keys(CAPABILITY_KEYS)

// Plantilla inicial por tipo de sistema; el usuario puede cambiarla con los
// toggles del formulario (REQ-011).
export const DEVICE_TYPE_TEMPLATES: Record<string, string[]> = {
  light: ['power.onoff', 'power.toggle', 'brightness', 'colorTemperature', 'colorRGB'],
  switch: ['power.onoff', 'power.toggle'],
  plug: ['power.onoff', 'power.toggle', 'energy.power'],
  tv: ['power.onoff', 'volume', 'mute', 'input.source', 'media.playback', 'media.app'],
  speaker: ['power.onoff', 'volume', 'mute', 'media.playback', 'media.app'],
  coffee_maker: ['power.onoff'],
  refrigerator: ['power.onoff', 'temperature'],
  microwave: ['power.onoff'],
  washing_machine: ['power.onoff'],
  air_conditioner: ['power.onoff', 'temperature'],
  curtain: ['position', 'percentage'],
  camera: ['power.onoff'],
  sensor: [
    'battery', 'rssi', 'sensor.contact', 'sensor.motion', 'sensor.leak',
    'sensor.smoke', 'temperature', 'humidity',
  ],
  lock: ['lock', 'battery'],
  network: ['rssi'],
  other: ['power.onoff'],
}

export const PROTOCOLS: HomeDeviceProtocol[] = [
  'manual',
  'ewelink-ihost',
  'sony-bravia',
  'sonoff-diy',
  'matter',
  'other',
]

export function deviceTypeLabel(t: Translate, type: HomeDeviceType): string {
  if (!type.is_system) return type.name
  const key = SYSTEM_TYPE_KEYS[type.slug]
  return key ? t(key) : type.name
}

export function capabilityLabel(t: Translate, capability: string): string {
  const key = CAPABILITY_KEYS[capability]
  return key ? t(key) : capability
}

export function templateCapabilities(type?: HomeDeviceType | null): string[] {
  if (!type || !type.is_system) return []
  return DEVICE_TYPE_TEMPLATES[type.slug] ?? []
}
