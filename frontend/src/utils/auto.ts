import type { Auto, Institution, InstitutionCategory } from '../types'

type Translate = (key: string, fallback?: string) => string

// autoColorLabel traduce el código canónico de color (SPEC-118). Devuelve el
// código tal cual si no existe traducción y cadena vacía si no hay color.
export function autoColorLabel(t: Translate, code?: string): string {
  if (!code) return ''
  return t(`autos.colors.${code}`, code)
}

// autoSubtitle arma "tipo · año · color · placa" omitiendo las partes vacías,
// para que los campos opcionales no dejen separadores colgantes (SPEC-118
// REQ-007, SPEC-191 REQ-007).
export function autoSubtitle(t: Translate, auto: Pick<Auto, 'year' | 'color' | 'placa' | 'vehicle_type'>): string {
  const type = auto.vehicle_type ? t(`autos.types.${auto.vehicle_type}`, auto.vehicle_type) : ''
  return [type, auto.year ? String(auto.year) : '', autoColorLabel(t, auto.color), (auto.placa || '').trim()]
    .filter(Boolean)
    .join(' · ')
}

// gasStationOptions filtra las instituciones que pueden usarse como
// gasolinera: categoría gas_station y ámbito auto o both (SPEC-175).
export function gasStationOptions(institutions: Institution[], categories: InstitutionCategory[]): Institution[] {
  const category = categories.find((item) => item.key === 'gas_station')
  if (!category) return []
  return institutions.filter((institution) =>
    institution.category_id === category.id && (institution.scope === 'auto' || institution.scope === 'both')
  )
}

export function autoFuelTypeLabel(t: Translate, code?: string | null): string {
  if (!code) return ''
  return t(`autos.fuel_types.${code}`, code)
}
