import { useCallback, useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { useToast } from '../../components/Toast'
import { Icon } from '../../components/Icons'
import CardMenu from '../../components/CardMenu'
import CreateMenu from '../../components/CreateMenu'
import DeleteModal from '../../components/DeleteModal'
import LoadingSpinner from '../../components/LoadingSpinner'
import Select from '../../components/Select'
import { TextInput } from '../../components/rental/RentalUI'
import { deviceTypeLabel } from '../../utils/deviceType'
import type {
  HomeDevice,
  HomeDeviceStatus,
  HomeDeviceType,
} from '../../types/homeDevice'

export default function HomeDeviceTab({ homeId }: { homeId: number }) {
  const navigate = useNavigate()
  const { t } = useI18nStore()
  const { showToast } = useToast()

  const [items, setItems] = useState<HomeDevice[]>([])
  const [types, setTypes] = useState<HomeDeviceType[]>([])
  const [total, setTotal] = useState(0)
  const [activeCount, setActiveCount] = useState(0)
  const [archivedCount, setArchivedCount] = useState(0)
  const [status, setStatus] = useState<HomeDeviceStatus | ''>('')
  const [typeId, setTypeId] = useState<number | ''>('')
  const [search, setSearch] = useState('')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [deleteTarget, setDeleteTarget] = useState<HomeDevice | null>(null)
  const [statusSaving, setStatusSaving] = useState<number | null>(null)

  useEffect(() => {
    const timer = setTimeout(() => setQuery(search.trim()), 300)
    return () => clearTimeout(timer)
  }, [search])

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [data, typeData] = await Promise.all([
        api.homeDevice.list(homeId, { status, type_id: typeId, q: query }),
        api.homeDevice.types.list(),
      ])
      setItems(data?.items ?? [])
      setTotal(data?.total ?? 0)
      setActiveCount(data?.active_count ?? 0)
      setArchivedCount(data?.archived_count ?? 0)
      setTypes(typeData?.items ?? [])
    } catch (err) {
      setError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setLoading(false)
    }
  }, [homeId, status, typeId, query, t])

  useEffect(() => {
    load()
  }, [load])

  const handleDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await api.homeDevice.delete(homeId, deleteTarget.id)
      showToast(t('homeDevice.deleted_ok'), 'success')
      setDeleteTarget(null)
      load()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    }
  }, [deleteTarget, homeId, load, showToast, t])

  const handleStatus = useCallback(async (item: HomeDevice) => {
    const next: HomeDeviceStatus = item.status === 'active' ? 'archived' : 'active'
    setStatusSaving(item.id)
    try {
      await api.homeDevice.setStatus(homeId, item.id, next)
      showToast(
        next === 'archived' ? t('homeDevice.archived_ok') : t('homeDevice.restored_ok'),
        'success',
      )
      load()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    } finally {
      setStatusSaving(null)
    }
  }, [homeId, load, showToast, t])

  const statusOptions = [
    { value: '', label: t('homeDevice.filter_all_statuses') },
    { value: 'active', label: t('homeDevice.status_active') },
    { value: 'archived', label: t('homeDevice.status_archived') },
  ]
  const typeOptions = [
    { value: '', label: t('homeDevice.filter_all_types') },
    ...types.map((type) => ({
      value: type.id,
      label: deviceTypeLabel(t, type),
      icon: type.icon,
    })),
  ]
  const hasFilters = status !== '' || typeId !== '' || query !== ''

  return (
    <div className="space-y-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="grid grid-cols-1 gap-2 sm:flex sm:items-center sm:flex-wrap">
          <div className="sm:w-56">
            <TextInput
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder={t('homeDevice.search_placeholder')}
              aria-label={t('homeDevice.search_placeholder')}
            />
          </div>
          <div className="grid grid-cols-2 gap-2">
            <Select
              options={statusOptions}
              value={status}
              onChange={(value) => setStatus(String(value) as HomeDeviceStatus | '')}
              placeholder={t('homeDevice.filter_status')}
              emptyLabel={t('app.no_results')}
            />
            <Select
              options={typeOptions}
              value={typeId}
              onChange={(value) => setTypeId(value === '' ? '' : Number(value))}
              placeholder={t('homeDevice.filter_type')}
              searchable
              searchPlaceholder={t('app.search')}
              emptyLabel={t('app.no_results')}
            />
          </div>
        </div>
        <div className="flex justify-end">
          <CreateMenu
            options={[
              {
                label: t('homeDevice.new'),
                icon: 'plus',
                onClick: () => navigate(`/home/${homeId}/devices/new`),
              },
            ]}
          />
        </div>
      </div>

      {loading ? (
        <LoadingSpinner />
      ) : error ? (
        <div className="bg-card rounded-ios shadow-ios p-6 text-center">
          <p className="text-sm text-danger">{error}</p>
          <button type="button" onClick={load} className="mt-3 text-sm text-primary hover:underline">
            {t('homeDevice.retry')}
          </button>
        </div>
      ) : (
        <>
          <div className="grid grid-cols-3 gap-2">
            <div className="bg-card rounded-ios shadow-ios p-3 sm:p-4">
              <p className="text-xs uppercase tracking-wide text-text-secondary">{t('homeDevice.total_label')}</p>
              <p className="text-2xl font-bold mt-1">{total}</p>
            </div>
            <div className="bg-card rounded-ios shadow-ios p-3 sm:p-4">
              <p className="text-xs uppercase tracking-wide text-text-secondary">{t('homeDevice.active_label')}</p>
              <p className="text-2xl font-bold mt-1">{activeCount}</p>
            </div>
            <button
              type="button"
              onClick={() => setStatus(status === 'archived' ? '' : 'archived')}
              className="bg-card rounded-ios shadow-ios p-3 sm:p-4 text-left hover:shadow-ios-lg transition-shadow min-h-[44px]"
            >
              <p className="text-xs uppercase tracking-wide text-text-secondary">{t('homeDevice.archived_label')}</p>
              <p className="text-2xl font-bold mt-1">{archivedCount}</p>
              {archivedCount > 0 && (
                <p className="text-xs text-primary mt-1">{t('homeDevice.view_archived')}</p>
              )}
            </button>
          </div>

          {items.length === 0 ? (
            hasFilters ? (
              <div className="bg-card rounded-ios shadow-ios p-6 text-center text-sm text-text-secondary">
                {t('app.no_results')}
              </div>
            ) : (
              <div className="bg-card rounded-ios shadow-ios p-8 sm:p-12 text-center max-w-md mx-auto mt-4">
                <div className="w-16 h-16 mx-auto mb-5 text-primary opacity-80">
                  <Icon name="monitor" className="w-full h-full" />
                </div>
                <h3 className="text-lg sm:text-xl font-semibold mb-2">{t('homeDevice.empty_title')}</h3>
                <p className="text-text-secondary">{t('homeDevice.empty_subtitle')}</p>
              </div>
            )
          ) : (
            <div className="space-y-3">
              {items.map((item) => (
                <div
                  key={item.id}
                  className="relative bg-card rounded-ios shadow-ios p-4 hover:shadow-ios-lg transition-shadow"
                >
                  <CardMenu
                    options={[
                      {
                        label: t('app.edit'),
                        icon: 'edit',
                        onClick: () => navigate(`/home/${homeId}/devices/${item.id}/edit`),
                      },
                      {
                        label: item.status === 'active' ? t('homeDevice.archive') : t('homeDevice.restore'),
                        icon: item.status === 'active' ? 'recycling' : 'refresh',
                        disabled: statusSaving === item.id,
                        onClick: () => handleStatus(item),
                      },
                      {
                        label: t('app.delete'),
                        icon: 'delete',
                        danger: true,
                        onClick: () => setDeleteTarget(item),
                      },
                    ]}
                  />
                  <button
                    type="button"
                    onClick={() => navigate(`/home/${homeId}/devices/${item.id}`)}
                    className="block w-full text-left pr-10"
                  >
                    <div className="flex items-start gap-3">
                      <div className="w-11 h-11 rounded-ios bg-primary/10 text-primary flex items-center justify-center shrink-0">
                        <Icon name={item.type?.icon || 'monitor'} className="w-5 h-5" />
                      </div>
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="font-semibold break-words">{item.name}</span>
                          <span className={`text-xs font-semibold px-2 py-0.5 rounded-full ${
                            item.status === 'active'
                              ? 'bg-success/10 text-success'
                              : 'bg-bg text-text-secondary'
                          }`}>
                            {t(`homeDevice.status_${item.status}`)}
                          </span>
                        </div>
                        <p className="text-sm text-text-secondary mt-0.5">
                          {item.type ? deviceTypeLabel(t, item.type) : ''}
                        </p>
                        {(item.brand || item.model || item.year) && (
                          <p className="text-sm text-text-secondary mt-1 break-words">
                            {[item.brand, item.model, item.year].filter(Boolean).join(' · ')}
                          </p>
                        )}
                        <div className="flex flex-wrap items-center gap-x-4 gap-y-1 mt-2 text-xs text-text-secondary">
                          {item.location && <span>{item.location}</span>}
                          {item.serial_number && <span>{t('homeDevice.serial_short')}: {item.serial_number}</span>}
                          <span>{t('homeDevice.attribute_count')}: {item.attribute_count}</span>
                          <span>{t('homeDevice.capability_count')}: {item.capability_count}</span>
                        </div>
                      </div>
                    </div>
                  </button>
                </div>
              ))}
            </div>
          )}
        </>
      )}

      {deleteTarget && (
        <DeleteModal
          title={t('homeDevice.delete_title')}
          subtitle={t('homeDevice.delete_subtitle').replace('{name}', deleteTarget.name)}
          onConfirm={handleDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      )}
    </div>
  )
}
