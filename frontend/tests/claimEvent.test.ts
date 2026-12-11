import { test } from 'node:test'
import assert from 'node:assert/strict'
import {
  claimEventDateLabel,
  claimEventErrorKey,
  claimEventMediaKind,
  claimEventMonthLabel,
  eventIntervalDays,
  groupClaimEventsByMonth,
  hasMultipleClaimEventMonths,
  shouldShowEventGap,
  sortClaimEventsDesc,
} from '../src/utils/claimEvent.ts'
import type { AutoClaimEvent } from '../src/types/index.ts'

function event(id: number, eventOn: string, title = `Evento ${id}`): AutoClaimEvent {
  return {
    id,
    claim_id: 3,
    event_on: eventOn,
    title,
    description: '',
    created_at: '2026-11-24T15:00:00Z',
    updated_at: '2026-11-24T15:00:00Z',
    attachments: [],
  }
}

test('sortClaimEventsDesc ordena por fecha y desempata por id', () => {
  const items = [
    event(1, '2026-11-20'),
    event(3, '2026-11-25'),
    event(2, '2026-11-25'),
    event(4, '2026-11-18'),
  ]
  assert.deepEqual(sortClaimEventsDesc(items).map((item) => item.id), [3, 2, 1, 4])
})

test('eventIntervalDays calcula la diferencia absoluta en días', () => {
  assert.equal(eventIntervalDays('2026-11-25', '2026-11-25'), 0)
  assert.equal(eventIntervalDays('2026-11-25', '2026-11-23'), 2)
  assert.equal(eventIntervalDays('2026-11-25', '2026-11-18'), 7)
  assert.equal(eventIntervalDays('2026-03-01', '2026-02-28'), 1)
  assert.equal(eventIntervalDays('2026-11-25', 'invalida'), null)
})

test('shouldShowEventGap solo muestra huecos de 3 días o más', () => {
  assert.equal(shouldShowEventGap(0), false)
  assert.equal(shouldShowEventGap(2), false)
  assert.equal(shouldShowEventGap(3), true)
  assert.equal(shouldShowEventGap(7), true)
  assert.equal(shouldShowEventGap(null), false)
})

test('groupClaimEventsByMonth agrupa y conserva el orden descendente', () => {
  const items = [event(1, '2026-10-31'), event(2, '2026-11-20'), event(3, '2026-11-25')]
  const groups = groupClaimEventsByMonth(items)
  assert.deepEqual(groups.map((group) => group.month), ['2026-11', '2026-10'])
  assert.deepEqual(groups[0].events.map((item) => item.id), [3, 2])
  assert.equal(hasMultipleClaimEventMonths(items), true)
  assert.equal(hasMultipleClaimEventMonths([event(4, '2026-11-01'), event(5, '2026-11-02')]), false)
})

test('claimEventDateLabel no corre un día por zona horaria', () => {
  const label = claimEventDateLabel('2026-03-12', 'es')
  assert.match(label, /12/)
  assert.match(label, /2026/)
  assert.ok(!label.includes('11'), `la fecha se corrió: ${label}`)
  const english = claimEventDateLabel('2026-03-12', 'en')
  assert.match(english, /Mar/)
  assert.match(english, /12/)
})

test('claimEventMonthLabel rotula el mes del separador', () => {
  assert.match(claimEventMonthLabel('2026-03', 'en'), /March/)
  assert.match(claimEventMonthLabel('2026-03', 'es'), /2026/)
})

test('claimEventMediaKind clasifica por MIME con respaldo en media_type', () => {
  assert.equal(claimEventMediaKind('image/jpeg'), 'image')
  assert.equal(claimEventMediaKind('video/mp4'), 'video')
  assert.equal(claimEventMediaKind('application/pdf'), 'document')
  assert.equal(claimEventMediaKind('', 'video'), 'video')
  assert.equal(claimEventMediaKind('application/octet-stream', 'image'), 'image')
})

test('claimEventErrorKey traduce los errores de evidencia', () => {
  assert.equal(claimEventErrorKey('El archivo supera el máximo de 25 MB'), 'autos.claims.events.evidence.too_large')
  assert.equal(claimEventErrorKey('se alcanzó el máximo de 20 adjuntos por evento'), 'autos.claims.events.evidence.limit')
  assert.equal(claimEventErrorKey('archivo inválido'), 'autos.claims.events.evidence.invalid_type')
  assert.equal(claimEventErrorKey('fallo de red'), 'autos.claims.events.evidence.upload_error')
})
