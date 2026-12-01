export type PolicyTone = 'danger' | 'warning' | 'success'

export type PolicyCountdown = {
  days: number
  tone: PolicyTone
  text: string
  expired: boolean
}

type Dated = { end_date?: string | null }

function parseDateOnly(value?: string | null): Date | null {
  const text = (value ?? '').trim()
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(text)
  if (!match) return null
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  const date = new Date(year, month - 1, day)
  if (date.getFullYear() !== year || date.getMonth() !== month - 1 || date.getDate() !== day) return null
  return date
}

function utcDay(date: Date): number {
  return Date.UTC(date.getFullYear(), date.getMonth(), date.getDate())
}

function dayDiff(from: Date, to: Date): number {
  return Math.round((utcDay(to) - utcDay(from)) / 86_400_000)
}

function relativeText(days: number, lang: string): string {
  const abs = Math.abs(days)
  const unit = abs < 14 ? 'day' : abs < 60 ? 'week' : abs < 365 ? 'month' : 'year'
  const value = abs < 14 ? abs : abs < 60 ? Math.trunc(abs / 7) : abs < 365 ? Math.trunc(abs / 30) : Math.trunc(abs / 365)
  const singular = value === 1
  if (days === 0) return lang === 'en' ? 'today' : 'hoy'
  if (lang === 'en') {
    const words = { day: ['day', 'days'], week: ['week', 'weeks'], month: ['month', 'months'], year: ['year', 'years'] }
    const word = singular ? words[unit][0] : words[unit][1]
    return days > 0 ? `in ${value} ${word}` : `${value} ${word} ago`
  }
  const words = { day: ['día', 'días'], week: ['semana', 'semanas'], month: ['mes', 'meses'], year: ['año', 'años'] }
  const word = singular ? words[unit][0] : words[unit][1]
  return days > 0 ? `en ${value} ${word}` : `hace ${value} ${word}`
}

// policyCountdown calcula la cuenta regresiva de una póliza con la fecha local
// del dispositivo. No usa `active`: la vigencia se decide por `end_date`.
export function policyCountdown(endDate: string | null | undefined, lang = 'es', today = new Date()): PolicyCountdown | null {
  const end = parseDateOnly(endDate)
  if (!end) return null
  const days = dayDiff(today, end)
  const tone: PolicyTone = days < 0 || days <= 30 ? 'danger' : days <= 180 ? 'warning' : 'success'
  return { days, tone, text: relativeText(days, lang), expired: days < 0 }
}

// sortInsurancePolicies separa vigentes y vencidas. Las vigentes van primero
// por vencimiento más próximo (sin fecha al final) y las vencidas por la más
// reciente primero.
export function sortInsurancePolicies<T extends Dated>(items: T[], today = new Date()): { current: T[]; expired: T[] } {
  const current: T[] = []
  const expired: T[] = []
  for (const item of items) {
    const end = parseDateOnly(item.end_date)
    if (end && dayDiff(today, end) < 0) expired.push(item)
    else current.push(item)
  }
  current.sort((a, b) => {
    const da = parseDateOnly(a.end_date)
    const db = parseDateOnly(b.end_date)
    if (!da && !db) return 0
    if (!da) return 1
    if (!db) return -1
    return da.getTime() - db.getTime()
  })
  expired.sort((a, b) => {
    const da = parseDateOnly(a.end_date)
    const db = parseDateOnly(b.end_date)
    if (!da && !db) return 0
    if (!da) return 1
    if (!db) return -1
    return db.getTime() - da.getTime()
  })
  return { current, expired }
}

// telHref devuelve un enlace tel: solo cuando el valor parece un teléfono.
export function telHref(value?: string | null): string | null {
  const raw = (value ?? '').trim()
  if (!raw) return null
  const plus = raw.startsWith('+')
  const digits = raw.replace(/\D/g, '')
  if (digits.length < 5 || digits.length > 15) return null
  return `tel:${plus ? '+' : ''}${digits}`
}
