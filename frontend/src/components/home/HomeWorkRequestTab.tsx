import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { api } from '../../api'
import { useI18nStore } from '../../stores/i18nStore'
import { useToast } from '../../components/Toast'
import { Icon } from '../../components/Icons'
import CreateMenu from '../../components/CreateMenu'
import DeleteModal from '../../components/DeleteModal'
import LoadingSpinner from '../../components/LoadingSpinner'
import Select from '../../components/Select'
import Tabs, { type TabItem } from '../../components/Tabs'
import HomeWorkRequestCard from './HomeWorkRequestCard'
import type {
  HomeWorkRequest,
  HomeWorkRequestCategory,
} from '../../types/homeWorkRequest'

const CATEGORIES: HomeWorkRequestCategory[] = ['repair', 'improvement', 'maintenance', 'other']

type ReportTab = 'open' | 'converted'

export default function HomeWorkRequestTab({ homeId }: { homeId: number }) {
  const navigate = useNavigate()
  const { t } = useI18nStore()
  const { showToast } = useToast()
  const [searchParams, setSearchParams] = useSearchParams()

  const tab: ReportTab = searchParams.get('reportTab') === 'converted' ? 'converted' : 'open'

  const [items, setItems] = useState<HomeWorkRequest[]>([])
  const [pendingCount, setPendingCount] = useState(0)
  const [openCount, setOpenCount] = useState(0)
  const [convertedCount, setConvertedCount] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [category, setCategory] = useState<HomeWorkRequestCategory | ''>('')
  const [deleteTarget, setDeleteTarget] = useState<HomeWorkRequest | null>(null)

  const setTab = useCallback(
    (next: ReportTab) => {
      const params = new URLSearchParams(searchParams)
      if (next === 'converted') {
        params.set('reportTab', 'converted')
      } else {
        params.delete('reportTab')
      }
      setSearchParams(params, { replace: true })
    },
    [searchParams, setSearchParams],
  )

  const load = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await api.homeWorkRequest.list(homeId, {
        converted: tab === 'converted',
        category,
        include: 'attachments',
      })
      setItems(data?.items ?? [])
      setPendingCount(data?.pending_count ?? 0)
      setOpenCount(data?.open_count ?? 0)
      setConvertedCount(data?.converted_count ?? 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : t('errors.generic'))
    } finally {
      setLoading(false)
    }
  }, [homeId, tab, category, t])

  useEffect(() => {
    load()
  }, [load])

  const handleDelete = useCallback(async () => {
    if (!deleteTarget) return
    try {
      await api.homeWorkRequest.delete(homeId, deleteTarget.id)
      showToast(t('homeWorkRequest.deleted_ok'), 'success')
      setDeleteTarget(null)
      load()
    } catch (err) {
      showToast(err instanceof Error ? err.message : t('errors.generic'), 'error')
    }
  }, [deleteTarget, homeId, load, showToast, t])

  const categoryOptions = [
    { value: '', label: t('homeWorkRequest.filter_all_categories') },
    ...CATEGORIES.map((value) => ({ value, label: t(`homeWorkRequest.category_${value}`) })),
  ]
  const hasCategoryFilter = category !== ''
  const newURL = `/home/${homeId}/workrequests/new`

  const tabItems: TabItem<ReportTab>[] = [
    { key: 'open', label: t('homeWorkRequest.tab_open'), icon: 'warning', count: openCount },
    { key: 'converted', label: t('homeWorkRequest.tab_converted'), icon: 'check', count: convertedCount },
  ]

  const emptyOpen = (
    <div className="bg-card rounded-ios shadow-ios p-8 text-center">
      <div className="w-12 h-12 rounded-ios bg-primary/10 text-primary flex items-center justify-center mx-auto">
        <Icon name="warning" className="w-6 h-6" />
      </div>
      <h3 className="text-lg font-semibold mt-3">{t('homeWorkRequest.empty_title')}</h3>
      <p className="text-sm text-text-secondary mt-1">{t('homeWorkRequest.empty_subtitle')}</p>
    </div>
  )

  const emptyConverted = (
    <div className="bg-card rounded-ios shadow-ios p-8 text-center">
      <div className="w-12 h-12 rounded-ios bg-success/10 text-success flex items-center justify-center mx-auto">
        <Icon name="check" className="w-6 h-6" />
      </div>
      <h3 className="text-lg font-semibold mt-3">{t('homeWorkRequest.empty_converted_title')}</h3>
      <p className="text-sm text-text-secondary mt-1">{t('homeWorkRequest.empty_converted_subtitle')}</p>
      <button
        type="button"
        onClick={() => setTab('open')}
        className="mt-4 inline-flex min-h-[44px] items-center justify-center rounded-ios-sm bg-bg px-4 py-2 text-sm font-medium text-text hover:bg-border transition-colors"
      >
        {t('homeWorkRequest.view_open')}
      </button>
    </div>
  )

  const emptyFiltered = (
    <div className="bg-card rounded-ios shadow-ios p-8 text-center">
      <div className="w-12 h-12 rounded-ios bg-bg text-text-secondary flex items-center justify-center mx-auto">
        <Icon name="search" className="w-6 h-6" />
      </div>
      <h3 className="text-lg font-semibold mt-3">{t('homeWorkRequest.empty_filtered_title')}</h3>
      <p className="text-sm text-text-secondary mt-1">{t('homeWorkRequest.empty_filtered_subtitle')}</p>
      <button
        type="button"
        onClick={() => setCategory('')}
        className="mt-4 inline-flex min-h-[44px] items-center justify-center rounded-ios-sm bg-bg px-4 py-2 text-sm font-medium text-text hover:bg-border transition-colors"
      >
        {t('homeWorkRequest.clear_filters')}
      </button>
    </div>
  )

  const renderContent = () => {
    if (loading) return <LoadingSpinner />
    if (error) {
      return (
        <div className="bg-card rounded-ios shadow-ios p-6 text-center">
          <p className="text-sm text-danger">{error}</p>
          <button type="button" onClick={load} className="mt-3 text-sm text-primary hover:underline">
            {t('homeWorkRequest.retry')}
          </button>
        </div>
      )
    }

    if (tab === 'open' && !hasCategoryFilter && openCount === 0) return emptyOpen
    if (tab === 'converted' && !hasCategoryFilter && convertedCount === 0) return emptyConverted
    if (hasCategoryFilter && items.length === 0) return emptyFiltered

    return (
      <>
        {tab === 'open' && (
          <div className="bg-card rounded-ios shadow-ios p-4">
            <p className="text-xs uppercase tracking-wide text-text-secondary">
              {t('homeWorkRequest.pending_label')}
            </p>
            <p className="text-2xl font-bold mt-1">{pendingCount}</p>
            <p className="text-xs text-text-secondary mt-1">
              {t('homeWorkRequest.pending_hint')}
            </p>
          </div>
        )}

        {items.length === 0 ? (
          <div className="bg-card rounded-ios shadow-ios p-6 text-center text-sm text-text-secondary">
            {t('app.no_results')}
          </div>
        ) : (
          <div className="space-y-3">
            {items.map((item) => (
              <HomeWorkRequestCard
                key={item.id}
                homeId={homeId}
                item={item}
                onOpen={() => navigate(`/home/${homeId}/workrequests/${item.id}`)}
                onEdit={() => navigate(`/home/${homeId}/workrequests/${item.id}/edit`)}
                onDelete={() => setDeleteTarget(item)}
              />
            ))}
          </div>
        )}
      </>
    )
  }

  return (
    <div className="space-y-4">
      <Tabs<ReportTab> items={tabItems} value={tab} onChange={setTab} ariaLabel={t('homeWorkRequest.tab')} />

      <div className="flex flex-col sm:flex-row sm:items-center gap-3 sm:justify-between">
        <div className="grid grid-cols-2 gap-2 sm:flex sm:items-center">
          <Select
            options={categoryOptions}
            value={category}
            onChange={(value) => setCategory(String(value) as HomeWorkRequestCategory | '')}
            placeholder={t('homeWorkRequest.filter_category')}
            emptyLabel={t('app.no_results')}
          />
        </div>
        <div className="flex justify-end">
          <CreateMenu
            options={[
              { label: t('homeWorkRequest.new'), icon: 'plus', onClick: () => navigate(newURL) },
            ]}
          />
        </div>
      </div>

      {renderContent()}

      {deleteTarget && (
        <DeleteModal
          title={t('homeWorkRequest.delete_title')}
          subtitle={t('homeWorkRequest.delete_subtitle').replace('{title}', deleteTarget.title)}
          onConfirm={handleDelete}
          onCancel={() => setDeleteTarget(null)}
        />
      )}
    </div>
  )
}
