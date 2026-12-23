import type { AutoMileageLog } from '../types'

// latestMileageLog devuelve el registro de kilometraje más reciente usando el
// mismo orden que el backend (recorded_at DESC, id DESC). Devuelve null si no
// hay registros (SPEC-194).
export function latestMileageLog(logs: AutoMileageLog[]): AutoMileageLog | null {
  if (!logs || logs.length === 0) return null
  return logs.reduce((latest, item) => {
    if (item.recorded_at > latest.recorded_at) return item
    if (item.recorded_at === latest.recorded_at && item.id > latest.id) return item
    return latest
  })
}
