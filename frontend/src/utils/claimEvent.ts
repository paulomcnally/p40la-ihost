import type { AutoClaimEvent, ClaimEvidenceKind } from '../types'

const DAY_MS = 86_400_000

// parseDateOnly interpreta YYYY-MM-DD como medianoche UTC para que la fecha
// no se corra un día según la zona horaria (SPEC-189).
export function parseClaimEventDate(value?: string | null): number | null {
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

// sortClaimEventsDesc ordena del hecho más reciente al más antiguo y
// desempata por id descendente.
export function sortClaimEventsDesc(events: AutoClaimEvent[]): AutoClaimEvent[] {
  return [...events].sort((a, b) => {
    if (a.event_on !== b.event_on) return a.event_on < b.event_on ? 1 : -1
    return b.id - a.id
  })
}

// eventIntervalDays devuelve la diferencia absoluta en días entre dos fechas
// YYYY-MM-DD, o null si alguna es inválida.
export function eventIntervalDays(newer: string, older: string): number | null {
  const newerTime = parseClaimEventDate(newer)
  const olderTime = parseClaimEventDate(older)
  if (newerTime === null || olderTime === null) return null
  return Math.round(Math.abs(newerTime - olderTime) / DAY_MS)
}

// shouldShowEventGap marca los huecos de 3 días o más entre eventos.
export function shouldShowEventGap(days: number | null): boolean {
  return days !== null && days >= 3
}

export interface ClaimEventMonthGroup {
  month: string
  events: AutoClaimEvent[]
}

// groupClaimEventsByMonth agrupa eventos ya ordenados por YYYY-MM; se usa solo
// cuando el historial cruza más de un mes.
export function groupClaimEventsByMonth(events: AutoClaimEvent[]): ClaimEventMonthGroup[] {
  const groups: ClaimEventMonthGroup[] = []
  for (const event of sortClaimEventsDesc(events)) {
    const month = event.event_on.slice(0, 7)
    const current = groups[groups.length - 1]
    if (current && current.month === month) current.events.push(event)
    else groups.push({ month, events: [event] })
  }
  return groups
}

// hasMultipleClaimEventMonths indica si corresponde mostrar separadores.
export function hasMultipleClaimEventMonths(events: AutoClaimEvent[]): boolean {
  const months = new Set(events.map((event) => event.event_on.slice(0, 7)))
  return months.size > 1
}

// claimEventDateLabel formatea la fecha local sin pasar por
// new Date('YYYY-MM-DD'), que se interpreta como medianoche UTC.
export function claimEventDateLabel(value: string, lang = 'es'): string {
  const timestamp = parseClaimEventDate(value)
  if (timestamp === null) return value
  const locale = lang === 'en' ? 'en-US' : 'es-AR'
  return new Intl.DateTimeFormat(locale, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    timeZone: 'UTC',
  }).format(new Date(timestamp))
}

// claimEventMonthLabel rotula el separador de mes.
export function claimEventMonthLabel(month: string, lang = 'es'): string {
  const timestamp = parseClaimEventDate(`${month}-01`)
  if (timestamp === null) return month
  const locale = lang === 'en' ? 'en-US' : 'es-AR'
  return new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(timestamp))
}

// claimEventMediaKind clasifica un adjunto por MIME, con la media_type del
// backend como respaldo.
export function claimEventMediaKind(mime: string, mediaType?: ClaimEvidenceKind): ClaimEvidenceKind {
  const value = (mime || '').toLowerCase()
  if (value.startsWith('image/')) return 'image'
  if (value.startsWith('video/')) return 'video'
  if (value === 'application/pdf') return 'document'
  return mediaType ?? 'document'
}

// claimEventErrorKey traduce el error de la API a una clave visible junto al
// formulario o a la evidencia.
export function claimEventErrorKey(message: string): string {
  const value = (message || '').toLowerCase()
  if (value.includes('25 mb') || value.includes('too large') || value.includes('supera el máximo')) {
    return 'autos.claims.events.evidence.too_large'
  }
  if (value.includes('20 adjuntos') || value.includes('límite') || value.includes('limit')) {
    return 'autos.claims.events.evidence.limit'
  }
  if (value.includes('válid') || value.includes('invalid') || value.includes('firma') || value.includes('tipo')) {
    return 'autos.claims.events.evidence.invalid_type'
  }
  return 'autos.claims.events.evidence.upload_error'
}
