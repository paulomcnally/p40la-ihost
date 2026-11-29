import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api'
import { useI18nStore } from '../stores/i18nStore'
import { usePageTitle } from '../hooks/usePageTitle'
import { useToast } from '../components/Toast'
import { Icon } from '../components/Icons'
import CardMenu from '../components/CardMenu'
import DeleteModal from '../components/DeleteModal'
import LoadingSpinner from '../components/LoadingSpinner'
import { Badge, PrimaryButton, SectionCard } from '../components/rental/RentalUI'
import { capabilityLabel, deviceTypeLabel } from '../utils/deviceType'
import type { HomeDevice } from '../types/homeDevice'

function protocolLabel(protocol: HomeDevice['protocol']): string {
  return `homeDevice.protocol_${protocol.replace('-', '_')}`
}

export default function HomeDeviceShowPage() {
  const navigate = useNavigate()
  const { id, deviceId } = useParams()
  const homeId = Number(id)
  const recordId = Number(deviceId)
  const { t } = useI18nStore()
  const { showToast } = useToast()

  const [record, setRecord] = useState<HomeDevice | null>(null)
  const [homeName, setHomeName] = useState('')
  const [loading, setLoading] = useState(true)
  const [deleteOpen, setDeleteOpen] = useState(false)
  const [statusSaving, setStatusSaving] = useState(false)

  usePageTitle(t('homeDevice.detail_title'))

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const [data, home] = await Promise.all([
        api.homeDevice.get(homeId, recordId),
        api.homes.get(homeId),
      ])
      setRecord(data)
      setHomeName(home?.name ?? '')
    } catch {
      setRecord(null)
    } finally {
      setLoading(false)
    }
  }, [homeId, recordId])

  useEffect(() => {
    load()
  }, [load])

  const backToHome = () => navigate(`/home/${homeId}?tab=devices`)

  const handleDelete = useCallback(async () => {
    try {
      await api.homeDevice.delete(homeId, recordId)
      showToast(t('homeDevice.deleted_ok'), 'success')
      setDeleteOpen(false)
      backToHome()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    }
  }, [homeId, recordId, showToast, t])

  const handleStatus = useCallback(async () => {
    if (!record) return
    const next = record.status === 'active' ? 'archived' : 'active'
    setStatusSaving(true)
    try {
      const updated = await api.homeDevice.setStatus(homeId, recordId, next)
      if (updated) setRecord(updated)
      showToast(
        next === 'archived' ? t('homeDevice.archived_ok') : t('homeDevice.restored_ok'),
        'success',
      )
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    } finally {
      setStatusSaving(false)
    }
  }, [record, homeId, recordId, showToast, t])

  if (loading) return <LoadingSpinner />

  if (!record) {
    return (
      <div className="bg-card rounded-ios shadow-ios p-8 text-center max-w-md mx-auto mt-8">
        <h3 className="text-lg font-semibold mb-2">{t('homeDevice.not_found')}</h3>
        <p className="text-sm text-text-secondary mb-4">{t('homeDevice.not_found_hint')}</p>
        <PrimaryButton onClick={backToHome}>{t('homeDevice.back_to_home')}</PrimaryButton>
      </div>
    )
  }

  const menu = [
    {
      label: t('app.edit'),
      icon: 'edit',
      onClick: () => navigate(`/home/${homeId}/devices/${record.id}/edit`),
    },
    {
      label: record.status === 'active' ? t('homeDevice.archive') : t('homeDevice.restore'),
      icon: record.status === 'active' ? 'recycling' : 'refresh',
      disabled: statusSaving,
      onClick: handleStatus,
    },
    {
      label: t('app.delete'),
      icon: 'delete',
      danger: true,
      onClick: () => setDeleteOpen(true),
    },
  ]

  const typeName = record.type ? deviceTypeLabel(t, record.type) : ''

  return (
    <div className="space-y-4 sm:space-y-5">
      <div className="relative bg-card rounded-ios shadow-ios p-4 sm:p-6">
        <CardMenu options={menu} />
        <div className="flex items-start gap-3">
          <div className="w-12 h-12 rounded-ios bg-primary/10 text-primary flex items-center justify-center shrink-0">
            <Icon name={record.type?.icon || 'monitor'} className="w-6 h-6" />
          </div>
          <div className="min-w-0 pr-10">
            <h2 className="text-xl font-bold break-words">{record.name}</h2>
            <div className="flex flex-wrap items-center gap-2 mt-2">
              <Badge tone={record.status === 'active' ? 'success' : 'neutral'}>
                {t(`homeDevice.status_${record.status}`)}
              </Badge>
              {typeName && (
                <span className="text-xs px-2 py-0.5 rounded-full bg-bg text-text-secondary">
                  {typeName}
                </span>
              )}
            </div>
            {homeName && <p className="text-sm text-text-secondary mt-1">{homeName}</p>}
          </div>
        </div>
      </div>

      <SectionCard title={t('homeDevice.identification')}>
        <dl className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
          <div>
            <dt className="text-text-secondary">{t('homeDevice.type')}</dt>
            <dd className="font-medium mt-0.5">{typeName}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.location')}</dt>
            <dd className="font-medium mt-0.5">{record.location || t('homeDevice.empty_value')}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.brand')}</dt>
            <dd className="font-medium mt-0.5">{record.brand || t('homeDevice.empty_value')}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.model')}</dt>
            <dd className="font-medium mt-0.5">{record.model || t('homeDevice.empty_value')}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.year')}</dt>
            <dd className="font-medium mt-0.5">{record.year ?? t('homeDevice.empty_value')}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.serial_number')}</dt>
            <dd className="font-medium mt-0.5 break-words">{record.serial_number || t('homeDevice.empty_value')}</dd>
          </div>
        </dl>
        <div className="mt-4">
          <p className="text-sm text-text-secondary">{t('homeDevice.notes')}</p>
          <p className="text-sm mt-1 whitespace-pre-wrap break-words">
            {record.notes || t('homeDevice.no_notes')}
          </p>
        </div>
      </SectionCard>

      <SectionCard title={t('homeDevice.technical')}>
        {record.attributes && record.attributes.length > 0 ? (
          <dl className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
            {record.attributes.map((attribute) => (
              <div key={attribute.id ?? `${attribute.label}-${attribute.value}`}>
                <dt className="text-text-secondary">{attribute.label}</dt>
                <dd className="font-medium mt-0.5 break-words">
                  {[attribute.value, attribute.unit].filter(Boolean).join(' ')}
                </dd>
              </div>
            ))}
          </dl>
        ) : (
          <p className="text-sm text-text-secondary">{t('homeDevice.no_attributes')}</p>
        )}
      </SectionCard>

      <SectionCard title={t('homeDevice.capabilities')} subtitle={t('homeDevice.capabilities_readonly')}>
        {record.capabilities && record.capabilities.length > 0 ? (
          <div className="flex flex-wrap gap-2">
            {record.capabilities.map((capability) => (
              <span
                key={capability.capability}
                className="inline-flex items-center gap-1.5 text-xs px-2.5 py-1 rounded-full bg-bg text-text-secondary"
              >
                {capabilityLabel(t, capability.capability)}
                <span className="text-[10px] uppercase tracking-wide text-text-secondary/70">
                  {t(`homeDevice.source_${capability.source}`)}
                </span>
              </span>
            ))}
          </div>
        ) : (
          <p className="text-sm text-text-secondary">{t('homeDevice.no_capabilities')}</p>
        )}
      </SectionCard>

      <SectionCard title={t('homeDevice.integration')}>
        <dl className="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
          <div>
            <dt className="text-text-secondary">{t('homeDevice.protocol')}</dt>
            <dd className="font-medium mt-0.5">{t(protocolLabel(record.protocol))}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.host')}</dt>
            <dd className="font-medium mt-0.5 break-words">{record.host || t('homeDevice.empty_value')}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.mac')}</dt>
            <dd className="font-medium mt-0.5">{record.mac || t('homeDevice.empty_value')}</dd>
          </div>
          <div>
            <dt className="text-text-secondary">{t('homeDevice.integration_ref')}</dt>
            <dd className="font-medium mt-0.5 break-words">
              {record.integration_ref || t('homeDevice.empty_value')}
            </dd>
          </div>
        </dl>
        <p className="text-xs text-text-secondary mt-4">{t('homeDevice.control_stage_two')}</p>
      </SectionCard>

      {deleteOpen && (
        <DeleteModal
          title={t('homeDevice.delete_title')}
          subtitle={t('homeDevice.delete_subtitle').replace('{name}', record.name)}
          onConfirm={handleDelete}
          onCancel={() => setDeleteOpen(false)}
        />
      )}

      {statusSaving && <span className="sr-only">{t('app.saving')}</span>}
    </div>
  )
}
