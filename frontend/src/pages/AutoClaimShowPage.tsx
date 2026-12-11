import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'
import { useAppStore } from '../stores/appStore'
import { useCurrencyFormatStore } from '../stores/currencyFormatStore'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { Icon } from '../components/Icons'
import LoadingSpinner from '../components/LoadingSpinner'
import CardMenu from '../components/CardMenu'
import CreateMenu from '../components/CreateMenu'
import DeleteModal from '../components/DeleteModal'
import MaintenanceModal from '../components/MaintenanceModal'
import ClaimModal from '../components/auto/ClaimModal'
import ClaimStatusBadge from '../components/auto/ClaimStatusBadge'
import ClaimTimeline from '../components/auto/ClaimTimeline'
import ClaimEventModal from '../components/auto/ClaimEventModal'
import ClaimEvidenceViewer from '../components/auto/ClaimEvidenceViewer'
import { useToast } from '../components/Toast'
import type { Auto, AutoClaimDetail, AutoClaimEvent } from '../types'
import { claimDaysInProgress, claimDaysInProgressText, claimTitle } from '../utils/autoClaim'
import { resolveCurrency } from '../utils/currency'

export default function AutoClaimShowPage() {
  const { id, claimId } = useParams()
  const navigate = useNavigate()
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const formatMoney = useCurrencyFormatStore((state) => state.formatMoney)
  const { currencies, loadCurrencies } = useAppStore()
  const [auto, setAuto] = useState<Auto | null>(null)
  const [claim, setClaim] = useState<AutoClaimDetail | null>(null)
  const [loading, setLoading] = useState(true)
  const [editOpen, setEditOpen] = useState(false)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [repairOpen, setRepairOpen] = useState(false)
  const [events, setEvents] = useState<AutoClaimEvent[]>([])
  const [eventsLoading, setEventsLoading] = useState(true)
  const [eventsError, setEventsError] = useState(false)
  const [eventModal, setEventModal] = useState<'new' | AutoClaimEvent | null>(null)
  const [eventDelete, setEventDelete] = useState<AutoClaimEvent | null>(null)
  const [viewer, setViewer] = useState<{ eventId: number; attachmentId: number } | null>(null)

  usePageTitle(t('autos.claims.detail.title'))

  const loadEvents = useCallback(async () => {
    try {
      const items = await api.autos.claims.events.list(Number(id), Number(claimId))
      setEvents(items ?? [])
      setEventsError(false)
    } catch {
      setEvents([])
      setEventsError(true)
    } finally {
      setEventsLoading(false)
    }
  }, [id, claimId])

  const loadDetail = useCallback(async () => {
    const [autoData, claimData] = await Promise.all([
      api.autos.get(Number(id)),
      api.autos.claims.get(Number(id), Number(claimId)),
    ])
    setAuto(autoData)
    setClaim(claimData)
    await loadEvents()
  }, [id, claimId, loadEvents])

  useEffect(() => {
    loadCurrencies()
    loadDetail().finally(() => setLoading(false))
  }, [loadCurrencies, loadDetail])

  const currencyLabel = (currencyId: number) => {
    const resolved = resolveCurrency(currencies, { id: currencyId })
    return resolved.symbol || resolved.code
  }

  const handleDelete = useCallback(async () => {
    if (!claim) return
    try {
      await api.autos.claims.delete(Number(id), claim.id)
      showToast(t('autos.claims.toasts.deleted'), 'success')
      navigate(`/autos/${id}?tab=seguros&view=claims`)
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('autos.claims.toasts.delete_error'), 'error')
      setDeleteOpen(false)
    }
  }, [claim, id, navigate, showToast, t])

  const handleDeleteEvent = useCallback(async () => {
    if (!eventDelete) return
    try {
      await api.autos.claims.events.delete(Number(id), Number(claimId), eventDelete.id)
      showToast(t('autos.claims.events.toasts.deleted'), 'success')
      setEventDelete(null)
      await loadEvents()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('autos.claims.events.toasts.delete_error'), 'error')
      setEventDelete(null)
    }
  }, [claimId, eventDelete, id, loadEvents, showToast, t])

  if (loading) return <LoadingSpinner />
  if (!claim || !auto) {
    return (
      <div className="p-8 text-center text-text-secondary">
        <p className="font-medium">{t('autos.claims.detail.not_found')}</p>
      </div>
    )
  }

  const title = claimTitle(claim)
  const viewerEvent = viewer ? events.find((item) => item.id === viewer.eventId) ?? null : null
  const coverageLabel = t(claim.coverage_type === 'full_cover' ? 'services.coverage_full' : 'services.coverage_third_party')
  const menuOptions = [
    { label: t('app.edit'), icon: 'edit', onClick: () => setEditOpen(true) },
    { label: t('app.delete'), icon: 'delete', danger: true, onClick: () => setDeleteOpen(true) },
    ...(claim.status === 'approved'
      ? [{ label: t('autos.claims.repairs.register'), icon: 'wrench', onClick: () => setRepairOpen(true) }]
      : []),
  ]

  const rows: { key: string; label: string; value: string; nowrap?: boolean }[] = [
    { key: 'policy', label: t('autos.claims.detail.policy'), value: claim.policy_number || claim.service_name },
    { key: 'insurer', label: t('autos.claims.detail.insurer'), value: claim.institution_name },
    { key: 'occurred', label: t('autos.claims.detail.occurred_on'), value: claim.occurred_on, nowrap: true },
    { key: 'submitted', label: t('autos.claims.detail.submitted_on'), value: claim.submitted_on, nowrap: true },
  ]
  const days = claim.status === 'in_progress' ? claimDaysInProgress(claim.submitted_on) : null
  if (days !== null) {
    rows.push({
      key: 'days',
      label: t('autos.claims.days.label'),
      value: claimDaysInProgressText(days, t),
      nowrap: true,
    })
  }
  if (claim.resolved_on) rows.push({ key: 'resolved', label: t('autos.claims.detail.resolved_on'), value: claim.resolved_on, nowrap: true })
  if (claim.claimed_amount > 0) rows.push({ key: 'claimed', label: t('autos.claims.detail.claimed_amount'), value: formatMoney(claim.claimed_amount, currencyLabel(claim.currency_id)), nowrap: true })
  if (claim.approved_amount > 0) rows.push({ key: 'approved', label: t('autos.claims.detail.approved_amount'), value: formatMoney(claim.approved_amount, currencyLabel(claim.currency_id)), nowrap: true })

  return (
    <div>
      <div className="relative mb-6 overflow-hidden rounded-ios bg-card p-4 shadow-ios sm:p-6">
        <CardMenu options={menuOptions} />
        <div className="pr-10">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="break-words text-xl font-bold sm:text-2xl">{title}</h2>
            <ClaimStatusBadge status={claim.status} />
            <span className="inline-flex items-center rounded-full border border-border bg-bg px-2.5 py-1 text-xs font-semibold">
              {coverageLabel}
            </span>
          </div>
          <p className="mt-1 break-words text-text-secondary">
            {claim.service_name}
            {claim.institution_name ? ` · ${claim.institution_name}` : ''}
          </p>
          {claim.description && <p className="mt-2 break-words text-sm text-text-secondary">{claim.description}</p>}
        </div>
      </div>

      <section className="mb-6 rounded-ios bg-card p-4 shadow-ios sm:p-6">
        <dl className="grid grid-cols-1 gap-x-6 gap-y-3 sm:grid-cols-2">
          {rows.map((row) => (
            <div key={row.key} className="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5 border-b border-border/60 pb-2 last:border-0">
              <dt className="text-sm text-text-secondary">{row.label}</dt>
              <dd className={`ml-auto text-right text-sm font-medium ${row.nowrap ? 'whitespace-nowrap tabular-nums' : 'break-all'}`}>
                {row.value || '—'}
              </dd>
            </div>
          ))}
        </dl>
        {claim.notes && (
          <div className="mt-4 border-t border-border pt-3">
            <p className="text-sm text-text-secondary">{t('autos.claims.detail.notes')}</p>
            <p className="mt-1 break-words text-sm">{claim.notes}</p>
          </div>
        )}
      </section>

      <section className="mb-6 rounded-ios bg-card p-4 shadow-ios sm:p-6">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h3 className="flex items-center gap-2 text-lg font-bold">
            <Icon name="clock" className="h-5 w-5 text-text-secondary" />
            {t('autos.claims.events.section_title')}
            <span className="rounded-full bg-bg px-2 py-0.5 text-xs text-text-secondary ring-1 ring-border">
              {events.length}
            </span>
          </h3>
          <CreateMenu
            title={t('autos.claims.events.add')}
            options={[{ label: t('autos.claims.events.add'), icon: 'plus', onClick: () => setEventModal('new') }]}
          />
        </div>

        {eventsLoading ? (
          <div className="flex items-center justify-center py-6 text-text-secondary">
            <LoadingSpinner />
          </div>
        ) : eventsError ? (
          <p className="py-6 text-center text-sm text-danger">{t('autos.claims.events.load_error')}</p>
        ) : events.length === 0 ? (
          <div className="py-6 text-center">
            <div className="mx-auto mb-3 h-12 w-12 text-text-secondary opacity-50">
              <Icon name="clock" className="h-full w-full" />
            </div>
            <p className="font-medium">{t('autos.claims.events.empty_title')}</p>
            <p className="mx-auto mt-1 max-w-md text-sm text-text-secondary">{t('autos.claims.events.empty_hint')}</p>
          </div>
        ) : (
          <ClaimTimeline
            autoId={Number(id)}
            claimId={claim.id}
            events={events}
            onEdit={(item) => setEventModal(item)}
            onDelete={(item) => setEventDelete(item)}
            onOpenViewer={(item, attachmentId) => setViewer({ eventId: item.id, attachmentId })}
          />
        )}
      </section>

      <section className="rounded-ios bg-card p-4 shadow-ios sm:p-6">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h3 className="flex items-center gap-2 text-lg font-bold">
            <Icon name="wrench" className="h-5 w-5 text-text-secondary" />
            {t('autos.claims.repairs.title')}
            <span className="rounded-full bg-bg px-2 py-0.5 text-xs text-text-secondary ring-1 ring-border">
              {claim.repairs.length}
            </span>
          </h3>
          {claim.status === 'approved' && claim.repairs.length > 0 && (
            <CardMenu
              inline
              size="lg"
              options={[{ label: t('autos.claims.repairs.register'), icon: 'plus', onClick: () => setRepairOpen(true) }]}
            />
          )}
        </div>

        {claim.totals_by_currency.length > 0 && (
          <div className="mb-3 flex flex-wrap gap-x-4 gap-y-1 rounded-ios-sm border border-border bg-bg p-3 text-sm text-text-secondary">
            {claim.totals_by_currency.map((total) => (
              <span key={total.currency_id} className="whitespace-nowrap">
                {t('autos.claims.repairs.labor')}: <strong className="text-text">{formatMoney(total.labor_cost, currencyLabel(total.currency_id))}</strong>
                {' · '}
                {t('autos.claims.repairs.supplies')}: <strong className="text-text">{formatMoney(total.supplies_cost, currencyLabel(total.currency_id))}</strong>
                {' · '}
                {t('autos.claims.repairs.total')}: <strong className="text-text">{formatMoney(total.total, currencyLabel(total.currency_id))}</strong>
              </span>
            ))}
          </div>
        )}

        {claim.repairs.length === 0 ? (
          <div className="py-6 text-center">
            <div className="mx-auto mb-3 h-12 w-12 text-text-secondary opacity-50">
              <Icon name="wrench" className="h-full w-full" />
            </div>
            <p className="text-text-secondary">{t('autos.claims.repairs.empty')}</p>
            <p className="mt-1 text-sm text-text-secondary">
              {claim.status === 'approved' ? t('autos.claims.repairs.empty_approved_hint') : t('autos.claims.repairs.not_approved_hint')}
            </p>
            {claim.status === 'approved' && (
              <div className="mt-4 flex justify-center">
                <CardMenu
                  inline
                  size="lg"
                  options={[{ label: t('autos.claims.repairs.register'), icon: 'plus', onClick: () => setRepairOpen(true) }]}
                />
              </div>
            )}
          </div>
        ) : (
          <div className="space-y-2">
            {claim.repairs.map((repair) => (
              <div key={repair.id} className="rounded-ios-sm border border-border bg-bg p-3">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
                    <span className="text-sm font-semibold">{repair.performed_at}</span>
                    <span className="break-words text-sm text-text-secondary">{repair.institution_name}</span>
                  </div>
                  <button
                    type="button"
                    onClick={() => navigate(`/autos/${id}/maintenances/${repair.id}`)}
                    className="inline-flex min-h-[36px] items-center gap-1.5 rounded-ios-sm bg-primary/10 px-3 py-1.5 text-xs font-semibold text-primary transition-colors hover:bg-primary/20"
                  >
                    <Icon name="info" className="h-3.5 w-3.5" />
                    {t('autos.claims.repairs.view')}
                  </button>
                </div>
                {repair.description && <p className="mt-1 break-words text-sm text-text-secondary">{repair.description}</p>}
                <div className="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-xs text-text-secondary">
                  <span>{t('autos.claims.repairs.labor')}: <strong className="text-text">{formatMoney(repair.labor_cost, currencyLabel(repair.currency_id))}</strong></span>
                  <span>{t('autos.claims.repairs.supplies')}: <strong className="text-text">{formatMoney(repair.supplies_cost, currencyLabel(repair.currency_id))}</strong></span>
                  <span className="font-semibold text-text">{t('autos.claims.repairs.total')}: {formatMoney(repair.total_cost, currencyLabel(repair.currency_id))}</span>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>

      {editOpen && (
        <ClaimModal
          autoId={Number(id)}
          claim={claim}
          onSaved={() => {
            setEditOpen(false)
            loadDetail()
            showToast(t('autos.claims.toasts.updated'), 'success')
          }}
          onCancel={() => setEditOpen(false)}
        />
      )}

      {repairOpen && (
        <MaintenanceModal
          autoId={Number(id)}
          claimId={claim.id}
          onSaved={() => {
            setRepairOpen(false)
            loadDetail()
          }}
          onCancel={() => setRepairOpen(false)}
        />
      )}

      {deleteOpen && (
        <DeleteModal
          title={t('autos.claims.delete_title')}
          subtitle={t('autos.claims.delete_subtitle').replace('{title}', title)}
          onConfirm={handleDelete}
          onCancel={() => setDeleteOpen(false)}
        />
      )}

      {eventModal && (
        <ClaimEventModal
          autoId={Number(id)}
          claimId={claim.id}
          event={eventModal === 'new' ? null : eventModal}
          claimOccurredOn={claim.occurred_on}
          onSaved={() => {
            setEventModal(null)
            loadEvents()
          }}
          onClose={() => setEventModal(null)}
          onEvidenceChanged={() => {
            loadEvents()
          }}
        />
      )}

      {eventDelete && (
        <DeleteModal
          title={t('autos.claims.events.delete_title')}
          subtitle={t('autos.claims.events.delete_subtitle').replace('{title}', eventDelete.title)}
          onConfirm={handleDeleteEvent}
          onCancel={() => setEventDelete(null)}
        />
      )}

      {viewerEvent && viewer && (
        <ClaimEvidenceViewer
          autoId={Number(id)}
          claimId={claim.id}
          eventId={viewerEvent.id}
          attachments={viewerEvent.attachments ?? []}
          initialAttachmentId={viewer.attachmentId}
          onClose={() => setViewer(null)}
        />
      )}
    </div>
  )
}
